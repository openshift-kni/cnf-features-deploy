package dpdk

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"

	sriovv1 "github.com/k8snetworkplumbingwg/sriov-network-operator/api/v1"
	sriovcluster "github.com/k8snetworkplumbingwg/sriov-network-operator/test/util/cluster"
	. "github.com/onsi/gomega"
	"github.com/openshift-kni/cnf-features-deploy/cnf-tests/testsuites/pkg/client"
	"github.com/openshift-kni/cnf-features-deploy/cnf-tests/testsuites/pkg/namespaces"
	"github.com/openshift-kni/cnf-features-deploy/cnf-tests/testsuites/pkg/performanceprofile"
	mcv1 "github.com/openshift/machine-config-operator/pkg/apis/machineconfiguration.openshift.io/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	goclient "sigs.k8s.io/controller-runtime/pkg/client"
)

const snoGatewayConfigAnnotation = "k8s.ovn.org/l3-gateway-config"

var (
	snoDPDKNodeName     string
	snoManagementMAC    string
	snoInterfacePattern = regexp.MustCompile(`^[a-zA-Z0-9_.-]{1,15}$`)
)

func parseSnoDPDKInterfaces(value string) (map[string]struct{}, error) {
	interfaces := make(map[string]struct{})
	for _, name := range strings.Split(value, ",") {
		name = strings.TrimSpace(name)
		if name == "" {
			return nil, fmt.Errorf("CNF_TEST_SRIOV_INTERFACES contains an empty interface name")
		}
		if !snoInterfacePattern.MatchString(name) {
			return nil, fmt.Errorf("invalid SNO SR-IOV interface name %q", name)
		}
		if _, exists := interfaces[name]; exists {
			return nil, fmt.Errorf("duplicate SNO SR-IOV interface %q", name)
		}
		interfaces[name] = struct{}{}
	}
	if len(interfaces) == 0 {
		return nil, fmt.Errorf("CNF_TEST_SRIOV_INTERFACES must list at least one SNO test interface")
	}
	return interfaces, nil
}

func validateSnoDPDKNodeAndPerformanceProfile() {
	nodeList, err := client.Client.Nodes().List(context.Background(), metav1.ListOptions{})
	Expect(err).ToNot(HaveOccurred())
	Expect(nodeList.Items).To(HaveLen(1), "the SNO DPDK suite requires exactly one node")

	node := nodeList.Items[0]
	snoDPDKNodeName = node.Name
	roleLabel := strings.TrimSuffix(workerCnfLabelSelector, "=")
	_, hasRole := node.Labels[roleLabel]
	Expect(hasRole).To(BeTrue(), "SNO node %q must have the %q scheduling label", node.Name, roleLabel)

	filter := os.Getenv(sriovcluster.NodeAndDeviceNameFilterEnvVar)
	Expect(filter).NotTo(BeEmpty(), "%s must restrict SR-IOV discovery to approved SNO interfaces", sriovcluster.NodeAndDeviceNameFilterEnvVar)

	gatewayConfig := node.Annotations[snoGatewayConfigAnnotation]
	Expect(gatewayConfig).NotTo(BeEmpty(), "SNO node is missing its OVN gateway interface annotation")
	var gateway struct {
		Default struct {
			MACAddress string `json:"mac-address"`
		} `json:"default"`
	}
	Expect(json.Unmarshal([]byte(gatewayConfig), &gateway)).To(Succeed())
	snoManagementMAC = strings.ToLower(gateway.Default.MACAddress)
	Expect(snoManagementMAC).NotTo(BeEmpty(), "SNO OVN gateway annotation is missing its MAC address")

	profile, err := performanceprofile.FindDefaultPerformanceProfile(performanceProfileName)
	Expect(err).ToNot(HaveOccurred(), "SNO DPDK requires the preconfigured PerformanceProfile %q", performanceProfileName)
	Expect(profile.Spec.CPU).NotTo(BeNil(), "PerformanceProfile %q must configure isolated CPUs", performanceProfileName)
	Expect(profile.Spec.CPU.Isolated).NotTo(BeNil(), "PerformanceProfile %q must configure isolated CPUs", performanceProfileName)
	valid, err := performanceprofile.ValidatePerformanceProfile(profile)
	Expect(err).ToNot(HaveOccurred())
	Expect(valid).To(BeTrue(), "PerformanceProfile %q must already satisfy the DPDK CPU and hugepage requirements; SNO DPDK will not replace it", performanceProfileName)
	pool := &mcv1.MachineConfigPool{}
	Expect(client.Client.Get(context.Background(), goclient.ObjectKey{Name: "master"}, pool)).To(Succeed())
	Expect(profile.Spec.MachineConfigPoolSelector).NotTo(BeEmpty(), "PerformanceProfile %q must select the built-in master MCP", performanceProfileName)
	Expect(labels.SelectorFromSet(profile.Spec.MachineConfigPoolSelector).Matches(labels.Set(pool.Labels))).To(BeTrue(), "PerformanceProfile %q does not select the master MCP", performanceProfileName)
	Expect(profile.Spec.NodeSelector).NotTo(BeEmpty(), "PerformanceProfile %q must select the SNO node", performanceProfileName)
	selector := labels.Set(profile.Spec.NodeSelector).AsSelector()
	Expect(selector.Matches(labels.Set(node.Labels))).To(BeTrue(), "PerformanceProfile %q does not select the SNO node %q", performanceProfileName, node.Name)
}

func validateSnoDPDKInterfaces() {
	sriovInfos, err := sriovcluster.DiscoverSriov(sriovclient, namespaces.SRIOVOperator)
	Expect(err).ToNot(HaveOccurred())
	Expect(sriovInfos).NotTo(BeNil())
	Expect(sriovInfos.Nodes).To(ConsistOf(snoDPDKNodeName), "SR-IOV discovery must be limited to the single SNO node")

	devices, err := sriovInfos.FindSriovDevices(snoDPDKNodeName)
	Expect(err).ToNot(HaveOccurred())
	Expect(validateSnoDPDKDevices(devices, snoDPDKInterfaces, snoManagementMAC)).To(Succeed())
}

func validateSnoDPDKDevices(devices []*sriovv1.InterfaceExt, allowed map[string]struct{}, managementMAC string) error {
	seen := make(map[string]struct{}, len(devices))
	for _, device := range devices {
		if device == nil {
			return fmt.Errorf("SR-IOV discovery returned a nil interface")
		}
		if _, approved := allowed[device.Name]; !approved {
			return fmt.Errorf("SR-IOV discovery selected unapproved interface %q", device.Name)
		}
		if device.Mac == "" {
			return fmt.Errorf("cannot verify whether SNO interface %q is the management interface: MAC address is missing", device.Name)
		}
		if strings.EqualFold(device.Mac, managementMAC) {
			return fmt.Errorf("refusing to use the OVN management interface %q for DPDK", device.Name)
		}
		seen[device.Name] = struct{}{}
	}
	for name := range allowed {
		if _, found := seen[name]; !found {
			return fmt.Errorf("approved SNO interface %q was not discovered as an eligible SR-IOV PF", name)
		}
	}
	return nil
}

func snoDPDKDeviceAllowed(device *sriovv1.InterfaceExt) bool {
	if device == nil {
		return false
	}
	_, approved := snoDPDKInterfaces[device.Name]
	return approved && device.Mac != "" && !strings.EqualFold(device.Mac, snoManagementMAC)
}

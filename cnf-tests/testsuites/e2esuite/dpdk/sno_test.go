package dpdk

import (
	"testing"

	sriovv1 "github.com/k8snetworkplumbingwg/sriov-network-operator/api/v1"
)

func TestParseSnoDPDKInterfaces(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		want      []string
		wantError bool
	}{
		{name: "comma separated interfaces", input: "ens7f0np0,ens7f3np3", want: []string{"ens7f0np0", "ens7f3np3"}},
		{name: "trims whitespace", input: " ens7f0np0, ens7f3np3 ", want: []string{"ens7f0np0", "ens7f3np3"}},
		{name: "rejects empty selection", input: " , ", wantError: true},
		{name: "rejects trailing separator", input: "ens7f0np0,", wantError: true},
		{name: "rejects empty entry", input: "ens7f0np0,,ens7f3np3", wantError: true},
		{name: "rejects duplicate interfaces", input: "ens7f0np0,ens7f0np0", wantError: true},
		{name: "rejects invalid interface characters", input: "ens7f0np0;touch", wantError: true},
		{name: "rejects overlong interface names", input: "this-interface-name-is-too-long", wantError: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseSnoDPDKInterfaces(tt.input)
			if (err != nil) != tt.wantError {
				t.Fatalf("parseSnoDPDKInterfaces(%q) error = %v, wantError %t", tt.input, err, tt.wantError)
			}
			if tt.wantError {
				return
			}
			if len(got) != len(tt.want) {
				t.Fatalf("parseSnoDPDKInterfaces(%q) returned %d interfaces, want %d", tt.input, len(got), len(tt.want))
			}
			for _, name := range tt.want {
				if _, ok := got[name]; !ok {
					t.Errorf("parseSnoDPDKInterfaces(%q) missing interface %q", tt.input, name)
				}
			}
		})
	}
}

func TestValidateSnoDPDKDevices(t *testing.T) {
	approved := map[string]struct{}{"ens7f0np0": {}, "ens7f3np3": {}}
	const managementMAC = "40:a6:b7:91:92:c8"
	interfaces := []*sriovv1.InterfaceExt{
		{Name: "ens7f0np0", Mac: "40:a6:b7:a0:fd:10"},
		{Name: "ens7f3np3", Mac: "40:a6:b7:a0:fd:13"},
	}
	for _, tt := range []struct {
		name    string
		devices []*sriovv1.InterfaceExt
		wantErr bool
	}{
		{name: "approved interfaces", devices: interfaces},
		{name: "missing approved interface", devices: interfaces[:1], wantErr: true},
		{name: "extra interface matched by broad filter", devices: append(append([]*sriovv1.InterfaceExt{}, interfaces...), &sriovv1.InterfaceExt{Name: "ens2f0", Mac: "10:10:10:10:10:10"}), wantErr: true},
		{name: "management interface disguised as test interface", devices: []*sriovv1.InterfaceExt{{Name: "ens7f0np0", Mac: "40:A6:B7:91:92:C8"}, interfaces[1]}, wantErr: true},
		{name: "missing MAC prevents management interface verification", devices: []*sriovv1.InterfaceExt{{Name: "ens7f0np0"}, interfaces[1]}, wantErr: true},
		{name: "nil interface", devices: []*sriovv1.InterfaceExt{nil, interfaces[1]}, wantErr: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := validateSnoDPDKDevices(tt.devices, approved, managementMAC)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateSnoDPDKDevices() error = %v, want error %t", err, tt.wantErr)
			}
		})
	}
}

func TestSnoDPDKDeviceAllowed(t *testing.T) {
	previousInterfaces, previousMAC := snoDPDKInterfaces, snoManagementMAC
	t.Cleanup(func() {
		snoDPDKInterfaces, snoManagementMAC = previousInterfaces, previousMAC
	})
	snoDPDKInterfaces = map[string]struct{}{"ens7f0np0": {}}
	snoManagementMAC = "40:a6:b7:91:92:c8"

	for _, tt := range []struct {
		name   string
		device *sriovv1.InterfaceExt
		want   bool
	}{
		{name: "approved test NIC", device: &sriovv1.InterfaceExt{Name: "ens7f0np0", Mac: "40:a6:b7:a0:fd:10"}, want: true},
		{name: "unapproved NIC", device: &sriovv1.InterfaceExt{Name: "eno12399np0", Mac: "40:a6:b7:a0:fd:10"}},
		{name: "management MAC even with approved name", device: &sriovv1.InterfaceExt{Name: "ens7f0np0", Mac: "40:A6:B7:91:92:C8"}},
		{name: "missing MAC", device: &sriovv1.InterfaceExt{Name: "ens7f0np0"}},
		{name: "nil interface"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := snoDPDKDeviceAllowed(tt.device); got != tt.want {
				t.Errorf("snoDPDKDeviceAllowed(%v) = %t, want %t", tt.device, got, tt.want)
			}
		})
	}
}

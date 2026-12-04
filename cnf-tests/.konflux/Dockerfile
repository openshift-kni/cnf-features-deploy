FROM registry.redhat.io/openshift4/ose-cli-rhel9:v4.22.0 AS oc

FROM registry.redhat.io/openshift/golang-builder:golang-builder-v1.26-rhel9@sha256:78bd08b0aa5520dec6f388f5d17c5da6e44ee9b8f826aebc8f3264738e9532e2 AS builder-stresser
ENV PKG_NAME=github.com/openshift-kni/cnf-features-deploy
ENV PKG_PATH=/go/src/$PKG_NAME
ENV TESTER_PATH=$PKG_PATH/cnf-tests/pod-utils/stresser
RUN mkdir -p $PKG_PATH
COPY . $PKG_PATH/
WORKDIR $TESTER_PATH
RUN go build -mod=vendor -o /stresser

FROM registry.redhat.io/openshift/golang-builder:golang-builder-v1.26-rhel9@sha256:78bd08b0aa5520dec6f388f5d17c5da6e44ee9b8f826aebc8f3264738e9532e2 AS builder-sctptester
ENV PKG_NAME=github.com/openshift-kni/cnf-features-deploy
ENV PKG_PATH=/go/src/$PKG_NAME
ENV TESTER_PATH=$PKG_PATH/cnf-tests/pod-utils/sctptester
RUN mkdir -p $PKG_PATH
COPY . $PKG_PATH/
WORKDIR $TESTER_PATH
RUN go build -mod=vendor -o /sctptest

FROM registry.redhat.io/openshift/golang-builder:golang-builder-v1.26-rhel9@sha256:78bd08b0aa5520dec6f388f5d17c5da6e44ee9b8f826aebc8f3264738e9532e2 AS builder-hugepages-allocator
ENV PKG_NAME=github.com/openshift-kni/cnf-features-deploy
ENV PKG_PATH=/go/src/$PKG_NAME
ENV TESTER_PATH=$PKG_PATH/cnf-tests/pod-utils/hugepages-allocator
RUN mkdir -p $PKG_PATH
COPY . $PKG_PATH/
WORKDIR $TESTER_PATH
RUN go build -mod=vendor -o /hugepages-allocator

FROM registry.redhat.io/openshift/golang-builder:golang-builder-v1.26-rhel9@sha256:78bd08b0aa5520dec6f388f5d17c5da6e44ee9b8f826aebc8f3264738e9532e2 AS builder-latency-test-runners
ENV PKG_NAME=github.com/openshift-kni/cnf-features-deploy
ENV PKG_PATH=/go/src/$PKG_NAME
ENV TESTER_PATH=$PKG_PATH/cnf-tests/pod-utils
RUN mkdir -p $PKG_PATH
COPY . $PKG_PATH/
WORKDIR $TESTER_PATH
RUN go build -mod=vendor -o /oslat-runner oslat-runner/main.go && \
    go build -mod=vendor -o /cyclictest-runner cyclictest-runner/main.go && \
    go build -mod=vendor -o /hwlatdetect-runner hwlatdetect-runner/main.go

FROM registry.redhat.io/openshift/golang-builder:golang-builder-v1.26-rhel9@sha256:78bd08b0aa5520dec6f388f5d17c5da6e44ee9b8f826aebc8f3264738e9532e2 AS gobuilder
WORKDIR /app
COPY . .
RUN make test-bin

# Container runtime image
FROM registry.access.redhat.com/ubi9/ubi-minimal:latest

RUN mkdir -p /usr/local/etc/cnf
RUN microdnf install -y lksctp-tools iproute \
      ethtool iputils procps-ng numactl-libs iptables nftables \
      kmod realtime-tests linuxptp iperf3 nc findutils \
      python3 # python3 is needed for hwlatdetect

COPY --from=oc /usr/bin/oc /usr/bin/oc
COPY --from=gobuilder /app/cnf-tests/submodules/cluster-node-tuning-operator/build/_output/bin/latency-e2e.test /usr/bin/latency-e2e.test
COPY --from=gobuilder /app/cnf-tests/entrypoint/test-run.sh /usr/bin/test-run.sh
COPY --from=gobuilder /app/cnf-tests/bin/mirror /usr/bin/mirror
COPY --from=gobuilder /app/cnf-tests/mirror/images.json /usr/local/etc/cnf
COPY --from=builder-latency-test-runners /oslat-runner /usr/bin/oslat-runner
COPY --from=builder-latency-test-runners /cyclictest-runner /usr/bin/cyclictest-runner
COPY --from=builder-latency-test-runners /hwlatdetect-runner /usr/bin/hwlatdetect-runner
COPY --from=builder-stresser /stresser /usr/bin/stresser
COPY --from=builder-sctptester /sctptest /usr/bin/sctptest
COPY --from=builder-hugepages-allocator /hugepages-allocator /usr/bin/hugepages-allocator

RUN sed -i 's/quay.io\/openshift-kni\//registry.redhat.io\/openshift5\//g' /usr/local/etc/cnf/images.json
RUN sed -i 's/cnf-tests:5.0/cnf-tests-rhel9:v5.0/g' /usr/local/etc/cnf/images.json
RUN sed -i 's/dpdk:5.0/dpdk-base-rhel9:v5.0/g' /usr/local/etc/cnf/images.json

ENV OCP_VERSION=5.0
ENV IMAGE_REGISTRY=registry.redhat.io/openshift5/
ENV CNF_TESTS_IMAGE=cnf-tests-rhel9:v${OCP_VERSION}
ENV DPDK_TESTS_IMAGE=dpdk-base-rhel9:v${OCP_VERSION}

CMD ["/usr/bin/test-run.sh"]

LABEL com.redhat.component="cnf-tests-container" \
      name="openshift5/cnf-tests-rhel9" \
      cpe="cpe:/a:redhat:openshift:5.0::el9" \
      summary="Cluster verification tests image" \
      io.openshift.expose-services="" \
      io.openshift.tags="data,images" \
      io.k8s.display-name="cnf-tests" \
      io.openshift.maintainer.component="Telco CNF tests image" \
      io.openshift.maintainer.product="OpenShift Container Platform" \
      io.k8s.description="Cluster verification tests image" \
      maintainer="cnf-devel@redhat.com" \
      description="Cluster verification tests image" \
      url="https://github.com/openshift-kni/cnf-features-deploy"

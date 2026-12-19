FROM registry.redhat.io/openshift4/ose-cli:v4.15.0 AS oc

FROM registry.redhat.io/openshift/golang-builder:golang-builder-v1.19-rhel8@sha256:7773d888eaa359ee69159cb6f71fadd7206a7d9dadc9671afd071dc7f1d9383e AS builder-stresser
ENV PKG_NAME=github.com/openshift-kni/cnf-features-deploy
ENV PKG_PATH=/go/src/$PKG_NAME
ENV TESTER_PATH=$PKG_PATH/cnf-tests/pod-utils/stresser
RUN mkdir -p $PKG_PATH
COPY . $PKG_PATH/
WORKDIR $TESTER_PATH
RUN go build -mod=vendor -o /stresser

FROM registry.redhat.io/openshift/golang-builder:golang-builder-v1.19-rhel8@sha256:7773d888eaa359ee69159cb6f71fadd7206a7d9dadc9671afd071dc7f1d9383e AS builder-sctptester
ENV PKG_NAME=github.com/openshift-kni/cnf-features-deploy
ENV PKG_PATH=/go/src/$PKG_NAME
ENV TESTER_PATH=$PKG_PATH/cnf-tests/pod-utils/sctptester
RUN mkdir -p $PKG_PATH
COPY . $PKG_PATH/
WORKDIR $TESTER_PATH
RUN go build -mod=vendor -o /sctptest

FROM registry.redhat.io/openshift/golang-builder:golang-builder-v1.19-rhel8@sha256:7773d888eaa359ee69159cb6f71fadd7206a7d9dadc9671afd071dc7f1d9383e AS builder-latency-test-runners
ENV PKG_NAME=github.com/openshift-kni/cnf-features-deploy
ENV PKG_PATH=/go/src/$PKG_NAME
ENV TESTER_PATH=$PKG_PATH/cnf-tests/pod-utils
RUN mkdir -p $PKG_PATH
COPY . $PKG_PATH/
WORKDIR $TESTER_PATH
RUN go build -mod=vendor -o /oslat-runner oslat-runner/main.go && \
    go build -mod=vendor -o /cyclictest-runner cyclictest-runner/main.go && \
    go build -mod=vendor -o /hwlatdetect-runner hwlatdetect-runner/main.go

FROM registry.redhat.io/openshift/golang-builder:golang-builder-v1.19-rhel8@sha256:7773d888eaa359ee69159cb6f71fadd7206a7d9dadc9671afd071dc7f1d9383e AS gobuilder
WORKDIR /app
COPY . .
RUN make test-bin

# Container runtime image
FROM registry.access.redhat.com/ubi8-minimal:latest

RUN mkdir -p /usr/local/etc/cnf
RUN microdnf install -y lksctp-tools iproute libhugetlbfs-utils libhugetlbfs \
      tmux ethtool iputils procps-ng numactl-libs iptables \
      kmod rt-tests linuxptp iperf3 nc findutils \
      python3 # python3 is needed for hwlatdetect

COPY --from=oc /usr/bin/oc /usr/bin/oc
COPY --from=gobuilder /app/cnf-tests/bin/cnftests /usr/bin/cnftests
COPY --from=gobuilder /app/cnf-tests/bin/configsuite /usr/bin/configsuite
COPY --from=gobuilder /app/cnf-tests/bin/validationsuite /usr/bin/validationsuite
COPY --from=gobuilder /app/cnf-tests/entrypoint/test-run.sh /usr/bin/test-run.sh
COPY --from=gobuilder /app/cnf-tests/bin/mirror /usr/bin/mirror
COPY --from=gobuilder /app/cnf-tests/mirror/images.json /usr/local/etc/cnf
COPY --from=builder-latency-test-runners /oslat-runner /usr/bin/oslat-runner
COPY --from=builder-latency-test-runners /cyclictest-runner /usr/bin/cyclictest-runner
COPY --from=builder-latency-test-runners /hwlatdetect-runner /usr/bin/hwlatdetect-runner
COPY --from=builder-stresser /stresser /usr/bin/stresser
COPY --from=builder-sctptester /sctptest /usr/bin/sctptest

RUN sed -i 's/quay.io\/openshift-kni\//registry.redhat.io\/openshift4\//g' /usr/local/etc/cnf/images.json
RUN sed -i 's/cnf-tests:4.12/cnf-tests-rhel8:v4.12/g' /usr/local/etc/cnf/images.json
RUN sed -i 's/dpdk:4.12/dpdk-base-rhel8:v4.12/g' /usr/local/etc/cnf/images.json

ENV OCP_VERSION=4.12
ENV IMAGE_REGISTRY=registry.redhat.io/openshift4/
ENV CNF_TESTS_IMAGE=cnf-tests-rhel8:v${OCP_VERSION}
ENV DPDK_TESTS_IMAGE=dpdk-base-rhel8:v${OCP_VERSION}
ENV SUITES_PATH=/usr/bin/

CMD ["/usr/bin/test-run.sh"]

LABEL com.redhat.component="cnf-tests-container" \
      name="openshift4/cnf-tests-rhel8" \
      cpe="cpe:/a:redhat:openshift:4.12::el8" \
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

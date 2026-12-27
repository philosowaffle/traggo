# Runs on the build host's arch: ca-certificates.crt is arch-independent, and
# release runners have no QEMU, so a RUN under the target arch would fail with
# "exec format error". Keep RUN instructions out of the final stage too.
FROM --platform=$BUILDPLATFORM alpine:3.22 AS certs
RUN apk add --no-cache ca-certificates

FROM scratch
LABEL org.opencontainers.image.source="https://github.com/philosowaffle/traggo"
WORKDIR /opt/traggo
COPY --from=certs /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY traggo /opt/traggo
EXPOSE 3030
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 CMD ["/opt/traggo/traggo", "healthcheck"]
ENTRYPOINT ["./traggo"]

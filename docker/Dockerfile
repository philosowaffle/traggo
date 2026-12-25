FROM alpine:3.22 AS certs
RUN apk add --no-cache ca-certificates

FROM scratch
LABEL org.opencontainers.image.source="https://github.com/philosowaffle/traggo"
WORKDIR /opt/traggo
COPY --from=certs /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY traggo /opt/traggo
EXPOSE 3030
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 CMD ["/opt/traggo/traggo", "healthcheck"]
ENTRYPOINT ["./traggo"]

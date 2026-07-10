FROM docker.io/golang:1.26.5-alpine3.24 AS BUILDER
# FROM docker.io/golang:1.26.5-trixie AS BUILDER

WORKDIR /usr/src/app

# pre-copy/cache go.mod for pre-downloading dependencies and only redownloading them in subsequent builds if they change
COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -v -o ./go-speedtest-cli main.go

FROM scratch

COPY --from=BUILDER /usr/src/app/binaries /usr/local/bin/binaries
COPY --from=BUILDER /usr/src/app/go-speedtest-cli /usr/local/bin/go-speedtest-cli
COPY --from=BUILDER /usr/src/app/speedtest-cli.json /usr/local/bin/.config/ookla/speedtest-cli.json
COPY --from=BUILDER /usr/src/app/speedtest-cli.json /root/.config/ookla/speedtest-cli.json
COPY --from=BUILDER /usr/src/app/speedtest-cli.json .config/ookla/speedtest-cli.json
COPY --from=BUILDER /usr/src/app/speedtest-cli.json speedtest-cli.json
# Copy the CA certificates from the builder image to the scratch image, otherwise this error occurs:
# ```
# http.DefaultClient.Do failed, err=Get "https://ipinfo.io/json": tls: failed to verify certificate: x509: certificate signed by unknown authority
# Failed to retrieve IP information
# ```
COPY --from=BUILDER /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

WORKDIR /usr/local/bin
ENTRYPOINT ["go-speedtest-cli"]


FROM docker.io/golang:1.26.5-alpine3.24
# FROM docker.io/golang:1.26.5-trixie

WORKDIR /usr/src/app

# pre-copy/cache go.mod for pre-downloading dependencies and only redownloading them in subsequent builds if they change
COPY go.mod go.sum ./
RUN go mod download

COPY . .
COPY speedtest-cli.json /root/.config/ookla/speedtest-cli.json

RUN go build -v -o /usr/local/bin/app main.go

ENTRYPOINT ["app"]

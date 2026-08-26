FROM golang:1.26

ENV GOPROXY=off GOSUMDB=off CGO_ENABLED=1
WORKDIR /src
COPY go.mod go.sum ./
COPY vendor ./vendor
COPY . .
RUN go build -mod=vendor -o /opt/flueguard ./cmd/flueguard
CMD ["/opt/flueguard"]

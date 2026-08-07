FROM --platform=$BUILDPLATFORM registry-cn-hangzhou.ack.aliyuncs.com/dev/golang:1.23.7 AS builder
ARG TARGETOS
ARG TARGETARCH

WORKDIR /usr/local/alibabacloudkmsagent

COPY go.mod go.sum ./
RUN go mod download

COPY main.go main.go
COPY cmd/ cmd/
COPY configs/ configs/
COPY internal/ internal/
COPY pkg/ pkg/

RUN CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH} go build .

FROM --platform=${TARGETPLATFORM:-linux/amd64} registry-cn-hangzhou.ack.aliyuncs.com/dev/alpine:3.20-base


WORKDIR /usr/local/alibabacloudkmsagent

COPY --from=builder /usr/local/alibabacloudkmsagent/alibabacloud-kms-agent .
COPY --from=builder /usr/local/alibabacloudkmsagent/configs/config.toml .

CMD ["./alibabacloud-kms-agent", "agent", "./config.toml"]

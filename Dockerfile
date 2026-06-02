# APP
FROM golang:1.26-alpine AS go-builder

WORKDIR /src

COPY go.mod .
COPY go.sum .

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 \
    GOOS=linux \
    go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/node \
    ./cmd/node

# XRAY
FROM alpine:latest AS xray-builder

ARG XRAY_VERSION=v25.6.8

RUN apk add --no-cache \
    wget \
    unzip

COPY scripts/xray.sh /xray.sh

RUN chmod +x /xray.sh && \
    XRAY_VERSION=${XRAY_VERSION} /xray.sh

# Final image
FROM alpine:latest

RUN apk add --no-cache \
    ca-certificates \
    tzdata

WORKDIR /app
RUN mkdir -p \
    /app/data \
    /app/logs

COPY --from=go-builder /out/node ./node

COPY --from=xray-builder /opt/xray ./xray

RUN chmod +x \
    /app/node \
    /app/xray/xray

ENTRYPOINT ["/app/node"]
FROM golang:1.27-alpine AS builder
WORKDIR /src
ARG GOPROXY=https://goproxy.cn,https://proxy.golang.org

# go.mod replaces watchtower.local/sdk with ./third_party/watchtower.
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -mod=readonly -trimpath -tags timetzdata \
        -ldflags="-s -w" -o /out/ztimer ./cmd/ztimer && \
    mkdir -p /out/log

FROM scratch
ENV TZ=Asia/Shanghai
WORKDIR /app
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder --chown=65532:65532 /out/ /app/
USER 65532:65532
EXPOSE 9001 9002
ENTRYPOINT ["/app/ztimer"]
CMD ["-conf", "/app/configs"]

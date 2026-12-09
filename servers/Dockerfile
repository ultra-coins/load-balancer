# DB のマイグレーションを適用するイメージ。deploy/admin.yaml の initContainer が使う
FROM docker.io/arigaio/atlas:1.4.2-community-alpine AS migrate
COPY servers/migrations /migrations

FROM golang:1.27.4 AS base

WORKDIR /app

COPY go.mod go.sum ./
COPY gen ./gen
COPY servers ./servers

FROM base AS admin
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -buildvcs=false -o /load-balancer ./servers/cmd/admin

CMD ["/load-balancer"]

FROM base AS xds
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -buildvcs=false -o /load-balancer ./servers/cmd/xds

CMD ["/load-balancer"]

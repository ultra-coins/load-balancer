# DB のマイグレーションを適用するイメージ。deploy/admin.yaml の initContainer が使う
FROM docker.io/arigaio/atlas:1.4.2-community-alpine AS migrate
COPY servers/migrations /migrations

FROM golang:1.27.4 AS base

WORKDIR /app

COPY . ./

FROM base AS admin
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -o /load-balancer ./servers/cmd/admin

CMD ["/load-balancer"]

FROM base AS xds
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -o /load-balancer ./servers/cmd/xds

CMD ["/load-balancer"]

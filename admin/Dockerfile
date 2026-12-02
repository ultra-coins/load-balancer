FROM golang:1.27.4

WORKDIR /app

COPY . ./
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -o /load-balancer .

CMD ["/load-balancer"]

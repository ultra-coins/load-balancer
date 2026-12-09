# load-balancer

## ディレクトリ構成

| パス | 内容 |
| --- | --- |
| `go.mod` | Go のモジュール（`github.com/ultra-coins/load-balancer`、単一モジュール） |
| `servers/cmd/admin` | 管理 API サーバー（ConnectRPC、OIDC 認証、PostgreSQL） |
| `servers/cmd/xds` | envoy に設定を配る xDS コントロールプレーン |
| `servers/cmd/atlas-loader` | Atlas が移行先とするスキーマを出力する |
| `servers/internal/` | サーバーの実装（auth, session, store, web など） |
| `servers/migrations/` | Atlas のマイグレーション（`make migrate-diff`） |
| `clients/cmd/cli` | admin API を操作する CLI（`lbctl`） |
| `clients/internal/` | CLI の実装（OIDC ログイン、認証情報、API クライアント） |
| `gen/` | `proto/` から生成したコード（`make proto`） |
| `deploy/` | Kubernetesのマニフェスト |
| `proto/` | Protocol Buffers 定義 |
| `web/` | フロントエンド |
| `envoy/` | envoy の bootstrap（mTLS で xds に接続して設定を受け取る） |
| `scripts/` | 開発用の補助スクリプト |
| `coredns/` | `*.lb.local` を envoy に向ける CoreDNS の設定 |
| `dex-config.yaml` | OIDC プロバイダ dex の設定 |
| `compose.yaml` | admin, xds, envoy, coredns, dex, postgres の構成 |

## Docker イメージ

`servers/Dockerfile` はターゲットでコマンドを切り替える。

```sh
docker build -f servers/Dockerfile --target admin .
docker build -f servers/Dockerfile --target xds .
```

## 主な make ターゲット

| ターゲット | 内容 |
| --- | --- |
| `make certs` | xDS の mTLS 用の証明書を `certs/` に作る（初回の `docker compose up` の前に実行する） |
| `make admin` / `make xds` | 該当サービスだけ再ビルドして再起動 |
| `make test` | テスト |
| `make proto` | `gen` を再生成 |
| `make migrate-diff NAME=<name>` | GORM モデルの変更からマイグレーションを作る |

## ローカルでの開発

```sh
./bin/lbctl login --server http://localhost:4000 --insecure --issuer http://dex:5556/dex --client-id example-app
```

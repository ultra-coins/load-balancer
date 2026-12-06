# load-balancer

## ディレクトリ構成

| パス | 内容 |
| --- | --- |
| `backend/` | Go のバックエンド（単一モジュール） |
| `backend/cmd/admin` | 管理 API サーバー（ConnectRPC、OIDC 認証、PostgreSQL） |
| `backend/cmd/xds` | envoy に設定を配る xDS コントロールプレーン |
| `backend/cmd/atlas-loader` | Atlas が移行先とするスキーマを出力する |
| `backend/internal/` | admin の実装（auth, session, store, web など） |
| `backend/gen/` | `proto/` から生成したコード（`make proto`） |
| `backend/migrations/` | Atlas のマイグレーション（`make migrate-diff`） |
| `deploy/` | Kubernetesのマニフェスト |
| `proto/` | Protocol Buffers 定義 |
| `web/` | フロントエンド |
| `envoy/` | envoy の bootstrap（mTLS で xds に接続して設定を受け取る） |
| `scripts/` | 開発用の補助スクリプト |
| `coredns/` | `*.lb.local` を envoy に向ける CoreDNS の設定 |
| `dex-config.yaml` | OIDC プロバイダ dex の設定 |
| `compose.yaml` | admin, xds, envoy, coredns, dex, postgres の構成 |

## Docker イメージ

`backend/Dockerfile` はターゲットでコマンドを切り替える。

```sh
docker build --target admin backend
docker build --target xds backend
```

## 主な make ターゲット

| ターゲット | 内容 |
| --- | --- |
| `make certs` | xDS の mTLS 用の証明書を `certs/` に作る（初回の `docker compose up` の前に実行する） |
| `make admin` / `make xds` | 該当サービスだけ再ビルドして再起動 |
| `make test` | backend のテスト |
| `make proto` | `backend/gen` を再生成 |
| `make migrate-diff NAME=<name>` | GORM モデルの変更からマイグレーションを作る |

## ローカルでの開発

```sh
./bin/lbctl login --server http://localhost:4000 --insecure --issuer http://dex:5556/dex --client-id example-app
```

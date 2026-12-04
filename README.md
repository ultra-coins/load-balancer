# load-balancer

## ディレクトリ構成

| パス | 内容 |
| --- | --- |
| `backend/` | Go のバックエンド（単一モジュール） |
| `backend/cmd/admin` | 管理 API サーバー（ConnectRPC、OIDC 認証、PostgreSQL） |
| `backend/cmd/xds` | envoy に設定を配る xDS コントロールプレーン |
| `backend/cmd/speaker` | envoy が健全な間だけ VIP を BGP で広報する(envoy のサイドカー) |
| `backend/cmd/atlas-loader` | Atlas が移行先とするスキーマを出力する |
| `backend/internal/` | admin の実装（auth, session, store, web など） |
| `backend/gen/` | `proto/` から生成したコード（`make proto`） |
| `backend/migrations/` | Atlas のマイグレーション（`make migrate-diff`） |
| `deploy/` | Kubernetesのマニフェスト |
| `proto/` | Protocol Buffers 定義 |
| `web/` | フロントエンド |
| `envoy/` | envoy の bootstrap（xds に接続して設定を受け取る） |
| `coredns/` | `*.lb.local` を envoy に向ける CoreDNS の設定 |
| `dex-config.yaml` | OIDC プロバイダ dex の設定 |
| `compose.yaml` | admin, xds, envoy, coredns, dex, postgres の構成 |

## Docker イメージ

`backend/Dockerfile` はターゲットでコマンドを切り替える。

```sh
docker build --target admin backend
docker build --target xds backend
docker build --target speaker backend
```

## 主な make ターゲット

| ターゲット | 内容 |
| --- | --- |
| `make admin` / `make xds` | 該当サービスだけ再ビルドして再起動 |
| `make test` | backend のテスト |
| `make proto` | `backend/gen` を再生成 |
| `make migrate-diff NAME=<name>` | GORM モデルの変更からマイグレーションを作る |

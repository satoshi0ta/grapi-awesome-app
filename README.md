# Awesome App

grapi フレームワークを使用した Go の gRPC サービスアプリケーション

## 概要

このプロジェクトは書籍管理機能を提供する gRPC サービスです。grpc-gateway を使用して HTTP REST エンドポイントも同時に提供します。

## プロジェクト構成

```
.
├── cmd/server/          # アプリケーションエントリーポイント
├── app/server/          # ビジネスロジック実装
├── api/                 # API定義と生成コード
│   ├── protos/         # Protocol Buffers定義
│   └── *.pb.go         # 生成されたGoコード
├── grapi.toml          # grapiフレームワーク設定
└── go.mod              # Goモジュール定義
```

## 技術スタック

- Go 1.24.5
- gRPC
- grpc-gateway
- Protocol Buffers
- grapi フレームワーク

## 主要依存関係

- `github.com/x-izumin/grapi` - gRPC アプリケーションフレームワーク
- `github.com/grpc-ecosystem/grpc-gateway` - gRPC-HTTP gateway
- `google.golang.org/grpc` - gRPC Go 実装

## 使い方

### 1. 依存関係のインストール

```bash
go mod download
```

### 2. Protocol Buffers のコード生成

API 定義を変更した場合は、以下のコマンドでコードを再生成します：

```bash
go generate ./...
```

または grapi コマンドを使用：

```bash
./bin/grapi protoc
```

### 3. サーバーの起動

```bash
go run cmd/server/main.go
```

または、ビルドしてから実行：

```bash
go build -o bin/server cmd/server/main.go
./bin/server
```

### 4. API エンドポイント

このサービスは以下のエンドポイントを提供します：

#### gRPC エンドポイント

- デフォルトポート: `:9000`

#### HTTP REST エンドポイント (grpc-gateway 経由)

- デフォルトポート: `:8080`

利用可能な API：

- `GET /books` - 書籍一覧を取得
- `GET /books/{book_id}` - 特定の書籍を取得
- `POST /books` - 新しい書籍を作成
- `PATCH /books/{book_id}` - 書籍情報を更新
- `DELETE /books/{book_id}` - 書籍を削除

### 5. 開発ツール

grapi フレームワークは開発を支援する様々なツールを提供しています：

```bash
# 新しいサービスを追加
grapi g service [service_name]

# 新しいメソッドを追加
grapi g method [service_name] [method_name]
```

### 6. テストの実行

```bash
go test ./...
```

## 詳細情報

grapi フレームワークの詳細については、[公式ドキュメント](https://github.com/x-izumin/grapi)を参照してください。

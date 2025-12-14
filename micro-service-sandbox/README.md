# Micro Service Sandbox

マイクロサービスアーキテクチャの学習・検証用サンドボックスプロジェクトです。

## システム構成

### アーキテクチャ概要

```
                              ┌──────────────────┐
                      ┌──────▶│   User Service   │────┐
                      │ gRPC  │     (Go/gRPC)    │    │
                      │       │   Port:50051     │    │ SNS Publish
                      │       └──────────────────┘    │
                      │                               ▼
┌─────────────┐       │       ┌──────────────────┐  ┌──────────────┐
│   Frontend  │───────┼──────▶│   Task Service   │◀─│  LocalStack  │
│  (Next.js)  │       │ gRPC  │    (Go/gRPC)     │  │   (SNS/SQS)  │
│  Port:4000  │       │       │   Port:50052     │──│  Port:4566   │
└─────────────┘       │       └──────────────────┘  └──────────────┘
                      │         SQS Subscribe │        ▲  │
                      │         SNS Publish   │        │  │ SQS Subscribe
                      │                       └────────┘  │
                      │       ┌──────────────────┐        │
                      └──────▶│ Comment Service  │◀───────┘
                        gRPC  │    (Go/gRPC)     │
                              │   Port:50053     │
                              └──────────────────┘
```

**通信フロー:**
- Frontend → 各サービス: gRPC による直接通信
- User Service → LocalStack: ユーザーイベントを SNS に発行
- Task Service ← LocalStack: ユーザーイベントを SQS から購読
- Task Service → LocalStack: タスクイベントを SNS に発行
- Comment Service ← LocalStack: ユーザー/タスクイベントを SQS から購読

### サービス一覧

| サービス | 言語/フレームワーク | ポート | 説明 |
|----------|---------------------|--------|------|
| Frontend | Next.js 14 / React 18 | 4000 (外部) / 3000 (内部) | WebフロントエンドUI |
| User Service | Go / gRPC | 50051 | ユーザー管理サービス |
| Task Service | Go / gRPC | 50052 | タスク管理サービス |
| Comment Service | Go / gRPC | 50053 | コメント管理サービス |

### インフラストラクチャ

| コンポーネント | イメージ | ポート | 説明 |
|----------------|----------|--------|------|
| PostgreSQL (User) | postgres:15-alpine | 5434 | User Serviceのデータベース |
| PostgreSQL (Task) | postgres:15-alpine | 5433 | Task Serviceのデータベース |
| PostgreSQL (Comment) | postgres:15-alpine | 5435 | Comment Serviceのデータベース |
| LocalStack | localstack/localstack:3.0 | 4566 | AWS SNS/SQS エミュレータ |

### メッセージング構成 (Pub/Sub)

#### SNS Topics
- `user-events` - ユーザー関連イベント
- `task-events` - タスク関連イベント

#### SQS Queues
- `task-service-user-queue` - Task Serviceがユーザーイベントを受信
- `comment-service-user-queue` - Comment Serviceがユーザーイベントを受信
- `comment-service-task-queue` - Comment Serviceがタスクイベントを受信

## 必要条件

- Docker & Docker Compose
- Go 1.23以上 (ローカル開発用)
- Node.js 20以上 (フロントエンド開発用)
- protoc (Protocol Buffers コンパイラ)
- Kubernetes / Minikube (K8sデプロイ用、オプション)

> **Note:** Kubernetes マニフェストは現在 User Service, Task Service, Frontend のみ対応しています。Comment Service の K8s 対応は未実装です。

## 起動方法

### Docker Compose での起動 (推奨)

#### LocalStack (AWS SNS/SQS) を使用する場合

```bash
# 全サービスをビルド＆起動
make docker-compose-up

# または直接 docker-compose を実行
docker-compose up --build -d

# ログを確認
make docker-compose-logs

# 停止 (ボリュームも削除)
make docker-compose-down
```

#### Kafka を使用する場合

```bash
docker-compose -f docker-compose.kafka.yaml up --build -d
```

起動後、ブラウザで http://localhost:4000 にアクセスしてください。

### ローカル開発

各サービスを個別に起動する場合：

```bash
# データベースとLocalStackのみ起動
docker-compose up -d postgres-user postgres-task postgres-comment localstack localstack-init

# User Service
make dev-user
# または: cd services/user-service && go run ./cmd/server

# Task Service
make dev-task
# または: cd services/task-service && go run ./cmd/server

# Frontend
make dev-frontend
# または: cd frontend && npm run dev
```

### Kubernetes (Minikube) での起動

```bash
# Minikubeの起動とDockerイメージのビルド
make k8s-setup

# リソースのデプロイ
make k8s-deploy

# フロントエンドへのポートフォワード
make k8s-port-forward

# クリーンアップ
make k8s-delete
```

## ディレクトリ構成

```
micro-service-sandbox/
├── docker-compose.yaml          # メイン構成ファイル (LocalStack)
├── docker-compose.kafka.yaml    # Kafka使用時の構成ファイル
├── Makefile                     # ビルド・起動コマンド
├── proto/                       # Protocol Buffers 定義 (共有)
│   ├── user/user.proto
│   ├── task/task.proto
│   └── comment/comment.proto
├── services/
│   ├── user-service/           # ユーザー管理サービス
│   │   ├── cmd/server/         # エントリポイント
│   │   ├── internal/
│   │   │   ├── handler/        # gRPCハンドラ
│   │   │   ├── model/          # データモデル
│   │   │   ├── repository/     # データアクセス層
│   │   │   └── pubsub/         # SNS/Kafka パブリッシャー
│   │   ├── pb/                 # 生成されたgRPCコード
│   │   ├── proto/              # サービス固有のproto定義
│   │   └── Dockerfile
│   ├── task-service/           # タスク管理サービス
│   │   ├── cmd/server/
│   │   ├── internal/
│   │   │   ├── handler/
│   │   │   ├── model/
│   │   │   ├── repository/     # task_repository, user_repository
│   │   │   └── pubsub/         # SQSサブスクライバー, SNSパブリッシャー
│   │   ├── pb/
│   │   ├── proto/
│   │   └── Dockerfile
│   └── comment-service/        # コメント管理サービス
│       ├── cmd/server/
│       ├── internal/
│       │   ├── handler/
│       │   ├── model/
│       │   ├── repository/     # comment_repository, user_repository, task_repository
│       │   └── pubsub/         # SQSサブスクライバー
│       ├── pb/                 # (空 - Dockerfile内で生成)
│       ├── proto/
│       └── Dockerfile
├── frontend/                   # Webフロントエンド (BFF)
│   ├── src/
│   │   ├── app/               # Next.js App Router (/users, /tasks, /comments)
│   │   ├── components/        # Reactコンポーネント
│   │   └── lib/grpc/          # gRPCクライアント (user, task, comment)
│   ├── package.json
│   └── Dockerfile
├── k8s/                        # Kubernetes マニフェスト (comment-service未対応)
│   ├── namespace.yaml
│   ├── postgres-user.yaml
│   ├── postgres-task.yaml
│   ├── localstack.yaml
│   ├── user-service.yaml
│   ├── task-service.yaml
│   └── frontend.yaml
└── scripts/
    ├── generate-proto.sh       # protoファイルからGoコード生成 (user, taskのみ)
    └── init-localstack.sh      # LocalStack初期化スクリプト
```

## API仕様 (gRPC)

### UserService

| メソッド | リクエスト | レスポンス | 説明 |
|----------|------------|------------|------|
| CreateUser | CreateUserRequest | User | ユーザー作成 |
| GetUser | GetUserRequest | User | ユーザー取得 |
| ListUsers | ListUsersRequest | ListUsersResponse | ユーザー一覧 |
| UpdateUser | UpdateUserRequest | User | ユーザー更新 |
| DeleteUser | DeleteUserRequest | DeleteUserResponse | ユーザー削除 |

### TaskService

| メソッド | リクエスト | レスポンス | 説明 |
|----------|------------|------------|------|
| CreateTask | CreateTaskRequest | Task | タスク作成 |
| GetTask | GetTaskRequest | Task | タスク取得 |
| ListTasks | ListTasksRequest | ListTasksResponse | タスク一覧 |
| UpdateTask | UpdateTaskRequest | Task | タスク更新 |
| DeleteTask | DeleteTaskRequest | DeleteTaskResponse | タスク削除 |

### CommentService

| メソッド | リクエスト | レスポンス | 説明 |
|----------|------------|------------|------|
| CreateComment | CreateCommentRequest | Comment | コメント作成 |
| GetComment | GetCommentRequest | Comment | コメント取得 |
| ListComments | ListCommentsRequest | ListCommentsResponse | コメント一覧 |
| ListCommentsByTask | ListCommentsByTaskRequest | ListCommentsResponse | タスク別コメント一覧 |
| UpdateComment | UpdateCommentRequest | Comment | コメント更新 |
| DeleteComment | DeleteCommentRequest | DeleteCommentResponse | コメント削除 |

## 開発コマンド

```bash
# Protocol Buffers コードの再生成 (user, taskのみ。commentはDocker内で生成)
make proto-gen

# Go モジュールの整理 (user, taskのみ)
make go-tidy

# ローカル開発サーバー起動
make dev-user      # User Service (port 50051)
make dev-task      # Task Service (port 50052)
make dev-frontend  # Frontend (port 3000)
# Note: Comment Service のローカル起動は cd services/comment-service && go run ./cmd/server

# Dockerイメージのビルド (comment-serviceはdocker-compose時に自動ビルド)
make build-all
make build-services  # user-service, task-service のみ
make build-frontend

# Kubernetes ログの確認
make k8s-logs-user
make k8s-logs-task
make k8s-logs-frontend
```

## 技術スタック

### バックエンド
- **言語**: Go 1.23
- **通信**: gRPC / Protocol Buffers
- **データベース**: PostgreSQL 15
- **メッセージング**: AWS SNS/SQS (LocalStack) または Apache Kafka

### フロントエンド
- **フレームワーク**: Next.js 14 (App Router)
- **UI**: React 18 + Tailwind CSS
- **gRPCクライアント**: @grpc/grpc-js

### インフラ
- **コンテナ化**: Docker / Docker Compose
- **オーケストレーション**: Kubernetes (オプション)
- **AWSエミュレーション**: LocalStack

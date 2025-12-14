#!/bin/bash

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(dirname "$SCRIPT_DIR")"

# Generate Go code for user-service
protoc --proto_path="$ROOT_DIR/proto" \
  --go_out="$ROOT_DIR/services/user-service/pb" \
  --go_opt=paths=source_relative \
  --go-grpc_out="$ROOT_DIR/services/user-service/pb" \
  --go-grpc_opt=paths=source_relative \
  "$ROOT_DIR/proto/user/user.proto"

# Generate Go code for task-service
protoc --proto_path="$ROOT_DIR/proto" \
  --go_out="$ROOT_DIR/services/task-service/pb" \
  --go_opt=paths=source_relative \
  --go-grpc_out="$ROOT_DIR/services/task-service/pb" \
  --go-grpc_opt=paths=source_relative \
  "$ROOT_DIR/proto/task/task.proto"

echo "Proto generation completed!"

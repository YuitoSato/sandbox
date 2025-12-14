FROM golang:1.23-alpine AS builder

RUN apk add --no-cache protobuf protobuf-dev git

WORKDIR /app

# Install protoc plugins
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.34.2
RUN go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1

COPY go.mod ./
RUN go mod download || true

COPY . .

# Remove old generated files and regenerate
RUN rm -rf pb/*.go && mkdir -p pb && protoc --proto_path=proto \
    --go_out=pb --go_opt=paths=source_relative \
    --go-grpc_out=pb --go-grpc_opt=paths=source_relative \
    proto/task.proto

RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -o /task-service ./cmd/server

FROM alpine:3.19

RUN apk --no-cache add ca-certificates

WORKDIR /

COPY --from=builder /task-service /task-service

EXPOSE 50052

CMD ["/task-service"]

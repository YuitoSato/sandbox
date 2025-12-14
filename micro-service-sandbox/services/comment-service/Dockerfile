FROM golang:1.23-alpine AS builder

RUN apk add --no-cache protobuf protobuf-dev git

WORKDIR /app

RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.34.2
RUN go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1

COPY go.mod ./
RUN go mod download || true

COPY . .

RUN rm -rf pb/*.go && mkdir -p pb && protoc --proto_path=proto \
    --go_out=pb --go_opt=paths=source_relative \
    --go-grpc_out=pb --go-grpc_opt=paths=source_relative \
    proto/comment.proto

RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -o /comment-service ./cmd/server

FROM alpine:3.19

RUN apk --no-cache add ca-certificates

COPY --from=builder /comment-service /comment-service

EXPOSE 50053

CMD ["/comment-service"]

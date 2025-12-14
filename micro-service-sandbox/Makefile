.PHONY: all build-services build-frontend docker-compose-up docker-compose-down k8s-deploy k8s-delete

# Docker Compose commands
docker-compose-up:
	docker-compose up --build -d

docker-compose-down:
	docker-compose down -v

docker-compose-logs:
	docker-compose logs -f

# Build Docker images for Kubernetes
build-services:
	docker build -t user-service:latest ./services/user-service
	docker build -t task-service:latest ./services/task-service

build-frontend:
	docker build -t frontend:latest ./frontend

build-all: build-services build-frontend

# Kubernetes commands (requires minikube)
k8s-setup:
	minikube start
	eval $$(minikube docker-env) && $(MAKE) build-all

k8s-deploy:
	kubectl apply -f k8s/namespace.yaml
	kubectl apply -f k8s/postgres-user.yaml
	kubectl apply -f k8s/postgres-task.yaml
	kubectl apply -f k8s/localstack.yaml
	sleep 30
	kubectl apply -f k8s/user-service.yaml
	kubectl apply -f k8s/task-service.yaml
	kubectl apply -f k8s/frontend.yaml

k8s-delete:
	kubectl delete -f k8s/ --ignore-not-found

k8s-logs-user:
	kubectl logs -f -n microservice-sandbox -l app=user-service

k8s-logs-task:
	kubectl logs -f -n microservice-sandbox -l app=task-service

k8s-logs-frontend:
	kubectl logs -f -n microservice-sandbox -l app=frontend

k8s-port-forward:
	kubectl port-forward -n microservice-sandbox svc/frontend 3000:3000

# Go module commands
go-tidy:
	cd services/user-service && go mod tidy
	cd services/task-service && go mod tidy

# Proto generation (requires protoc)
proto-gen:
	./scripts/generate-proto.sh

# Development
dev-user:
	cd services/user-service && go run ./cmd/server

dev-task:
	cd services/task-service && go run ./cmd/server

dev-frontend:
	cd frontend && npm run dev

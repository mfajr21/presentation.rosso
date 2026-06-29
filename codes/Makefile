IMAGE_NAME = readapp
CONTAINER_NAME = creadapp
PORT = 9009

.PHONY: build run stop clean proto proto-clean

# Build the Docker image
build:
	docker build -t $(IMAGE_NAME) .

# Run the container with a strict 100MB memory limit (no swap, halts if limit is exceeded)
run:
	docker run \
		--name $(CONTAINER_NAME) \
		-p $(PORT):$(PORT) \
		-m 100m \
		--memory-swap 100m \
		--restart no \
		-e SFTP_ADDR=$(shell secretspec get SFTP_ADDR) \
		-e SFTP_USER=$(shell secretspec get SFTP_USER) \
		-e SFTP_PASSWORD=$(shell secretspec get SFTP_PASSWORD) \
		-e SFTP_WORKDIR=$(shell secretspec get SFTP_WORKDIR) \
		-e APP_PORT=$(shell secretspec get APP_PORT) \
		$(IMAGE_NAME)

# Stop and remove the running container
stop:
	docker stop $(CONTAINER_NAME) || true
	docker rm $(CONTAINER_NAME) || true

# Remove the Docker image
clean: stop
	docker rmi $(IMAGE_NAME) || true

GATEWAY_PATH = $(shell go env GOPATH)/pkg/mod/github.com/grpc-ecosystem/grpc-gateway@v1.16.0/third_party/googleapis
PROTO_FILES = $(wildcard *.proto)

proto: $(PROTO_FILES)
	protoc \
		--proto_path=. \
		--proto_path=$(GATEWAY_PATH) \
		--go_out=. --go_opt=module=presentation \
		--go-grpc_out=. --go-grpc_opt=module=presentation \
		--grpc-gateway_out=. --grpc-gateway_opt=module=presentation \
		$(PROTO_FILES)

proto-clean:
	rm -f pb/*.go
docker inspect --format='{{.State.OOMKilled}}' $(CONTAINER_NAME)


docker inspect --format='killed: {{.State.OOMKilled}} Status: {{.State.Status}} ExitCodde: {{.State.ExitCode}}' $(CONTAINER_NAME)

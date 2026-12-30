CONTAINER_CMD ?= $(shell command -v podman 2> /dev/null || echo docker)

build:
	go build -o pondgrotto .

run:
	go run .

test:
	go test ./...

container:
	$(CONTAINER_CMD) build \
		-t pondgrotto:latest \
		-f Dockerfile.pondgrotto \
		--load .
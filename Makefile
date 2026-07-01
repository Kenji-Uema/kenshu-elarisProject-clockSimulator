IMAGE_TAG ?= 1.0.0

build: generate
	go build .

test:
	GOCACHE=$(PWD)/.gocache GOMODCACHE=$(PWD)/.gomodcache go test ./...

generate:
	npx buf generate

docker-build:
	 docker buildx build --build-arg SERVICE_NAME=clock-emulator --build-arg VERSION=$(IMAGE_TAG) -t clock-simulator:$(IMAGE_TAG) --load .

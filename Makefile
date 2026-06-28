build: generate
	go build .

test:
	GOCACHE=$(PWD)/.gocache GOMODCACHE=$(PWD)/.gomodcache go test ./...

generate:
	npx buf generate

docker-build:
	 docker buildx build --build-arg SERVICE_NAME=clock-simulator --build-arg VERSION=1.0.0 -t clock-simulator:1.0.0 --load .

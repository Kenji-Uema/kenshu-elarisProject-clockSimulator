build: generate
	go build .

generate:
	npx buf generate

docker-build:
	 docker build --build-arg SERVICE_NAME=clock-emulator --build-arg VERSION=latest -t clock-emulator:latest .
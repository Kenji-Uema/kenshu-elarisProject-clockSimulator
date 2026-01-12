build: generate
	go build .

generate:
	npx buf generate

docker-build:
	docker build -t clock-emulator .
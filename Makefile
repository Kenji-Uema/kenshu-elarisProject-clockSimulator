build: generate
	go build .

generate:
	npx buf generate

# 1) Pull deps and export googleapis locally so IntelliJ resolves imports
proto-deps:
	rm -rf third_party/googleapis
	npx buf dep update
	mkdir -p third_party/googleapis
	npx buf export buf.build/googleapis/googleapis --output third_party/googleapis

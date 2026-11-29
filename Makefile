BUILD_DIR=./bin
BIN_PREFIX=small-talk

.PHONY: build check test
build: check
	@mkdir -p ${BUILD_DIR}
	@go build -v -o ${BUILD_DIR}/${BIN_PREFIX}-server ./cmd/server
	@go build -v -o ${BUILD_DIR}/${BIN_PREFIX}-client ./cmd/client

check:
	@go mod tidy
	@go fmt ./... 
	@go vet ./...

test: check
	@go test -v ./...

clean:
	rm -rf ${BUILD_DIR}

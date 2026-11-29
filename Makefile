BUILD_DIR=./bin
BIN_PREFIX=small-talk

.PHONY: build check test
build: check
	@mkdir -p ${BUILD_DIR}
	@go build -o ${BUILD_DIR}/${BIN_PREFIX}-server
	@go build -o ${BUILD_DIR}/${BIN_PREFIX}-client

check:
	@go fmt ./... 
	@go mod tidy
	@go vet ./...

test: check
	@go test -v ./...

clean:
	rm -rf ${BUILD_DIR}

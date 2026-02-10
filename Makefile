BINARY=sort
BIN_DIR=bin

.PHONY: build test lint run clean

build:
	@mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/$(BINARY) ./cmd/sort

test:
	go test -v ./internal/...
	go test -v -tags=integration ./integration/...

run: build
	./$(BIN_DIR)/$(BINARY)

lint:
	go vet ./...

clean:
	rm -rf $(BIN_DIR)
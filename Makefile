 BINARY_NAME=bin/app.exe

 all: fmt lint test build

 fmt:
	go fmt ./...

 lint:
	golangci-lint run

 test:
	go test -v -race ./...

 build:
	go build -o $(BINARY_NAME) ./cmd/app/main.go

 run: build
	./$(BINARY_NAME)

 clean:
	rm -rf bin/
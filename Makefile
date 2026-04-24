BINARY := gover

.PHONY: build-darwin build-linux test clean

all: build-darwin build-linux build-host test

build-darwin:
	GOOS=darwin GOARCH=arm64 go build -o $(BINARY)-darwin

build-linux:
	GOOS=linux GOARCH=amd64 go build -o $(BINARY)-linux

build-host:
	go build -o $(BINARY)

test: build-host
	go vet ./...
	./$(BINARY) --json $(BINARY) >/dev/null
	go test ./...

clean:
	rm -f $(BINARY)-darwin $(BINARY)-linux $(BINARY)

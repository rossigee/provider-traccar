.PHONY: test lint generate coverage build install clean

test:
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

lint:
	golangci-lint run

generate:
	go generate ./...

coverage:
	bash scripts/coverage.sh

build:
	go build -o bin/provider-traccar ./...

install:
	go install ./...

clean:
	rm -rf bin/
	rm -f coverage.out coverage.html

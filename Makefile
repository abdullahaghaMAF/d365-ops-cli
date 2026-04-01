BINARY=d365
VERSION=0.1.0

build:
	go build -ldflags "-X github.com/abdullahaghaMAF/d365-ops-cli/cmd.Version=$(VERSION)" -o $(BINARY).exe .

test:
	go test -v ./...

lint:
	golangci-lint run

clean:
	del /f $(BINARY).exe 2>nul

cross-build:
	set GOOS=windows&& set GOARCH=amd64&& go build -o dist/d365-windows-amd64.exe .
	set GOOS=linux&& set GOARCH=amd64&& go build -o dist/d365-linux-amd64 .
	set GOOS=darwin&& set GOARCH=amd64&& go build -o dist/d365-darwin-amd64 .
	set GOOS=darwin&& set GOARCH=arm64&& go build -o dist/d365-darwin-arm64 .

.PHONY: build test lint clean cross-build
dev:
	go run main.go

build:
	go build -o ./dist/build.exe

test:
	go test -v ./...

.PHONY: dev
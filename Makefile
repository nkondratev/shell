.PHONY: run build clean install uninstall
TARGET=shell

run:
	@go run ./main.go

build:
	@mkdir -p build
	@go build -o build/$(TARGET)

clean:
	@rm -rf ./build/$(TARGET)

install: build
	@sudo mv ./build/$(TARGET) /usr/local/bin/

uninstall:
	@sudo rm /usr/local/bin/$(TARGET)

build-releases:
	@mkdir -p build
	@GOOS=linux GOARCH=amd64 go build -o build/shell-linux-amd64
	@GOOS=linux GOARCH=386 go build -o build/shell-linux-386
	@GOOS=linux GOARCH=arm64 go build -o build/shell-linux-arm64
	@GOOS=windows GOARCH=amd64 go build -o build/shell-windows-amd64
	@GOOS=windows GOARCH=386 go build -o build/shell-windows-386
	@GOOS=windows GOARCH=arm64 go build -o build/shell-windows-arm64

clean-releases:
	@rm -rf ./build

.PHONY: build run-channels

build:
	go build -o ./build/src_channels ./src_channels/main.go

run-channels:
	go run ./src_channels/main.go

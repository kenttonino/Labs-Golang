.PHONY: build run-channels
build-src-channels:
	go build -o ./build/src_channels ./src_channels/main.go
src-channels:
	go run ./src_channels/main.go

.PHONY:

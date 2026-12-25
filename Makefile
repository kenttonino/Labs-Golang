.PHONY: build-src-channels run-channels
build-src-channels:
	go build -o ./build/src_channels ./src_channels/main.go
src-channels:
	go run ./src_channels/main.go

.PHONY: build-src-json src-json
build-src-json:
	go build -o ./build/src_json ./src_json/main.go
src-json:
	go run ./src_json/main.go

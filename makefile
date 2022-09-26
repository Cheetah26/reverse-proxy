OUTPUT_DIR := build
GOOS := linux

windows: clean build-windows build-frontend copy-config
linux: clean build-linux build-frontend copy-config

clean:
	rm -rf $(OUTPUT_DIR)

build-windows:
	go build -o $(OUTPUT_DIR)/reverse-proxy.exe reverse-proxy

build-linux:
	GOOS=$(GOOS) go build -o $(OUTPUT_DIR)/reverse-proxy reverse-proxy

build-frontend: frontend/*
	npm --prefix frontend run build
	mkdir -p $(OUTPUT_DIR)/webui
	cp -r frontend/dist/* $(OUTPUT_DIR)/webui/

copy-config:
	cp -r src/static/* $(OUTPUT_DIR)/
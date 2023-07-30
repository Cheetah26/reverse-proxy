OUTPUT_DIR := build
CONTAINER_NAME := cheetah26/reverse-proxy

windows: clean build-windows build-frontend copy-config
linux: clean build-linux build-frontend copy-config

docker: linux
	docker build -t $(CONTAINER_NAME) .

clean:
	rm -rf $(OUTPUT_DIR)

build-windows:
	go build -o $(OUTPUT_DIR)/reverse-proxy.exe reverse-proxy

build-linux:
	GOOS=linux go build -o $(OUTPUT_DIR)/reverse-proxy reverse-proxy

build-frontend: frontend/*
	npm --prefix frontend run build
	mkdir -p $(OUTPUT_DIR)/webui
	cp -r frontend/dist/* $(OUTPUT_DIR)/webui/

copy-config:
	cp -r src/config/ $(OUTPUT_DIR)/config
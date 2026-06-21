APP=ntpfix_v1

.PHONY: build clean docker

build:
	mkdir -p bin
	CGO_ENABLED=0 go build -ldflags="-s -w" -o ./bin/$(APP) ./cmd/main.go
	cp ./bin/$(APP) ./deploy/docker/$(APP)
	cp ./config/config.yaml ./deploy/docker/config.yaml

clean:
	rm -rf ./bin

docker: build
	docker compose -f deploy/docker-compose.yml build
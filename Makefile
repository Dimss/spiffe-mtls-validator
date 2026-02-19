build:
	go build -o server cmd/server/main.go
	go build -o client cmd/client/main.go

image:
	docker buildx build \
	--platform linux/arm64,linux/amd64 \
    --push \
    -t docker.io/dimssss/spiffe-mtls-validator .
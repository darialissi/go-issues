.PHONY: \
tidy \
fmt

tidy:
	go mod tidy

fmt:
	go fmt ./...
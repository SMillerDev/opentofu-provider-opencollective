default: fmt lint install generate

build:
	go build -v ./...

install: build
	go install -v ./...

lint:
	golangci-lint run

generate:
	cd tools; go generate ./...

fmt:
	gofmt -s -w -e .

test:
	go test -v -cover -timeout=120s -parallel=10 ./...

# Acceptance tests run against OpenTofu. Override TOFU to use another binary.
TOFU ?= $(shell command -v tofu)

testacc:
	TF_ACC=1 \
	TF_ACC_TERRAFORM_PATH="$(TOFU)" \
	TF_ACC_PROVIDER_HOST=registry.opentofu.org \
	TF_ACC_PROVIDER_NAMESPACE=hashicorp \
	go test -v -cover -timeout 120m ./...

.PHONY: fmt lint test testacc build install generate

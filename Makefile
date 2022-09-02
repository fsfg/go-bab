PROJECT_NAME := "bed-and-breakfast"
PKG := "gitlab.com/fsfg/$(PROJECT_NAME)"
PKG_LIST := $(shell go list ${PKG}/... | grep -v /vendor/)
GO_FILES := $(shell find . -name '*.go' | grep -v /vendor/ | grep -v _test.go)

.PHONY: all dep test lint

all: lint

lint: ## Lint the files
	@go fmt ${PKG_LIST}

vet: ## Report suspicious constructs
	@go vet ${PKG_LIST}

test: ## Run unittests
	@go test -short -coverprofile=coverage.out ${PKG_LIST}

test-coverage: test ## Run unittests with coverage
	@go tool cover -html=coverage.out -o coverage.html

test-coverage-ci: test-coverage ## Run unittests with coverage
	@go tool cover -func=coverage.out

race: dep ## Run data race detector
	@go test -race -short ${PKG_LIST}

dep: ## Get the dependencies
	@go get -v -d ./...

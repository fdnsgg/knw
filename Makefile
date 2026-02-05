# GLOBAL ENVIRONMENT VARIABLES #################################################

APP_NAME = knw

# GENERAL PURPOSE TARGETS ######################################################

.PHONY: help
help: ## Display available commands.
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# Style and cleanup.

.PHONY: lint
lint: ## Run all code formatters, linters and analysers. Must always be run before GIT commit or push commands!
	# Format source code.
	goimports -w .
	# Report source code irregularities.
	go vet ./...
	# Report cyclomatic complexity of functions over 15.
	gocyclo -over 15 -ignore "_test|testdata/" .
	# Report source code errors, bugs and smells.
	golangci-lint run --config scripts/linter/.golangci.yaml
	# Prune unused packages and dependencies from the go.mod file.
	go mod tidy -v
	# Remove artefact files left behind by other operations.
	go clean ./...

# Test targets.

.PHONY: test
test: ## Run whole test suite including both unit and integration.
	go test -v -race -timeout=180s -count=1 -cover ./...

.PHONY: test-unit
test-unit: ## Run only unit tests.
	go test -v -race -tags integration -timeout=180s -count=1 -cover ./...

.PHONY: test-html
test-html: ## Run whole test suite and create code coverage report in HTML format.
	go test -timeout=180s -count=1 -coverprofile tmp/coverage.out ./...
	go tool cover -html=tmp/coverage.out -o tmp/coverage.html

# Building and running.

.PHONY: build
build: ## Build the CLI.
	go build -race -ldflags "-s -w" -o bin/${APP_NAME} main.go

.PHONY: build-all
build-all:
	GOOS=linux GOARCH=amd64 go build -a -o bin/${APP_NAME}.linux-amd64 -ldflags "-s -w" main.go
	GOOS=linux GOARCH=arm64 go build -a -o bin/${APP_NAME}.linux-arm64 -ldflags "-s -w" main.go
	GOOS=darwin GOARCH=amd64 go build -a -o bin/${APP_NAME}.darwin-amd64 -ldflags "-s -w" main.go
	GOOS=darwin GOARCH=arm64 go build -a -o bin/${APP_NAME}.darwin-arm64 -ldflags "-s -w" main.go
	cd ./bin && find . -name '${APP_NAME}*' | xargs -I{} tar czf {}.tar.gz {}

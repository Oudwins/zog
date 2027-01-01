test-watch:
	@gotestsum --format=short-verbose --watch

test:
	@gotestsum --format=short-verbose

test-cover:
	@CGO_ENABLED=1 gotestsum -- -race -covermode=atomic -coverprofile="profile.cov" ./... && go tool cover -func=profile.cov | grep -v "100.0%"

lint:
	@go run github.com/golangci/golangci-lint/cmd/golangci-lint@v1.64.8 run

# Checks the Lean proofs. Needs elan (https://github.com/leanprover/elan), the first run takes a few minutes
verify:
	@go run github.com/kitproj/go2lean/cmd/go2lean@v0.38.0 check ./internal/intrange

docs-install:
	cd ./docs && npm i
docs-dev:
	cd ./docs && npm start

.PHONY: gen-zss-schema
gen-zss-schema:
	go run ./cmd/gen/internal/zssschema -version "$(VERSION)"

.PHONY: gen-metadata
gen-metadata:
	go generate meta.go

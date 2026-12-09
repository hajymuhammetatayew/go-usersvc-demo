default:
    @just --list

fmt:
    unformatted="$(find . -type f -name '*.go' -not -path './vendor/*' -not -path './docs/*' -print0 | xargs -0 gofmt -l)"; if [ -n "$unformatted" ]; then printf '%s\n' "$unformatted"; exit 1; fi

lint: _generate-docs
    golangci-lint run ./...

test: _generate-docs
    go test ./...

test-race: _generate-docs
    go test -race ./...

cover: _generate-docs
    go test -cover ./...

build: _generate-docs
    go build ./...

_generate-docs:
    go install github.com/swaggo/swag/cmd/swag@v1.16.6
    "$(go env GOPATH)/bin/swag" init -g cmd/server/main.go -o ./docs

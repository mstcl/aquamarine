export CGO_ENABLED := "0"

# build locally
build: tidy sqlc
	go build -gcflags "-l" -ldflags "-w -s" ./cmd/aquamarine

# run golangci-lint
lint:
	golangci-lint run

# run go mod tidy
tidy:
	go mod tidy

sqlc:
	sqlc generate

# install to user path
install: tidy build
	go install -gcflags "-l" -ldflags "-w -s" ./cmd/aquamarine

# run go test
test:
	go test ./...

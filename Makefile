.PHONY: setup gen dev dev-server dev-client check check-server check-client build run

setup:
	cd client && bun install --frozen-lockfile
	cd server && go mod download

# Regenerate the Go and TypeScript message types from proto/.
gen:
	cd proto && ../client/node_modules/.bin/buf lint && ../client/node_modules/.bin/buf generate

dev:
	$(MAKE) -j2 dev-server dev-client

dev-server:
	cd server && go run ./cmd/gunsurvival

dev-client:
	cd client && bun run dev

check: check-server check-client

check-server:
	cd server && test -z "$$(gofmt -l .)" && go vet ./... && go test -race ./...

check-client:
	cd client && bun run typecheck && bun test

build:
	cd client && bun run build
	cd server && go build -o bin/gunsurvival ./cmd/gunsurvival

# Serve the built client and the game from one origin.
run: build
	server/bin/gunsurvival -static client/dist

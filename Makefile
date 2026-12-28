.PHONY: setup gen dev dev-server dev-client check lint lint-proto lint-server lint-client \
	test test-server test-client fixtures bench-net fmt build run

# Installs dependencies and turns on the pre-push hook.
setup:
	git config core.hooksPath .githooks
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

check: lint test

lint: lint-proto lint-server lint-client

test: test-server test-client

lint-proto:
	cd proto && ../client/node_modules/.bin/buf lint && ../client/node_modules/.bin/buf format -d --exit-code

# golangci-lint also runs go vet and checks gofumpt formatting.
lint-server:
	cd server && golangci-lint run ./...

lint-client:
	cd client && bun run lint && bun run typecheck

test-server:
	cd server && go test -race ./...

test-client:
	cd client && bun test

# Measures how the game feels on good and bad networks: the real client code
# against the real server, through a simulated link. Takes about 25 seconds.
bench-net:
	cd server && go build -o bin/gunsurvival ./cmd/gunsurvival
	cd client && bun bench/netcode.ts

# Rewrites the test data that both the server and client tests check.
fixtures:
	cd server && go test ./internal/game ./internal/protocol -run Fixture -update
	cd client && UPDATE_FIXTURES=1 bun test wire

fmt:
	cd proto && ../client/node_modules/.bin/buf format -w
	cd server && golangci-lint fmt
	cd client && bun run format

build:
	cd client && bun run build
	cd server && go build -o bin/gunsurvival ./cmd/gunsurvival

# Serve the built client and the game from one origin.
run: build
	server/bin/gunsurvival -static client/dist

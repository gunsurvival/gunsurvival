.PHONY: lint-netcode lint-server test-netcode test-server setup gen rules dev dev-server dev-client check lint lint-proto lint-go lint-ts \
	test test-go test-ts fixtures bench-net fmt build run deploy agent ask

# Where the agent is, see README.md. Without it nobody can make laws.
-include .env
export DEN_URL MODEL_BASE_URL MODEL_API_KEY MODEL CAREFUL_MODEL CHAT_MODEL IMAGE_MODEL PICTURE_ORIGIN

# Installs dependencies and turns on the pre-push hook.
setup:
	git config core.hooksPath .githooks
	bun install --frozen-lockfile
	cd netcode && go mod download
	cd server && go mod download

# Regenerate the Go and TypeScript message types from proto/.
gen:
	cd proto && ../client/node_modules/.bin/buf lint && ../client/node_modules/.bin/buf generate

# Rebuilds the client's copy of server/internal/rules. Needs TinyGo 0.43+; nothing else does.
rules:
	cd server && tinygo build -o ../client/src/game/rules.wasm -target wasm-unknown -opt 2 -no-debug ./cmd/rules

# With bots until enough people play: make dev BOTS=0
BOTS ?= 6
# Enough for a wish at once. Players of a real server begin with none: make dev POINTS=0
POINTS ?= 100
dev:
	$(MAKE) -j2 dev-server dev-client

dev-server:
	cd server && go run ./cmd/gunsurvival -bots $(BOTS) -points $(POINTS) -memory bots.json

dev-client:
	cd client && bun run dev

# Starts den, in which the agent that writes laws works.
agent:
	docker compose -f agent/compose.yaml up -d

# Asks the real agent for laws and shows them, while no game server runs:
# make ask WISH="everybody is a duck"
ask: export WISH := $(WISH)
ask:
	cd server && PICTURE_ORIGIN=$(or $(PICTURE_ORIGIN),http://127.0.0.1:8787) go test ./internal/maintainer -run Live -v -count 1

check: lint test

lint: lint-proto lint-go lint-ts

test: test-go test-ts

lint-proto:
	cd proto && ../client/node_modules/.bin/buf lint && ../client/node_modules/.bin/buf format -d --exit-code

# golangci-lint also runs go vet and checks gofumpt formatting.
lint-go: lint-netcode lint-server

# Two at once would wait for each other's lock without the flag.
lint-netcode lint-server: lint-%:
	cd $* && golangci-lint run --allow-parallel-runners ./...

lint-ts:
	bun run lint
	cd netcode/ts && bun run typecheck
	cd client && bun run typecheck

test-go: test-netcode test-server

test-netcode test-server: test-%:
	cd $* && go test -race ./...

test-ts:
	bun test ./client ./netcode

# Measures how the game feels on good and bad networks: the real client code
# against the real server, through a simulated link. Takes about 25 seconds.
bench-net:
	cd server && go build -o bin/gunsurvival ./cmd/gunsurvival
	cd client && bun bench/netcode.ts

# Rewrites the test data that both the Go and the TypeScript tests check.
fixtures:
	cd netcode && go test . -run Fixture -update
	cd server && go test ./internal/rules ./internal/match -run Fixture -update
	UPDATE_FIXTURES=1 bun test format

fmt:
	cd proto && ../client/node_modules/.bin/buf format -w
	cd netcode && golangci-lint fmt
	cd server && golangci-lint fmt
	bun run format

build:
	cd client && bun run build
	cd server && go build -o bin/gunsurvival ./cmd/gunsurvival

# Serve the built client and the game from one origin.
run: build
	server/bin/gunsurvival -static client/dist

# Puts the game on a server that has Docker, into ~/gunsurvival: make deploy HOST=example.com
# The .env there names its port and, like the one here, the agent. It stays as it is.
deploy:
	@test -n "$(HOST)" || { echo "make deploy HOST=example.com"; exit 1; }
	cd client && bun run build
	cd server && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../deploy/gunsurvival ./cmd/gunsurvival
	rm -rf deploy/static && cp -r client/dist deploy/static
	rsync -az --delete --exclude .env deploy agent $(HOST):gunsurvival/
	ssh $(HOST) 'cd gunsurvival && docker compose --env-file .env -f agent/compose.yaml up -d \
		&& docker compose --env-file .env -f deploy/compose.yaml up -d --build'

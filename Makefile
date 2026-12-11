.PHONY: help server-build server-test server-run client-install client-dev client-build bundle-web desktop-build mobile-sync docker-build test clean

help:
	@echo "Remote Agent Server & Client App — Makefile targets:"
	@echo "  make server-build   Build the Go remote agent server binary"
	@echo "  make server-test    Run Go unit & integration tests"
	@echo "  make client-install Install Vue client npm dependencies"
	@echo "  make client-dev     Start Vue dev server (Vite)"
	@echo "  make client-build   Build Vue client production bundle"
	@echo "  make bundle-web     Build Vue client and embed into Go server binary"
	@echo "  make mobile-sync    Build Vue client and sync Capacitor iOS/Android projects"
	@echo "  make desktop-build  Build Wails desktop app (requires wails CLI)"
	@echo "  make docker-build   Build Docker image"
	@echo "  make test           Run all server and client checks/tests"

server-build:
	cd server && go build -o bin/agent-server ./cmd/agent-server

server-test:
	cd server && go test -v ./...

client-install:
	cd client && npm install

client-dev:
	cd client && npm run dev

client-build:
	cd client && npm run build

bundle-web: client-build
	rm -rf server/internal/webui/dist/*
	cp -R client/dist/* server/internal/webui/dist/
	cd server && go build -tags embed_webui -o bin/agent-server ./cmd/agent-server

mobile-sync: client-build
	cd client && npx cap sync

desktop-build: client-build
	rm -rf desktop/frontend/dist
	mkdir -p desktop/frontend/dist
	cp -R client/dist/* desktop/frontend/dist/
	cd desktop && wails build

docker-build:
	docker build -f docker/Dockerfile -t remote-agent-server:latest .

test: server-test
	cd client && npm run typecheck && npm run build

clean:
	rm -rf server/bin client/dist server/internal/webui/dist/* desktop/build/bin desktop/frontend
	touch server/internal/webui/dist/.gitkeep

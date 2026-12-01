# ==============================================================================
# DevTool Makefile
# ==============================================================================
# Cross-platform development automation for DevTool.
# Compatible with both GNU Make and Taskfile.
# ==============================================================================

SHELL := /bin/bash
.DEFAULT_GOAL := help

# Environment & Directories
BIN_DIR := bin
APP_NAME := devtool
CLI_NAME := devtool-cli
WAILS_VERSION := v3.1.0
MOCKERY_VERSION := v3.9.0
NODE_TARGET_VERSION := 26
GO_TARGET_VERSION := 1.27

.PHONY: help setup check-go check-node check-pnpm check-container install-tools \
        deps dev build build-cli run test test-e2e test-all typecheck lint \
        sqlc mock bindings clean

help: ## Hiển thị hướng dẫn các lệnh khả dụng
	@echo "DevTool CLI & Desktop Workstation — Makefile"
	@echo ""
	@echo "Sử dụng: make [target]"
	@echo ""
	@echo "Các lệnh thiết lập & công cụ:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}'

# ------------------------------------------------------------------------------
# 1. Setup & Toolchain Installation
# ------------------------------------------------------------------------------

setup: check-go check-node check-pnpm check-container install-tools ## Cài đặt toàn bộ môi trường (Go, Node 26, pnpm, Docker/Podman, Wails, Mockery, SQLC)
	@echo ""
	@echo "✅ Thiết lập môi trường DevTool hoàn tất!"
	@echo "Khởi chạy môi trường phát triển: make dev"

check-go: ## Kiểm tra Go; cài đặt qua ducconit/gvm nếu chưa có
	@if command -v go >/dev/null 2>&1; then \
		echo "✅ Go đã cài đặt: $$(go version)"; \
	else \
		echo "⚠️ Go chưa được cài đặt. Đang cài đặt gvm (https://github.com/ducconit/gvm)..."; \
		curl -fsSL https://raw.githubusercontent.com/ducconit/gvm/main/install.sh | bash; \
		if [ -f "$$HOME/.gvm/bin/g" ]; then \
			export PATH="$$HOME/.gvm/bin:$$PATH"; \
			echo "Cài đặt Go $(GO_TARGET_VERSION) qua g..."; \
			$$HOME/.gvm/bin/g install $(GO_TARGET_VERSION) && $$HOME/.gvm/bin/g use $(GO_TARGET_VERSION); \
		else \
			echo "Vui lòng mở terminal mới hoặc nạp lại shell để dùng g: source ~/.gvm/bin/g"; \
		fi; \
	fi

check-node: ## Kiểm tra Node; cài đặt nvm & Node 26 nếu chưa có
	@if command -v node >/dev/null 2>&1; then \
		echo "✅ Node.js đã cài đặt: $$(node -v)"; \
	else \
		echo "⚠️ Node.js chưa cài đặt. Đang cài đặt nvm và Node $(NODE_TARGET_VERSION)..."; \
		curl -o- https://raw.githubusercontent.com/nvm-sh/nvm/v0.40.1/install.sh | bash; \
		export NVM_DIR="$$HOME/.nvm"; \
		[ -s "$$NVM_DIR/nvm.sh" ] && . "$$NVM_DIR/nvm.sh"; \
		nvm install $(NODE_TARGET_VERSION) && nvm use $(NODE_TARGET_VERSION) && nvm alias default $(NODE_TARGET_VERSION); \
		echo "Node.js đã được cài đặt: $$(node -v)"; \
	fi

check-pnpm: ## Kiểm tra pnpm; cài đặt nếu chưa có
	@if command -v pnpm >/dev/null 2>&1; then \
		echo "✅ pnpm đã cài đặt: $$(pnpm -v)"; \
	else \
		echo "⚠️ pnpm chưa cài đặt. Đang tiến hành cài đặt pnpm..."; \
		curl -fsSL https://get.pnpm.io/install.sh | sh - || npm install -g pnpm; \
		echo "pnpm đã được cài đặt: $$(pnpm -v)"; \
	fi

check-container: ## Kiểm tra Docker hoặc Podman; nếu cả 2 đều chưa có thì cài đặt Podman
	@if command -v docker >/dev/null 2>&1; then \
		echo "✅ Docker đã được cài đặt: $$(docker --version)"; \
	elif command -v podman >/dev/null 2>&1; then \
		echo "✅ Podman đã được cài đặt: $$(podman --version)"; \
	else \
		echo "⚠️ Chưa tìm thấy Docker hoặc Podman. Đang tiến hành cài đặt Podman..."; \
		if command -v apt-get >/dev/null 2>&1; then \
			sudo apt-get update && sudo apt-get install -y podman; \
		elif command -v dnf >/dev/null 2>&1; then \
			sudo dnf install -y podman; \
		elif command -v brew >/dev/null 2>&1; then \
			brew install podman; \
		else \
			echo "❌ Không nhận diện được trình quản lý gói. Vui lòng cài Docker hoặc Podman thủ công."; \
			exit 1; \
		fi; \
		echo "Podman đã được cài đặt: $$(podman --version)"; \
	fi

install-tools: ## Cài đặt Wails v3 (v3.1.0), Mockery v3, và sqlc qua go install
	@echo "📦 Cài đặt công cụ phát triển Go..."
	@echo "  -> Cài đặt Wails v3 ($(WAILS_VERSION))..."
	@go install github.com/wailsapp/wails/v3/cmd/wails3@$(WAILS_VERSION)
	@echo "  -> Cài đặt Mockery v3 ($(MOCKERY_VERSION))..."
	@go install github.com/vektra/mockery/v3@$(MOCKERY_VERSION)
	@echo "  -> Cài đặt sqlc (latest)..."
	@go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
	@echo "✅ Tất cả công cụ Go CLI đã được cài đặt vào $$(go env GOPATH)/bin"

# ------------------------------------------------------------------------------
# 2. Development, Build & Testing
# ------------------------------------------------------------------------------

deps: ## Cài đặt dependencies cho cả Backend (Go) và Frontend (pnpm)
	go mod tidy
	cd frontend && pnpm install

dev: ## Chạy desktop app ở chế độ Live Reload (Wails dev)
	wails3 dev -config ./build/config.yml

dev-server: ## Chạy Go backend ở chế độ Wails Server Mode (port 9246) cho trình duyệt web
	go run -tags server .

build: ## Biên dịch binary desktop production độc lập
	@mkdir -p $(BIN_DIR)
	cd frontend && pnpm run build
	go build -tags production -trimpath -ldflags="-w -s" -o $(BIN_DIR)/$(APP_NAME) .
	@echo "Binary đã sẵn sàng tại: $(BIN_DIR)/$(APP_NAME)"

build-cli: ## Biên dịch binary CLI độc lập
	@mkdir -p $(BIN_DIR)
	go build -trimpath -ldflags="-w -s" -o $(BIN_DIR)/$(CLI_NAME) ./cmd/devtool-cli
	@echo "CLI binary đã sẵn sàng tại: $(BIN_DIR)/$(CLI_NAME)"

run: ## Chạy binary production sau khi build
	./$(BIN_DIR)/$(APP_NAME)

test: ## Chạy Go unit tests với DB ngẫu nhiên cách ly
	go test -v ./...

test-e2e: ## Chạy Playwright E2E browser tests
	cd frontend && pnpm run test:e2e

test-all: test test-e2e ## Chạy toàn bộ test suites (Go unit tests + Playwright E2E)

typecheck: ## Kiểm tra kiểu TypeScript frontend (vue-tsc)
	cd frontend && pnpm run typecheck

lint: ## Kiểm tra tĩnh Go bằng go vet
	go vet ./...

sqlc: ## Sinh mã Go type-safe từ SQLite queries
	sqlc generate

mock: ## Sinh mã Mock từ Go interfaces bằng Mockery v3
	go run github.com/vektra/mockery/v3@$(MOCKERY_VERSION)

bindings: ## Sinh TypeScript client bindings từ Go backend services
	wails3 generate bindings -ts

clean: ## Dọn dẹp binaries và file build tạm
	rm -rf $(BIN_DIR) frontend/dist

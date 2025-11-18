# Makefile para Build Multi-plataforma em Go

# Configurações
APP_NAME := chat
MAIN_FILE := ./cmd/client/main.go
VERSION := $(shell git describe --tags --always 2>/dev/null || echo "dev")
BUILD_DATE := $(shell date -u '+%Y-%m-%d %H:%M:%S')
COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")

# Flags de compilação com informações
LDFLAGS := -ldflags "-X main.Version=$(VERSION) -X 'main.BuildDate=$(BUILD_DATE)' -X main.Commit=$(COMMIT)"

# Diretório de saída
BUILD_DIR := dist

# Cores para output
GREEN := \033[0;32m
BLUE := \033[0;34m
YELLOW := \033[0;33m
NC := \033[0m # No Color

# Targets
.PHONY: help build build-all build-linux build-mac build-mac-arm build-windows clean run

help:
	@echo "$(BLUE)╔════════════════════════════════════════════╗$(NC)"
	@echo "$(BLUE)║       Chat Application - Build Commands    ║$(NC)"
	@echo "$(BLUE)╚════════════════════════════════════════════╝$(NC)"
	@echo ""
	@echo "$(GREEN)Comandos disponíveis:$(NC)"
	@echo ""
	@echo "  $(YELLOW)make build$(NC)              Build para seu SO atual"
	@echo "  $(YELLOW)make build-all$(NC)          Build para todos os SOs (Linux, Mac, Windows)"
	@echo "  $(YELLOW)make build-linux$(NC)        Build apenas para Linux"
	@echo "  $(YELLOW)make build-mac$(NC)          Build apenas para Mac (Intel)"
	@echo "  $(YELLOW)make build-mac-arm$(NC)      Build apenas para Mac (Apple Silicon)"
	@echo "  $(YELLOW)make build-windows$(NC)      Build apenas para Windows"
	@echo "  $(YELLOW)make run$(NC)                Executar localmente"
	@echo "  $(YELLOW)make clean$(NC)              Limpar builds"
	@echo "  $(YELLOW)make help$(NC)               Mostrar esta mensagem"
	@echo ""
	@echo "$(BLUE)Informações:$(NC)"
	@echo "  Versão: $(VERSION)"
	@echo "  Commit: $(COMMIT)"
	@echo "  Data: $(BUILD_DATE)"
	@echo ""

# Build para SO atual
build:
	@echo "$(GREEN)▶ Building $(APP_NAME) para seu SO atual...$(NC)"
	go build $(LDFLAGS) -o $(APP_NAME) $(MAIN_FILE)
	@echo "$(GREEN)✓ Build completo: ./$(APP_NAME)$(NC)"

# Build para todos os SOs
build-all: clean build-linux build-mac build-mac-arm build-windows
	@echo ""
	@echo "$(GREEN)╔════════════════════════════════════════════╗$(NC)"
	@echo "$(GREEN)║        ✓ Todos os builds completos!        ║$(NC)"
	@echo "$(GREEN)╚════════════════════════════════════════════╝$(NC)"
	@echo ""
	@echo "$(BLUE)Arquivos gerados em ./$(BUILD_DIR)/:$(NC)"
	@echo "  📦 $(APP_NAME)-linux       (Linux 64-bit)"
	@echo "  🍎 $(APP_NAME)-mac-intel   (macOS Intel 64-bit)"
	@echo "  🍎 $(APP_NAME)-mac-arm64   (macOS Apple Silicon)"
	@echo "  🪟 $(APP_NAME).exe         (Windows 64-bit)"
	@echo ""

# Build para Linux
build-linux:
	@mkdir -p $(BUILD_DIR)
	@echo "$(GREEN)▶ Building para Linux (amd64)...$(NC)"
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(APP_NAME)-linux $(MAIN_FILE)
	@echo "$(GREEN)✓ Linux: $(BUILD_DIR)/$(APP_NAME)-linux$(NC)"

# Build para Mac Intel
build-mac:
	@mkdir -p $(BUILD_DIR)
	@echo "$(GREEN)▶ Building para macOS Intel (amd64)...$(NC)"
	GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(APP_NAME)-mac-intel $(MAIN_FILE)
	@echo "$(GREEN)✓ Mac Intel: $(BUILD_DIR)/$(APP_NAME)-mac-intel$(NC)"

# Build para Mac Apple Silicon
build-mac-arm:
	@mkdir -p $(BUILD_DIR)
	@echo "$(GREEN)▶ Building para macOS Apple Silicon (arm64)...$(NC)"
	GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(APP_NAME)-mac-arm64 $(MAIN_FILE)
	@echo "$(GREEN)✓ Mac ARM64: $(BUILD_DIR)/$(APP_NAME)-mac-arm64$(NC)"

# Build para Windows
build-windows:
	@mkdir -p $(BUILD_DIR)
	@echo "$(GREEN)▶ Building para Windows (amd64)...$(NC)"
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(APP_NAME).exe $(MAIN_FILE)
	@echo "$(GREEN)✓ Windows: $(BUILD_DIR)/$(APP_NAME).exe$(NC)"

# Rodar localmente
run: build
	@echo "$(GREEN)▶ Executando $(APP_NAME)...$(NC)"
	./$(APP_NAME)

# Limpar builds
clean:
	@echo "$(YELLOW)▶ Limpando builds...$(NC)"
	rm -rf $(BUILD_DIR)
	rm -f $(APP_NAME) $(APP_NAME).exe
	@echo "$(GREEN)✓ Limpeza concluída$(NC)"

# Target padrão
.DEFAULT_GOAL := help
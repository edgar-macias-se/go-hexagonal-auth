
# ============================================================================
# MAKEFILE - Lambda Build & Deploy
# ============================================================================
# Automatiza la compilación de Go para AWS Lambda.
#
# AWS Lambda ejecuta en Linux ARM64 (Graviton2).
# Go debe compilarse cross-platform: macOS/Windows → Linux ARM64
#
# Targets principales:
#   make build     - Compila el binario para Lambda
#   make zip       - Crea el archivo ZIP para deployment
#   make clean     - Limpia archivos generados
#   make deploy    - Build + Terraform apply
# ============================================================================

# Variables
BINARY_NAME=bootstrap
HANDLER_PATH=cmd/lambda
BUILD_DIR=build
ZIP_FILE=$(BUILD_DIR)/lambda.zip

# Go build flags
GOOS=linux
GOARCH=arm64
CGO_ENABLED=0

# Colores para output
GREEN=\033[0;32m
YELLOW=\033[1;33m
NC=\033[0m # No Color

.PHONY: help build zip clean deploy test

# Default target
help:
	@echo "$(GREEN)═══════════════════════════════════════════════════════$(NC)"
	@echo "$(GREEN)  Lambda Build & Deploy$(NC)"
	@echo "$(GREEN)═══════════════════════════════════════════════════════$(NC)"
	@echo ""
	@echo "Targets disponibles:"
	@echo "  $(YELLOW)make build$(NC)   - Compila el binario para Lambda (Linux ARM64)"
	@echo "  $(YELLOW)make zip$(NC)     - Crea lambda.zip listo para deployment"
	@echo "  $(YELLOW)make clean$(NC)   - Limpia archivos generados"
	@echo "  $(YELLOW)make deploy$(NC)  - Build + Terraform apply"
	@echo "  $(YELLOW)make test$(NC)    - Ejecuta tests"
	@echo ""

# ============================================================================
# BUILD
# ============================================================================

build:
	@echo "$(GREEN)Building Lambda function...$(NC)"
	@mkdir -p $(BUILD_DIR)
	
	@echo "$(YELLOW)Compiling for Linux ARM64...$(NC)"
	GOOS=$(GOOS) GOARCH=$(GOARCH) CGO_ENABLED=$(CGO_ENABLED) \
		go build -ldflags="-s -w" \
		-o $(BUILD_DIR)/$(BINARY_NAME) \
		./$(HANDLER_PATH)
	
	@echo "$(GREEN)✓ Build complete: $(BUILD_DIR)/$(BINARY_NAME)$(NC)"
	@ls -lh $(BUILD_DIR)/$(BINARY_NAME)

# Explicación de flags:
# -ldflags="-s -w"  → Reduce tamaño del binario:
#   -s: Omit symbol table
#   -w: Omit DWARF debug info
# Reducción típica: 30-40% del tamaño

# ============================================================================
# ZIP
# ============================================================================

zip: build
	@echo "$(GREEN)Creating deployment package...$(NC)"
	
	@# Eliminar ZIP anterior si existe
	@rm -f $(ZIP_FILE)
	
	@# Crear ZIP (Lambda requiere que el binario se llame 'bootstrap')
	@cd $(BUILD_DIR) && zip -q $(notdir $(ZIP_FILE)) $(BINARY_NAME)
	
	@echo "$(GREEN)✓ Package created: $(ZIP_FILE)$(NC)"
	@ls -lh $(ZIP_FILE)
	@echo ""
	@echo "$(YELLOW)Ready for deployment!$(NC)"

# Por qué 'bootstrap':
# Lambda custom runtime busca un ejecutable llamado 'bootstrap'
# Para Go, AWS Lambda Go SDK maneja esto automáticamente

# ============================================================================
# CLEAN
# ============================================================================

clean:
	@echo "$(YELLOW)Cleaning build artifacts...$(NC)"
	@rm -rf $(BUILD_DIR)
	@echo "$(GREEN)✓ Clean complete$(NC)"

# ============================================================================
# DEPLOY
# ============================================================================

deploy: zip
	@echo "$(GREEN)Deploying to AWS...$(NC)"
	@cd terraform && terraform apply -auto-approve
	@echo "$(GREEN)✓ Deployment complete$(NC)"

# ============================================================================
# TEST
# ============================================================================

test:
	@echo "$(GREEN)Running tests...$(NC)"
	@go test -v ./...

# Test local con AWS SAM (opcional)
test-local: zip
	@echo "$(GREEN)Testing locally with SAM...$(NC)"
	@sam local invoke CreateSessionFunction \
		--event test/events/create-session.json

# ============================================================================
# DESARROLLO
# ============================================================================

# Ejecutar tests en watch mode (requiere watchexec)
watch:
	@watchexec -e go -r "make test"

# Ver tamaño del binario
size: build
	@echo "$(GREEN)Binary size analysis:$(NC)"
	@ls -lh $(BUILD_DIR)/$(BINARY_NAME)
	@file $(BUILD_DIR)/$(BINARY_NAME)

# Verificar que es ARM64
verify: build
	@echo "$(GREEN)Verifying binary architecture:$(NC)"
	@file $(BUILD_DIR)/$(BINARY_NAME) | grep ARM64 && \
		echo "$(GREEN)✓ Correct architecture$(NC)" || \
		echo "$(YELLOW)⚠ Wrong architecture$(NC)"

# ============================================================================
# TIPS
# ============================================================================
#
# 1. COMPILACIÓN CRUZADA:
#    Go compila nativamente para otras arquitecturas.
#    No necesitas Docker ni máquina virtual.
#
# 2. TAMAÑO DEL BINARIO:
#    - Sin optimización: ~8-12 MB
#    - Con -ldflags="-s -w": ~5-8 MB
#    - Con UPX compression: ~2-3 MB (no recomendado para Lambda)
#
# 3. COLD START:
#    - Binarios pequeños = cold start más rápido
#    - Go tiene ventaja sobre Python/Node.js aquí
#
# 4. DEPLOYMENT:
#    - Terraform sube el ZIP automáticamente
#    - Lambda descomprime y ejecuta 'bootstrap'
#
# ============================================================================

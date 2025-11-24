.PHONY: build install clean test run help

# 變數定義
BINARY_NAME=awsRegionChange
BUILD_DIR=.
INSTALL_PATH=/usr/local/bin

# 預設目標
.DEFAULT_GOAL := help

## build: 編譯專案
build:
	@echo "Building $(BINARY_NAME)..."
	go build -o $(BUILD_DIR)/$(BINARY_NAME) main.go
	@echo "Build complete: $(BUILD_DIR)/$(BINARY_NAME)"

## install: 安裝到系統路徑
install: build
	@echo "Installing $(BINARY_NAME) to $(INSTALL_PATH)..."
	sudo cp $(BUILD_DIR)/$(BINARY_NAME) $(INSTALL_PATH)/awsRegionChange
	@echo "Installation complete. You can now use 'awsRegionChange' command."

## clean: 清除編譯產物
clean:
	@echo "Cleaning..."
	rm -f $(BUILD_DIR)/$(BINARY_NAME)
	@echo "Clean complete."

## run: 執行程式
run: build
	@./$(BINARY_NAME)

## test: 執行測試
test:
	@echo "Running tests..."
	go test -v ./...

## fmt: 格式化程式碼
fmt:
	@echo "Formatting code..."
	go fmt ./...

## vet: 檢查程式碼
vet:
	@echo "Vetting code..."
	go vet ./...

## deps: 下載依賴套件
deps:
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy

## help: 顯示幫助訊息
help:
	@echo "Available targets:"
	@sed -n 's/^##//p' ${MAKEFILE_LIST} | column -t -s ':' | sed -e 's/^/ /'

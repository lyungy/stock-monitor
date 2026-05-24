.PHONY: build run test lint clean dev

# 构建
build:
	go build -o bin/monitor ./cmd/server

# 运行
run: build
	./bin/monitor

# 测试
test:
	go test -v ./...

# 快速测试（跳过集成测试）
test-unit:
	go test -v -short ./...

# Lint检查
lint:
	golangci-lint run ./...

# 清理
clean:
	rm -rf bin/ data/ server

# 一键开发：lint + test + build
dev: lint test-unit build

# 初始化依赖
deps:
	go mod tidy

# 前端开发
web-dev:
	cd web && npm run dev

# 前端构建
web-build:
	cd web && npm run build

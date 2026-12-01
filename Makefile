# opic-techbase —— gopherforge 工程模式 Makefile
SHELL := /bin/bash

DSN ?= postgres://postgres:postgres@localhost:5432/go_techbase?sslmode=disable
GOOSE := go run github.com/pressly/goose/v3/cmd/goose

.PHONY: setup dev build test lint clean frontend-install frontend-build \
        migrate-up migrate-status migrate-down migrate-create \
        compose-up compose-down compose-logs docker-build \
        image-prepare image-build image-push frontend-image-push

setup: ## 初始化:下载依赖 + 复制 .env
	go mod download
	@test -f .env || cp .env.example .env
	@echo "setup 完成"

dev: ## 本地启动后端(:9680,自动 goose 迁移 + 种子)
	go run ./cmd/techbase

dev-frontend: ## 本地启动前端(:5173,proxy → 9680)
	cd frontend && npm run dev

build: ## 编译后端二进制
	go build -o bin/techbase ./cmd/techbase

test: ## 单元测试
	go test ./...

lint: ## go vet
	go vet ./...

frontend-install: ## 安装前端依赖
	cd frontend && npm install

frontend-build: ## 构建前端产物(frontend/dist)
	cd frontend && npm run build

migrate-up: ## goose 迁移 Up(DSN 变量可覆盖)
	$(GOOSE) -dir migrations postgres "$(DSN)" up

migrate-status: ## goose 迁移状态
	$(GOOSE) -dir migrations postgres "$(DSN)" status

migrate-down: ## goose 回滚最近一笔
	$(GOOSE) -dir migrations postgres "$(DSN)" down

migrate-create: ## goose 新建迁移(make migrate-create MIGRATION_NAME=add_xxx)
	$(GOOSE) -dir migrations create $(MIGRATION_NAME) sql

compose-up: ## 拉起数据栈 + 应用栈(含网关/前端)
	docker compose -f docker-compose.infra.yml -p opic-techbase-infra up -d --wait
	docker compose -p opic-techbase up -d --build

compose-down: ## 停止应用栈与数据栈
	docker compose -p opic-techbase down
	docker compose -f docker-compose.infra.yml -p opic-techbase-infra down

compose-logs: ## 跟踪应用栈日志
	docker compose -p opic-techbase logs -f

docker-build: ## 构建后端镜像
	docker build -t opic-techbase:latest .

clean: ## 清理构建产物
	rm -rf bin frontend/dist frontend/node_modules log

# ── step1 基础设施集成（Harbor 镜像仓 + 生产部署）─────────────────────────────
HARBOR_REGISTRY ?= 192.168.3.200:18700
HARBOR_PROJECT  ?= opic
PROD_HOST       ?= root@192.168.3.200
PROD_DIR        ?= /opt/opic-prod/apps/techbase
BASE_DOMAIN     ?= opic-ai.ccoe.tech

harbor-build: ## 构建并打 Harbor 镜像 tag（后端+前端）
	docker build -t $(HARBOR_REGISTRY)/$(HARBOR_PROJECT)/techbase:latest .
	docker build -t $(HARBOR_REGISTRY)/$(HARBOR_PROJECT)/techbase-frontend:latest ./frontend

# ⚠ harbor push 前需 docker daemon insecure-registries 含 $(HARBOR_REGISTRY)（变更窗口重启 daemon）
harbor-push: harbor-build ## 推送镜像到 Harbor
	docker push $(HARBOR_REGISTRY)/$(HARBOR_PROJECT)/techbase:latest
	docker push $(HARBOR_REGISTRY)/$(HARBOR_PROJECT)/techbase-frontend:latest

deploy-prod: ## 同步源码到生产构建并拉起（实测流程：服务器 build 需 --network host 绕 DNS 脏条目）
	ssh $(PROD_HOST) "mkdir -p $(PROD_DIR)-src $(PROD_DIR)"
	rsync -a --delete --exclude '.git' --exclude 'node_modules' --exclude 'frontend/dist' --exclude 'log' ./ $(PROD_HOST):$(PROD_DIR)-src/
	rsync -a --delete $(PROD_HOST):$(PROD_DIR)-src/configs/ /dev/null 2>/dev/null || true
	ssh $(PROD_HOST) "cd $(PROD_DIR)-src && docker build --network host -t $(HARBOR_REGISTRY)/$(HARBOR_PROJECT)/techbase:latest . && \
		docker build --network host -t $(HARBOR_REGISTRY)/$(HARBOR_PROJECT)/techbase-frontend:latest ./frontend && \
		cp -a docker-compose.yml configs $(PROD_DIR)/ 2>/dev/null; cp -a configs $(PROD_DIR)/ && \
		cp -f /opt/opic-prod/certs/ca.crt $(PROD_DIR)/ca.crt && chmod 644 $(PROD_DIR)/ca.crt && \
		test -f $(PROD_DIR)/.env || (printf 'JWT_SECRET=%s\nEVENTBUS_PASSWORD=%s\n' \"\$$(openssl rand -hex 32)\" \"\$$(grep '^NATS_PASSWORD=' /opt/opic-prod/.env | cut -d= -f2)\" > $(PROD_DIR)/.env && chmod 600 $(PROD_DIR)/.env) && \
		cd $(PROD_DIR) && set -a && source .env && set +a && set -a && source /opt/opic-prod/.env && set +a && \
		BASE_DOMAIN=$(BASE_DOMAIN) TRAEFIK_ENTRYPOINT=websecure docker compose up -d && docker compose ps"
	@echo "验证: curl -ks https://techbase.$(BASE_DOMAIN)/health/live"

deploy-prod-down: ## 停止生产 techbase 栈
	ssh $(PROD_HOST) "cd $(PROD_DIR) && docker compose down"

# ---- HA-INFRA 发布镜像：无外网构建路径 ----
# 节点拉不到 docker.io 的 golang 基础镜像，因此先在本地交叉编译静态二进制，
# 再用节点已有的 alpine:3.20 打包。镜像名与现网 compose 的后端 IMAGE_PREFIX 对应。
REGISTRY      ?= registry.opic-dev.ccoe.tech
IMAGE_PROJECT ?= opic
IMAGE_NAME    ?= opic-k8smanager
IMAGE_TAG     ?= $(shell git rev-parse --short HEAD)
BUILD_HOST    ?= root@55.32.170.133
BUILD_ROOT    ?= /opt/opic/build
RELEASE_DIR   ?= .release

image-prepare: ## 交叉编译 linux/amd64 静态二进制并打发布包
	rm -rf $(RELEASE_DIR)
	mkdir -p $(RELEASE_DIR)
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o $(RELEASE_DIR)/techbase ./cmd/techbase
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o $(RELEASE_DIR)/mcpserver ./cmd/mcpserver
	cp -a configs models migrations $(RELEASE_DIR)/
	cp Dockerfile.release $(RELEASE_DIR)/Dockerfile
	tar czf /tmp/$(IMAGE_NAME)-$(IMAGE_TAG).tar.gz -C $(RELEASE_DIR) .
	@echo "发布包: /tmp/$(IMAGE_NAME)-$(IMAGE_TAG).tar.gz"

image-build: image-prepare ## 上传发布包并在 HA-INFRA 节点构建镜像
	scp /tmp/$(IMAGE_NAME)-$(IMAGE_TAG).tar.gz $(BUILD_HOST):$(BUILD_ROOT)/
	ssh $(BUILD_HOST) "cd $(BUILD_ROOT) && rm -rf $(IMAGE_NAME)-src-$(IMAGE_TAG) && mkdir -p $(IMAGE_NAME)-src-$(IMAGE_TAG) && tar xzf $(IMAGE_NAME)-$(IMAGE_TAG).tar.gz -C $(IMAGE_NAME)-src-$(IMAGE_TAG) && docker build -t $(REGISTRY)/$(IMAGE_PROJECT)/$(IMAGE_NAME):$(IMAGE_TAG) $(IMAGE_NAME)-src-$(IMAGE_TAG)"

image-push: image-build ## 构建并推送镜像到私有仓库（同时打 latest）
	ssh $(BUILD_HOST) "docker push $(REGISTRY)/$(IMAGE_PROJECT)/$(IMAGE_NAME):$(IMAGE_TAG) && docker tag $(REGISTRY)/$(IMAGE_PROJECT)/$(IMAGE_NAME):$(IMAGE_TAG) $(REGISTRY)/$(IMAGE_PROJECT)/$(IMAGE_NAME):latest && docker push $(REGISTRY)/$(IMAGE_PROJECT)/$(IMAGE_NAME):latest"
	@echo "已推送: $(REGISTRY)/$(IMAGE_PROJECT)/$(IMAGE_NAME):$(IMAGE_TAG) 与 :latest"

# ---- HA-INFRA 前端发布镜像：本地构建 dist + 节点现成 nginx ----
IMAGE_FRONTEND ?= $(IMAGE_NAME)-frontend

frontend-image-push: frontend-build ## 构建前端 dist 并在 HA-INFRA 节点打包推送前端镜像
	rm -rf /tmp/$(IMAGE_FRONTEND)-$(IMAGE_TAG)
	mkdir -p /tmp/$(IMAGE_FRONTEND)-$(IMAGE_TAG)
	cp -a frontend/dist /tmp/$(IMAGE_FRONTEND)-$(IMAGE_TAG)/dist
	cp frontend/nginx.conf frontend/Dockerfile.release /tmp/$(IMAGE_FRONTEND)-$(IMAGE_TAG)/
	scp -r /tmp/$(IMAGE_FRONTEND)-$(IMAGE_TAG) $(BUILD_HOST):$(BUILD_ROOT)/
	ssh $(BUILD_HOST) "cd $(BUILD_ROOT) && docker build -f $(IMAGE_FRONTEND)-$(IMAGE_TAG)/Dockerfile.release -t $(REGISTRY)/$(IMAGE_PROJECT)/$(IMAGE_FRONTEND):$(IMAGE_TAG) $(IMAGE_FRONTEND)-$(IMAGE_TAG) && docker push $(REGISTRY)/$(IMAGE_PROJECT)/$(IMAGE_FRONTEND):$(IMAGE_TAG) && docker tag $(REGISTRY)/$(IMAGE_PROJECT)/$(IMAGE_FRONTEND):$(IMAGE_TAG) $(REGISTRY)/$(IMAGE_PROJECT)/$(IMAGE_FRONTEND):latest && docker push $(REGISTRY)/$(IMAGE_PROJECT)/$(IMAGE_FRONTEND):latest"
	@echo "已推送: $(REGISTRY)/$(IMAGE_PROJECT)/$(IMAGE_FRONTEND):$(IMAGE_TAG) 与 :latest"

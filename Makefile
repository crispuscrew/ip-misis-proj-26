# stockpile-sim - сборка, проверки и контейнеры (Podman)
#
# Локальная сборка:   make build && make run
# Проверки (gate):    make check
# Контейнер:          make image && make image-run

BINARY        := stockpile-sim
PKG           := ./cmd/stockpile/
OUTPUT_DIR    := output
IMAGE         := localhost/stockpile-sim:latest
CONTAINER_TOOL := podman

# Default target: показать список команд
.DEFAULT_GOAL := help

## help: показать доступные команды
.PHONY: help
help:
	@echo "stockpile-sim - доступные команды:"
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/## /  /'

# --- Локальная разработка -------------------------------------------------

## build: собрать бинарь $(BINARY)
.PHONY: build
build:
	go build -o $(BINARY) $(PKG)

## run: собрать и запустить сравнение алгоритмов
.PHONY: run
run: build
	./$(BINARY) run

## export: собрать и выгрузить рейсы и блочные модели в $(OUTPUT_DIR)/
.PHONY: export
export: build
	./$(BINARY) export $(OUTPUT_DIR)/

## test: запустить юнит-тесты
.PHONY: test
test:
	go test ./...

## vet: статический анализ go vet
.PHONY: vet
vet:
	go vet ./...

## fmt: отформатировать исходники (gofmt -w)
.PHONY: fmt
fmt:
	gofmt -w .

## fmt-check: проверить форматирование без правки (падает, если есть отклонения)
.PHONY: fmt-check
fmt-check:
	@out=$$(gofmt -l .); if [ -n "$$out" ]; then echo "не отформатировано:"; echo "$$out"; exit 1; fi

## tidy: привести go.mod в порядок
.PHONY: tidy
tidy:
	go mod tidy

## check: полный gate - формат, vet, тесты, сборка
.PHONY: check
check: fmt-check vet test build

## clean: удалить бинарь и выгрузки
.PHONY: clean
clean:
	go clean
	rm -f $(BINARY)
	rm -rf $(OUTPUT_DIR)

# --- Контейнеры (Podman) --------------------------------------------------

## image: собрать контейнерный образ $(IMAGE)
.PHONY: image
image:
	$(CONTAINER_TOOL) build -t $(IMAGE) -f Containerfile .

## image-run: запустить сравнение алгоритмов внутри контейнера
.PHONY: image-run
image-run: image
	$(CONTAINER_TOOL) run --rm $(IMAGE) run

## image-export: выгрузить CSV из контейнера в ./$(OUTPUT_DIR) (монтирование тома)
.PHONY: image-export
image-export: image
	mkdir -p $(OUTPUT_DIR)
	$(CONTAINER_TOOL) run --rm -v ./$(OUTPUT_DIR):/data:Z $(IMAGE) export /data

## image-clean: удалить контейнерный образ
.PHONY: image-clean
image-clean:
	-$(CONTAINER_TOOL) rmi $(IMAGE)

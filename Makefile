# ARA 310 — build com Go (sem dependências externas).
#   make        -> compila bin/ara310
#   make test   -> roda os testes
#   make clean  -> remove artefatos de build

BIN = bin/ara310

.PHONY: all build test clean

all: build

build:
	@mkdir -p bin
	go build -o $(BIN) ./cmd/ara310

test:
	go test ./...

clean:
	rm -rf bin

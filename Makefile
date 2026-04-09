.PHONY: run build tidy clean test

## Instalar dependencias y compilar
tidy:
	go mod tidy

build: tidy
	go build -o bin/librerai ./main.go

## Correr en modo desarrollo
run:
	go run ./main.go

## Correr con hot-reload (requiere: go install github.com/air-verse/air@latest)
dev:
	air

## Tests
test:
	go test ./...

## Limpiar índice (resetear datos)
clean-index:
	rm -rf ./data

## Limpiar binarios
clean:
	rm -rf bin/

## Ver todos los endpoints disponibles
help:
	@echo ""
	@echo "  LibrerIA — API REST de Librería con Búsqueda Inteligente"
	@echo ""
	@echo "  Endpoints:"
	@echo "    GET  /health"
	@echo "    GET  /api/v1/stats"
	@echo "    GET  /api/v1/books/search?q=garcia&page=1&page_size=12"
	@echo "    GET  /api/v1/books/search?q=borges&author=Jorge+Luis+Borges"
	@echo "    GET  /api/v1/books/search?min_price=200&max_price=400"
	@echo "    GET  /api/v1/books/autocomplete?q=garc&size=5"
	@echo "    GET  /api/v1/books/:id"
	@echo "    POST /api/v1/books"
	@echo "    PUT  /api/v1/books/:id"
	@echo "    POST /api/v1/books/bulk"
	@echo ""

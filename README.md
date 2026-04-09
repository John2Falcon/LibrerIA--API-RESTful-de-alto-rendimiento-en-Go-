# 📚 LibrerIA — API REST con Búsqueda Inteligente

Backend completo para una librería online con **Gin** (router HTTP) + **Bleve** (motor de búsqueda full-text).

## Stack

| Capa | Tecnología |
|------|-----------|
| Router HTTP | [Gin](https://github.com/gin-gonic/gin) |
| Motor de búsqueda | [Bleve v2](https://blevesearch.com/) |
| Análisis de texto | Analizador español + Edge N-gram |
| Autocompletado | Edge N-gram tokenizer |
| Facetas | Bleve facet API |

---

## 🚀 Instalación rápida

### 1. Instalar Go (si no lo tienes)

**macOS:**
```bash
brew install go
```

**Linux / WSL:**
```bash
wget https://go.dev/dl/go1.22.4.linux-amd64.tar.gz
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.22.4.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc
```

**Windows:** Descargar instalador desde https://go.dev/dl/

Verificar:
```bash
go version   # debe mostrar go1.22.x
```

### 2. Clonar y ejecutar

```bash
# Colocar el proyecto en tu máquina
cd librerai

# Instalar dependencias
go mod tidy

# Ejecutar
go run ./main.go
# ó: make run
```

El servidor arranca en `http://localhost:8080` con **30 libros de ejemplo** ya indexados.

---

## 📡 Endpoints

### Health check
```
GET /health
```

### Estadísticas
```
GET /api/v1/stats
```

### Búsqueda con facetas
```
GET /api/v1/books/search
```

| Parámetro | Descripción | Ejemplo |
|-----------|-------------|---------|
| `q` | Texto a buscar | `?q=garcia` |
| `page` | Número de página | `?page=2` |
| `page_size` | Resultados por página | `?page_size=6` |
| `min_price` | Precio mínimo | `?min_price=200` |
| `max_price` | Precio máximo | `?max_price=400` |
| `author` | Filtrar por autor exacto | `?author=Jorge+Luis+Borges` |
| `publisher` | Filtrar por editorial | `?publisher=Anagrama` |
| `language` | Filtrar por idioma | `?language=Español` |

**Ejemplos:**
```bash
# Buscar "García Márquez"
curl "http://localhost:8080/api/v1/books/search?q=garcia"

# Libros de Borges entre $200 y $300
curl "http://localhost:8080/api/v1/books/search?author=Jorge+Luis+Borges&min_price=200&max_price=300"

# Todos los libros en inglés, ordenados — página 2
curl "http://localhost:8080/api/v1/books/search?language=Inglés&page=2"

# Búsqueda de frase exacta
curl "http://localhost:8080/api/v1/books/search?q=cien+años+de+soledad"
```

**Respuesta:**
```json
{
  "total": 3,
  "page": 1,
  "page_size": 12,
  "pages": 1,
  "took_ms": "1.23",
  "books": [...],
  "facets": {
    "authors": [{"term": "Jorge Luis Borges", "count": 2}],
    "publishers": [...],
    "languages": [...],
    "price_ranges": [
      {"label": "Menos de $200", "count": 5},
      {"label": "$200 - $400", "count": 12}
    ]
  }
}
```

### Autocompletado
```
GET /api/v1/books/autocomplete?q=garc&size=5
```

```json
{
  "suggestions": [
    {"text": "Gabriel García Márquez", "type": "author", "score": 1.2},
    {"text": "Cien años de soledad",   "type": "title",  "score": 0.9}
  ]
}
```

### Obtener libro por ID
```
GET /api/v1/books/:id
```

### Crear libro
```
POST /api/v1/books
Content-Type: application/json

{
  "title": "El otoño del patriarca",
  "author": "Gabriel García Márquez",
  "publisher": "Sudamericana",
  "price": 290.00,
  "year": 1975,
  "language": "Español",
  "categories": ["Literatura latinoamericana"],
  "description": "El monólogo de un dictador caribeño..."
}
```

### Actualizar libro
```
PUT /api/v1/books/:id
```

### Indexación masiva
```
POST /api/v1/books/bulk
Content-Type: application/json

[{"title": "...", ...}, {"title": "...", ...}]
```

---

## 🏗️ Estructura del proyecto

```
librerai/
├── main.go                     ← Entrada principal
├── go.mod
├── Makefile
├── data/                       ← Índice Bleve (auto-creado)
└── internal/
    ├── config/
    │   └── config.go           ← Variables de entorno
    ├── models/
    │   └── book.go             ← Structs: Book, SearchRequest, SearchResponse...
    ├── index/
    │   └── index.go            ← Motor Bleve: indexar, buscar, autocompletar
    ├── handlers/
    │   └── books.go            ← Handlers HTTP (Gin)
    ├── router/
    │   └── router.go           ← Rutas + CORS
    └── seed/
        └── seed.go             ← 30 libros de ejemplo
```

---

## 🔍 Cómo funciona la búsqueda

### Análisis de texto
- **Analizador español** (`es`): elimina stopwords (el, la, de...), aplica stemming (corriendo → corr)
- **Edge N-gram**: tokeniza por prefijos para autocompletado en tiempo real

### Relevancia por campo
```
Frase exacta en título  → boost ×5  (más relevante)
Término en título       → boost ×3
Término en autor        → boost ×2
Término en descripción  → boost ×1  (menos relevante)
```

### Facetas
Las facetas devuelven conteos de cuántos resultados hay por autor, editorial, idioma y rango de precio, **sin cambiar la página actual**.

---

## ⚙️ Variables de entorno

```bash
PORT=8080              # Puerto del servidor
INDEX_PATH=./data/books.bleve   # Ruta del índice
ENV=development        # development | production
```

---

## 🧪 Comandos útiles

```bash
make run          # Correr servidor
make build        # Compilar binario
make test         # Tests
make clean-index  # Borrar índice (resetear datos)
make help         # Ver endpoints
```

---

## 💡 Ideas para extender el proyecto

- [ ] Middleware de autenticación JWT
- [ ] Caché de resultados con Redis
- [ ] Búsqueda fuzzy (tolerancia a errores tipográficos)
- [ ] Ordenamiento por precio, rating, año
- [ ] Exportar a PostgreSQL + Bleve como índice secundario
- [ ] Frontend en React/Vue que consuma esta API
- [ ] Tests unitarios e integración con `httptest`

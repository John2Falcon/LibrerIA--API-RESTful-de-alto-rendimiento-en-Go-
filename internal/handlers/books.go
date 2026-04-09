package handlers

import (
	"net/http"
	"strconv"

	"librerai/internal/index"
	"librerai/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// Handler agrupa todas las dependencias de los handlers
type Handler struct {
	idx *index.Index
}

// New crea un nuevo Handler
func New(idx *index.Index) *Handler {
	return &Handler{idx: idx}
}

// HealthCheck godoc
// GET /health
func (h *Handler) HealthCheck(c *gin.Context) {
	count, _ := h.idx.Count()
	c.JSON(http.StatusOK, gin.H{
		"status":         "ok",
		"indexed_books":  count,
		"engine":         "Gin + Bleve",
	})
}

// Search godoc
// GET /api/v1/books/search?q=garcia&page=1&page_size=12&min_price=100&max_price=500&sort_by=rating
func (h *Handler) Search(c *gin.Context) {
	var req models.SearchRequest

	// Bind query params
	req.Query = c.DefaultQuery("q", "")
	req.Page, _ = strconv.Atoi(c.DefaultQuery("page", "1"))
	req.PageSize, _ = strconv.Atoi(c.DefaultQuery("page_size", "12"))
	req.SortBy = c.DefaultQuery("sort_by", "")
	req.MinPrice, _ = strconv.ParseFloat(c.DefaultQuery("min_price", "0"), 64)
	req.MaxPrice, _ = strconv.ParseFloat(c.DefaultQuery("max_price", "0"), 64)

	// Facetas como query params: ?author=Borges&publisher=Anagrama
	req.Facets = make(map[string]string)
	for _, field := range []string{"author", "publisher", "language"} {
		if v := c.Query(field); v != "" {
			req.Facets[field] = v
		}
	}

	result, err := h.idx.Search(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// Autocomplete godoc
// GET /api/v1/books/autocomplete?q=gabo&size=8
func (h *Handler) Autocomplete(c *gin.Context) {
	prefix := c.DefaultQuery("q", "")
	if len(prefix) < 2 {
		c.JSON(http.StatusOK, models.AutocompleteResponse{
			Suggestions: []models.Suggestion{},
		})
		return
	}

	size, _ := strconv.Atoi(c.DefaultQuery("size", "8"))

	result, err := h.idx.Autocomplete(prefix, size)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// GetBook godoc
// GET /api/v1/books/:id
func (h *Handler) GetBook(c *gin.Context) {
	id := c.Param("id")
	book, err := h.idx.GetBook(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Libro no encontrado"})
		return
	}
	c.JSON(http.StatusOK, book)
}

// CreateBook godoc
// POST /api/v1/books
func (h *Handler) CreateBook(c *gin.Context) {
	var book models.Book
	if err := c.ShouldBindJSON(&book); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if book.ID == "" {
		book.ID = uuid.New().String()
	}

	if err := h.idx.IndexBook(book); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, book)
}

// UpdateBook godoc
// PUT /api/v1/books/:id
func (h *Handler) UpdateBook(c *gin.Context) {
	id := c.Param("id")
	var book models.Book
	if err := c.ShouldBindJSON(&book); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	book.ID = id

	if err := h.idx.IndexBook(book); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, book)
}

// BulkIndex godoc
// POST /api/v1/books/bulk
func (h *Handler) BulkIndex(c *gin.Context) {
	var books []models.Book
	if err := c.ShouldBindJSON(&books); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	for i := range books {
		if books[i].ID == "" {
			books[i].ID = uuid.New().String()
		}
	}

	if err := h.idx.IndexBooks(books); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"indexed": len(books),
		"message": "Libros indexados correctamente",
	})
}

// Stats godoc
// GET /api/v1/stats
func (h *Handler) Stats(c *gin.Context) {
	count, err := h.idx.Count()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"total_books": count,
	})
}

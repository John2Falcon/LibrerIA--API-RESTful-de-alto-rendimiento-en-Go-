package router

import (
	"librerai/internal/config"
	"librerai/internal/handlers"
	"librerai/internal/index"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// Setup configura todas las rutas y middlewares
func Setup(idx *index.Index, cfg *config.Config) *gin.Engine {
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()

	// CORS — permite peticiones desde el frontend
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: false,
	}))

	h := handlers.New(idx)

	// Health
	r.GET("/health", h.HealthCheck)

	// API v1
	v1 := r.Group("/api/v1")
	{
		books := v1.Group("/books")
		{
			// Búsqueda e indexación
			books.GET("/search", h.Search)            // ?q=...&page=1&author=Borges
			books.GET("/autocomplete", h.Autocomplete) // ?q=gar&size=5
			books.POST("/bulk", h.BulkIndex)           // [] JSON de libros

			// CRUD individual
			books.GET("/:id", h.GetBook)
			books.POST("", h.CreateBook)
			books.PUT("/:id", h.UpdateBook)
		}

		v1.GET("/stats", h.Stats)
	}

	return r
}

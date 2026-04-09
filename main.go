package main

import (
	"log"

	"librerai/internal/config"
	"librerai/internal/index"
	"librerai/internal/router"
	"librerai/internal/seed"
)

func main() {
	cfg := config.Load()

	// Inicializar índice Bleve
	idx, err := index.New(cfg.IndexPath)
	if err != nil {
		log.Fatalf("Error inicializando índice: %v", err)
	}
	defer idx.Close()

	// Cargar datos de ejemplo si el índice está vacío
	if err := seed.Load(idx); err != nil {
		log.Printf("Advertencia al cargar datos: %v", err)
	}

	// Iniciar servidor
	r := router.Setup(idx, cfg)
	log.Printf("🚀 LibrerIA corriendo en http://localhost:%s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Error al iniciar servidor: %v", err)
	}
}

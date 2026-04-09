# 🚀 Motor de Búsqueda In-Memory y API REST (Go & Bleve) — LibrerIA

Desarrollo de una API RESTful de alto rendimiento en Go, diseñada para resolver cuellos de botella en búsquedas de texto completo mediante indexación en memoria. 

A diferencia de las consultas SQL tradicionales que no escalan bien con texto libre, este motor implementa análisis léxico avanzado y recuperación de información en milisegundos, ideal para catálogos comerciales o análisis de datos.

## ⚙️ Stack Tecnológico
* **Lenguaje:** Go (Golang)
* **Framework Web:** Gin HTTP web framework
* **Motor de Búsqueda:** Apache Bleve (In-memory text indexing)

## 🧠 Características Core y Arquitectura

* **Ingeniería de Relevancia:** Ponderación matemática de campos (ej. *boost* de 5x para coincidencias exactas en el título del libro).
* **Análisis Léxico Predictivo:** Implementación de filtros *Edge N-grams* para habilitar un endpoint de autocompletado en tiempo real.
* **Procesamiento de Lenguaje Natural (NLP):** Integración de *stemming* y filtrado de *stopwords* nativos en español para búsquedas más orgánicas.
* **Agregación de Datos Dinámica:** Generación de facetas en la misma consulta, devolviendo conteos automáticos por autor, editorial y rangos de precio.

## 🚀 Cómo levantar el proyecto localmente

Asegúrate de tener Go instalado en tu sistema.

1. Clona este repositorio.
2. Instala las dependencias del módulo:
   ```bash
   go mod tidy

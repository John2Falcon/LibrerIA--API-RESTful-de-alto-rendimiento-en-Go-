package models

// Book representa un libro en la librería
type Book struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Author      string   `json:"author"`
	Publisher   string   `json:"publisher"`
	ISBN        string   `json:"isbn"`
	Description string   `json:"description"`
	Price       float64  `json:"price"`
	Year        int      `json:"year"`
	Pages       int      `json:"pages"`
	Language    string   `json:"language"`
	Categories  []string `json:"categories"`
	Tags        []string `json:"tags"`
	Rating      float64  `json:"rating"`
	Stock       int      `json:"stock"`
	CoverURL    string   `json:"cover_url"`
}

// SearchRequest representa una búsqueda del cliente
type SearchRequest struct {
	Query    string            `json:"query" form:"q"`
	Page     int               `json:"page"  form:"page"`
	PageSize int               `json:"page_size" form:"page_size"`
	Facets   map[string]string `json:"facets"` // ej: {"author": "García Márquez"}
	SortBy   string            `json:"sort_by" form:"sort_by"` // price_asc, price_desc, rating, year
	MinPrice float64           `json:"min_price" form:"min_price"`
	MaxPrice float64           `json:"max_price" form:"max_price"`
}

// SearchResponse respuesta paginada con facetas
type SearchResponse struct {
	Total    uint64      `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
	Pages    int         `json:"pages"`
	Books    []Book      `json:"books"`
	Facets   FacetResult `json:"facets"`
	Took     string      `json:"took_ms"`
}

// FacetResult agrupa los conteos de facetas
type FacetResult struct {
	Authors     []FacetTerm  `json:"authors"`
	Publishers  []FacetTerm  `json:"publishers"`
	Categories  []FacetTerm  `json:"categories"`
	Languages   []FacetTerm  `json:"languages"`
	PriceRanges []FacetRange `json:"price_ranges"`
}

// FacetTerm un valor de faceta con su conteo
type FacetTerm struct {
	Term  string `json:"term"`
	Count int    `json:"count"`
}

// FacetRange un rango numérico con su conteo
type FacetRange struct {
	Label string  `json:"label"`
	Min   float64 `json:"min"`
	Max   float64 `json:"max"`
	Count int     `json:"count"`
}

// AutocompleteResponse sugerencias de autocompletado
type AutocompleteResponse struct {
	Suggestions []Suggestion `json:"suggestions"`
}

// Suggestion una sugerencia individual
type Suggestion struct {
	Text  string `json:"text"`
	Type  string `json:"type"` // "title", "author", "category"
	Score float64 `json:"score"`
}

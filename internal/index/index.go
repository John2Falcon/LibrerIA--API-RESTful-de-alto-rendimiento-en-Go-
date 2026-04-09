package index

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"time"

	"librerai/internal/models"

	"github.com/blevesearch/bleve/v2"
	"github.com/blevesearch/bleve/v2/analysis/analyzer/custom"
	"github.com/blevesearch/bleve/v2/analysis/lang/es"
	"github.com/blevesearch/bleve/v2/analysis/token/edgengram"
	"github.com/blevesearch/bleve/v2/analysis/token/lowercase"
	"github.com/blevesearch/bleve/v2/analysis/tokenizer/unicode"
	bleveMapping "github.com/blevesearch/bleve/v2/mapping"
	bleveSearch "github.com/blevesearch/bleve/v2/search"
	bleveSQ "github.com/blevesearch/bleve/v2/search/query"
)

// Index envuelve el índice Bleve con métodos de dominio
type Index struct {
	b bleve.Index
}

// New abre o crea un índice en la ruta dada
func New(path string) (*Index, error) {
	if err := os.MkdirAll("./data", 0755); err != nil {
		return nil, err
	}
	if _, err := os.Stat(path); err == nil {
		idx, err := bleve.Open(path)
		if err == nil {
			return &Index{b: idx}, nil
		}
	}
	mapping, err := buildMapping()
	if err != nil {
		return nil, fmt.Errorf("error creando mapping: %w", err)
	}
	idx, err := bleve.New(path, mapping)
	if err != nil {
		return nil, fmt.Errorf("error creando índice: %w", err)
	}
	return &Index{b: idx}, nil
}

func buildMapping() (*bleveMapping.IndexMappingImpl, error) {
	mapping := bleve.NewIndexMapping()
	mapping.DefaultAnalyzer = es.AnalyzerName

	// 1. PRIMERO: Creamos el filtro de Edge N-Gram definiendo 'min' y 'max'
	err := mapping.AddCustomTokenFilter("mi_edge_ngram", map[string]interface{}{
		"type": edgengram.Name,
		"min":  2.0,  // Longitud mínima del prefijo (ej. "ca" de "casa")
		"max":  20.0, // Longitud máxima
	})
	if err != nil {
		return nil, err
	}
	// 2. SEGUNDO: Usamos el filtro que acabamos de crear en el analizador
	if err := mapping.AddCustomAnalyzer("autocomplete", map[string]interface{}{
		"type":      custom.Name,
		"tokenizer": unicode.Name,
		"token_filters": []string{
			lowercase.Name,
			"mi_edge_ngram", // <-- Cambiamos edgengram.Name por nuestro filtro custom
		},
	}); err != nil {
		return nil, err
	}

	bookMapping := bleve.NewDocumentMapping()

	titleField := bleve.NewTextFieldMapping()
	titleField.Analyzer = "autocomplete"
	titleField.Store = true
	bookMapping.AddFieldMappingsAt("title", titleField)

	authorField := bleve.NewTextFieldMapping()
	authorField.Analyzer = "autocomplete"
	authorField.Store = true
	bookMapping.AddFieldMappingsAt("author", authorField)

	descField := bleve.NewTextFieldMapping()
	descField.Analyzer = es.AnalyzerName
	bookMapping.AddFieldMappingsAt("description", descField)

	publisherField := bleve.NewKeywordFieldMapping()
	bookMapping.AddFieldMappingsAt("publisher", publisherField)

	langField := bleve.NewKeywordFieldMapping()
	bookMapping.AddFieldMappingsAt("language", langField)

	for _, name := range []string{"price", "year", "rating", "pages", "stock"} {
		f := bleve.NewNumericFieldMapping()
		bookMapping.AddFieldMappingsAt(name, f)
	}

	mapping.AddDocumentMapping("book", bookMapping)
	mapping.DefaultMapping = bookMapping
	return mapping, nil
}

// ── Indexación ───────────────────────────────────────────────────────────────

func (i *Index) IndexBook(book models.Book) error {
	return i.b.Index(book.ID, book)
}

func (i *Index) IndexBooks(books []models.Book) error {
	batch := i.b.NewBatch()
	for _, b := range books {
		if err := batch.Index(b.ID, b); err != nil {
			return err
		}
	}
	return i.b.Batch(batch)
}

// ── Búsqueda ─────────────────────────────────────────────────────────────────

func (i *Index) Search(req models.SearchRequest) (*models.SearchResponse, error) {
	start := time.Now()

	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 12
	}
	from := (req.Page - 1) * req.PageSize

	// ── Query principal ──────────────────────────────────────────────────────
	// Usamos bleveSQ.Query (interfaz del subpaquete) para declarar variables
	var mainQuery bleveSQ.Query
	if req.Query == "" {
		mainQuery = bleve.NewMatchAllQuery()
	} else {
		phraseQ := bleve.NewMatchPhraseQuery(req.Query)
		phraseQ.SetField("title")
		phraseQ.SetBoost(5.0)

		titleQ := bleve.NewMatchQuery(req.Query)
		titleQ.SetField("title")
		titleQ.SetBoost(3.0)

		authorQ := bleve.NewMatchQuery(req.Query)
		authorQ.SetField("author")
		authorQ.SetBoost(2.0)

		descQ := bleve.NewMatchQuery(req.Query)
		descQ.SetField("description")
		descQ.SetBoost(1.0)

		boolQ := bleve.NewBooleanQuery()
		boolQ.AddShould(phraseQ)
		boolQ.AddShould(titleQ)
		boolQ.AddShould(authorQ)
		boolQ.AddShould(descQ)
		mainQuery = boolQ
	}

	// ── Filtros ──────────────────────────────────────────────────────────────
	var filters []bleveSQ.Query

	if req.MinPrice > 0 || req.MaxPrice > 0 {
		maxP := req.MaxPrice
		if maxP == 0 {
			maxP = 999999
		}
		incMin, incMax := true, true
		priceQ := bleve.NewNumericRangeInclusiveQuery(&req.MinPrice, &maxP, &incMin, &incMax)
		priceQ.SetField("price")
		filters = append(filters, priceQ)
	}

	for field, value := range req.Facets {
		fq := bleve.NewTermQuery(value)
		fq.SetField(field)
		filters = append(filters, fq)
	}

	// Combinar query + filtros con AND
	var finalQuery bleveSQ.Query
	if len(filters) > 0 {
		combined := bleve.NewConjunctionQuery(mainQuery)
		for _, f := range filters {
			combined.AddQuery(f)
		}
		finalQuery = combined
	} else {
		finalQuery = mainQuery
	}

	// ── Construir request ────────────────────────────────────────────────────
	searchReq := bleve.NewSearchRequestOptions(finalQuery, req.PageSize, from, false)
	searchReq.Fields = []string{"*"}

	searchReq.AddFacet("authors", bleve.NewFacetRequest("author", 15))
	searchReq.AddFacet("publishers", bleve.NewFacetRequest("publisher", 10))
	searchReq.AddFacet("languages", bleve.NewFacetRequest("language", 10))

	priceFacet := bleve.NewFacetRequest("price", 5)
	priceFacet.AddNumericRange("Menos de $200", nil, float64Ptr(200))
	priceFacet.AddNumericRange("$200 - $400", float64Ptr(200), float64Ptr(400))
	priceFacet.AddNumericRange("$400 - $600", float64Ptr(400), float64Ptr(600))
	priceFacet.AddNumericRange("Más de $600", float64Ptr(600), nil)
	searchReq.AddFacet("price_ranges", priceFacet)

	result, err := i.b.Search(searchReq)
	if err != nil {
		return nil, fmt.Errorf("error en búsqueda: %w", err)
	}

	books := make([]models.Book, 0, len(result.Hits))
	for _, hit := range result.Hits {
		if book, err := hitToBook(hit); err == nil {
			books = append(books, book)
		}
	}

	totalPages := int(math.Ceil(float64(result.Total) / float64(req.PageSize)))

	return &models.SearchResponse{
		Total:    result.Total,
		Page:     req.Page,
		PageSize: req.PageSize,
		Pages:    totalPages,
		Books:    books,
		Facets:   buildFacetResult(result),
		Took:     fmt.Sprintf("%.2f", float64(time.Since(start).Microseconds())/1000),
	}, nil
}

// ── Autocompletado ───────────────────────────────────────────────────────────

func (i *Index) Autocomplete(prefix string, size int) (*models.AutocompleteResponse, error) {
	if size < 1 || size > 20 {
		size = 8
	}

	titleQ := bleve.NewMatchQuery(prefix)
	titleQ.SetField("title")
	titleQ.SetBoost(2.0)

	authorQ := bleve.NewMatchQuery(prefix)
	authorQ.SetField("author")

	boolQ := bleve.NewBooleanQuery()
	boolQ.AddShould(titleQ)
	boolQ.AddShould(authorQ)

	req := bleve.NewSearchRequest(boolQ)
	req.Size = size * 3
	req.Fields = []string{"title", "author"}

	result, err := i.b.Search(req)
	if err != nil {
		return nil, err
	}

	suggestions := make([]models.Suggestion, 0, size)
	seen := make(map[string]bool)

	for _, hit := range result.Hits {
		if title, ok := hit.Fields["title"].(string); ok && !seen[title] {
			seen[title] = true
			suggestions = append(suggestions, models.Suggestion{
				Text: title, Type: "title", Score: hit.Score,
			})
		}
		if author, ok := hit.Fields["author"].(string); ok && !seen[author] {
			seen[author] = true
			suggestions = append(suggestions, models.Suggestion{
				Text: author, Type: "author", Score: hit.Score * 0.9,
			})
		}
		if len(suggestions) >= size {
			break
		}
	}

	return &models.AutocompleteResponse{Suggestions: suggestions}, nil
}

// ── GetBook ───────────────────────────────────────────────────────────────────

func (i *Index) GetBook(id string) (*models.Book, error) {
	q := bleve.NewDocIDQuery([]string{id})
	req := bleve.NewSearchRequest(q)
	req.Size = 1
	req.Fields = []string{"*"}

	result, err := i.b.Search(req)
	if err != nil {
		return nil, err
	}
	if result.Total == 0 || len(result.Hits) == 0 {
		return nil, fmt.Errorf("libro no encontrado: %s", id)
	}

	book, err := hitToBook(result.Hits[0])
	if err != nil {
		return nil, err
	}
	return &book, nil
}

// ── Utilidades ────────────────────────────────────────────────────────────────

func (i *Index) Count() (uint64, error) {
	return i.b.DocCount()
}

func (i *Index) Close() error {
	return i.b.Close()
}

func hitToBook(hit *bleveSearch.DocumentMatch) (models.Book, error) {
	data, err := json.Marshal(hit.Fields)
	if err != nil {
		return models.Book{}, err
	}
	var book models.Book
	if err := json.Unmarshal(data, &book); err != nil {
		return models.Book{}, err
	}
	book.ID = hit.ID
	return book, nil
}

func buildFacetResult(result *bleve.SearchResult) models.FacetResult {
	fr := models.FacetResult{}
	if f, ok := result.Facets["authors"]; ok {
		for _, t := range f.Terms.Terms() {
			fr.Authors = append(fr.Authors, models.FacetTerm{Term: t.Term, Count: t.Count})
		}
	}
	if f, ok := result.Facets["publishers"]; ok {
		for _, t := range f.Terms.Terms() {
			fr.Publishers = append(fr.Publishers, models.FacetTerm{Term: t.Term, Count: t.Count})
		}
	}
	if f, ok := result.Facets["languages"]; ok {
		for _, t := range f.Terms.Terms() {
			fr.Languages = append(fr.Languages, models.FacetTerm{Term: t.Term, Count: t.Count})
		}
	}
	if f, ok := result.Facets["price_ranges"]; ok {
		for _, r := range f.NumericRanges {
			fr.PriceRanges = append(fr.PriceRanges, models.FacetRange{
				Label: r.Name,
				Count: r.Count,
			})
		}
	}
	return fr
}

func float64Ptr(v float64) *float64 { return &v }

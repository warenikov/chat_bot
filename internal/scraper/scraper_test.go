package scraper_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/warenikov/chat_bot/internal/scraper"
)

// productPageHTML is a minimal catalog page with two products.
const productPageHTML = `<!DOCTYPE html>
<html>
<body>
  <div class="product-card" data-id="sku-001">
    <h2 class="product-name">Балтика 7</h2>
    <p class="description">Классическое светлое пиво</p>
    <span class="price">85 руб.</span>
    <img class="product-img" src="/img/baltika7.jpg">
  </div>
  <div class="product-card" data-id="sku-002">
    <h2 class="product-name">Guinness Extra Stout</h2>
    <p class="description">Насыщенный тёмный стаут</p>
    <span class="price">220,50 руб.</span>
    <img class="product-img" src="/img/guinness.jpg">
  </div>
</body>
</html>`

func testServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, productPageHTML)
	}))
}

func testConfig(url string) scraper.Config {
	return scraper.Config{
		URL:             url,
		ProductSelector: "div.product-card",
		Pagination:      scraper.PaginationConfig{Type: "none"},
		Fields: map[string]scraper.FieldMapping{
			"external_id": {Selector: "div.product-card", Attr: "data-id"},
			"name":        {Selector: "h2.product-name", Attr: "text"},
			"description": {Selector: "p.description", Attr: "text"},
			"price":       {Selector: "span.price", Attr: "text", Transform: "price"},
			"image_url":   {Selector: "img.product-img", Attr: "src"},
		},
	}
}

func TestScraper_ExtractsProducts(t *testing.T) {
	srv := testServer(t)
	defer srv.Close()

	s := scraper.New(testConfig(srv.URL))
	result := s.Run(context.Background())

	require.Empty(t, result.Errors, "expected no scrape errors")
	require.Len(t, result.Products, 2)

	first := result.Products[0]
	assert.Equal(t, "Балтика 7", first["name"])
	assert.Equal(t, "85", first["price"])
	assert.Equal(t, "/img/baltika7.jpg", first["image_url"])
}

func TestScraper_ParsesDecimalPrice(t *testing.T) {
	srv := testServer(t)
	defer srv.Close()

	s := scraper.New(testConfig(srv.URL))
	result := s.Run(context.Background())

	require.Len(t, result.Products, 2)
	assert.Equal(t, "220.50", result.Products[1]["price"])
}

func TestScraper_EmptyProductSelector_NoProducts(t *testing.T) {
	srv := testServer(t)
	defer srv.Close()

	cfg := testConfig(srv.URL)
	cfg.ProductSelector = "div.nonexistent"

	s := scraper.New(cfg)
	result := s.Run(context.Background())

	assert.Empty(t, result.Products)
}

func TestScraper_InvalidURL_ReturnsError(t *testing.T) {
	cfg := testConfig("http://127.0.0.1:1") // nothing listens here
	s := scraper.New(cfg)
	result := s.Run(context.Background())

	assert.NotEmpty(t, result.Errors)
}

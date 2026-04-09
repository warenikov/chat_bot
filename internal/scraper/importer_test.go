package scraper_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	repomocks "github.com/warenikov/chat_bot/internal/repository/mocks"
	"github.com/warenikov/chat_bot/internal/scraper"
	"github.com/warenikov/chat_bot/internal/service"
)

func TestImporter_Run_ImportsProducts(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, productPageHTML)
	}))
	defer srv.Close()

	productRepo := &repomocks.ProductRepository{}
	productSvc := service.NewProductService(productRepo)

	tenantID := uuid.New()

	// BulkUpsert is called by BulkImport.
	productRepo.On("BulkUpsert", mock.Anything, tenantID, mock.MatchedBy(func(ps interface{}) bool {
		return true
	})).Return(nil)

	im := scraper.NewImporter(productSvc)
	result, err := im.Run(context.Background(), tenantID, testConfig(srv.URL))

	require.NoError(t, err)
	assert.Equal(t, 2, result.Imported)
	assert.Empty(t, result.Errors)
}

func TestImporter_Run_SkipsProductsWithoutName(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Product without a name field.
		fmt.Fprint(w, `<html><body>
			<div class="product-card">
				<span class="price">100</span>
			</div>
		</body></html>`)
	}))
	defer srv.Close()

	productRepo := &repomocks.ProductRepository{}
	productSvc := service.NewProductService(productRepo)

	im := scraper.NewImporter(productSvc)

	cfg := scraper.Config{
		URL:             srv.URL,
		ProductSelector: "div.product-card",
		Pagination:      scraper.PaginationConfig{Type: "none"},
		Fields: map[string]scraper.FieldMapping{
			"price": {Selector: "span.price", Attr: "text", Transform: "price"},
		},
	}

	result, err := im.Run(context.Background(), uuid.New(), cfg)

	require.NoError(t, err)
	assert.Equal(t, 0, result.Imported)
	assert.NotEmpty(t, result.Errors) // "product has no name"
}

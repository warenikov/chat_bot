package scraper

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/gocolly/colly/v2"
	"github.com/shopspring/decimal"
)

// RawProduct holds the raw field values extracted from one product card.
type RawProduct map[string]string

// RunResult summarises what happened during a scrape run.
type RunResult struct {
	Products []RawProduct
	Errors   []string
	Pages    int
}

// Scraper crawls a website and extracts products according to a Config.
type Scraper struct {
	cfg Config
}

// New creates a Scraper from the given config.
func New(cfg Config) *Scraper {
	return &Scraper{cfg: cfg}
}

// Run executes the scrape and returns raw product data.
func (s *Scraper) Run(_ context.Context) RunResult {
	var result RunResult

	maxPages := s.cfg.Pagination.MaxPages
	if maxPages == 0 {
		maxPages = 50 // sensible default safety limit
	}

	c := colly.NewCollector(
		colly.MaxDepth(1),
		colly.Async(false),
	)

	c.OnHTML("html", func(e *colly.HTMLElement) {
		result.Pages++

		// Extract each product card.
		e.DOM.Find(s.cfg.ProductSelector).Each(func(_ int, card *goquery.Selection) {
			raw := s.extractFields(card)
			if len(raw) > 0 {
				result.Products = append(result.Products, raw)
			}
		})

		// Pagination — follow "next" link if within page limit.
		if result.Pages >= maxPages {
			return
		}
		switch s.cfg.Pagination.Type {
		case "next_button":
			if sel := s.cfg.Pagination.Selector; sel != "" {
				href, exists := e.DOM.Find(sel).Attr("href")
				if exists && href != "" {
					if err := c.Visit(e.Request.AbsoluteURL(href)); err != nil {
						result.Errors = append(result.Errors, fmt.Sprintf("visit next page: %v", err))
					}
				}
			}
		}
	})

	c.OnError(func(r *colly.Response, err error) {
		result.Errors = append(result.Errors, fmt.Sprintf("request %s: %v", r.Request.URL, err))
	})

	if err := c.Visit(s.cfg.URL); err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("visit %s: %v", s.cfg.URL, err))
	}

	c.Wait()
	return result
}

// extractFields extracts all configured fields from a single product card.
func (s *Scraper) extractFields(card *goquery.Selection) RawProduct {
	raw := make(RawProduct, len(s.cfg.Fields))
	for fieldName, mapping := range s.cfg.Fields {
		var value string
		el := card
		if mapping.Selector != "" {
			el = card.Find(mapping.Selector)
		}

		switch mapping.Attr {
		case "text", "":
			value = strings.TrimSpace(el.Text())
		default:
			value, _ = el.Attr(mapping.Attr)
			value = strings.TrimSpace(value)
		}

		if mapping.Transform == "price" {
			value = normalizePrice(value)
		}

		raw[fieldName] = value
	}
	return raw
}

var nonNumericRe = regexp.MustCompile(`[^\d.,]`)

// normalizePrice strips currency symbols and whitespace, returning a numeric string.
func normalizePrice(s string) string {
	s = nonNumericRe.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, ",", ".")
	// Remove duplicate dots and trailing dot.
	parts := strings.SplitN(s, ".", 2)
	if len(parts) == 2 {
		decimal := strings.ReplaceAll(parts[1], ".", "")
		if decimal == "" {
			s = parts[0]
		} else {
			s = parts[0] + "." + decimal
		}
	}
	// Validate that it parses.
	if _, err := decimal.NewFromString(s); err != nil {
		return ""
	}
	return s
}

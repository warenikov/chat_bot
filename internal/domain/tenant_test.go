package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/warenikov/chat_bot/internal/domain"
)

func TestDefaultTenantSettings(t *testing.T) {
	s := domain.DefaultTenantSettings()

	assert.Equal(t, 10, s.FeedbackEveryN)
	assert.Equal(t, 15, s.MaxProductsContext)
	assert.Equal(t, 20, s.MaxDialogHistory)
}

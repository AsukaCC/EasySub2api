package service

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestChatSessionIDIsolation(t *testing.T) {
	account := &Account{Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Extra: map[string]any{OpenAIChatSessionIDExtraKey: true}}
	headerFor := func(key string) string {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Set("api_key", &APIKey{ID: key})
		headers := make(http.Header)
		applyOpenAIChatSessionIDHeader(c, account, headers, []byte(`{"prompt_cache_key":"shared-session"}`))
		return headers.Get(openAIChatSessionIDHeader)
	}
	first := headerFor("key-a")
	require.NotEmpty(t, first)
	require.Equal(t, first, headerFor("key-a"))
	require.NotEqual(t, first, headerFor("key-b"))
	require.Empty(t, headerFor(""))
	account.Extra[OpenAIChatSessionIDExtraKey] = false
	require.Empty(t, headerFor("key-a"))
}

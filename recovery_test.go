package rollbar

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/rollbar/rollbar-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRecovery(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	router.Use(Recovery(false))

	router.GET("/", func(c *gin.Context) {
		baseError := errors.New("test error")
		err := &gin.Error{
			Err:  baseError,
			Type: gin.ErrorTypePublic,
		}
		_ = err.SetMeta("some data")
		_ = c.Error(err)

		panic("occurs panic")
	})

	w := performRequest(t, "GET", "/", router)
	assert.Equal(t, 500, w.Code)
}

func TestRecoverySendsCustomData(t *testing.T) {
	type item struct {
		Level  string         `json:"level"`
		Title  string         `json:"title"`
		Custom map[string]any `json:"custom"`
	}

	// Larger than needed, so that unexpected items fail the test instead of blocking the server.
	items := make(chan item, 10)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			Data item `json:"data"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Errorf("decode payload: %v", err)
		}
		items <- payload.Data
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)

	// The client is global and sends in the background: let items from other tests drain first.
	rollbar.Wait()
	token, endpoint := rollbar.Token(), rollbar.Endpoint()
	rollbar.SetToken("test-token")
	rollbar.SetEndpoint(server.URL)
	t.Cleanup(func() {
		rollbar.SetToken(token)
		rollbar.SetEndpoint(endpoint)
	})

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(Recovery(false))
	router.GET("/", func(c *gin.Context) {
		_ = c.Error(errors.New("test error")).SetMeta("some data")
		panic("occurs panic")
	})

	w := performRequest(t, http.MethodGet, "/?id=1", router)
	assert.Equal(t, http.StatusInternalServerError, w.Code)

	rollbar.Wait()
	require.Len(t, items, 2)
	got := []item{<-items, <-items}
	assert.ElementsMatch(t, []item{
		{
			Level:  rollbar.CRIT,
			Title:  "occurs panic",
			Custom: map[string]any{"endpoint": "/?id=1"},
		},
		{
			Level:  rollbar.ERR,
			Title:  "test error",
			Custom: map[string]any{"endpoint": "/?id=1", "meta": "some data"},
		},
	}, got)
}

func performRequest(
	t testing.TB,
	method, target string,
	router *gin.Engine,
) *httptest.ResponseRecorder {
	r := httptest.NewRequestWithContext(t.Context(), method, target, nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, r)
	return w
}

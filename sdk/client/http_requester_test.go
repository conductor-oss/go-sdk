package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/conductor-sdk/conductor-go/sdk/settings"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRequests_SendOneContentType(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name string
		call func(c *APIClient) (*http.Response, error)
		want string
	}{
		{"json body", func(c *APIClient) (*http.Response, error) {
			return c.Post(ctx, "/thing", map[string]string{"a": "b"}, nil)
		}, "application/json"},
		{"string body", func(c *APIClient) (*http.Response, error) {
			return c.Post(ctx, "/thing", "payload", nil)
		}, "application/json"},
		{"explicit content type", func(c *APIClient) (*http.Response, error) {
			return c.PutWithContentType(ctx, "/thing", "payload", "text/plain", nil)
		}, "text/plain"},
		{"no body", func(c *APIClient) (*http.Response, error) {
			return c.Get(ctx, "/thing", nil, nil)
		}, "application/json"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				got = r.Header.Values("Content-Type")
			}))
			defer srv.Close()

			_, err := tt.call(NewAPIClient(nil, settings.NewHttpSettings(srv.URL)))

			require.NoError(t, err)
			assert.Equal(t, []string{tt.want}, got)
		})
	}
}

func TestRequests_DefaultHeadersFillOnlyWhatIsMissing(t *testing.T) {
	var got http.Header
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header
	}))
	defer srv.Close()
	httpSettings := settings.NewHttpSettings(srv.URL)
	httpSettings.Headers["X-Custom"] = "custom"
	httpSettings.Headers["content-type"] = "text/xml"

	_, err := NewAPIClient(nil, httpSettings).Post(context.Background(), "/thing", map[string]string{"a": "b"}, nil)

	require.NoError(t, err)
	assert.Equal(t, []string{"custom"}, got.Values("X-Custom"))
	assert.Equal(t, []string{"application/json"}, got.Values("Accept"))
	assert.Equal(t, []string{"application/json"}, got.Values("Content-Type"))
}

func TestPrepareRequest_MultipartKeepsItsBoundary(t *testing.T) {
	h := NewHttpRequester(nil, settings.NewHttpSettings("http://localhost"), http.DefaultClient, nil, nil)

	req, err := h.prepareRequest(context.Background(), "/upload", http.MethodPost, nil, map[string]string{}, nil, nil, "f.txt", []byte("data"))

	require.NoError(t, err)
	got := req.Header.Values("Content-Type")
	require.Len(t, got, 1)
	assert.True(t, strings.HasPrefix(got[0], "multipart/form-data; boundary="), got[0])
}

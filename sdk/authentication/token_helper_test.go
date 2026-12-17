package authentication

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/conductor-sdk/conductor-go/sdk/settings"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetToken_SendsOneContentType(t *testing.T) {
	var contentType, accept []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		contentType = r.Header.Values("Content-Type")
		accept = r.Header.Values("Accept")
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"token":"t1"}`)
	}))
	defer srv.Close()

	token, _, err := GetToken(*settings.NewAuthenticationSettings("key", "secret"), settings.NewHttpSettings(srv.URL), srv.Client())

	require.NoError(t, err)
	assert.Equal(t, "t1", token.Token)
	assert.Equal(t, []string{"application/json; charset=utf-8"}, contentType)
	assert.Equal(t, []string{"*/*", "application/json"}, accept)
}

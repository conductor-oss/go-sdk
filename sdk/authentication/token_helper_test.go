//  Licensed under the Apache License, Version 2.0 (the "License"); you may not use this file except in compliance with
//  the License. You may obtain a copy of the License at
//
//  http://www.apache.org/licenses/LICENSE-2.0
//
//  Unless required by applicable law or agreed to in writing, software distributed under the License is distributed on
//  an "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied. See the License for the
//  specific language governing permissions and limitations under the License.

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
	assert.Equal(t, []string{"*/*"}, accept)
}

func TestGetToken_SendsConfiguredHeaders(t *testing.T) {
	var got http.Header
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"token":"t1"}`)
	}))
	defer srv.Close()
	httpSettings := settings.NewClientSettings(
		settings.WithServerURL(srv.URL),
		settings.WithHTTPHeaders(map[string]string{"X-Custom": "custom", "content-type": "text/xml"}),
	).HTTP

	_, _, err := GetToken(*settings.NewAuthenticationSettings("key", "secret"), httpSettings, srv.Client())

	require.NoError(t, err)
	assert.Equal(t, []string{"custom"}, got.Values("X-Custom"))
	assert.Equal(t, []string{"application/json; charset=utf-8"}, got.Values("Content-Type"))
}

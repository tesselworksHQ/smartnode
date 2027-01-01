package wallet

import (
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/rocket-pool/smartnode/rocketpool/api/snroute"
	"github.com/rocket-pool/smartnode/shared/types/api"
)

// A malformed or zero address must be rejected before the handler loads any
// service, instead of being turned into some other address by HexToAddress.
func TestAddressParamHandlersRejectBadAddress(t *testing.T) {
	handlers := []struct {
		name   string
		handle func(rec *httptest.ResponseRecorder, values url.Values)
	}{
		{"masquerade", func(rec *httptest.ResponseRecorder, v url.Values) {
			masqueradeHandler(postContext(rec, "/api/wallet/masquerade", v))
		}},
		{"search-and-recover", func(rec *httptest.ResponseRecorder, v url.Values) {
			searchAndRecoverHandler(postContext(rec, "/api/wallet/search-and-recover", v))
		}},
		{"test-search-and-recover", func(rec *httptest.ResponseRecorder, v url.Values) {
			testSearchAndRecoverHandler(getContext(rec, "/api/wallet/test-search-and-recover", v))
		}},
	}
	for _, h := range handlers {
		for _, tc := range []struct{ name, value string }{
			{"missing", ""},
			{"short", "0x1234"},
			{"zero", "0x0000000000000000000000000000000000000000"},
			{"not hex", "mynode.eth"},
		} {
			t.Run(h.name+"/"+tc.name, func(t *testing.T) {
				rec := httptest.NewRecorder()
				h.handle(rec, url.Values{"address": {tc.value}, "mnemonic": {"test"}})
				var resp api.APIResponse
				if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
					t.Fatalf("decode failed: %v (body %q)", err, rec.Body.String())
				}
				if resp.Status != "error" || !strings.Contains(resp.Error, "invalid address") {
					t.Fatalf("expected an invalid address error, got status=%q err=%q", resp.Status, resp.Error)
				}
			})
		}
	}
}

func getContext(rec *httptest.ResponseRecorder, path string, values url.Values) snroute.Context {
	return snroute.Context{Writer: rec, Request: httptest.NewRequest("GET", path+"?"+values.Encode(), nil)}
}

func postContext(rec *httptest.ResponseRecorder, path string, values url.Values) snroute.WriteContext {
	r := httptest.NewRequest("POST", path, strings.NewReader(values.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return snroute.WriteContext{Context: snroute.Context{Writer: rec, Request: r}}
}

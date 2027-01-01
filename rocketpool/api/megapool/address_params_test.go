package megapool

import (
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/rocket-pool/smartnode/rocketpool/api/snroute"
	"github.com/rocket-pool/smartnode/shared/types/api"
)

// A malformed or zero megapool address must be rejected before the handler
// loads any service. HexToAddress turned it into the zero address, and a
// delegateUpgrade() call to an address without code succeeds and burns gas.
func TestDelegateUpgradeHandlersRejectBadAddress(t *testing.T) {
	for _, tc := range []struct{ name, value string }{
		{"missing", ""},
		{"short", "0x1234"},
		{"zero", "0x0000000000000000000000000000000000000000"},
		{"not hex", "mynode.eth"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			values := url.Values{"address": {tc.value}}

			rec := httptest.NewRecorder()
			r := httptest.NewRequest("GET", "/api/megapool/can-delegate-upgrade?"+values.Encode(), nil)
			canDelegateUpgradeHandler(snroute.Context{Writer: rec, Request: r})
			expectInvalidAddress(t, "GET", rec)

			rec = httptest.NewRecorder()
			r = httptest.NewRequest("POST", "/api/megapool/delegate-upgrade", strings.NewReader(values.Encode()))
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			delegateUpgradeHandler(snroute.WriteContext{Context: snroute.Context{Writer: rec, Request: r}})
			expectInvalidAddress(t, "POST", rec)
		})
	}
}

// megapoolAddress is optional for verify-performance, but a malformed value must
// not fall back to the node's own megapool (HexToAddress("mynode.eth") is the
// zero address) or verify a padded address instead of the one the user meant.
func TestVerifyPerformanceHandlerRejectsBadMegapoolAddress(t *testing.T) {
	for _, tc := range []struct{ name, value string }{
		{"short", "0x1234"},
		{"zero", "0x0000000000000000000000000000000000000000"},
		{"not hex", "mynode.eth"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			values := url.Values{"targets": {"all"}, "startEpoch": {"1"}, "endEpoch": {"2"}, "megapoolAddress": {tc.value}}
			rec := httptest.NewRecorder()
			r := httptest.NewRequest("GET", "/api/megapool/verify-performance?"+values.Encode(), nil)
			verifyPerformanceHandler(snroute.Context{Writer: rec, Request: r})
			expectInvalidAddress(t, "GET", rec)
		})
	}
}

func expectInvalidAddress(t *testing.T, method string, rec *httptest.ResponseRecorder) {
	t.Helper()
	var resp api.APIResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("%s decode failed: %v (body %q)", method, err, rec.Body.String())
	}
	if resp.Status != "error" || !strings.Contains(resp.Error, "a nonzero address is required") {
		t.Fatalf("%s expected an invalid address error, got status=%q err=%q", method, resp.Status, resp.Error)
	}
}

package node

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
	for _, tc := range []struct{ name, value string }{
		{"missing", ""},
		{"short", "0x1234"},
		{"zero", "0x0000000000000000000000000000000000000000"},
		{"not hex", "mynode.eth"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			nodeValues := url.Values{"nodeAddress": {tc.value}}

			rec := httptest.NewRecorder()
			r := httptest.NewRequest("GET", "/api/node/can-claim-unclaimed-rewards?"+nodeValues.Encode(), nil)
			canClaimUnclaimedRewardsHandler(snroute.Context{Writer: rec, Request: r})
			expectInvalidParam(t, "can-claim-unclaimed-rewards", "nodeAddress", rec)

			rec = httptest.NewRecorder()
			r = httptest.NewRequest("POST", "/api/node/claim-unclaimed-rewards", strings.NewReader(nodeValues.Encode()))
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			claimUnclaimedRewardsHandler(snroute.WriteContext{Context: snroute.Context{Writer: rec, Request: r}})
			expectInvalidParam(t, "claim-unclaimed-rewards", "nodeAddress", rec)

			rec = httptest.NewRecorder()
			r = httptest.NewRequest("GET", "/api/node/reverse-resolve-ens-name?"+url.Values{"address": {tc.value}}.Encode(), nil)
			reverseResolveEnsNameHandler(snroute.Context{Writer: rec, Request: r})
			expectInvalidParam(t, "reverse-resolve-ens-name", "address", rec)
		})
	}
}

func expectInvalidParam(t *testing.T, route string, param string, rec *httptest.ResponseRecorder) {
	t.Helper()
	var resp api.APIResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("%s decode failed: %v (body %q)", route, err, rec.Body.String())
	}
	if resp.Status != "error" || !strings.Contains(resp.Error, "invalid "+param) {
		t.Fatalf("%s expected an invalid %s error, got status=%q err=%q", route, param, resp.Status, resp.Error)
	}
}

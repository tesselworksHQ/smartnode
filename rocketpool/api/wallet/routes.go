package wallet

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/ethereum/go-ethereum/common"

	"github.com/rocket-pool/smartnode/rocketpool/api/response"
	"github.com/rocket-pool/smartnode/rocketpool/api/snroute"
)

// RegisterRoutes registers the wallet module's HTTP routes onto router.
func RegisterRoutes(router *snroute.Router) {
	snroute.Read("/api/wallet/status", statusHandler).RegisterTo(router)
	snroute.Write("/api/wallet/set-password", setPasswordHandler).RegisterTo(router)
	snroute.Write("/api/wallet/init", initHandler).RegisterTo(router)

	// Reports on the recovery currently holding the lock below, so the CLI can
	// explain a rejected command rather than just failing
	snroute.Read("/api/wallet/recovery-status", recoveryStatusHandler).RegisterTo(router)
	snroute.Write("/api/wallet/recover", recoverHandler).RegisterTo(router)
	snroute.Write("/api/wallet/search-and-recover", searchAndRecoverHandler).RegisterTo(router)
	snroute.Read("/api/wallet/test-recover", testRecoverHandler).RegisterTo(router)
	snroute.Read("/api/wallet/test-search-and-recover", testSearchAndRecoverHandler).RegisterTo(router)
	snroute.Write("/api/wallet/rebuild", rebuildHandler).RegisterTo(router)
	snroute.Write("/api/wallet/export", exportHandler).RegisterTo(router)
	snroute.Write("/api/wallet/masquerade", masqueradeHandler).RegisterTo(router)
	snroute.Write("/api/wallet/end-masquerade", endMasqueradeHandler).RegisterTo(router)
	snroute.Read("/api/wallet/estimate-gas-set-ens-name", estimateGasSetEnsNameHandler).RegisterTo(router)
	snroute.Write("/api/wallet/set-ens-name", setEnsNameHandler).RegisterTo(router)
}

// Read a required, nonzero address param. common.HexToAddress never fails: it
// pads or truncates malformed hex into some other address and turns a missing
// value into the zero address.
func parseAddress(r *http.Request, name string) (common.Address, error) {
	raw := strings.TrimSpace(r.FormValue(name))
	if !common.IsHexAddress(raw) || common.HexToAddress(raw) == (common.Address{}) {
		return common.Address{}, &response.BadRequestError{Err: fmt.Errorf("invalid %s '%s': a nonzero address is required", name, raw)}
	}
	return common.HexToAddress(raw), nil
}

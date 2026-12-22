package stellar

import (
	"strings"
	"testing"

	"github.com/stellar/go-stellar-sdk/keypair"
)

// FuzzInstanceLedgerKey feeds arbitrary contract IDs through the instance
// ledger-key builder. The contract ID comes from soroforge.yaml or the HTTP
// API, so bad input must produce an error rather than a panic.
func FuzzInstanceLedgerKey(f *testing.F) {
	account := keypair.MustRandom().Address()
	contractID := "CDLZFC3SYJYDZT7K67VZ75HPJVIEUVNIXF47ZG2FB2RMQQVU2HHGCYSC"

	f.Add(contractID)
	f.Add("")
	f.Add(account)
	f.Add(contractID[:len(contractID)/2])
	f.Add(strings.ToLower(contractID))
	f.Add("C" + strings.Repeat("0", 55))
	f.Add("  " + contractID + "  ")
	f.Add(string([]byte{0xff, 0x00, 0x13, 0x37}))

	f.Fuzz(func(_ *testing.T, s string) {
		// InstanceLedgerKey returns an error for anything that is not a C...
		// contract address; the only property that must hold for every input
		// is that it does not panic.
		_, _ = InstanceLedgerKey(s)
	})
}

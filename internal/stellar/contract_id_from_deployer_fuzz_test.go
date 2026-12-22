package stellar

import (
	"strings"
	"testing"

	"github.com/stellar/go-stellar-sdk/keypair"
)

// FuzzContractIDFromDeployer feeds arbitrary deployer addresses and network
// passphrases through the contract-ID derivation. The deployer address comes
// from soroforge.yaml or the CLI and the passphrase from the network preset,
// so bad input must produce an error rather than a panic.
func FuzzContractIDFromDeployer(f *testing.F) {
	account := keypair.MustRandom().Address()
	contractID := "CDLZFC3SYJYDZT7K67VZ75HPJVIEUVNIXF47ZG2FB2RMQQVU2HHGCYSC"
	salt := [32]byte{}

	f.Add(account, "Test SDF Network ; September 2015")
	f.Add(account, "")
	f.Add("", "Test SDF Network ; September 2015")
	f.Add(account, "Public Global Stellar Network ; September 2015")
	f.Add(" "+account+" ", "Test SDF Network ; September 2015")
	f.Add(account[:len(account)/2], "Test SDF Network ; September 2015")
	f.Add(strings.ToLower(account), "Test SDF Network ; September 2015")
	f.Add(contractID, "Test SDF Network ; September 2015")
	f.Add(account, string([]byte{0xff, 0x00, 0x13, 0x37}))

	f.Fuzz(func(_ *testing.T, deployer, networkPassphrase string) {
		// ContractIDFromDeployer returns an error for anything that is not a
		// G... account address; the only property that must hold for every
		// input pair is that it does not panic.
		_, _ = ContractIDFromDeployer(networkPassphrase, deployer, salt)
	})
}

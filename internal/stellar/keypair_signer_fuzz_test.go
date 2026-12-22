package stellar

import (
	"strings"
	"testing"

	"github.com/stellar/go-stellar-sdk/keypair"
)

// FuzzNewKeypairSigner feeds arbitrary strings through the secret-seed parser.
// The seed comes from an environment variable or a keystore file, so the
// parser must reject bad input with an error rather than panic, whatever the
// string holds.
func FuzzNewKeypairSigner(f *testing.F) {
	seed := keypair.MustRandom().Seed()
	account := keypair.MustRandom().Address()

	f.Add(seed)
	f.Add("")
	f.Add(account)
	f.Add(" " + seed + " ")
	f.Add(seed[:len(seed)/2])
	f.Add(strings.ToLower(seed))
	f.Add("S" + strings.Repeat("0", 55))
	f.Add(string([]byte{0xff, 0x00, 0x13, 0x37}))

	f.Fuzz(func(_ *testing.T, s string) {
		// NewKeypairSigner returns an error for anything that is not a valid
		// S... secret seed; the only property that must hold for every input
		// is that it does not panic.
		_, _ = NewKeypairSigner(s)
	})
}

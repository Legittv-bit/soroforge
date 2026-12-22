package stellar

import (
	"strings"
	"testing"

	"github.com/stellar/go-stellar-sdk/keypair"
)

// FuzzNewCommandSigner feeds arbitrary command lines and public keys through
// the external-signer constructor. Both come from soroforge.yaml, so bad input
// must produce an error rather than a panic. The command is only split on
// whitespace here; it is never run.
func FuzzNewCommandSigner(f *testing.F) {
	account := keypair.MustRandom().Address()

	f.Add("signer-tool --key hsm", account)
	f.Add("", account)
	f.Add("   ", account)
	f.Add("signer-tool", "")
	f.Add("signer-tool", "  "+account+"  ")
	f.Add("signer-tool", account[:len(account)/2])
	f.Add("signer-tool", strings.ToLower(account))
	f.Add("signer-tool\u00a0--arg", account)
	f.Add(string([]byte{0xff, 0x00, 0x13, 0x37}), account)

	f.Fuzz(func(_ *testing.T, command, address string) {
		// NewCommandSigner returns an error for an empty command or anything
		// that is not a G... account address; the only property that must
		// hold for every input pair is that it does not panic.
		_, _ = NewCommandSigner(CommandSignerOptions{Command: command, Address: address})
	})
}

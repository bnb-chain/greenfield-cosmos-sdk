package testdata

import "github.com/cosmos/go-bip39"

// TestMnemonic uses the public BIP-39 zero-entropy vector for reproducible Ledger tests.
var TestMnemonic, _ = bip39.NewMnemonic(make([]byte, 16))

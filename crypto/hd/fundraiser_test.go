package hd_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/cometbft/cometbft/crypto"
	"github.com/cosmos/go-bip39"
	"github.com/stretchr/testify/require"

	"github.com/cosmos/cosmos-sdk/crypto/hd"
	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
)

type addrData struct {
	MasterSHA256 string
	SeedSHA256   string
	PrivSHA256   string
	Pub          string
	Addr         string
}

func TestFullFundraiserPath(t *testing.T) {
	require.Equal(t, "m/44'/118'/0'/0/0", hd.NewFundraiserParams(0, 118, 0).String())
}

func initFundraiserTestVectors(t *testing.T) []addrData {
	// NOTE: atom fundraiser address
	// var hdPath string = "m/44'/118'/0'/0/0"
	var hdToAddrTable []addrData

	b, err := os.ReadFile("testdata/test.json")
	if err != nil {
		t.Fatalf("could not read fundraiser test vector file (testdata/test.json): %s", err)
	}

	err = json.Unmarshal(b, &hdToAddrTable)
	if err != nil {
		t.Fatalf("could not decode test vectors (testdata/test.json): %s", err)
	}
	return hdToAddrTable
}

func TestFundraiserCompatibility(t *testing.T) {
	hdToAddrTable := initFundraiserTestVectors(t)

	for i, d := range hdToAddrTable {
		pubB, _ := hex.DecodeString(d.Pub)
		addrB, _ := hex.DecodeString(d.Addr)

		// Reproduce the public test vectors without storing wallet mnemonics.
		entropy := sha256.Sum256([]byte(fmt.Sprintf("fundraiser test vector %d", i)))
		mnemonic, err := bip39.NewMnemonic(entropy[:16])
		require.NoError(t, err)
		seed := bip39.NewSeed(mnemonic, "")

		master, ch := hd.ComputeMastersFromSeed(seed)
		priv, err := hd.DerivePrivateKeyForPath(master, ch, "m/44'/118'/0'/0/0")
		require.NoError(t, err)

		privKey := &secp256k1.PrivKey{Key: priv}
		pub := privKey.PubKey()

		// Compare against digests of the original test vectors without storing raw keys.
		require.Equalf(t, d.SeedSHA256, fmt.Sprintf("%x", sha256.Sum256(seed)), "seed mismatch at vector %d", i)
		require.Equalf(t, d.MasterSHA256, fmt.Sprintf("%x", sha256.Sum256(master[:])), "master mismatch at vector %d", i)
		require.Equalf(t, d.PrivSHA256, fmt.Sprintf("%x", sha256.Sum256(priv[:])), "private key mismatch at vector %d", i)
		pubBFixed := make([]byte, secp256k1.PubKeySize)
		copy(pubBFixed, pubB)
		require.Equal(t, pub, &secp256k1.PubKey{Key: pubBFixed}, fmt.Sprintf("Expected pub keys to match for %d", i))

		addr := pub.Address()
		t.Logf("ADDR  \t%X %X\n", addrB, addr)
		require.Equal(t, addr, crypto.Address(addrB), fmt.Sprintf("Expected addresses to match %d", i))

	}
}

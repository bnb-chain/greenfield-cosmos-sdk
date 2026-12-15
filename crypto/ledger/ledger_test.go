package ledger

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/cosmos/cosmos-sdk/codec/legacy"
	"github.com/cosmos/cosmos-sdk/crypto/hd"
	"github.com/cosmos/cosmos-sdk/crypto/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

func TestErrorHandling(t *testing.T) {
	// first, try to generate a key, must return an error
	// (no panic)
	path := *hd.NewParams(44, 555, 0, false, 0)
	_, err := NewPrivKeySecp256k1Unsafe(path)
	require.Error(t, err)
}

func TestPublicKeyUnsafe(t *testing.T) {
	path := *hd.NewFundraiserParams(0, sdk.CoinType, 0)
	priv, err := NewPrivKeySecp256k1Unsafe(path)
	require.NoError(t, err)
	checkDefaultPubKey(t, priv)
}

func checkDefaultPubKey(t *testing.T, priv types.LedgerPrivKey) {
	require.NotNil(t, priv)
	expectedPkStr := "PubKeySecp256k1{024F4E2AD99C34D60B9BA6283C9431A8418AF8673212961F97A77B6377FCD05B62}"
	require.Equal(t, "eb5ae98721024f4e2ad99c34d60b9ba6283c9431a8418af8673212961f97a77b6377fcd05b62",
		fmt.Sprintf("%x", cdc.Amino.MustMarshalBinaryBare(priv.PubKey())),
		"Is your device using the BIP-39 zero-entropy test vector?")
	require.Equal(t, expectedPkStr, priv.PubKey().String())
	addr := sdk.AccAddress(priv.PubKey().Address()).String()
	require.Equal(t, "0x28Ff5c6d57D8cFD492B6FB42614536eD648E01Fd",
		addr, "Is your device using the BIP-39 zero-entropy test vector?")
}

func TestPublicKeyUnsafeHDPath(t *testing.T) {
	expectedAnswers := []string{
		"PubKeySecp256k1{024F4E2AD99C34D60B9BA6283C9431A8418AF8673212961F97A77B6377FCD05B62}",
		"PubKeySecp256k1{03A9A0776157F1DEE1FE2D65628747059A8796DE9A379F3015C4DCF483F64840A6}",
		"PubKeySecp256k1{02E10ECEA7C647934ED84A4C6F5AB326C669E95266260096E4D1A39AE133396445}",
		"PubKeySecp256k1{033E6DED7EAE9FCE61EA80885C4A96AC7C90D3E9ADAF6A312DB9F89646C348EF36}",
		"PubKeySecp256k1{0235905CDF7FE6B7913195D99C09F023E4190F1FBADC0B4B2AD0377A5FE542865C}",
		"PubKeySecp256k1{034C68776CB5C124CC71FC057824A702427B16BD74874DF0204EFC73CDE0DAE347}",
		"PubKeySecp256k1{03DE7EA4ACAF4959598DC5AB38FA7F5EBFDD6CA0DF1896755103A9CCF449D78E33}",
		"PubKeySecp256k1{02AF5B79A7558D0390092A9125A7BE843D955C643EF922B71DF600C345DB36F0F5}",
		"PubKeySecp256k1{035C8C9FADDB1BB71A0083A3D4BBA04CD0C6FAAE8151376D504E506A720B1387D8}",
		"PubKeySecp256k1{03E8EBD2D86B893C6633FF800B9ADE0517206DE7D05737B13E527C027ED1E6A9D2}",
	}

	const numIters = 10

	privKeys := make([]types.LedgerPrivKey, numIters)

	// Check with device
	for i := uint32(0); i < 10; i++ {
		path := *hd.NewFundraiserParams(0, sdk.CoinType, i)
		t.Logf("Checking keys at %v\n", path)

		priv, err := NewPrivKeySecp256k1Unsafe(path)
		require.NoError(t, err)
		require.NotNil(t, priv)

		// Check other methods
		tmp := priv.(PrivKeyLedgerSecp256k1)
		require.NoError(t, tmp.ValidateKey())
		(&tmp).AssertIsPrivKeyInner()

		// in this test we are chekcking if the generated keys are correct.
		require.Equal(t, expectedAnswers[i], priv.PubKey().String(),
			"Is your device using the BIP-39 zero-entropy test vector?")

		// Store and restore
		serializedPk := priv.Bytes()
		require.NotNil(t, serializedPk)
		require.True(t, len(serializedPk) >= 50)

		privKeys[i] = priv
	}

	// Now check equality
	for i := 0; i < 10; i++ {
		for j := 0; j < 10; j++ {
			require.Equal(t, i == j, privKeys[i].Equals(privKeys[j]))
			require.Equal(t, i == j, privKeys[j].Equals(privKeys[i]))
		}
	}
}

func TestPublicKeySafe(t *testing.T) {
	path := *hd.NewFundraiserParams(0, sdk.CoinType, 0)
	priv, addr, err := NewPrivKeySecp256k1(path, "cosmos")

	require.NoError(t, err)
	require.NotNil(t, priv)
	require.Nil(t, ShowAddress(path, priv.PubKey(), sdk.GetConfig().GetBech32AccountAddrPrefix()))
	checkDefaultPubKey(t, priv)

	addr2 := sdk.AccAddress(priv.PubKey().Address()).String()
	require.Equal(t, addr, addr2)
}

func TestPublicKeyHDPath(t *testing.T) {
	expectedPubKeys := []string{
		"PubKeySecp256k1{024F4E2AD99C34D60B9BA6283C9431A8418AF8673212961F97A77B6377FCD05B62}",
		"PubKeySecp256k1{03A9A0776157F1DEE1FE2D65628747059A8796DE9A379F3015C4DCF483F64840A6}",
		"PubKeySecp256k1{02E10ECEA7C647934ED84A4C6F5AB326C669E95266260096E4D1A39AE133396445}",
		"PubKeySecp256k1{033E6DED7EAE9FCE61EA80885C4A96AC7C90D3E9ADAF6A312DB9F89646C348EF36}",
		"PubKeySecp256k1{0235905CDF7FE6B7913195D99C09F023E4190F1FBADC0B4B2AD0377A5FE542865C}",
		"PubKeySecp256k1{034C68776CB5C124CC71FC057824A702427B16BD74874DF0204EFC73CDE0DAE347}",
		"PubKeySecp256k1{03DE7EA4ACAF4959598DC5AB38FA7F5EBFDD6CA0DF1896755103A9CCF449D78E33}",
		"PubKeySecp256k1{02AF5B79A7558D0390092A9125A7BE843D955C643EF922B71DF600C345DB36F0F5}",
		"PubKeySecp256k1{035C8C9FADDB1BB71A0083A3D4BBA04CD0C6FAAE8151376D504E506A720B1387D8}",
		"PubKeySecp256k1{03E8EBD2D86B893C6633FF800B9ADE0517206DE7D05737B13E527C027ED1E6A9D2}",
	}

	expectedAddrs := []string{
		"0x28Ff5c6d57D8cFD492B6FB42614536eD648E01Fd",
		"0x90Edb6e1C8016bcEf766D0BA657F9977ee9F72b6",
		"0xb4d1e5B0F10660863142CFAE6FBAbC1A472b1D80",
		"0x17196d1ccEA90B0705faf174331C5D1C98cb0d7a",
		"0x56704E35A8aBBF3B897C8225cA08c692053b0bC9",
		"0x9e4848FD3eb49303877439DE8d5e48FAE68e68a0",
		"0x12DbFDCA0e123B478Df1730f134124E9ADc8BCF4",
		"0x190fD6f8cEa4E84A8AE1Fe350F187C36fBb5c3bf",
		"0x78a90E83289C5da96f4f36aA5710Eea31a2e4797",
		"0xb0475511B5f523826f0aa861e3e3676812a7C401",
	}

	const numIters = 10

	privKeys := make([]types.LedgerPrivKey, numIters)

	// Check with device
	for i := 0; i < len(expectedAddrs); i++ {
		path := *hd.NewFundraiserParams(0, sdk.CoinType, uint32(i))
		t.Logf("Checking keys at %s\n", path.String())

		priv, addr, err := NewPrivKeySecp256k1(path, "cosmos")
		require.NoError(t, err)
		require.NotNil(t, addr)
		require.NotNil(t, priv)

		addr2 := sdk.AccAddress(priv.PubKey().Address()).String()
		require.Equal(t, addr2, addr)
		require.Equal(t,
			expectedAddrs[i], addr,
			"Is your device using the BIP-39 zero-entropy test vector?")

		// Check other methods
		tmp := priv.(PrivKeyLedgerSecp256k1)
		require.NoError(t, tmp.ValidateKey())
		(&tmp).AssertIsPrivKeyInner()

		// in this test we are chekcking if the generated keys are correct and stored in a right path.
		require.Equal(t,
			expectedPubKeys[i], priv.PubKey().String(),
			"Is your device using the BIP-39 zero-entropy test vector?")

		// Store and restore
		serializedPk := priv.Bytes()
		require.NotNil(t, serializedPk)
		require.True(t, len(serializedPk) >= 50)

		privKeys[i] = priv
	}

	// Now check equality
	for i := 0; i < 10; i++ {
		for j := 0; j < 10; j++ {
			require.Equal(t, i == j, privKeys[i].Equals(privKeys[j]))
			require.Equal(t, i == j, privKeys[j].Equals(privKeys[i]))
		}
	}
}

func getFakeTx(accountNumber uint32) []byte {
	tmp := fmt.Sprintf(
		`{"account_number":"%d","chain_id":"1234","fee":{"amount":[{"amount":"150","denom":"atom"}],"gas":"5000"},"memo":"memo","msgs":[[""]],"sequence":"6"}`,
		accountNumber)

	return []byte(tmp)
}

func TestSignaturesHD(t *testing.T) {
	for account := uint32(0); account < 100; account += 30 {
		msg := getFakeTx(account)

		path := *hd.NewFundraiserParams(account, sdk.CoinType, account/5)
		t.Logf("Checking signature at %v    ---   PLEASE REVIEW AND ACCEPT IN THE DEVICE\n", path)

		priv, err := NewPrivKeySecp256k1Unsafe(path)
		require.NoError(t, err)

		pub := priv.PubKey()
		sig, err := priv.Sign(msg)
		require.NoError(t, err)

		valid := pub.VerifySignature(msg, sig)
		require.True(t, valid, "Is your device using the BIP-39 zero-entropy test vector?")
	}
}

func TestRealDeviceSecp256k1(t *testing.T) {
	msg := getFakeTx(50)
	path := *hd.NewFundraiserParams(0, sdk.CoinType, 0)
	priv, err := NewPrivKeySecp256k1Unsafe(path)
	require.NoError(t, err)

	pub := priv.PubKey()
	sig, err := priv.Sign(msg)
	require.NoError(t, err)

	valid := pub.VerifySignature(msg, sig)
	require.True(t, valid)

	// now, let's serialize the public key and make sure it still works
	bs := cdc.Amino.MustMarshalBinaryBare(priv.PubKey())
	pub2, err := legacy.PubKeyFromBytes(bs)
	require.Nil(t, err, "%+v", err)

	// make sure we get the same pubkey when we load from disk
	require.Equal(t, pub, pub2)

	// signing with the loaded key should match the original pubkey
	sig, err = priv.Sign(msg)
	require.NoError(t, err)
	valid = pub.VerifySignature(msg, sig)
	require.True(t, valid)

	// make sure pubkeys serialize properly as well
	bs = legacy.Cdc.MustMarshal(pub)
	bpub, err := legacy.PubKeyFromBytes(bs)
	require.NoError(t, err)
	require.Equal(t, pub, bpub)
}

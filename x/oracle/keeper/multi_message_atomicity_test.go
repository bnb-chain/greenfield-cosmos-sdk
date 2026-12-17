package keeper

import (
	"errors"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"

	storetypes "github.com/cosmos/cosmos-sdk/store/types"
	"github.com/cosmos/cosmos-sdk/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/x/oracle/types"
)

type batchTestApp struct {
	sdk.CrossChainApplication
	run func(sdk.Context, []byte) sdk.ExecuteResult
}

func (a batchTestApp) ExecuteSynPackage(ctx sdk.Context, _ *sdk.CrossChainAppContext, payload []byte) sdk.ExecuteResult {
	return a.run(ctx, payload)
}

func TestMultiMessageAtomicity(t *testing.T) {
	const (
		channel  = sdk.ChannelID(1)
		srcChain = sdk.ChainID(2)
	)
	for _, tc := range []struct {
		name        string
		children    []string
		wantKeys    []string
		wantFailAck bool
	}{
		{
			name:     "business failure does not affect successful siblings",
			children: []string{"first", "rejected", "last"},
			wantKeys: []string{"first", "last"},
		},
		{
			name:        "panic discards the entire batch",
			children:    []string{"first", "panic", "last"},
			wantFailAck: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			key := storetypes.NewKVStoreKey("oracle_test")
			base := testutil.DefaultContext(key, storetypes.NewTransientStoreKey("transient_test"))
			ctx := sdk.NewContext(base.MultiStore(), base.BlockHeader(), false,
				func(_ sdk.Context, name string) bool { return name == sdk.OracleMultiMessageAtomicity }, base.Logger())

			messages := make([][]byte, 0, len(tc.children))
			acks := make([][]byte, 0, len(tc.children))
			childFee := big.NewInt(0)
			for _, child := range tc.children {
				message, err := MessageTypeArgs.Pack(uint8(channel), []byte(child), childFee, childFee, common.Address{})
				require.NoError(t, err)
				messages = append(messages, message)
				acks = append(acks, EncodeAckMessage(uint8(channel), childFee, []byte(child+" ack")))
			}
			encoded, err := MessagesAbi.Methods["method"].Outputs.Pack(messages)
			require.NoError(t, err)
			payload := append([]byte{0}, encoded...)
			header := sdk.PackageHeader{
				PackageType:   sdk.SynCrossChainPackageType,
				Timestamp:     1,
				RelayerFee:    big.NewInt(1),
				AckRelayerFee: big.NewInt(2),
			}
			pack := &types.Package{
				ChannelId: types.MultiMessageChannelId,
				Payload:   append(sdk.EncodePackageHeader(header), payload...),
			}

			mock := types.NewMockCrossChainKeeper(gomock.NewController(t))
			mock.EXPECT().GetReceiveSequence(gomock.Any(), srcChain, pack.ChannelId).Return(uint64(0))
			app := batchTestApp{run: func(ctx sdk.Context, payload []byte) sdk.ExecuteResult {
				store := ctx.KVStore(key)
				child := string(payload)
				if child == "last" {
					require.True(t, store.Has([]byte("first")))
					require.False(t, store.Has([]byte("rejected")))
				}
				store.Set(payload, []byte("written"))
				ctx.EventManager().EmitEvent(sdk.NewEvent(child))
				result := sdk.ExecuteResult{Payload: []byte(child + " ack")}
				switch child {
				case "rejected":
					result.Err = errors.New("business rule rejected the operation")
				case "panic":
					panic("unexpected application error")
				}
				return result
			}}
			numCalls := len(tc.children)
			ackType, ackPayload := sdk.FailAckCrossChainPackageType, payload
			if tc.wantFailAck {
				numCalls = 2
			} else {
				ackType = sdk.AckCrossChainPackageType
				ackPayload, err = EncodeMultiAckMessage(acks)
				require.NoError(t, err)
			}
			mock.EXPECT().GetCrossChainApp(channel).Return(app).Times(numCalls)
			mock.EXPECT().CreateRawIBCPackageWithFee(gomock.Any(), srcChain, pack.ChannelId,
				ackType, ackPayload, header.AckRelayerFee, sdk.NilAckRelayerFee).Return(uint64(1), nil)

			k := Keeper{CrossChainKeeper: mock}
			_, claim, err := k.handlePackage(ctx, pack, uint32(srcChain), 3, header.Timestamp)
			require.NoError(t, err)
			require.Equal(t, tc.wantFailAck, claim.Crash)

			wantEvents := sdk.Events{}
			for _, child := range tc.children {
				committed := false
				for _, wanted := range tc.wantKeys {
					if child == wanted {
						committed = true
						wantEvents = append(wantEvents, sdk.NewEvent(child))
					}
				}
				require.Equal(t, committed, ctx.KVStore(key).Has([]byte(child)), child)
			}
			require.Equal(t, wantEvents, ctx.EventManager().Events())
		})
	}
}

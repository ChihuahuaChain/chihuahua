package app

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

type timeoutTx struct {
	sdk.Tx
	height uint64
	stamp  time.Time
}

func (t timeoutTx) GetTimeoutHeight() uint64       { return t.height }
func (t timeoutTx) GetTimeoutTimeStamp() time.Time { return t.stamp }

func TestRejectExpiringTx(t *testing.T) {
	now := time.Unix(1_800_000_000, 0).UTC()
	base := sdk.Context{}.WithBlockHeader(cmtproto.Header{Height: 100, Time: now})
	next := func(ctx sdk.Context, _ sdk.Tx, _ bool) (sdk.Context, error) { return ctx, nil }

	for name, tc := range map[string]struct {
		tx       timeoutTx
		checkTx  bool
		simulate bool
		fails    bool
	}{
		"no timeout":                  {tx: timeoutTx{}, checkTx: true},
		"height in the past":          {tx: timeoutTx{height: 99}, checkTx: true, fails: true},
		"height equal to committed":   {tx: timeoutTx{height: 100}, checkTx: true, fails: true},
		"height of the next block":    {tx: timeoutTx{height: 101}, checkTx: true},
		"time equal to committed":     {tx: timeoutTx{stamp: now}, checkTx: true, fails: true},
		"time after committed":        {tx: timeoutTx{stamp: now.Add(time.Second)}, checkTx: true},
		"execution is left unchanged": {tx: timeoutTx{height: 100}},
		"simulation is not affected":  {tx: timeoutTx{height: 100}, checkTx: true, simulate: true},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := NewRejectExpiringTxDecorator().AnteHandle(base.WithIsCheckTx(tc.checkTx), tc.tx, tc.simulate, next)
			if tc.fails {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

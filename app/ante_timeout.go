package app

import (
	errorsmod "cosmossdk.io/errors"

	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/cosmos/cosmos-sdk/x/auth/ante"
)

// RejectExpiringTxDecorator keeps transactions that can no longer execute out
// of the mempool. CheckTx runs at the last committed height, so a timeout equal
// to that height or block time has already passed when the next block executes.
// It matches the check in Cosmos SDK v0.55.2. Block execution is not affected.
type RejectExpiringTxDecorator struct{}

// NewRejectExpiringTxDecorator returns a RejectExpiringTxDecorator.
func NewRejectExpiringTxDecorator() RejectExpiringTxDecorator {
	return RejectExpiringTxDecorator{}
}

// AnteHandle implements sdk.AnteDecorator.
func (RejectExpiringTxDecorator) AnteHandle(ctx sdk.Context, tx sdk.Tx, simulate bool, next sdk.AnteHandler) (sdk.Context, error) {
	if !ctx.IsCheckTx() || simulate {
		return next(ctx, tx, simulate)
	}

	timeoutTx, ok := tx.(ante.TxWithTimeoutHeight)
	if !ok {
		return ctx, errorsmod.Wrap(sdkerrors.ErrTxDecode, "expected tx to implement TxWithTimeoutHeight")
	}

	if h := timeoutTx.GetTimeoutHeight(); h > 0 && uint64(ctx.BlockHeight()) >= h {
		return ctx, errorsmod.Wrapf(sdkerrors.ErrTxTimeoutHeight, "block height: %d, timeout height: %d", ctx.BlockHeight(), h)
	}

	blockTime := ctx.BlockHeader().Time
	if t := timeoutTx.GetTimeoutTimeStamp(); !t.IsZero() && t.Unix() != 0 && !t.After(blockTime) {
		return ctx, errorsmod.Wrapf(sdkerrors.ErrTxTimeout, "block time: %s, timeout timestamp: %s", blockTime, t)
	}

	return next(ctx, tx, simulate)
}

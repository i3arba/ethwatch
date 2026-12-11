package watch

import (
	"context"
	"math/big"

	"github.com/ethereum/go-ethereum/core/types"
)

// fakeSource plays a node. Each call for the latest block
// returns the next number in latest,
// and the last one repeats once the list runs out.
// A call with a number returns that block.
type fakeSource struct {
	latest []uint64
	calls  int
	err    error
}

func (fake *fakeSource) HeaderByNumber(ctx context.Context, number *big.Int) (*types.Header, error) {
	// If the scenario has an error
	if fake.err != nil {
		// return early with the provided error
		return nil, fake.err
	}

	// Poll asked for a specific block, so return a header for that block.
	// new(big.Int).Set copies the number instead of keeping Poll's box.
	if number != nil {
		return &types.Header{Number: new(big.Int).Set(number)}, nil
	}

	// Pick the next answer from the list, but never go past the last one,
	// so the last number repeats once the list runs out.
	index := min(fake.calls, len(fake.latest)-1)
	// Remember this call, so the next one gets the next number in the list.
	fake.calls++
	// Build a new header holding the number at that position in the list.
	return &types.Header{Number: new(big.Int).SetUint64(fake.latest[index])}, nil
}

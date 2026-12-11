package watch

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/core/types"
)

// This interface has the same functioning as Solidity's ones.
// The difference is that no other component/type must declare that use it
// By having the X is Y, or "I implement this"
type HeaderSource interface {
	HeaderByNumber(ctx context.Context, number *big.Int) (*types.Header, error)
}

// Poll asks source for the latest block every interval
// and sends every new header on newHeaders, in order
// until ctx is cancelled
func Poll(ctx context.Context, source HeaderSource, interval time.Duration, newHeaders chan<- *types.Header) error {
	// Creates a clock that drops the current time into ticker.C
	// every time the interval passes.
	ticker := time.NewTicker(interval)
	// Turns the clock off when Poll returns.
	defer ticker.Stop()

	// True until Poll sends its first block.
	// On the first round, the latest block is sent straight away.
	isFirstRound := true
	// The block number of the last header sent into newHeaders.
	// It tells Poll which blocks are new.
	var lastSent uint64

	// No condition, so it loops forever.
	// Only the return statements get out of it.
	for {
		// nil asks for the latest block.
		// ctx goes along so the request stops if someone says stop.
		latest, err := source.HeaderByNumber(ctx, nil)
		// If the call failed, return the node's error with our message on top.
		if err != nil {
			return fmt.Errorf("fetching latest block: %w", err)
		}

		// task 3.5 goes here
		if isFirstRound {
			// We call send with the received inputs, plus the queried latest block number
			err = send(ctx, newHeaders, latest)
			// If it fails, bubble up the wrapped error
			if err != nil {
				return fmt.Errorf("send failed: %w", err)
			}
			// If it succeeds
			// update `lastSent`
			lastSent = latest.Number.Uint64()
			// Update isFirstRount, because it's passed.
			isFirstRound = false
		}

		// While lastSent is smaller than latest
		if lastSent < latest.Number.Uint64() {
			// query a new block number
			header, err := source.HeaderByNumber(ctx, new(big.Int).SetUint64(lastSent+1))
			// If the call failed, return the node's error with our message on top.
			if err != nil {
				return fmt.Errorf("fetching block %d: %w", lastSent+1, err)
			}

			// call send passing the new header
			err = send(ctx, newHeaders, header)
			// if fails, bubble up the error
			if err != nil {
				return err
			}
			// Increase lastSent
			lastSent++
		}

		// Waits until one of the two channels has something,
		// then runs that case.
		select {
		// Someone said stop (Ctrl+C in ethwatch).
		// ctx.Err() says why, usually "context canceled".
		case <-ctx.Done():
			return ctx.Err()
		// A tick arrived. Nothing to do here, so the select ends
		// and the loop goes around to ask the node again.
		case <-ticker.C:
		}
	}

}

func send(ctx context.Context, newHeaders chan<- *types.Header, header *types.Header) error {
	// Same as above. it wais until one of the two channels has something
	// once it pops up, run that case
	select {
	// newHeaders is the pipeline that support `*types.Header` values
	// `header` is a value of `*types.Header`.
	// `header` stays "outside" of the pipeline while a receiver isn't ready to take it
	case newHeaders <- header:
		// In this scenario, we return nil. As no error occurred.
		return nil
	// This has the same functioning. If someone says stop, it stops
	case <-ctx.Done():
		// And return the reason for it to have stopped.
		return ctx.Err()
	}
}

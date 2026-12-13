package watch

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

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

func TestPoll(t *testing.T) {
	cases := []struct {
		name   string
		latest []uint64
		want   []uint64
	}{
		{"one at a time", []uint64{5, 6, 7}, []uint64{5, 6, 7}},
		{"no new block", []uint64{5, 5, 6}, []uint64{5, 6}},
		{"missed blocks", []uint64{5, 8}, []uint64{5, 6, 7, 8}},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			newHeaders := make(chan *types.Header)

			go Poll(ctx, &fakeSource{latest: testCase.latest}, time.Millisecond, newHeaders)

			for _, wantNumber := range testCase.want {
				select {
				case header := <-newHeaders:
					if header.Number.Uint64() != wantNumber {
						t.Fatalf("got block %d, want %d", header.Number, wantNumber)
					}
				case <-time.After(time.Second):
					t.Fatalf("no block %d after one second", wantNumber)
				}
			}

			select {
			case header := <-newHeaders:
				t.Fatalf("got extra block %d", header.Number)
			case <-time.After(50 * time.Millisecond):
				// empty case.
			}
		})
	}
}

func TestPollStops(t *testing.T) {
	// context.Background() is the empty context that never stops on its own.
	// WithCancel wraps it and adds a stop button, cancel, the test's Ctrl+C.
	ctx, cancel := context.WithCancel(context.Background())
	// The pipe Poll sends blocks into.
	newHeaders := make(chan *types.Header)
	// The pipe that carries Poll's return value back to the test.
	pollResults := make(chan error)

	// Run Poll in the background, and send whatever it returns into pollResults.
	go func() {
		pollResults <- Poll(ctx, &fakeSource{latest: []uint64{5}}, time.Millisecond, newHeaders)
	}()

	// Wait for the first block, so Poll is surely running before we stop it.
	<-newHeaders
	// Press stop.
	cancel()

	select {
	// Poll returned. It must say it stopped because of the cancel.
	case err := <-pollResults:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("got %v, want context.Canceled", err)
		}
	// Nothing after one second means Poll ignored the stop.
	case <-time.After(time.Second):
		t.Fatal("Poll did not stop after cancel")
	}
}

func TestPollError(t *testing.T) {

	source := &fakeSource{err: errors.New("node down")}

	ctx := context.Background()

	newHeaders := make(chan *types.Header)

	err := Poll(ctx, source, time.Millisecond, newHeaders)
	if err == nil {
		t.Fatal("expected an error, got none")
	}
	t.Log(err)
}

package watch

import (
	"math/big"
	"testing"
)

func TestTracker(t *testing.T) {
	tr := NewTracker(big.NewInt(100))

	steps := []struct {
		balance int64
		want    string
		changed bool
	}{
		{100, "", false},
		{150, "50", true},
		{150, "", false},
		{120, "-30", true},
		{0, "-120", true},
	}

	for _, step := range steps {
		change, changed := tr.Update(big.NewInt(step.balance))

		if changed != step.changed {
			t.Fatalf("expected %v, received %v", changed, step.changed)
		}

		if changed && change.String() != step.want {
			t.Errorf("expected %q change for %v input, received %q", step.want, step.balance, change.String())
		}
	}
}

func TestSignedEther(t *testing.T) {
	cases := []struct {
		wei  string
		want string
	}{
		{"0", "0"},
		{"1000000000000000000", "+1"},
		{"-1000000000000000000", "-1"},
		{"500000000000000000", "+0.5"},
		{"-1", "-0.000000000000000001"},
	}

	for _, testCase := range cases {
		t.Run(testCase.wei, func(t *testing.T) {
			// SignedEther takes a bigInt as input
			// So, we first need to convert the wei string into a bigInt
			wei, _ := new(big.Int).SetString(testCase.wei, 10)
			// Once we have it, we call the func
			got, err := SignedEther(wei)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got != testCase.want {
				t.Errorf("got %s, want %s", got, testCase.want)
			}
		})
	}
}

func FuzzTracker(f *testing.F) {
	// Set the initial inputs for the fuzzer
	f.Add(uint64(100), uint64(150))
	// Define the fuzzing structure
	f.Fuzz(func(t *testing.T, startValue uint64, futureValue uint64) {
		// Convert the uint64 fuzzed values into bigInts
		start := new(big.Int).SetUint64(startValue)
		next := new(big.Int).SetUint64(futureValue)

		// Start the Tracker wiht the `start` value.
		tracker := NewTracker(start)

		// Calls the function under test
		change, changed := tracker.Update(next)

		// First Property: if `changed == true`,
		// `startValue` must be different than `futureValue`
		if changed != (startValue != futureValue) {
			t.Fatalf("expected %v, received %v", changed, (startValue != futureValue))
		}

		if changed {
			sum := new(big.Int).Add(new(big.Int).SetUint64(startValue), change)

			if sum.Cmp(new(big.Int).SetUint64(futureValue)) != 0 {
				t.Fatalf("expected %v, received %v", futureValue, sum)
			}
		}

		if start.Cmp(new(big.Int).SetUint64(startValue)) != 0 || next.Cmp(new(big.Int).SetUint64(futureValue)) != 0 {
			t.Fatalf("initial value mutated")
		}
	})
}

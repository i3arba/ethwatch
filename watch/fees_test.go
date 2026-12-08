package watch

import (
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/core/types"
)

func TestTransferCost(t *testing.T) {
	cases := []struct {
		fee  string
		want string
	}{
		{"0", "0"},
		{"1", "21000"},
		{"1000000000", "21000000000000"},
		{"18446744073709551615", "387381625547900583915000"},
	}

	// Iterate over the struct array
	for _, tc := range cases {
		t.Run("transfer fee calculation", func(t *testing.T) {
			// Set the string fee to base 10, and convert to a new big int
			fee, _ := new(big.Int).SetString(tc.fee, 10)
			// Call TransferCost with the new big int number
			got := TransferCost(fee)
			if got.String() != tc.want {
				t.Errorf("want %q, got %q", tc.want, got.String())
			}

			if fee.String() != tc.fee {
				t.Errorf("input changed to %s", fee.String())
			}
		})
	}
}

func TestFormatHead(t *testing.T) {
	cases := []struct {
		name    string
		number  int64
		baseFee *big.Int
		want    string
	}{
		{"one gwei", 436, big.NewInt(1000000000), "block 436 | base fee 1 gwei | transfer 0.000021 ETH"},
		{"low fee", 24000000, big.NewInt(412345678), "block 24000000 | base fee 0.412345678 gwei | transfer 0.000008659259238 ETH"},
		{"no base fee", 46147, nil, "block 46147"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			header := &types.Header{Number: big.NewInt(tc.number), BaseFee: tc.baseFee}

			formattedHeader, err := FormatHead(header)
			if err != nil {
				t.Fatalf("unexpected error: %s", err)
			}

			if formattedHeader != tc.want {
				t.Errorf("want: %s, but got: %s", tc.want, formattedHeader)
			}
		})
	}
}

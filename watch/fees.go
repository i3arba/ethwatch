package watch

import (
	"fmt"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/i3arba/ethkit/units"
	"math/big"
)

// Constant to hold a fixed value and avoid magic numbers
const ethTransferGas = 21000

// TransferCost takes a big int number and calculates the transfer cost
// Using the static 21.000 gas required for eth transfers.
func TransferCost(baseFee *big.Int) *big.Int {
	// new(big.Int) give us a new big int to store the result
	// Mul is the func to multiply the baseFee input by the static gas amount
	// big.NewInt converts the number into a big int before the calculation
	return new(big.Int).Mul(baseFee, big.NewInt(ethTransferGas))
}

func FormatHead(h *types.Header) (string, error) {
	// This is required to ensure backwards compatibility
	// Given blocks before London upgrade have no base fee.
	// So, it would return nil and cause and error
	if h.BaseFee == nil {
		return fmt.Sprintf("block %s", h.Number), nil
	}

	convertedBaseFee, err := units.Convert(h.BaseFee.String(), "wei", "gwei")
	if err != nil {
		return "", err
	}

	convertedTransferCost, err := units.Convert(TransferCost(h.BaseFee).String(), "wei", "ether")
	if err != nil {
		return "", err
	}

	// Notice that %s also work for the `h.Number`, even though it is not an string.
	// The big.Int lib has a String method, which fmt calls for us.
	return fmt.Sprintf("block %s | base fee %s gwei | transfer %s ETH", h.Number, convertedBaseFee, convertedTransferCost), nil
}

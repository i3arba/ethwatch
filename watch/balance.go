package watch

import (
	"github.com/i3arba/ethkit/units"
	"math/big"
)

// Tracker stores the last balance it saw
type Tracker struct {
	last *big.Int
}

// NewTracker starts a Tracker at the given balance.
func NewTracker(start *big.Int) *Tracker {
	return &Tracker{last: start}
}

// Update records a new balance and returns how much it changed,
// and whether it changed at all.
// TODO: resume
func (t *Tracker) Update(balance *big.Int) (*big.Int, bool) {
	// Cmp compares two bigInts. In this case balance and t.last
	// It they are equal, we have 0. So, nothing to update, we return nil and false
	if balance.Cmp(t.last) == 0 {
		return nil, false
	}

	// Otherwise, we calculate the change.
	// Using Sub(tracting), we do balance - t.last
	change := new(big.Int).Sub(balance, t.last)

	// So, we update t.last with the new amount
	t.last = balance

	// return the change
	return change, true
}

func SignedEther(wei *big.Int) (string, error) {
	// First we remove the sign from the number, as it could be negative
	withoutSign := new(big.Int).Abs(wei)

	inEther, err := units.Convert(withoutSign.String(), "wei", "ether")
	if err != nil {
		return "", err
	}

	switch wei.Sign() {
	case 1:
		return "+" + inEther, nil
	case -1:
		return "-" + inEther, nil
	}

	return inEther, nil
}

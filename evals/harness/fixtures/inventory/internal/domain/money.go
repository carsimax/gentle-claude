package domain

import (
	"fmt"
	"strconv"
	"strings"
)

// Money is an amount in cents.
type Money int64

// String formats the amount with two decimals, e.g. "12.34" or "-0.05".
func (m Money) String() string {
	v := int64(m)
	sign := ""
	if v < 0 {
		sign = "-"
		v = -v
	}
	return fmt.Sprintf("%s%d.%02d", sign, v/100, v%100)
}

// ParseMoney reads "12.34", "-0.05" or "7" (whole units).
func ParseMoney(s string) (Money, error) {
	s = strings.TrimSpace(s)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	whole, frac, found := strings.Cut(s, ".")
	if !found {
		frac = "00"
	}
	if whole == "" || len(frac) != 2 {
		return 0, fmt.Errorf("%w: %q", ErrInvalidMoney, s)
	}
	w, err := strconv.ParseInt(whole, 10, 64)
	if err != nil || w < 0 {
		return 0, fmt.Errorf("%w: %q", ErrInvalidMoney, s)
	}
	f, err := strconv.ParseInt(frac, 10, 64)
	if err != nil || f < 0 {
		return 0, fmt.Errorf("%w: %q", ErrInvalidMoney, s)
	}
	v := w*100 + f
	if neg {
		v = -v
	}
	return Money(v), nil
}

// Times multiplies the amount by a quantity.
func (m Money) Times(qty int) Money { return m * Money(qty) }

// Scale multiplies the amount by bp/10000 and rounds half away from zero.
func (m Money) Scale(bp int64) Money {
	num := int64(m) * bp
	if num >= 0 {
		return Money((num + 5000) / 10000)
	}
	return Money(-((-num + 5000) / 10000))
}

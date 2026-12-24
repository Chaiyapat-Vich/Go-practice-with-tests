package discount

import "errors"

var (
	ErrInvalidTotal = errors.New("invalid total")
	ErrNegativeDiscount = errors.New("negative discount")
	ErrDiscountTooHigh = errors.New("discount too high")
)

type Discounter interface {
	Discount(total int) int
}

type Percent struct { Rate int}

func (p Percent) Discount(total int) int {
	perc := p.Rate

	final := (total * perc) / 100
	return final
}

type Fixed struct {Amount int} 

func (f Fixed) Discount(total int) int {
	return f.Amount 
}

func FinalPrice(total int, d Discounter) (int, error) {
	
	if total <= 0 {
		return  0 ,ErrInvalidTotal
	}

	if d == nil {
		return total, nil
	}

	off := d.Discount(total)

	if off < 0 {
		return 0, ErrNegativeDiscount
	}

	if off > total {
		return 0, ErrDiscountTooHigh
	}

	final := total - off

	return final, nil

}
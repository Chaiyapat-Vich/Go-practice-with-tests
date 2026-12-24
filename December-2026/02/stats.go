package stats

import (
	"errors"
)

var ErrEmpty = errors.New("slice is empty")

func Stats(score []int) (float64, int, error) {
	if len(score) == 0 {
		return 0, 0, ErrEmpty
	}

	var max int = score[0]
	var total int = 0

	for _, item := range score {
		if item > max {
			max = item
		}
		total += item
	}

	var avg float64 = float64(total) / float64(len(score))

	return avg, max, nil
}
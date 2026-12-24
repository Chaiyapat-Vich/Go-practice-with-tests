package grade

import (
	"errors"
)

var ErrInvalidScore = errors.New("invalid score")

func GradeVer01(score int) (string, error) {
	if score > 100 || score < 0 {
		return "", ErrInvalidScore
	}

	if score >= 80 {
		return "A", nil
	} else if score >= 70 {
		return "B", nil
	} else if score >= 60 {
		return "C", nil
	} else if score >= 50 {
		return "D", nil
	} else {
		return "F", nil
	}

}

func GradeVer02(score int) (string, error) {
	if score > 100 || score < 0 {
		return "", ErrInvalidScore
	}

	switch {
	case score >= 80:
		return "A", nil
	case score >= 70:
		return "B", nil
	case score >= 60:
		return "C", nil
	case score >= 50:
		return "D", nil
	default:
		return "F", nil
	}
}

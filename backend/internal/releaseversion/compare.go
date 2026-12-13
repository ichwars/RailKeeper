package releaseversion

import (
	"regexp"
	"strings"
)

var (
	releasePattern = regexp.MustCompile("^[0-9]+([.][0-9]+){2,3}(-[0-9A-Za-z-]+([.][0-9A-Za-z-]+)*)?$")
	digits         = regexp.MustCompile("[0-9]+")
)

func Valid(version string) bool {
	return releasePattern.MatchString(version)
}

// Compare orders release tags, including historical four-component RailKeeper versions.
func Compare(left, right string) int {
	leftCore, leftPrerelease := parts(left)
	rightCore, rightPrerelease := parts(right)
	leftNumbers, rightNumbers := digits.FindAllString(leftCore, -1), digits.FindAllString(rightCore, -1)
	if len(leftNumbers) == 0 || len(rightNumbers) == 0 {
		return strings.Compare(strings.TrimSpace(left), strings.TrimSpace(right))
	}
	for i := 0; i < max(len(leftNumbers), len(rightNumbers)); i++ {
		leftNumber, rightNumber := "0", "0"
		if i < len(leftNumbers) {
			leftNumber = leftNumbers[i]
		}
		if i < len(rightNumbers) {
			rightNumber = rightNumbers[i]
		}
		if order := compareNumber(leftNumber, rightNumber); order != 0 {
			return order
		}
	}
	switch {
	case leftPrerelease == rightPrerelease:
		return 0
	case leftPrerelease == "":
		return 1
	case rightPrerelease == "":
		return -1
	}
	leftIDs, rightIDs := strings.Split(leftPrerelease, "."), strings.Split(rightPrerelease, ".")
	for i := range min(len(leftIDs), len(rightIDs)) {
		leftID, rightID := leftIDs[i], rightIDs[i]
		leftNumeric := digits.FindString(leftID) == leftID
		rightNumeric := digits.FindString(rightID) == rightID
		switch {
		case leftNumeric && rightNumeric:
			if order := compareNumber(leftID, rightID); order != 0 {
				return order
			}
		case leftNumeric:
			return -1
		case rightNumeric:
			return 1
		default:
			if order := strings.Compare(leftID, rightID); order != 0 {
				return order
			}
		}
	}
	return len(leftIDs) - len(rightIDs)
}

func parts(value string) (string, string) {
	value, _, _ = strings.Cut(strings.TrimPrefix(strings.TrimSpace(value), "v"), "+")
	core, prerelease, _ := strings.Cut(value, "-")
	return core, prerelease
}

func compareNumber(left, right string) int {
	left, right = strings.TrimLeft(left, "0"), strings.TrimLeft(right, "0")
	if len(left) != len(right) {
		return len(left) - len(right)
	}
	return strings.Compare(left, right)
}

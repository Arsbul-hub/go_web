package validators

import (
	"app/data"
	"strings"
	"unicode/utf8"
)

func CheckEmptyTitle(title string) bool {
	return strings.TrimSpace(title) == ""
}

func CheckLongTitle(title string) bool {
	return utf8.RuneCountInString(title) > data.MAX_BULLETIN_TITLE
}

func CheckEmptyDescription(description string) bool {
	return strings.TrimSpace(description) == ""
}

func CheckLongDescription(description string) bool {
	return utf8.RuneCountInString(description) > data.MAX_BULLETIN_DESCRIPTION
}

func CheckInvalidPrice(price float32) bool {
	return price < 0
}

func CheckInvalidCount(count int) bool {
	return count < 0
}

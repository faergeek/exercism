package parsinglogfiles

import (
	"fmt"
	"regexp"
)

var prefix = regexp.MustCompile(`^\[(TRC|DBG|INF|WRN|ERR|FTL)\]`)

func IsValidLine(text string) bool {
	return prefix.MatchString(text)
}

var separator = regexp.MustCompile(`<[~*=-]*>`)

func SplitLogLine(text string) []string {
	return separator.Split(text, -1)
}

var password = regexp.MustCompile(`".*(?i:password).*"`)

func CountQuotedPasswords(lines []string) int {
	count := 0
	for _, line := range lines {
		if password.MatchString(line) {
			count++
		}
	}

	return count
}

var endOfLine = regexp.MustCompile(`end-of-line\d+`)

func RemoveEndOfLineText(text string) string {
	return endOfLine.ReplaceAllString(text, "")
}

var username = regexp.MustCompile(`User +(\S*)\s`)

func TagWithUserName(lines []string) []string {
	for i, line := range lines {
		if sub := username.FindStringSubmatch(line); sub != nil {
			lines[i] = fmt.Sprintf("[USR] %s %s", sub[1], line)
		}
	}

	return lines
}

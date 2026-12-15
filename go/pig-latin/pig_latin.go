package piglatin

import (
	"regexp"
	"strings"
)

type Rule struct {
	re   *regexp.Regexp
	repl string
}

var rules = []*Rule{
	{
		regexp.MustCompile(`^(?:[aeiou]|xr|yt)\w*$`),
		"${0}ay",
	},

	{
		regexp.MustCompile(`^([^aeiou]*qu)(\w*)$`),
		"${2}${1}ay",
	},

	{
		regexp.MustCompile(`^([^aeiou]+)([aeiou]\w*)$`),
		"${2}${1}ay",
	},

	{
		regexp.MustCompile(`^([^aeiou]+)(y\w*)$`),
		"${2}${1}ay",
	},
}

func Sentence(sentence string) string {
	words := strings.Split(sentence, " ")
	for i, word := range words {
		for _, rule := range rules {
			if rule.re.MatchString(word) {
				words[i] = rule.re.ReplaceAllString(word, rule.repl)
				break
			}
		}
	}

	return strings.Join(words, " ")
}

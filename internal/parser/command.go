package parser

import (
	"regexp"
	"strings"
)

var re = regexp.MustCompile(`"([^"]*)"|\S+`)

func Parse(line string) []string {
	matches := re.FindAllString(line, -1)

	var result []string
	for _, m := range matches {
		result = append(result, strings.Trim(m, `"`))
	}

	return result
}

package jev

import "strconv"

const inputLevels = 3

type inputLadder struct {
	full  int
	short int
	line  int
}

func (l inputLadder) levels() []int {
	return []int{l.full, l.short, l.line}
}

func parseInputLadder(text string) (inputLadder, bool) {
	fields, ok := parseList(text, nonEmpty)
	if !ok || len(fields) != inputLevels {
		return inputLadder{}, false
	}
	var runes []int
	for _, field := range fields {
		value, err := strconv.Atoi(field)
		if err != nil || value < 1 || (len(runes) > 0 && value > runes[len(runes)-1]) {
			return inputLadder{}, false
		}
		runes = append(runes, value)
	}
	return inputLadder{full: runes[0], short: runes[1], line: runes[2]}, true
}

package jev

import (
	"strconv"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

const settingMinReduction = "min_reduction"

type reductionTarget struct {
	minimum float64
	onShort onShort
	unit    reductionUnit
	dryRun  bool
}

func declareMinReduction(into *declarations, target *reductionTarget) {
	declare(into, setting{key: settingMinReduction, fallback: "0.25"}, &target.minimum, parseRatio)
}

func declareReductionHandling(into *declarations, target *reductionTarget) {
	declare(into, setting{key: "on_short", fallback: keepName}, &target.onShort, parseOnShort)
	declare(into, setting{key: "reduction_unit", fallback: unitNameCharacters}, &target.unit, parseReductionUnit)
	declareFlag(into, setting{key: "dry_run", fallback: switchedOff}, &target.dryRun)
}

func (t reductionTarget) checkWithin(limits budget) error {
	if t.minimum > limits.maxRemovedShare {
		return &settingError{key: settingMinReduction, value: strconv.FormatFloat(t.minimum, 'f', -1, 64)}
	}
	return nil
}

func (t reductionTarget) revertsShort() bool { return t.onShort == onShortRevert }

type onShort uint8

const (
	onShortKeep onShort = iota + 1
	onShortDone
	onShortRevert
)

func parseOnShort(text string) (onShort, bool) {
	switch text {
	case keepName:
		return onShortKeep, true
	case "done":
		return onShortDone, true
	case "revert":
		return onShortRevert, true
	}
	return 0, false
}

const unitNameCharacters = "characters"

type reductionUnit uint8

const (
	unitCharacters reductionUnit = iota + 1
	unitEstimated
)

func parseReductionUnit(text string) (reductionUnit, bool) {
	switch text {
	case unitNameCharacters:
		return unitCharacters, true
	case "tokens":
		return unitEstimated, true
	}
	return 0, false
}

func (u reductionUnit) size(text string) int {
	if u == unitEstimated {
		return estimateTokens(text)
	}
	return runeCount(text)
}

func (u reductionUnit) historySize(history contracts.History) int {
	total := 0
	for index := range history.Messages {
		total += u.size(history.Messages[index].Text)
		for _, call := range history.Messages[index].Calls {
			total += u.size(call.Input) + u.size(call.Result)
		}
	}
	return total
}

func (r removal) in(unit reductionUnit) int {
	if unit == unitEstimated {
		return r.tokens
	}
	return r.runes
}

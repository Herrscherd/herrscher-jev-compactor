package jev

import (
	"os"
	"strconv"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/backend"
)

const settingReplayDir = "replay_dir"

type options struct {
	access         jevAccess
	keep           keepThresholds
	preserve       preservation
	cut            truncation
	reduction      reductionTarget
	limits         requestLimits
	triggerPercent int
	policy         callPolicy
	budget         budget
	state          stateShape
	goal           goalSpec
	retry          retryPolicy
	spend          spendCaps
	records        records
}

func declareOptions(opts *options) declarations {
	var all declarations
	declareAccess(&all, &opts.access)
	declareKeepThresholds(&all, &opts.keep)
	declarePreservedCount(&all, &opts.preserve)
	declareTruncation(&all, &opts.cut)
	declareMinReduction(&all, &opts.reduction)
	declareRequestLimits(&all, &opts.limits)
	declare(&all, setting{key: "trigger_percent", fallback: noLimit}, &opts.triggerPercent, parseTriggerPercent)
	declareReductionHandling(&all, &opts.reduction)
	declareCallPolicy(&all, &opts.policy)
	declareBudget(&all, &opts.budget)
	declareStateShape(&all, &opts.state)
	declareGoal(&all, &opts.goal)
	declarePreservedParts(&all, &opts.preserve)
	declareRetryPolicy(&all, &opts.retry)
	declareSpendCaps(&all, &opts.spend)
	declareRecords(&all, &opts.records)
	return all
}

func parseTriggerPercent(text string) (int, bool) {
	parsed, err := strconv.Atoi(text)
	return parsed, err == nil && backend.ValidateStageTriggerPercent(parsed) == nil
}

func settings(texts *messages) []contracts.Setting {
	return describeSettings(declareOptions(&options{}), texts)
}

func parseOptions(cfg contracts.PluginConfig) (options, error) {
	if cfg.Get(settingAPIKey) == "" {
		return options{}, &missingKeyError{}
	}
	return readOptions(cfg)
}

func readOptions(cfg contracts.PluginConfig) (options, error) {
	var opts options
	if err := readSettings(declareOptions(&opts), cfg); err != nil {
		return options{}, err
	}
	if err := opts.check(); err != nil {
		return options{}, err
	}
	return opts, nil
}

func (o options) check() error {
	if err := o.goal.check(); err != nil {
		return err
	}
	if err := o.limits.check(); err != nil {
		return err
	}
	return o.reduction.checkWithin(o.budget)
}

type records struct {
	decisionLog string
	replayDir   string
}

func declareRecords(into *declarations, target *records) {
	declare(into, setting{key: "decision_log"}, &target.decisionLog, parseText)
	declare(into, setting{key: settingReplayDir}, &target.replayDir, parseReplayDir)
}

func parseReplayDir(text string) (string, bool) {
	info, err := os.Stat(text)
	return text, err != nil || info.IsDir()
}

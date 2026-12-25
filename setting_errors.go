package jev

import (
	"errors"
	"fmt"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

// ErrInvalidSetting is returned when a setting of the stage holds a value it
// does not accept. Match it with errors.Is.
var ErrInvalidSetting = errors.New("invalid jev setting")

// ErrMissingAPIKey is returned when the stage is built without a TypeSafe API
// key. Match it with errors.Is.
var ErrMissingAPIKey = errors.New("jev needs a TypeSafe API key")

var (
	_ contracts.NoticeError = (*settingError)(nil)
	_ contracts.NoticeError = (*incoherentError)(nil)
	_ contracts.NoticeError = (*missingKeyError)(nil)
)

type settingError struct {
	key   string
	value string
}

func (e *settingError) Error() string {
	return fmt.Sprintf("%s: %s=%q", ErrInvalidSetting, e.key, e.value)
}

func (e *settingError) Unwrap() error { return ErrInvalidSetting }

func (e *settingError) Notice() contracts.Notice { return invalidNotice(e.key, e.value) }

type incoherentError struct {
	message string
	setting string
	value   string
}

func (e *incoherentError) Error() string {
	return fmt.Sprintf("%s: %s", ErrInvalidSetting, e.message)
}

func (e *incoherentError) Unwrap() error { return ErrInvalidSetting }

func (e *incoherentError) Notice() contracts.Notice { return invalidNotice(e.setting, e.value) }

func invalidNotice(setting, value string) contracts.Notice {
	return contracts.Notice{
		Code: contracts.CodeSettingInvalid,
		Args: []contracts.Arg{contracts.Text("Setting", setting), contracts.Text("Value", value)},
	}
}

type missingKeyError struct{}

func (*missingKeyError) Error() string {
	return fmt.Sprintf("%s: set %s", ErrMissingAPIKey, typesafeEnv)
}

func (*missingKeyError) Unwrap() error { return ErrMissingAPIKey }

func (*missingKeyError) Notice() contracts.Notice {
	return contracts.Notice{
		Code: contracts.CodeSettingMissing,
		Args: []contracts.Arg{contracts.Text("Settings", settingAPIKey+" ("+typesafeEnv+")")},
	}
}

package wos

import (
	"errors"
)

var (
	InvalidCfgError = errors.New("invalid config")
	InvalidKey      = errors.New("invalid key")
	InvalidProvider = errors.New("invalid provider")
)

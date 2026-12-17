package matching

import "errors"

var (
	ErrMarketOrderNotSupported = errors.New("market order not supported")
	ErrEngineStopped           = errors.New("matching engine stopped")
)

package settings

import "errors"

var (
	ErrFetchSettingsFailed   = errors.New("failed to fetch existing settings")
	ErrInvalidProxyErrorPage = errors.New("invalid proxy error page")
)

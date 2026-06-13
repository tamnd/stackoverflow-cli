package cli

import (
	"errors"

	"github.com/tamnd/stackoverflow-cli/stackoverflow"
)

func isNotFound(err error) bool {
	return errors.Is(err, stackoverflow.ErrNotFound)
}

func isQuotaExceeded(err error) bool {
	return errors.Is(err, stackoverflow.ErrQuotaExceeded)
}

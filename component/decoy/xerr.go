package decoy

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/metacubex/mihomo/log"
)

func joinArgs(args []any) string {
	var b strings.Builder
	for _, a := range args {
		fmt.Fprint(&b, a)
	}
	return b.String()
}

// newError concatenates args; a trailing error stays reachable through errors.Is.
func newError(args ...any) error {
	if len(args) > 0 {
		if err, ok := args[len(args)-1].(error); ok {
			return fmt.Errorf("%s%w", joinArgs(args[:len(args)-1]), err)
		}
	}
	return errors.New(joinArgs(args))
}

func logDebug(_ context.Context, args ...any)   { log.Debugln("%s", joinArgs(args)) }
func logInfo(_ context.Context, args ...any)    { log.Infoln("%s", joinArgs(args)) }
func logWarning(_ context.Context, args ...any) { log.Warnln("%s", joinArgs(args)) }

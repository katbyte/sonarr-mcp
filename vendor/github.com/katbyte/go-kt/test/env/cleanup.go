package env

import (
	"context"
	"testing"
)

// CleanupContext is the context for a call made in a test's clean-up. The test's own, t.Context(), is over before a clean-up runs, so a delete
// sent with it never leaves and the next run trips over what was left behind. This one holds what the test's holds and is never over.
func CleanupContext(t *testing.T) context.Context {
	t.Helper()

	return context.WithoutCancel(t.Context())
}

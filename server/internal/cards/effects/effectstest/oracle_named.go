package effectstest

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// OracleNamed is the oracle id of the catalog card printed as `name`.
func OracleNamed(t *testing.T, name string) string {
	t.Helper()
	for s := range effects.Each() {
		if s.Name == name {
			return s.OracleID
		}
	}
	t.Fatalf("no card %q in the catalog", name)
	return ""
}

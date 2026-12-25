package testsp

import (
	"strconv"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// #8001: an "Adapt N" row whose label goes on after the keyword (a cost
// clause) is not read by the bot's label pattern, so it declares
// Purpose.Adapt N; a row whose label ends at the keyword need not.
func TestAdaptRowsWithACostClauseDeclareAdapt(t *testing.T) {
	seen := 0
	for _, spec := range effects.All() {
		for _, a := range spec.Activated {
			i := strings.Index(a.Label, ": Adapt ")
			if i < 0 {
				continue
			}
			rest := a.Label[i+len(": Adapt "):]
			j := 0
			for j < len(rest) && rest[j] >= '0' && rest[j] <= '9' {
				j++
			}
			n, err := strconv.Atoi(rest[:j])
			if err != nil {
				continue
			}
			if tail := strings.TrimPrefix(rest[j:], "."); tail == "" {
				continue
			}
			seen++
			if a.Purpose.Adapt != n {
				t.Errorf("%s: %q declares Adapt %d, want %d", spec.Name, a.Label, a.Purpose.Adapt, n)
			}
		}
	}
	if seen < 2 {
		t.Errorf("found %d adapt rows with a clause after the keyword, want Pteramander's and Etherium Pteramander's", seen)
	}
}

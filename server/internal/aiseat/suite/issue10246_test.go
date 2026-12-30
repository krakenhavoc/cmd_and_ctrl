package suite

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestOwnPaymentKeepsRemovalManaPosition10246 pins #10246's window: in its
// own end step, at 9 life facing nine Vampires, the bot declines Killer
// Service's {2} for a 4/4 Rhino, because paying leaves the {2}{G} it held
// for Beast Within through both main phases. With Config.TaxKeepsRemoval
// off it pays, as the logged game did.
func TestOwnPaymentKeepsRemovalManaPosition10246(t *testing.T) {
	check7652(t, issue7652Position(t, "judged-2988ac82-1707-s1"),
		func(c *heuristic.Config) { c.TaxKeepsRemoval = false })
}

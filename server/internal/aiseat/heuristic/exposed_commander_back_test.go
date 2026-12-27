package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// exposed_commander_back_test.go pins Config.ExposedCommanderComesBack
// (#8691, exposed_loyalty.go): the bot's own commander walker is charged
// for its exposure at what losing it costs, 2 × CommanderTax, because it
// comes back from the command zone.

func commanderBack(burn bool) *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.ExposedCommanderComesBack = true
	cfg.ExposedLoyaltyBestLine, cfg.SignatureBurnReach = burn, burn
	return heuristic.NewWithConfig(cfg)
}

// Garruk on 3 beside a castable Bolt: with the #8691 burn readings on, the
// −1 is charged half of 2 × CommanderTax (1.00), not half his 5.0.
func TestAnExposedCommanderWalkerIsChargedItsComeback(t *testing.T) {
	bolt := signatureBolt(1, "")
	in := garrukWindow(t, &bolt)
	full := rankValue(t, burnOff(), in, oathGarrukMinus) - rankValue(t, burnOn(), in, oathGarrukMinus)
	back := rankValue(t, burnOff(), in, oathGarrukMinus) - rankValue(t, commanderBack(true), in, oathGarrukMinus)
	if !(full > 2) {
		t.Fatalf("the charge at full worth is %.2f, want over 2 (half of Garruk's 5.0)", full)
	}
	if !nearly(back, 1.0) {
		t.Errorf("the charge at the comeback is %.2f, want 1.00 (0.5 × 2 × CommanderTax)", back)
	}
}

// A walker that isn't a commander is charged its whole worth, as before.
func TestANonCommanderWalkerKeepsItsWholeCharge(t *testing.T) {
	in := exposedWindow(t, 4, cardID(30), creature(cardID(20), 1, "Bear", 2, 2))
	if on, off := rankValue(t, commanderBack(false), in, exposedMinus), rankValue(t, heuristic.New(), in, exposedMinus); !nearly(on, off) {
		t.Errorf("a non-commander walker's −3 is %.2f, want %.2f as with the switch off", on, off)
	}
}

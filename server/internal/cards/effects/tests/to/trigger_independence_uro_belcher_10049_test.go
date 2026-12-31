package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_uro_belcher_10049_test.go — #10049's Plague Belcher
// row (trig154 audit, 154004 T6): beside Uro's own pair, "whenever another
// Zombie you control dies" asked "watches permanents leaving the
// battlefield", though the only creature the batch can take off the
// battlefield is Uro, an Elder Giant. The row now declares its Zombie
// (LeaveWatch.Subtype), so the pair doesn't ask; with a Zombie leaving it
// still does (TestNecromancysZombieBesidePlagueBelcherStillAsks).

func t10049Belcher(g *game.Game, me *game.Player) {
	effectstest.PushCatalogPermanent(g, me.ID, "Plague Belcher", "Creature — Zombie Beast", effectstest.OracleByName("Plague Belcher"), false)
}

func TestUrosPairBesidePlagueBelcherDoesNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	hand := []t8572Land{{"Forest", "Basic Land — Forest"}}
	a, b := uroOrdersAgree(t, "Forest", hand, nil, t10049Belcher)
	if a != b {
		t.Fatalf("the order shows:\n%s\n%s", a, b)
	}
	asked, got := t8572Uro(t, game.TriggerOrderWhenItMatters, false, "Forest", hand, nil, t10049Belcher)
	if asked != 0 {
		t.Errorf("Uro's pair beside Plague Belcher asked %d times", asked)
	}
	if got != a {
		t.Errorf("the unasked game differs:\n%s\n%s", got, a)
	}
}

func TestPlagueBelcherDeclaresItsZombie(t *testing.T) {
	rows := game.CatalogTriggers(effectstest.OracleByName("Plague Belcher"))
	if len(rows) < 2 || rows[1].LeaveWatch.Subtype != "Zombie" || !rows[1].LeaveWatch.Creature {
		t.Fatalf("Plague Belcher's dies row declares %+v", rows)
	}
}

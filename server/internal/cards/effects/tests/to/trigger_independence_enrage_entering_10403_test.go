package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_enrage_entering_10403_test.go — #10403, trig199's
// audit replayed by trig204 (seeds 199204 T10 and 199205 T13): a Pirate
// entering under Gemcutter Buccaneer and Marauding Raptor asked "Ranging
// Raptors watches damage", and with the Raptors gone "Hornet Nest watches
// damage". The Raptor's 2 damage goes to the creature that entered, a new
// object (CR 400.7) that is neither of them, so neither enrage row can
// trigger, in either order.

const (
	t10403RangingOracle = "2a86b70b-34ca-45df-8aa1-c3fb2da72dc3"
	t10403HornetOracle  = "123d2b6e-114e-4767-860d-50790382ca4a"
)

func t10403Board(watchers func(g *game.Game, me *game.Player)) t10126Board {
	return t10126Board{
		setup: func(_ *testing.T, g *game.Game, me, _ *game.Player) {
			effectstest.PushCatalogPermanent(g, me.ID, "Amulet of Vigor", "Artifact", t10321AmuletOracle, false)
			effectstest.B12Push(g, me.ID, "Gemcutter Buccaneer", "Creature — Orc Pirate Artificer", t10321GemcutterOracle, 1, 3)
			effectstest.B12Push(g, me.ID, "Marauding Raptor", "Creature — Dinosaur", t10321RaptorOracle, 2, 3)
			watchers(g, me)
		},
		act: func(t *testing.T, g *game.Game, me, _ *game.Player) {
			effectstest.DcEnter(t, g, me.ID, "Deckhand", "Creature — Human Pirate", 3, 3)
		},
	}
}

func TestMaraudingRaptorDamageToTheEntrantBesideEnrageRowsDoesNotAsk(t *testing.T) {
	ranging := func(g *game.Game, me *game.Player) {
		effectstest.B12Push(g, me.ID, "Ranging Raptors", "Creature — Dinosaur", t10403RangingOracle, 2, 3)
	}
	hornet := func(g *game.Game, me *game.Player) {
		effectstest.B12Push(g, me.ID, "Hornet Nest", "Creature — Insect", t10403HornetOracle, 0, 2)
	}
	for name, w := range map[string]func(g *game.Game, me *game.Player){
		"Ranging Raptors":              ranging,
		"Hornet Nest":                  hornet,
		"Ranging Raptors and the Nest": func(g *game.Game, me *game.Player) { ranging(g, me); hornet(g, me) },
	} {
		t.Run(name, func(t *testing.T) {
			b := t10403Board(w)
			k8089Same(t, func(mode string) (bool, string) { return t10126Play(t, b, mode) })
		})
	}
}

// Ranging Raptors' row declares it sees only damage dealt to itself, as
// every Cmdr2B08EnrageTrigger row does.
func TestRangingRaptorsDeclaresItSeesOnlyDamageToItself(t *testing.T) {
	found := false
	for _, r := range game.CatalogTriggers(t10403RangingOracle) {
		found = found || r.DamageWatch.DealtToSelfOnly
	}
	if !found {
		t.Error("Ranging Raptors: no row declares DamageWatch.DealtToSelfOnly")
	}
}

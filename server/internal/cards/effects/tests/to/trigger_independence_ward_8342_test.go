package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_ward_8342_test.go — #8342, ADR 0018's fifty-ninth
// amendment: ward {N} is described by its declared tax. It writes the
// spell or ability that targeted its permanent and spends the mana of the
// player who controls it, so ward beside a trigger that touches neither
// doesn't ask. Two wards on one spell still do.

// boltTheGiant puts Rimeshield Frost Giant (ward {3}) under the next seat,
// with whatever setup adds, and has the active player Lightning Bolt it.
// It returns the warded player and the order prompt they get, if any.
func boltTheGiant(t *testing.T, setup func(g *game.Game, warded *game.Player)) (*game.Player, *game.PendingChoice) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	warded := effectstest.OpponentOf(g)
	giant := effectstest.PushCatalogPermanent(g, warded.ID, "Rimeshield Frost Giant", "Snow Creature — Giant Warrior", effectstest.RimeshieldFrostGiantOracle, false)
	setup(g, warded)
	effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle,
		[]game.TargetRef{{Kind: game.TargetCard, ID: giant}})
	return warded, effectstest.TriggerOrderPromptFor(g, warded.ID)
}

// Ward beside a gain of the warded player's: the gain touches neither the
// Bolt nor its controller's mana, so every order is the same game.
func TestWardBesideAGainDoesNotAsk(t *testing.T) {
	_, ch := boltTheGiant(t, func(g *game.Game, warded *game.Player) {
		effectstest.PushCatalogPermanent(g, warded.ID, "Independence Targeted Probe", "Enchantment", effectstest.IndependenceTargetedProbe, false)
	})
	if ch != nil {
		t.Fatalf("ward beside a gain asked: %q", ch.TriggerOrderWhy)
	}
}

// The done-when's other two cases, a draw and a token (#8342, trig77):
// neither touches the Bolt or its controller's mana, and neither is a
// "may", so every order is the same game.
func TestWardBesideADrawOrATokenDoesNotAsk(t *testing.T) {
	for _, probe := range []struct{ name, oracle string }{
		{"Independence Targeted Draw Probe", effectstest.IndependenceTargetedDrawProbe},
		{"Independence Targeted Token Probe", effectstest.IndependenceTargetedTokenProbe},
	} {
		t.Run(probe.name, func(t *testing.T) {
			warded, ch := boltTheGiant(t, func(g *game.Game, warded *game.Player) {
				effectstest.PushCatalogPermanent(g, warded.ID, probe.name, "Enchantment", probe.oracle, false)
			})
			if ch != nil {
				t.Fatalf("ward beside %s asked %s: %q", probe.name, warded.Name, ch.TriggerOrderWhy)
			}
		})
	}
}

// Two wards on one Bolt beside the gain: both write the Bolt and spend its
// controller's mana, so the footprint check asks. (A batch of the two
// wards alone is #7755's tax batch, whose order decides nothing: one
// player pays both from one pool.)
func TestTwoWardsOnOneSpellBesideAGainAsk(t *testing.T) {
	_, ch := boltTheGiant(t, func(g *game.Game, warded *game.Player) {
		effectstest.PushCatalogPermanent(g, warded.ID, "Independence Ward Probe", "Enchantment", effectstest.IndependenceWardProbe, false)
		effectstest.PushCatalogPermanent(g, warded.ID, "Independence Targeted Probe", "Enchantment", effectstest.IndependenceTargetedProbe, false)
	})
	if ch == nil {
		t.Fatal("two wards on one spell didn't ask")
	}
	t.Logf("%q", ch.TriggerOrderWhy)
}

// The issue's board: Shapers' Sanctuary's "you may draw a card" beside the
// ward still asks. The Sanctuary's row is described (a Do of DrawCards),
// but its "may draw" beside the ward, whose payer decides as it resolves,
// is what #7821 still asks about: in one order the warded player knows
// whether the Bolt was paid for before choosing, in the other the Bolt's
// controller sees the draw before paying. The sentence says so (trig77)
// rather than calling the row undescribed.
func TestWardBesideShapersSanctuaryStillAsks(t *testing.T) {
	_, ch := boltTheGiant(t, func(g *game.Game, warded *game.Player) {
		effectstest.PushCatalogPermanent(g, warded.ID, "Shapers' Sanctuary", "Enchantment", effectstest.OracleByName("Shapers' Sanctuary"), false)
	})
	if ch == nil {
		t.Fatal("ward beside Shapers' Sanctuary didn't ask")
	}
	const want = "Shapers' Sanctuary's \"you may\" is decided as it resolves, and another of these triggers could change what you know by then."
	if ch.TriggerOrderWhy != want {
		t.Fatalf("why = %q, want %q", ch.TriggerOrderWhy, want)
	}
}

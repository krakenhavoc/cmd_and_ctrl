package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_battle_axe_8498_test.go — #8498: Bloodforged
// Battle-Axe's "create a token that's a copy of this Equipment" declares
// the token copy of its source. The copy is an Equipment that enters
// attached to nothing, so its "equipped creature gets +2/+0" gives nothing
// yet, and the batch the Axe shares with Drana's counters at first-strike
// damage (data108's 10810200 r8–r10) goes on with no prompt.

const (
	t111BattleAxeOracle  = "81a7f559-5edd-47ec-91f7-51e5ee998ed0"
	t111QuicksmithOracle = "bca0c136-3845-4cb9-8d80-f504a01ad50a"
)

func TestBloodforgedBattleAxeDeclaresItsTokenCopy(t *testing.T) {
	rows := game.CatalogTriggers(t111BattleAxeOracle)
	if len(rows) != 1 || len(rows[0].Footprint) != 1 || rows[0].Footprint[0].Kind != game.FootprintCreateTokenCopyOfSource {
		t.Errorf("rows %+v, want one token copy of the source", rows)
	}
}

// t111AxeOnDrana is Drana, Liberator of Malakir carrying the Axe and a
// Grizzly Bears, both attacking the next seat, at first-strike damage.
// extra runs on that board before the attack.
func t111AxeOnDrana(t *testing.T, extra ...func(g *game.Game, me *game.Player, drana uuid.UUID)) (*game.Game, *game.Player, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	drana := effectstest.PushCatalogPermanent(g, me.ID, "Drana, Liberator of Malakir", "Legendary Creature — Vampire Ally", t72DranaOracle, false)
	axe := effectstest.PushCatalogPermanent(g, me.ID, "Bloodforged Battle-Axe", "Artifact — Equipment", t111BattleAxeOracle, false)
	effectstest.AttachForTest(t, g, axe, drana)
	bear := effectstest.B21Push(g, me.ID, "Grizzly Bears", "Creature — Bear", "", 2, 2)
	for _, f := range extra {
		f(g, me, drana)
	}
	declareAt(t, g, map[uuid.UUID]uuid.UUID{drana: opp.ID, bear: opp.ID})
	effectstest.AdvanceTo(t, g, game.StepFirstStrikeDamage)
	return g, me, drana, bear
}

func TestDranaBesideBloodforgedBattleAxeDoesNotAsk(t *testing.T) {
	g, me, drana, bear := t111AxeOnDrana(t)
	axes := effectstest.CountOnBattlefield(g, "Bloodforged Battle-Axe", me.ID)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{drana, bear} {
		if got := t64Counters(g, id); got != 1 {
			t.Errorf("%s has %d +1/+1 counters, want Drana's 1", id, got)
		}
	}
	if got := effectstest.CountOnBattlefield(g, "Bloodforged Battle-Axe", me.ID); got != axes+1 {
		t.Errorf("%d Battle-Axes, want %d (the Axe's token copy)", got, axes+1)
	}
}

// Swiftfoot Boots on Drana grant her hexproof and haste: not a fixed
// pump, so a counter on her is still a change to an object that bears
// rules, and the batch asks.
func TestDranaWearingSwiftfootBootsBesideTheAxeAsks(t *testing.T) {
	g, _, _, _ := t111AxeOnDrana(t, func(g *game.Game, me *game.Player, drana uuid.UUID) {
		boots := effectstest.PushCatalogPermanent(g, me.ID, "Swiftfoot Boots", "Artifact — Equipment", "c8b143ad-43ec-4e0d-a440-e348daa31391", false)
		effectstest.AttachForTest(t, g, boots, drana)
	})
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("a counter on a creature wearing Swiftfoot Boots must keep the prompt")
	}
}

// Quicksmith Genius watches artifacts entering under me: the Axe's token
// copy is one, so the order shows and the batch asks.
func TestTheAxesCopyBesideAnArtifactEntryWatcherAsks(t *testing.T) {
	g, _, _, _ := t111AxeOnDrana(t, func(g *game.Game, me *game.Player, _ uuid.UUID) {
		effectstest.PushCatalogPermanent(g, me.ID, "Quicksmith Genius", "Creature — Human Artificer", t111QuicksmithOracle, false)
	})
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("a watcher of artifacts entering must keep the prompt")
	}
}

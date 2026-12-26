package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_closures_8581_test.go — #8581 (the data117
// audit): Creeping Bloodsucker's upkeep drain was a closure with no
// footprint, so every upkeep batch beside it asked "The game can't yet
// compare Creeping Bloodsucker's trigger with the others" (11710402
// r7–10). It is now a Do step that declares its damage and its gain.

func TestCreepingBloodsuckerDeclaresAFootprint(t *testing.T) {
	rows := game.CatalogTriggers(effectstest.OracleByName("Creeping Bloodsucker"))
	if len(rows) != 1 {
		t.Fatalf("%d triggered rows, want 1", len(rows))
	}
	want := []game.FootprintKind{game.FootprintDamageEachOpponent, game.FootprintGainLife}
	if fp := rows[0].Footprint; len(fp) != len(want) || fp[0].Kind != want[0] || fp[0].N != 1 || fp[1].Kind != want[1] {
		t.Fatalf("footprint %+v, want %v with 1 damage", fp, want)
	}
}

// Creeping Bloodsucker beside Phyrexian Arena: no prompt, each opponent
// takes 1, and I gain what they took, lose Arena's 1 and draw.
func TestCreepingBloodsuckerBesideArenaDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	pushUpkeepCard(t, g, me, "Creeping Bloodsucker", "Creature — Vampire")
	pushUpkeepCard(t, g, me, "Phyrexian Arena", "Enchantment")
	toMyNextUpkeep(t, g)
	life, hand := me.Life, me.Hand.Size()
	opps := map[*game.Player]int{}
	for _, p := range g.Seats {
		if p != me {
			opps[p] = p.Life
		}
	}

	if ch := upkeepOrderPrompt(t, g); ch != nil {
		t.Fatalf("a trigger-order prompt opened (why %q)", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if want := life + len(opps) - 1; me.Life != want {
		t.Errorf("life %d, want %d", me.Life, want)
	}
	if me.Hand.Size() != hand+1 {
		t.Errorf("hand %d, want %d", me.Hand.Size(), hand+1)
	}
	for p, l := range opps {
		if p.Life != l-1 {
			t.Errorf("an opponent's life %d → %d, want 1 damage", l, p.Life)
		}
	}
}

// At 1 life the drain's gain and Bitterblossom's loss don't commute: the
// loss first ends the game for me (CR 704.5a). At 20 they do.
func TestCreepingBloodsuckerBesideBitterblossomAsksOnlyAtLowLife(t *testing.T) {
	for _, c := range []struct {
		life int
		ask  bool
	}{{1, true}, {20, false}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		pushUpkeepCard(t, g, me, "Creeping Bloodsucker", "Creature — Vampire")
		pushUpkeepCard(t, g, me, "Bitterblossom", "Kindred Enchantment — Faerie")
		me.Life = c.life
		toMyNextUpkeep(t, g)
		if ch := upkeepOrderPrompt(t, g); (ch != nil) != c.ask {
			t.Errorf("at %d life: prompt %v, want %v", c.life, ch != nil, c.ask)
		}
	}
}

// Ghirapur Orrery's draw is the upkeep player's, behind its "if that
// player has no cards in hand" (11710604 r8–11, beside Chitterspitter).
func TestGhirapurOrreryDeclaresAFootprint(t *testing.T) {
	rows := game.CatalogTriggers(effectstest.OracleByName("Ghirapur Orrery"))
	if len(rows) != 1 {
		t.Fatalf("%d triggered rows, want 1", len(rows))
	}
	fp := rows[0].Footprint
	if len(fp) != 2 || fp[0].Kind != game.FootprintCondition || fp[0].Cond != game.FootprintCondPlayers ||
		fp[1].Kind != game.FootprintDrawStepPlayerDraws || fp[1].N != 3 {
		t.Fatalf("footprint %+v, want the hand read, then that player draws 3", fp)
	}
}

func t8581OrreryUpkeep(t *testing.T, beside, besideType string) (*game.Game, *game.Player, *game.PendingChoice) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	pushUpkeepCard(t, g, me, "Ghirapur Orrery", "Artifact")
	pushUpkeepCard(t, g, me, beside, besideType)
	me.Hand.Cards = me.Hand.Cards[:0]
	toMyNextUpkeep(t, g)
	if me.Hand.Size() != 0 {
		t.Fatalf("hand %d at my upkeep, want it empty", me.Hand.Size())
	}
	return g, me, upkeepOrderPrompt(t, g)
}

// Beside Bitterblossom, whose loss and Faerie touch no hand: no prompt,
// three cards drawn.
func TestGhirapurOrreryBesideBitterblossomDoesNotAsk(t *testing.T) {
	g, me, ch := t8581OrreryUpkeep(t, "Bitterblossom", "Kindred Enchantment — Faerie")
	if ch != nil {
		t.Fatalf("a trigger-order prompt opened (why %q)", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if me.Hand.Size() != 3 {
		t.Errorf("hand %d, want the Orrery's 3", me.Hand.Size())
	}
}

// Beside Phyrexian Arena the order shows: the Arena's draw first leaves a
// card in hand, and the Orrery's "if" no longer holds (CR 603.4).
func TestGhirapurOrreryBesideArenaStillAsks(t *testing.T) {
	if _, _, ch := t8581OrreryUpkeep(t, "Phyrexian Arena", "Enchantment"); ch == nil {
		t.Fatal("Ghirapur Orrery beside Phyrexian Arena did not ask")
	}
}

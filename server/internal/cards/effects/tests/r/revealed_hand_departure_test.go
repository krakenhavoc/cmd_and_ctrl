package testsr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// #9497: a pick from a player's revealed hand must not hold the table once
// that player has left the game with the hand (CR 800.4a).

const kitesailFreebooterOracle = "8aa1bbc9-b047-4d68-93f4-728e40dafc5e"

// departures are the ways a player goes while somebody else is asked.
var departures = []struct {
	name  string
	leave func(t *testing.T, g *game.Game, p uuid.UUID)
}{
	{"concedes", func(t *testing.T, g *game.Game, p uuid.UUID) {
		if err := g.Concede(p); err != nil {
			t.Fatal(err)
		}
	}},
	{"is removed by the host or an admin", func(t *testing.T, g *game.Game, p uuid.UUID) {
		if err := g.RemoveSeatFromGame(p); err != nil {
			t.Fatal(err)
		}
	}},
	{"is away and the table moves on", func(t *testing.T, g *game.Game, p uuid.UUID) {
		if err := g.ConcedeForAway(uuid.Nil, p, 5); err != nil {
			t.Fatal(err)
		}
	}},
	{"loses the game", func(t *testing.T, g *game.Game, p uuid.UUID) {
		var lost bool
		var err error
		g.WithWriteLock(func() { lost, err = g.LoseTheGameForEffect(p, uuid.Nil) })
		if err != nil || !lost {
			t.Fatalf("lost %v, err %v", lost, err)
		}
		// The actions layer does this after every action.
		g.SettleResolution()
	}},
}

// tableMovesOn fails if anything still waits, then plays to the next turn.
func tableMovesOn(t *testing.T, g *game.Game) {
	t.Helper()
	for _, c := range g.PendingChoices {
		t.Errorf("%s still waits for %s, whose legal answers are %d",
			c.Kind, c.Chooser, len(legal.EnumerateFor(g, c.Chooser)))
	}
	if t.Failed() {
		t.FailNow()
	}
	for _, ev := range g.Events {
		if ev.Kind == game.EventEffectError {
			t.Errorf("effect error: %s", ev.ErrorMsg)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	turn := g.Turn.Seq
	for i := 0; i < 60 && g.Turn.Seq == turn; i++ {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("the table is stuck in %s: %v", g.Turn.Step, err)
		}
	}
	if g.Turn.Seq == turn {
		t.Fatalf("the turn never ended; the table is in %s", g.Turn.Step)
	}
}

func openRevealedPick(t *testing.T, g *game.Game) *game.PendingChoice {
	t.Helper()
	for _, c := range g.PendingChoices {
		if c.Kind == game.PendingChoiceDiscardFromHand || c.Kind == game.PendingChoiceRevealedHandPick {
			return c
		}
	}
	t.Fatalf("no revealed-hand pick is open: %+v", g.PendingChoices)
	return nil
}

func TestRevealedHandPickClosesWhenTheHandLeaves(t *testing.T) {
	for _, card := range []struct {
		name, typeLine, oracle string
		kind                   game.PendingChoiceKind
		life                   int // what the rest of the card does to the caster
	}{
		{"Thoughtseize", "Sorcery", effectstest.ThoughtseizeOracle, game.PendingChoiceDiscardFromHand, -2},
		{"Nightsnare", "Sorcery", effectstest.NightsnareOracle, game.PendingChoiceRevealedHandPick, 0},
		{"Tourach's Canticle", "Sorcery", effectstest.TourachsCanticleOracle, game.PendingChoiceRevealedHandPick, 0},
		// The life loss is printed after the pick and waits for it.
		{"Agonizing Remorse", "Sorcery", effectstest.AgonizingRemorseOracle, game.PendingChoiceRevealedHandPick, -1},
		{"Kitesail Freebooter", "Creature — Human Pirate", kitesailFreebooterOracle, game.PendingChoiceRevealedHandPick, 0},
	} {
		for _, d := range departures {
			t.Run(card.name+"/the player whose hand it is "+d.name, func(t *testing.T) {
				g := effectstest.NewCatalogGame(t)
				caster, victim := g.Seats[0], g.Seats[1]
				effectstest.RevealHand(victim, effectstest.RhForest(), effectstest.RhBolt(), effectstest.PbDivination())
				life := caster.Life
				if card.oracle == kitesailFreebooterOracle {
					effectstest.CastAt(t, g, card.name, card.typeLine, card.oracle)
					target := effectstest.LatestChoiceOfKind(g, game.PendingChoicePickTarget)
					if target == nil {
						t.Fatal("the Freebooter asked for no target")
					}
					if err := g.ResolvePickTarget(target.ID, caster.ID, effectstest.PbPlayer(victim.ID)); err != nil {
						t.Fatal(err)
					}
					effectstest.PassPriorityAroundTable(t, g)
				} else {
					effectstest.CastAt(t, g, card.name, card.typeLine, card.oracle, effectstest.PbPlayer(victim.ID))
				}
				if pick := openRevealedPick(t, g); pick.Kind != card.kind || pick.Chooser != caster.ID {
					t.Fatalf("open pick = %s for %s", pick.Kind, pick.Chooser)
				}
				d.leave(t, g, victim.ID)
				if got := caster.Life - life; got != card.life {
					t.Errorf("the caster's life changed by %d, want %d: the rest of the card did not happen as printed", got, card.life)
				}
				tableMovesOn(t, g)
			})
			t.Run(card.name+"/the chooser "+d.name, func(t *testing.T) {
				g := effectstest.NewCatalogGame(t)
				caster, victim := g.Seats[0], g.Seats[1]
				ids := effectstest.RevealHand(victim, effectstest.RhForest(), effectstest.RhBolt(), effectstest.PbDivination())
				if card.oracle == kitesailFreebooterOracle {
					t.Skip("the same path as the other revealed_hand_pick cards")
				}
				effectstest.CastAt(t, g, card.name, card.typeLine, card.oracle, effectstest.PbPlayer(victim.ID))
				openRevealedPick(t, g)
				d.leave(t, g, caster.ID)
				for _, id := range ids {
					if !victim.Hand.Contains(id) {
						t.Error("a card left the hand although nobody chose it")
					}
				}
				tableMovesOn(t, g)
			})
		}
	}
}

// A spell waiting under the pick still resolves.
func TestStackGoesOnWhenARevealedHandPickCloses(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	caster, victim, target := g.Seats[0], g.Seats[1], g.Seats[2]
	effectstest.RevealHand(victim, effectstest.RhForest(), effectstest.RhBolt())
	bolt := effectstest.PushCatalogHandCard(caster, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle)
	life := target.Life
	seize := effectstest.PushCatalogHandCard(caster, "Thoughtseize", "Instant", effectstest.ThoughtseizeOracle)
	for g.Turn.Step != game.StepPrecombatMain {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatal(err)
		}
	}
	for _, cast := range []struct{ id, at uuid.UUID }{{bolt, target.ID}, {seize, victim.ID}} {
		if err := g.CastSpell(caster.ID, cast.id, game.CastSpellParams{Targets: []game.TargetRef{effectstest.PbPlayer(cast.at)}}); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 8 && len(g.PendingChoices) == 0; i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatal(err)
		}
	}
	openRevealedPick(t, g)
	if err := g.Concede(victim.ID); err != nil {
		t.Fatal(err)
	}
	tableMovesOn(t, g)
	if target.Life != life-3 {
		t.Errorf("the spell under the pick did not resolve: life %d, want %d", target.Life, life-3)
	}
}

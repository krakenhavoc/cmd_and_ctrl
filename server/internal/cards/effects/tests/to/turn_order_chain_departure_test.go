package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// A card that asks each player in turn order asks the next one when the
// player being asked leaves the game: the departed player's answer is
// theirs, but the rest of the card is still the caster's (CR 800.4a takes
// only their own objects).

func chainPrompt(t *testing.T, g *game.Game, kind game.PendingChoiceKind, who uuid.UUID) *game.PendingChoice {
	t.Helper()
	c := effectstest.LatestChoiceOfKindFor(g, kind, who)
	if c == nil {
		t.Fatalf("no %s prompt for the player whose turn it is to answer", kind)
	}
	return c
}

func TestTemptWithDiscoveryAsksTheNextOpponentWhenOneLeaves(t *testing.T) {
	for _, midSearch := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, leaver, next := g.Seats[0], g.Seats[1], g.Seats[2]
		for _, p := range g.Seats {
			for i := 0; i < 3; i++ {
				effectstest.B07LibraryLand(p, "Forest", "Basic Land — Forest")
			}
		}
		effectstest.CastCatalogSpell(t, g, "Tempt with Discovery", "Sorcery", effectstest.B07TemptWithDiscoveryOracle, nil)
		effectstest.PassPriorityAroundTable(t, g)
		take := func(p *game.Player) {
			c := chainPrompt(t, g, game.PendingChoiceSearchLibrary, p.ID)
			effectstest.AnswerSearchByID(t, g, p.ID, c.SearchCards[0])
		}
		take(me)
		ask := chainPrompt(t, g, game.PendingChoiceConfirm, leaver.ID)
		if midSearch {
			if err := g.ResolveConfirm(ask.ID, leaver.ID, true); err != nil {
				t.Fatal(err)
			}
			chainPrompt(t, g, game.PendingChoiceSearchLibrary, leaver.ID)
		}
		if err := g.Concede(leaver.ID); err != nil {
			t.Fatal(err)
		}
		if midSearch {
			take(me) // that opponent had begun their search
		}
		// The next opponent is still tempted, and the caster still gets
		// a land for the one who accepts.
		ask = chainPrompt(t, g, game.PendingChoiceConfirm, next.ID)
		if err := g.ResolveConfirm(ask.ID, next.ID, true); err != nil {
			t.Fatal(err)
		}
		take(next)
		take(me)
		if n := effectstest.LatestChoiceOfKind(g, game.PendingChoiceSearchLibrary); n != nil {
			t.Errorf("midSearch=%v: a search is owed for the opponent who left", midSearch)
		}
	}
}

func TestEagerConstructAsksTheNextPlayerWhenOneLeavesMidScry(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, leaver, next := g.Seats[0], g.Seats[1], g.Seats[2]
	effectstest.CastHoldCreature(t, g, "Eager Construct", "Artifact Creature — Construct", "39363190-7f79-4fae-bcfc-b17ec4e07bfe", 2, 2)
	if err := g.ResolveConfirm(chainPrompt(t, g, game.PendingChoiceConfirm, me.ID).ID, me.ID, false); err != nil {
		t.Fatal(err)
	}
	if err := g.ResolveConfirm(chainPrompt(t, g, game.PendingChoiceConfirm, leaver.ID).ID, leaver.ID, true); err != nil {
		t.Fatal(err)
	}
	chainPrompt(t, g, game.PendingChoiceScry, leaver.ID)
	if err := g.Concede(leaver.ID); err != nil {
		t.Fatal(err)
	}
	chainPrompt(t, g, game.PendingChoiceConfirm, next.ID)
}

func TestSelectiveObliterationAsksTheNextPlayerWhenOneLeaves(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, leaver, next, last := g.Seats[0], g.Seats[1], g.Seats[2], g.Seats[3]
	green := effectstest.AcPermanent(g, next.ID, "Green Bear", "Creature — Bear", 2, 2, "G")
	white := effectstest.AcPermanent(g, last.ID, "White Cat", "Creature — Cat", 2, 2, "W")
	effectstest.CastCatalogSpell(t, g, "Selective Obliteration", "Sorcery", "9f95027a-5f04-48b4-99a0-8913be3a520a", nil)
	effectstest.PassPriorityAroundTable(t, g)
	answer := func(p *game.Player) {
		if err := g.ResolveColorChoice(chainPrompt(t, g, game.PendingChoiceColor, p.ID).ID, p.ID, "G"); err != nil {
			t.Fatal(err)
		}
	}
	answer(me)
	chainPrompt(t, g, game.PendingChoiceColor, leaver.ID)
	if err := g.Concede(leaver.ID); err != nil {
		t.Fatal(err)
	}
	answer(next)
	answer(last)
	if !g.Battlefield.Contains(green) {
		t.Error("the green permanent of the player who chose green was exiled")
	}
	if g.Battlefield.Contains(white) {
		t.Error("the white permanent of the player who chose green stayed")
	}
}

func TestGoblinAssassinFlipsForTheNextPlayerWhenOneLeaves(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, leaver, next := g.Seats[0], g.Seats[1], g.Seats[2]
	effectstest.CastWithCost(t, g, "Goblin Assassin", "Creature — Goblin Assassin", "{3}{R}{R}", "faf9bb36-e537-42a8-b9ee-bf2c50b0e5bd")
	effectstest.PassPriorityAroundTable(t, g)
	if err := g.ResolveCoinCall(chainPrompt(t, g, game.PendingChoiceCoinCall, me.ID).ID, me.ID, "heads"); err != nil {
		t.Fatal(err)
	}
	chainPrompt(t, g, game.PendingChoiceCoinCall, leaver.ID)
	if err := g.Concede(leaver.ID); err != nil {
		t.Fatal(err)
	}
	chainPrompt(t, g, game.PendingChoiceCoinCall, next.ID)
}

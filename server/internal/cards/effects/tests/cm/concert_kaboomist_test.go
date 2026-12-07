package testscm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const concertKaboomistOracle = "e821f6fd-3a55-4571-b9d2-3bba5842ebb4"

func kaboomistCastFree(t *testing.T, g *game.Game, p *game.Player, name, typeLine string) {
	t.Helper()
	id := effectstest.HandSpell(p, name, typeLine, "{0}")
	if err := g.CastSpell(p.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("CastSpell %s: %v", name, err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

// kaboomistEnters puts a Kaboomist onto the battlefield for p, aims its
// trigger at opp when asked, and resolves it.
func kaboomistEnters(t *testing.T, g *game.Game, p, opp *game.Player) uuid.UUID {
	t.Helper()
	id := effectstest.EnterFromHand(t, g, p.ID, "Concert Kaboomist", "Creature — Goblin Artificer", concertKaboomistOracle)
	if pick := effectstest.LatestPickTarget(g, p.ID); pick != nil {
		if err := g.ResolvePickTarget(pick.ID, p.ID, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID}); err != nil {
			t.Fatalf("ResolvePickTarget: %v", err)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	return id
}

// On your own turn the count starts at this turn's beginning: two
// noncreature spells and one creature spell make X = 2.
func TestConcertKaboomistCountsNoncreatureSpellsThisTurnOnYourTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	kaboomistCastFree(t, g, me, "Free Thought", "Instant")
	kaboomistCastFree(t, g, me, "Free Plan", "Sorcery")
	kaboomistCastFree(t, g, me, "Free Bear", "Creature — Bear")
	life := opp.Life
	kaboomistEnters(t, g, me, opp)
	if got := life - opp.Life; got != 2 {
		t.Fatalf("the opponent took %d, want 2 (two noncreature spells)", got)
	}
}

// On another player's turn, "your last turn" is your most recent one; once
// your next turn begins, the spells of the turn before no longer count.
func TestConcertKaboomistCountsFromYourMostRecentTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	next := (seat + 1) % len(g.Seats)
	opp := g.Seats[next]
	effectstest.AdvanceToMain(t, g)
	kaboomistCastFree(t, g, me, "Free Thought", "Instant")

	effectstest.AdvanceToMainOf(t, g, next)
	life := opp.Life
	kaboomistEnters(t, g, me, opp)
	if got := life - opp.Life; got != 1 {
		t.Fatalf("on the next player's turn the opponent took %d, want 1", got)
	}

	effectstest.AdvanceToMainOf(t, g, seat)
	life = opp.Life
	kaboomistEnters(t, g, me, opp)
	if got := life - opp.Life; got != 0 {
		t.Fatalf("on my next turn the opponent took %d, want 0 (nothing cast this turn)", got)
	}
}

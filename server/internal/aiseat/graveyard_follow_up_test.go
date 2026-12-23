package aiseat_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	_ "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// graveyard_follow_up_test.go — #7643, whole-engine: the real catalog
// cards, the real enumerator and the real heuristic. Config.ExilePutsByBoard
// and Config.PriceCastLockout read the words of a card's ability row, which
// the heuristic cannot look up in the catalog; these tests fail if the
// wording drifts.

const (
	botFanaticOracle = "017aa9b3-a8ea-4588-9c50-e914a7d8e4ee"
	botConduitOracle = "ed14be15-8f8d-4fe3-a147-f5da8ed873bf"
)

// followUpCard makes a public card of me's.
func followUpCard(g *game.Game, me *game.Player, name, typeLine, cost string, p, tough int, oracle string) game.Card {
	c := game.Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine, ManaCost: cost,
		Power: p, Toughness: tough, Owner: me.ID, Controller: me.ID, OracleID: oracle}
	c.AddKnowersAll(seatIDs(g))
	return c
}

// Winter exiles Metamorphosis Fanatic and leaves the 7/7 in the graveyard,
// so the Fanatic's own trigger can return it.
func TestHeuristicWinterLeavesTheFanaticItsReturn(t *testing.T) {
	g := newSettledTable(t, 7643)
	advanceToStep(t, g, game.StepPrecombatMain)
	me := g.Seats[g.Turn.ActiveSeat]
	wurm := followUpCard(g, me, "Test Wurm", "Creature — Wurm", "{5}{G}{G}", 7, 7, "")
	yard := []game.Card{
		followUpCard(g, me, "Forest", "Basic Land — Forest", "", 0, 0, ""),
		followUpCard(g, me, "Test Sorcery", "Sorcery", "{1}{B}", 0, 0, ""),
		followUpCard(g, me, "Test Instant", "Instant", "{B}", 0, 0, ""),
		followUpCard(g, me, "Metamorphosis Fanatic", "Creature — Human Cleric", "{4}{B}{B}", 4, 4, botFanaticOracle),
		wurm,
	}
	g.WithWriteLock(func() {
		g.Battlefield.PushTop(followUpCard(g, me, "Winter, Cynical Opportunist", "Legendary Creature — Human Warlock", "{2}{B}{G}", 2, 5, botWinterOracle))
		for _, c := range yard {
			me.Graveyard.PushTop(c)
		}
	})
	advanceToStep(t, g, game.StepEnd)
	pol := heuristic.New()
	playHeliodUntil(t, g, me, pol, func() bool { return g.Turn.Step != game.StepEnd })
	took := driveChoices(t, g, pol, me.ID, 6)
	playHeliodUntil(t, g, me, pol, func() bool { return g.Turn.Step != game.StepEnd })
	in := map[string]bool{}
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			in[c.Name] = true
		}
	})
	if !in["Metamorphosis Fanatic"] || !in[wurm.Name] {
		t.Fatalf("took %v: want both the Fanatic and the Wurm on the battlefield", took)
	}
}

// Conduit of Worlds' offer of a 1/1 is declined while the hand holds a 7/7
// the bot can cast, and taken when it holds nothing.
func TestHeuristicConduitOfferCostsTheTurnsOtherSpell(t *testing.T) {
	for _, tc := range []struct {
		name string
		hand bool
	}{{"a castable 7/7 in hand", true}, {"an empty hand", false}} {
		t.Run(tc.name, func(t *testing.T) {
			g := newSettledTable(t, 7643)
			advanceToStep(t, g, game.StepPrecombatMain)
			me := g.Seats[g.Turn.ActiveSeat]
			conduit := followUpCard(g, me, "Conduit of Worlds", "Artifact", "{2}{G}{G}", 0, 0, botConduitOracle)
			dryad := followUpCard(g, me, "Test Dryad", "Creature — Dryad", "{G}", 1, 1, "")
			g.WithWriteLock(func() {
				me.Hand.Cards = nil
				if tc.hand {
					me.Hand.PushTop(followUpCard(g, me, "Test Wurm", "Creature — Wurm", "{5}{G}{G}", 7, 7, ""))
				}
				g.Battlefield.PushTop(conduit)
				for range 7 {
					g.Battlefield.PushTop(followUpCard(g, me, "Forest", "Basic Land — Forest", "", 0, 0, ""))
				}
				me.Graveyard.PushTop(dryad)
			})
			if err := g.ActivateCatalogAbility(me.ID, conduit.InstanceID, 0, game.ActivateAbilityParams{
				Targets: []game.TargetRef{{Kind: game.TargetCard, ID: dryad.InstanceID}},
			}); err != nil {
				t.Fatal(err)
			}
			for i := 0; i < 4 && !owesChoice(g, me.ID); i++ {
				if err := g.PassPriority(); err != nil {
					t.Fatal(err)
				}
			}
			if !owesChoice(g, me.ID) {
				t.Fatal("Conduit of Worlds offered no cast")
			}
			took := driveChoices(t, g, heuristic.New(), me.ID, 3)
			declined := false
			g.ReadSnapshot(func() {
				for _, c := range me.Graveyard.Cards {
					declined = declined || c.InstanceID == dryad.InstanceID
				}
			})
			if declined != tc.hand {
				t.Errorf("took %v: declined = %v, want %v", took, declined, tc.hand)
			}
		})
	}
}

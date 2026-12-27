package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// ashnods_altar_oathbreaker_8675_test.go: Oathbreaker rule 906.10 for a
// mana ability's cost (#8675, ADR 0249 §9). "If an Oathbreaker would be
// exiled from anywhere or put into its owner's hand, graveyard, or library
// from anywhere, its owner may put it into the command zone instead."
// Ashnod's Altar activated directly asks the owner before anything is paid;
// a Commander table still pays first and asks afterwards (CR 903.9a).

// altar8675Oathbreaker seeds a creature Oathbreaker (an animated walker,
// so Ashnod's Altar can sacrifice it) on the battlefield under p.
func altar8675Oathbreaker(g *game.Game, p *game.Player) uuid.UUID {
	id := uuid.New()
	g.Battlefield.PushTop(game.Card{
		InstanceID: id, Name: "Test Oathbreaker", TypeLine: "Legendary Planeswalker Creature — Test",
		Power: 2, Toughness: 2, Counters: map[string]int{"loyalty": 3},
		Owner: p.ID, Controller: p.ID, IsCommander: true,
	})
	return id
}

func pendingOfKind(g *game.Game, kind game.PendingChoiceKind) *game.PendingChoice {
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == kind {
			return c
		}
	}
	return nil
}

func TestAshnodsAltarAsksAnOathbreakersOwnerFirst(t *testing.T) {
	for _, apply := range []bool{true, false} {
		name := "decline"
		if apply {
			name = "accept"
		}
		t.Run(name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			g.Settings.Format = game.FormatOathbreaker
			me := g.Seats[0]
			altar := effectstest.SeedPermanentWithOracle(g, me.ID, "Ashnod's Altar", "Artifact", effectstest.AshnodsAltarOracle)
			ob := altar8675Oathbreaker(g, me)
			if err := g.ActivateManaAbility(me.ID, altar, 0, game.ManaAbilityParams{SacrificeIDs: []uuid.UUID{ob}}); err != nil {
				t.Fatalf("ActivateManaAbility: %v", err)
			}
			if !g.Battlefield.Contains(ob) || me.ManaPool.Total() != 0 {
				t.Fatal("Ashnod's Altar was paid before the Oathbreaker's owner was asked")
			}
			c := pendingOfKind(g, game.PendingChoiceOptionalReplacement)
			if c == nil || c.Chooser != me.ID || c.Source != ob {
				t.Fatalf("no rule 906.10 prompt to the owner about the Oathbreaker; pending %v", g.PendingChoices)
			}
			if err := g.ResolveOptionalReplacement(c.ID, me.ID, apply); err != nil {
				t.Fatalf("answer: %v", err)
			}
			if me.ManaPool.Total() != 2 {
				t.Fatalf("mana pool = %d after the answer, want {C}{C}", me.ManaPool.Total())
			}
			want, other := me.Graveyard, me.Command
			if apply {
				want, other = me.Command, me.Graveyard
			}
			if !want.Contains(ob) || other.Contains(ob) || g.Battlefield.Contains(ob) {
				t.Fatalf("the Oathbreaker is not only in the %s", want.Kind)
			}
			effectstest.RunStateChecks(g)
			if pendingOfKind(g, game.PendingChoiceCommanderReturn) != nil {
				t.Error("CR 903.9a asked again after rule 906.10 was answered before the payment")
			}
		})
	}
}

func TestAshnodsAltarAtACommanderTableStillPaysFirst(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	altar := effectstest.SeedPermanentWithOracle(g, me.ID, "Ashnod's Altar", "Artifact", effectstest.AshnodsAltarOracle)
	cmd := altar8675Oathbreaker(g, me)
	if err := g.ActivateManaAbility(me.ID, altar, 0, game.ManaAbilityParams{SacrificeIDs: []uuid.UUID{cmd}}); err != nil {
		t.Fatalf("ActivateManaAbility: %v", err)
	}
	if me.ManaPool.Total() != 2 || !me.Graveyard.Contains(cmd) {
		t.Fatal("a Commander table did not pay Ashnod's Altar at once")
	}
	effectstest.RunStateChecks(g)
	if pendingOfKind(g, game.PendingChoiceCommanderReturn) == nil {
		t.Error("CR 903.9a did not offer the command zone afterwards")
	}
}

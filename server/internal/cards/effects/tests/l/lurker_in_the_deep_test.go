package testsl

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// lurker_in_the_deep_test.go — S9-14: the seek event names the sought
// cards; Lurker conjures a duplicate of each and manifests them.

const lurkerInTheDeepOracle = "b3e101ee-ad39-4776-9721-0afdce2c5d5d"

// lurkerEnters returns Lurker from me's graveyard to the battlefield, so its
// enters trigger seeks, and resolves everything.
func lurkerEnters(t *testing.T, g *game.Game, me *game.Player) uuid.UUID {
	t.Helper()
	spell := game.NewCard("Sought Spell", me.ID)
	spell.TypeLine = "Sorcery"
	spell.ManaCost = "{1}{U}"
	me.Library.PushTop(spell)
	for i := range me.Library.Cards {
		if me.Library.Cards[i].InstanceID != spell.InstanceID {
			me.Library.Cards[i].TypeLine = "Basic Land — Island"
		}
	}
	lurker := effectstest.PushCatalogGraveyardCard(me, "Lurker in the Deep", "Enchantment Creature — Fish Illusion", lurkerInTheDeepOracle, 7, 7)
	g.WithWriteLock(func() { _ = g.ReturnFromGraveyardForEffect(lurker, game.ZoneBattlefield) })
	effectstest.PassPriorityAroundTable(t, g)
	return spell.InstanceID
}

func lurkerManifests(g *game.Game, owner uuid.UUID) []game.Card {
	var out []game.Card
	for _, c := range g.Battlefield.Cards {
		if c.Controller == owner && c.FaceDown {
			out = append(out, c)
		}
	}
	return out
}

func TestLurkerInTheDeepManifestsADuplicateOfTheSoughtCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMainOf(t, g, 0)
	hand := len(me.Hand.Cards)
	spell := lurkerEnters(t, g, me)
	if !me.Hand.Contains(spell) {
		t.Fatal("the seek did not find the only nonland card")
	}
	if got := len(me.Hand.Cards); got != hand+1 {
		t.Fatalf("hand %d, want %d (the sought card; the duplicate was manifested)", got, hand+1)
	}
	m := lurkerManifests(g, me.ID)
	if len(m) != 1 || m[0].Name != "Sought Spell" || m[0].InstanceID == spell {
		t.Fatalf("manifested %+v, want one duplicate of Sought Spell", m)
	}
}

func TestLurkerInTheDeepNotDuringAnOpponentsTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMainOf(t, g, 1)
	hand := len(me.Hand.Cards)
	spell := lurkerEnters(t, g, me)
	if !me.Hand.Contains(spell) {
		t.Fatal("the seek did not find the only nonland card")
	}
	if got := len(me.Hand.Cards); got != hand+1 {
		t.Fatalf("hand %d, want %d", got, hand+1)
	}
	if m := lurkerManifests(g, me.ID); len(m) != 0 {
		t.Fatalf("%d manifests on an opponent's turn, want 0", len(m))
	}
}

package testst

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	archenemysCharmOracle    = "26ffb2ab-615f-4f6a-b5f7-a8ff3409304b"
	makeYourselfUsefulScheme = "1e502010-4cea-485b-ac89-abcbc725ba13"
)

type charmPool struct{ cards []game.Card }

func (p charmPool) CatalogCardFacts() []game.CatalogCardFacts {
	out := make([]game.CatalogCardFacts, 0, len(p.cards))
	for _, c := range p.cards {
		out = append(out, game.FactsOfCatalogCard(c))
	}
	return out
}

func (p charmPool) CatalogCardTemplate(oracleID string) (game.Card, bool) {
	for _, c := range p.cards {
		if c.OracleID == oracleID {
			return c, true
		}
	}
	return game.Card{}, false
}

// A player who is not the archenemy casts the Charm choosing Make Yourself
// Useful: the scheme is set in motion face up in their command zone, its
// "when you set this scheme in motion" ability destroys an opponent's
// creature and gains its toughness in life, and then the scheme leaves the
// game: it is not in the command zone and no scheme deck was made for it.
func TestTheArchenemysCharmSetsACatalogSchemeInMotionThenItLeaves(t *testing.T) {
	prev := game.CatalogCardPool
	game.CatalogCardPool = charmPool{cards: []game.Card{{
		OracleID: makeYourselfUsefulScheme, Name: "Make Yourself Useful", TypeLine: "Scheme",
	}}}
	t.Cleanup(func() { game.CatalogCardPool = prev })

	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	if me.Archenemy {
		t.Fatal("the caster is not the archenemy at this table")
	}
	bear := effectstest.PushVanillaCreature(g, opp.ID, "Big Bear", 3, 4)
	life := me.Life
	effectstest.CastCatalogSpellWithModes(t, g, "The Archenemy's Charm", "Instant", archenemysCharmOracle, []int{2})
	for i := 0; i < 8 && g.Battlefield.Contains(bear); i++ {
		if p := effectstest.LatestPickTarget(g, me.ID); p != nil {
			effectstest.PickCard(t, g, me.ID, bear)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	if g.Battlefield.Contains(bear) {
		t.Fatal("the scheme's ability destroys the opponent's creature")
	}
	if me.Life != life+4 {
		t.Errorf("life %d -> %d, want +4 (its toughness)", life, me.Life)
	}
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if me.Emblems != nil {
		for _, c := range me.Emblems.Cards {
			if c.Name == "Make Yourself Useful" {
				t.Fatal("the scheme is still face up after its ability left the stack")
			}
		}
	}
	if me.SchemeDeck != nil && me.SchemeDeck.Size() > 0 {
		t.Error("the scheme went to a scheme deck; it leaves the game")
	}
	saw := false
	for _, ev := range g.Events {
		if ev.Kind == game.EventSetInMotion && ev.Actor == me.ID {
			saw = true
		}
	}
	if !saw {
		t.Error("the scheme was set in motion by the caster")
	}
}

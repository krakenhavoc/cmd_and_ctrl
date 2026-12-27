package protocol

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #9047: a card the reader could cast says when the cast couldn't be
// countered, for a permanent's static as for the card's own text, and says
// it to the seat that holds it alone.
func TestHandCardSaysItsCastCantBeCountered(t *testing.T) {
	const shield, printed = "creature-shield", "printed-uncounterable"
	oldShields, oldPrinted := game.CatalogCounterShields, game.CatalogCantBeCountered
	game.CatalogCounterShields = func(key string) []game.CounterShieldStatic {
		if key == shield {
			return []game.CounterShieldStatic{{Whose: game.CounterShieldYouCast,
				Spell: func(_ *game.Game, spell game.Card, _ *game.Card) bool { return spell.IsCreature() }}}
		}
		return nil
	}
	game.CatalogCantBeCountered = func(key string) bool { return key == printed }
	t.Cleanup(func() { game.CatalogCounterShields, game.CatalogCantBeCountered = oldShields, oldPrinted })

	g := buildActiveGame(t)
	me := g.Seats[0]
	add := func(name, typeLine, oracle string) uuid.UUID {
		c := rowsFixtureCard(name, typeLine, oracle, me.ID)
		c.AddKnower(me.ID)
		g.WithWriteLock(func() { me.Hand.PushTop(c) })
		return c.InstanceID
	}
	bear := add("Bear", "Creature — Bear", "plain-bear")
	bolt := add("Bolt", "Instant", "plain-bolt")
	sure := add("Sure Bolt", "Instant", printed)
	land := add("Land", "Land", printed)
	check := func(when string, want map[uuid.UUID]bool) {
		t.Helper()
		g.BumpLayerVersionForTest()
		z := seatZones(ViewOfGameFor(g, me.ID.String()), me.ID.String())
		for id, w := range want {
			if v := findCardView(t, z, id); v.CantBeCountered != w {
				t.Errorf("%s, %s: cant_be_countered %v, want %v", when, v.Name, v.CantBeCountered, w)
			}
		}
	}
	check("alone", map[uuid.UUID]bool{bear: false, bolt: false, sure: true, land: false})
	g.WithWriteLock(func() {
		s := rowsFixtureCard("Shield", "Enchantment", shield, me.ID)
		s.Controller = me.ID
		g.Battlefield.PushTop(s)
	})
	check("under the shield", map[uuid.UUID]bool{bear: true, bolt: false, sure: true, land: false})
	for _, s := range ViewOfGameFor(g, g.Seats[1].ID.String()).Seats {
		for _, c := range s.Hand.Cards {
			if c.CantBeCountered {
				t.Error("another seat's view says a hand card can't be countered")
			}
		}
	}
}

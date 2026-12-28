package protocol

import (
	"testing"

	"github.com/google/uuid"

	_ "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// hand_cast_prices_view_test.go — tap92 (#9666). A card in its owner's
// hand carries `cast_prices` when a cost modifier moves its printed path
// off the printed cost, so a seat holding up a counterspell, which has no
// cast on offer with an empty stack, can read what it will cost. A board
// with no modifier stamps nothing, and only the owner's frame gets it.

const (
	thaliaGuardianOracle  = "9b7f1d05-707c-4ed3-9f0e-8ced1232c2ee" // noncreature spells cost {1} more
	sapphireMedallionView = "f1ef5698-14bd-42bf-aae5-2870699e4186" // blue spells you cast cost {1} less
)

func handSpell(p *game.Player, name, typeLine, cost string, colors ...string) uuid.UUID {
	id := uuid.New()
	p.Hand.PushTop(game.Card{
		InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: cost, Colors: colors,
		Owner: p.ID, Controller: p.ID, KnownBy: map[uuid.UUID]bool{p.ID: true},
		Power: 2, Toughness: 2,
	})
	return id
}

func modifierOnBattlefield(g *game.Game, p *game.Player, name, oracle, typeLine string) {
	c := game.NewCard(name, p.ID)
	c.TypeLine, c.OracleID, c.Controller = typeLine, oracle, p.ID
	g.Battlefield.PushTop(c)
}

// No modifier on the board: nothing is stamped, so the frame is as before.
// Thalia's {1} on and a Sapphire Medallion's {1} off cancel for a blue
// instant, and a green creature is read by neither: nothing again.
func TestHandCastPricesAreAbsentWhenNothingMovesThePrice(t *testing.T) {
	g := buildActiveGame(t)
	me, them := g.Seats[0], g.Seats[1]
	ids := []uuid.UUID{
		handSpell(me, "Counterspell", "Instant", "{U}{U}", "U"),
		handSpell(me, "Mana Leak", "Instant", "{1}{U}", "U"),
		handSpell(me, "Bear", "Creature — Bear", "{1}{G}", "G"),
	}
	v := ViewOfGameFor(g, me.ID.String())
	for _, id := range ids {
		if c := handCardView(t, v, 0, id); len(c.CastPrices) > 0 {
			t.Errorf("%s with no modifier on the board: cast_prices = %+v, want none", c.Name, c.CastPrices)
		}
	}
	modifierOnBattlefield(g, them, "Thalia, Guardian of Thraben", thaliaGuardianOracle, "Legendary Creature — Human Soldier")
	modifierOnBattlefield(g, me, "Sapphire Medallion", sapphireMedallionView, "Artifact")
	v = ViewOfGameFor(g, me.ID.String())
	for _, id := range ids {
		if c := handCardView(t, v, 0, id); len(c.CastPrices) > 0 {
			t.Errorf("%s under Thalia and a Sapphire Medallion: cast_prices = %+v, want none (the printed cost stands)", c.Name, c.CastPrices)
		}
	}
}

// Under an opponent's Thalia a Counterspell costs {1}{U}{U}, and under its
// owner's Sapphire Medallion a Mana Leak costs {U}. The owner's frame says
// so; the opponent's frame and a spectator's carry no price.
func TestHandCastPricesUnderACostModifier(t *testing.T) {
	g := buildActiveGame(t)
	me, them := g.Seats[0], g.Seats[1]
	counter := handSpell(me, "Counterspell", "Instant", "{U}{U}", "U")
	bear := handSpell(me, "Bear", "Creature — Bear", "{1}{G}", "G")
	modifierOnBattlefield(g, them, "Thalia, Guardian of Thraben", thaliaGuardianOracle, "Legendary Creature — Human Soldier")
	v := ViewOfGameFor(g, me.ID.String())
	if c := handCardView(t, v, 0, counter); len(c.CastPrices) == 0 || c.CastPrices[0].Cost != "{1}{U}{U}" || c.CastPrices[0].Printed || c.CastPrices[0].AlternativeCost != "" {
		t.Errorf("Counterspell under Thalia: cast_prices = %+v, want {1}{U}{U}, not printed", c.CastPrices)
	}
	if c := handCardView(t, v, 0, bear); len(c.CastPrices) > 0 {
		t.Errorf("a creature Thalia doesn't tax: cast_prices = %+v, want none", c.CastPrices)
	}
	for _, viewer := range []string{them.ID.String(), ""} {
		for _, c := range ViewOfGameFor(g, viewer).Seats[0].Hand.Cards {
			if len(c.CastPrices) > 0 {
				t.Errorf("viewer %q got the owner's hand price: %+v", viewer, c.CastPrices)
			}
		}
	}

	g2 := buildActiveGame(t)
	me2 := g2.Seats[0]
	leak := handSpell(me2, "Mana Leak", "Instant", "{1}{U}", "U")
	modifierOnBattlefield(g2, me2, "Sapphire Medallion", sapphireMedallionView, "Artifact")
	if c := handCardView(t, ViewOfGameFor(g2, me2.ID.String()), 0, leak); len(c.CastPrices) == 0 || c.CastPrices[0].Cost != "{U}" {
		t.Errorf("Mana Leak under its owner's Sapphire Medallion: cast_prices = %+v, want {U}", c.CastPrices)
	}
}

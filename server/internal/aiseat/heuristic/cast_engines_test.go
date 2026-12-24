package heuristic_test

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cast_engines_test.go is #6696's Config.PriceCastEngines
// (cast_engines.go).

func castEnginesOff(c *heuristic.Config) { c.PriceCastEngines = false }

// archmageBoard is a main phase with `lands` Islands and three cards in
// hand: a 0/2 that draws for each artifact spell ({2}{U}{U}), a 2/2
// artifact creature ({4}) and a 3/3 ({4}{U}) that is no artifact. extra
// cards join the battlefield.
func archmageBoard(t *testing.T, lands int, extra ...protocol.CardView) aiseat.Input {
	t.Helper()
	archmage := creature(cardID(10), 0, "Vedalken Archmage", 0, 2, withCost("{2}{U}{U}"))
	archmage.AbilityRows = []protocol.AbilityRowView{firingRow(protocol.PurposeView{Fires: "you_cast", CastSpells: "artifact", Draws: 1})}
	bird := creature(cardID(11), 0, "Bird", 2, 2, withCost("{4}"))
	bird.TypeLine = "Artifact Creature — Bird"
	beast := creature(cardID(12), 0, "Beast", 3, 3, withCost("{4}{U}"))
	bf := append([]protocol.CardView(nil), extra...)
	for i := 0; i < lands; i++ {
		bf = append(bf, basicLand(cardID(100+i), "Island", "Island", "{U}"))
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(archmage, bird, beast), landPlayed(1)), newSeat(1), newSeat(2), newSeat(3)},
		withTurn(8, 0, "precombat_main"),
		withBattlefield(bf...),
	)
	return input(0, v,
		passMove(0),
		stampedCast(t, cardID(10), "Cast Vedalken Archmage", "{2}{U}{U}"),
		stampedCast(t, cardID(11), "Cast Bird", "{4}"),
		stampedCast(t, cardID(12), "Cast Beast", "{4}{U}"),
	)
}

// Eight mana casts the engine and then the artifact it draws for; the
// artifact first draws nothing.
func TestCastEngineGoesBeforeItsFuel(t *testing.T) {
	in := archmageBoard(t, 8)
	if got := moveLabel(in, decideWith(t, in, castEnginesOff)); got == "Cast Vedalken Archmage" {
		t.Fatalf("with the switch off the bot already casts the Archmage first: the test shows nothing")
	}
	if d := decideWith(t, in, nil); moveLabel(in, d) != "Cast Vedalken Archmage" {
		t.Errorf("the bot chose %q (%s), want the Archmage, then the artifact", moveLabel(in, d), d.Reason)
	}
}

// With five mana nothing it draws for can follow it this turn: the
// engine gets no credit for the hand, and the switch changes nothing.
func TestCastEngineWithNoFuelThisTurnKeepsItsPrice(t *testing.T) {
	in := archmageBoard(t, 5)
	on, off := decideWith(t, in, nil), decideWith(t, in, castEnginesOff)
	if on.Index != off.Index || moveLabel(in, on) != "Cast Beast" {
		t.Errorf("the bot chose %q (%s), %q with the switch off; want the Beast both ways", moveLabel(in, on), on.Reason, moveLabel(in, off))
	}
}

// castPrice is Rank's price of the move labelled label.
func castPrice(t *testing.T, in aiseat.Input, label string, change func(*heuristic.Config)) float64 {
	t.Helper()
	cfg := heuristic.DefaultConfig()
	if change != nil {
		change(&cfg)
	}
	for _, c := range heuristic.NewWithConfig(cfg).Rank(context.Background(), in) {
		if in.Moves[c.Index].Label == label {
			return c.Value
		}
	}
	t.Fatalf("no price for %q", label)
	return 0
}

// An engine on the battlefield credits the casts it fires on and no
// other, and an instant not at all: it fires the row whenever it is cast.
func TestCastIsCreditedWithTheBoardsEngines(t *testing.T) {
	sai := creature(cardID(40), 0, "Sai", 1, 4)
	sai.AbilityRows = []protocol.AbilityRowView{firingRow(protocol.PurposeView{Fires: "you_cast", CastSpells: "artifact",
		Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 1, CreatureTokenToughness: 1, CreatureTokenKeywords: "flying"})}
	in := archmageBoard(t, 5, sai)
	if on, off := castPrice(t, in, "Cast Bird", nil), castPrice(t, in, "Cast Bird", castEnginesOff); on <= off {
		t.Errorf("the artifact prices %.2f beside Sai, %.2f with the switch off; want more", on, off)
	}
	if on, off := castPrice(t, in, "Cast Beast", nil), castPrice(t, in, "Cast Beast", castEnginesOff); on != off {
		t.Errorf("the Beast prices %.2f beside Sai, %.2f with the switch off; want the same", on, off)
	}
	hand := in.View.Seats[0].Hand.Cards
	hand[1].TypeLine = "Artifact Creature — Bird"
	hand[1].Abilities = append(hand[1].Abilities, "flash")
	if on, off := castPrice(t, in, "Cast Bird", nil), castPrice(t, in, "Cast Bird", castEnginesOff); on != off {
		t.Errorf("with flash the artifact prices %.2f, %.2f with the switch off; want the same", on, off)
	}
}

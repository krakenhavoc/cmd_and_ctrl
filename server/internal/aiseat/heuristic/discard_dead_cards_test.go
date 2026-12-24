package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// discard_dead_cards_test.go is Config.DiscardSeesDeadCards
// (discard_dead_cards.go, #7242), from #3615's windows
// judged-da80e21d-2070-s3 (Kaervek), judged-3f43e1c9-1821-s0 (Brightstone
// Ritual), judged-d32a21ac-1795-s0 (Farseek) and judged-7833f2c6-658-s2
// (Swiftwater Cliffs).

func missesDeadCards() heuristic.Config {
	c := heuristic.DefaultConfig()
	c.DiscardSeesDeadCards = false
	return c
}

// deadCardDiscard checks the discard with the switch on, and that it is
// `off` without it.
func deadCardDiscard(t *testing.T, in aiseat.Input, on, off string) {
	t.Helper()
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(missesDeadCards()), in)); got != "discard "+off {
		t.Errorf("DiscardSeesDeadCards off chose %q, want %s", got, off)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "discard "+on {
		t.Errorf("chose %q, want %s", got, on)
	}
}

// kaervekDiscard is seat 0 at `life` with nine lands, holding a two-mana
// spell, a one-mana spell and a land, under a Kaervek seat `owner` controls.
func kaervekDiscard(t *testing.T, life, owner int) aiseat.Input {
	t.Helper()
	in := ownDiscard(t, life, 9,
		spell(cardID(1), 0, "Mana Leak", "{1}{U}"),
		spell(cardID(2), 0, "Swan Song", "{U}"),
		manaLand(cardID(3), 0, "Forest", "Basic Land — Forest", "{G}"))
	kaervek := creature(cardID(50), owner, "Kaervek the Merciless", 5, 4)
	kaervek.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{
		Targets: &[]protocol.TargetPurposeView{{Slot: 0, DamageIsCastMV: true}},
	}}}
	in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, kaervek)
	return in
}

// At 2 life the two-mana spell can't be cast under Kaervek; the one-mana
// spell can.
func TestDiscardPitchesTheSpellAPunisherMakesLethal(t *testing.T) {
	deadCardDiscard(t, kaervekDiscard(t, 2, 1), "Mana Leak", "Forest")
}

// A life total that survives it, or the bot's own Kaervek, changes nothing.
func TestDiscardKeepsTheSpellAPunisherCannotKillWith(t *testing.T) {
	deadCardDiscard(t, kaervekDiscard(t, 3, 1), "Forest", "Forest")
	deadCardDiscard(t, kaervekDiscard(t, 2, 0), "Forest", "Forest")
}

// ritualDiscard is seat 0 at nine lands with a ritual that counts `count`,
// a land and `extra` in hand.
func ritualDiscard(t *testing.T, count, subtype string, extra ...protocol.CardView) aiseat.Input {
	t.Helper()
	ritual := spell(cardID(1), 0, "Ritual", "{R}")
	ritual.Purpose = &protocol.PurposeView{Answers: &[]string{"value"}, ManaCounted: count, ManaCountSubtype: subtype}
	return ownDiscard(t, 30, 9, append([]protocol.CardView{ritual,
		manaLand(cardID(2), 0, "Forest", "Basic Land — Forest", "{G}")}, extra...)...)
}

// A ritual with nothing to count is a dead card.
func TestDiscardPitchesTheRitualWithNothingToCount(t *testing.T) {
	bear := creature(cardID(60), 1, "Bear", 2, 2)
	bear.TypeLine = "Creature — Bear"
	in := ritualDiscard(t, "creatures_of_subtype", "Goblin")
	in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, bear)
	deadCardDiscard(t, in, "Ritual", "Forest")

	// "creatures" is the bot's own.
	in = ritualDiscard(t, "creatures", "")
	in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, bear)
	deadCardDiscard(t, in, "Ritual", "Forest")

	deadCardDiscard(t, ritualDiscard(t, "creature_cards_in_your_graveyard", ""), "Ritual", "Forest")
}

// Something to count, on the board, in the graveyard or still in hand,
// keeps it.
func TestDiscardKeepsTheRitualThatAddsMana(t *testing.T) {
	goblin := func(owner int) protocol.CardView {
		c := creature(cardID(61), owner, "Goblin Piker", 2, 1)
		c.TypeLine = "Creature — Goblin Warrior"
		c.ManaCost = "{1}{R}"
		return c
	}
	theirs := ritualDiscard(t, "creatures_of_subtype", "Goblin")
	theirs.View.Battlefield.Cards = append(theirs.View.Battlefield.Cards, goblin(1))
	buried := ritualDiscard(t, "creature_cards_in_your_graveyard", "")
	buried.View.Seats[0].Graveyard.Cards = []protocol.CardView{goblin(0)}
	for name, in := range map[string]aiseat.Input{
		"an opponent's Goblin":    theirs,
		"a Goblin in hand":        ritualDiscard(t, "creatures_of_subtype", "Goblin", goblin(0)),
		"a creature in hand":      ritualDiscard(t, "creatures", "", goblin(0)),
		"a creature in graveyard": buried,
	} {
		t.Run(name, func(t *testing.T) { deadCardDiscard(t, in, "Forest", "Forest") })
	}
}

// farseekDiscard is seat 0 at `lands` lands with Farseek, a two-mana
// instant and `extra` in hand.
func farseekDiscard(t *testing.T, lands int, ps protocol.PurposeView, extra ...protocol.CardView) aiseat.Input {
	t.Helper()
	farseek := spell(cardID(2), 0, "Farseek", "{1}{G}")
	farseek.TypeLine = "Sorcery"
	farseek.Purpose = &ps
	return ownDiscard(t, 30, lands, append([]protocol.CardView{spell(cardID(1), 0, "Counterspell", "{U}{U}"), farseek}, extra...)...)
}

// Past the mana the bot wants, ramp is the card to give up.
func TestDiscardPitchesSpareRamp(t *testing.T) {
	ramp := protocol.PurposeView{Lands: 1, Answers: &[]string{"value"}}
	deadCardDiscard(t, farseekDiscard(t, 9, ramp), "Farseek", "Counterspell")
}

// But not before a land the bot has no use for either.
func TestDiscardPitchesASurplusLandBeforeSpareRamp(t *testing.T) {
	ramp := protocol.PurposeView{Lands: 1, Answers: &[]string{"value"}}
	deadCardDiscard(t, farseekDiscard(t, 9, ramp, manaLand(cardID(3), 0, "Forest", "Basic Land — Forest", "{G}")), "Forest", "Forest")
}

// Short of that mana, with a card that needs more, with a landfall payoff
// out, or for a spell that does something else too, it keeps its price.
func TestDiscardKeepsRampItStillWants(t *testing.T) {
	ramp := protocol.PurposeView{Lands: 1, Answers: &[]string{"value"}}
	landfall := farseekDiscard(t, 9, ramp)
	payoff := creature(cardID(70), 0, "Rampaging Baloths", 6, 6)
	payoff.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{
		LandfallPayoff: &protocol.LandfallPayoffView{Tokens: 1},
	}}}
	landfall.View.Battlefield.Cards = append(landfall.View.Battlefield.Cards, payoff)
	for name, in := range map[string]aiseat.Input{
		"six lands":         farseekDiscard(t, 6, ramp),
		"a ten-drop":        farseekDiscard(t, 9, ramp, spell(cardID(3), 0, "Ulamog", "{10}")),
		"landfall":          landfall,
		"it draws as well":  farseekDiscard(t, 9, protocol.PurposeView{Lands: 1, Draws: 1}),
		"it gains life too": farseekDiscard(t, 9, protocol.PurposeView{Lands: 1, LifeGain: 4}),
	} {
		t.Run(name, func(t *testing.T) { deadCardDiscard(t, in, "Counterspell", "Counterspell") })
	}
}

// spareLandDiscard is seat 0 at four lands, the turn's land played, with a
// two-mana spell, a `top`-mana spell, a tapped land and a basic in hand.
func spareLandDiscard(t *testing.T, top string) aiseat.Input {
	t.Helper()
	cliffs := manaLand(cardID(3), 0, "Swiftwater Cliffs", "Land", "{U|R}")
	cliffs.Purpose = &protocol.PurposeView{LandEntry: "tapped"}
	in := ownDiscard(t, 38, 4,
		spell(cardID(1), 0, "Abrade", "{1}{R}"),
		spell(cardID(2), 0, "Mystic Confluence", top),
		cliffs,
		manaLand(cardID(4), 0, "Mountain", "Basic Land — Mountain", "{R}"))
	in.View.Seats[0].LandDropsPerTurn, in.View.Seats[0].LandsPlayedThisTurn = 1, 1
	return in
}

// The Mountain is next turn's drop and casts everything, so the tapped
// land goes before a live spell.
func TestDiscardPitchesTheLandBehindTheNextDrop(t *testing.T) {
	deadCardDiscard(t, spareLandDiscard(t, "{3}{U}{U}"), "Swiftwater Cliffs", "Abrade")
}

// A land the hand needs, or one the bot can still play this turn, keeps
// its floor.
func TestDiscardKeepsTheLandItWillPlay(t *testing.T) {
	deadCardDiscard(t, spareLandDiscard(t, "{4}{U}{U}"), "Abrade", "Abrade")
	open := spareLandDiscard(t, "{3}{U}{U}")
	open.View.Seats[0].LandsPlayedThisTurn = 0
	deadCardDiscard(t, open, "Abrade", "Abrade")
}

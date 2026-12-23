package heuristic_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// opening_ramp_mana_test.go is Config.OpeningRampByMana (#3615 bot28).

// solRingKeepHand is seed 7561006's hand (simic-ramp, Tatyova; two
// mulligans taken, two cards to the bottom).
func solRingKeepHand() []protocol.CardView {
	strip := basic(cardID(3), "Strip Mine", "{C}")
	strip.TypeLine = "Land"
	field := basic(cardID(7), "Field of the Dead", "{C}")
	field.TypeLine = "Land"
	talisman := rock(cardID(5), 0, "Talisman of Curiosity", "{2}",
		protocol.ManaAbilityView{TapCost: true, Produced: "{C}"},
		protocol.ManaAbilityView{Index: 1, TapCost: true, Produced: "{G|U}"})
	return []protocol.CardView{
		solRing(cardID(1), 0),
		sorcery(cardID(2), 0, "Hour of Promise", "{4}{G}", &protocol.PurposeView{Lands: 2}),
		strip,
		basic(cardID(4), "Forest", "{G}"),
		talisman,
		typed(cardID(6), "World Shaper", "{3}{G}", "Creature — Merfolk Shaman", 3, 3),
		field,
	}
}

// pairBottomInput is a London mulligan's bottom pick of two cards over
// hand, one move per pair, offered in hand order.
func pairBottomInput(t *testing.T, hand []protocol.CardView) aiseat.Input {
	t.Helper()
	const choiceID = "choice-london"
	pick := handChoice(choiceID, "London mulligan — put 2 cards from your hand on the bottom of your library", 2, 2, hand...)
	pick.ChooseDestination = "library_bottom"
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)}, withChoice(pick))
	v.MulligansOpen = true
	var moves []legal.Move
	for i := range hand {
		for j := i + 1; j < len(hand); j++ {
			moves = append(moves, choiceMove(t, 0, choiceID, fmt.Sprintf("bottom %s + %s", hand[i].Name, hand[j].Name),
				map[string]any{"card_ids": []string{hand[i].InstanceID, hand[j].InstanceID}}))
		}
	}
	return input(0, v, moves...)
}

func TestOpeningBottomKeepsSolRingOverATalisman(t *testing.T) {
	in := pairBottomInput(t, solRingKeepHand())
	got := chose(t, in, decide(t, heuristic.New(), in))
	if strings.Contains(got, "Sol Ring") {
		t.Errorf("on: chose %q, want Sol Ring kept", got)
	}
	cfg := heuristic.DefaultConfig()
	cfg.OpeningRampByMana = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in)); got != "bottom Sol Ring + Hour of Promise" {
		t.Errorf("off: chose %q, want the old pick (Sol Ring and Hour of Promise on the bottom)", got)
	}
}

// Offered the other way round, the pick is the same: the keep is not
// decided by which answer comes first.
func TestOpeningBottomKeepsSolRingWhateverTheOrder(t *testing.T) {
	hand := solRingKeepHand()
	hand[0], hand[4] = hand[4], hand[0]
	in := pairBottomInput(t, hand)
	if got := chose(t, in, decide(t, heuristic.New(), in)); strings.Contains(got, "Sol Ring") {
		t.Errorf("chose %q, want Sol Ring kept", got)
	}
}

// A single Talisman beside four lands keeps the floor it kept before:
// one land drop's price, not more.
func TestOpeningBottomOneManaRockKeepsOneDrop(t *testing.T) {
	hand := []protocol.CardView{
		basic(cardID(1), "Forest", "{G}"),
		basic(cardID(2), "Forest", "{G}"),
		basic(cardID(3), "Island", "{U}"),
		arcaneSignetCard(cardID(4)),
		typed(cardID(5), "Bear", "{1}{G}", "Creature — Bear", 2, 2),
		typed(cardID(6), "Drake", "{3}{U}", "Creature — Drake", 2, 3),
		typed(cardID(7), "Dragon", "{6}{G}{G}", "Creature — Dragon", 6, 6),
	}
	on := bottomWith(t, true, hand)
	cfg := heuristic.DefaultConfig()
	cfg.OpeningRampByMana = false
	in := bottomInput(t, hand)
	off := chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
	if on != off || on != "bottom Dragon" {
		t.Errorf("on chose %q, off %q; want the Dragon on the bottom both ways", on, off)
	}
}

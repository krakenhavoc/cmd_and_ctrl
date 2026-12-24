package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// returned_card_test.go pins Config.PriceReturnedCards (#6699): a pick of a
// graveyard card is priced by what the card does where the clause puts it.

const returnRow = "Return target card from a graveyard"

// returnInput: a trigger of the bot's own, with the declared entry e, picks
// between graveyard cards of seat `owner`, on `lands` lands.
func returnInput(t *testing.T, e protocol.TargetPurposeView, owner, lands, experience int, cards ...protocol.CardView) aiseat.Input {
	t.Helper()
	const choiceID = "choice-return"
	src := creature(cardID(1), 0, "Returner", 3, 3)
	src.ManaCost = "{4}{B}{B}"
	src.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: returnRow,
		Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{e}}}}
	seats := []protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2)}
	seats[owner] = newSeat(owner, withGraveyardCards(cards...))
	if experience > 0 {
		seats[0].Counters = map[string]int{"experience": experience}
	}
	ids := make([]string, len(cards))
	moves := make([]legal.Move, len(cards))
	for i, c := range cards {
		ids[i] = c.InstanceID
		moves[i] = choiceMove(t, 0, choiceID, c.Name, map[string]any{"target": map[string]any{"kind": "card", "id": c.InstanceID}})
	}
	v := newView(seats, withTurn(12, 0, "precombat_main"),
		withBattlefield(append([]protocol.CardView{src}, manaLands(lands, 0, 100)...)...),
		withChoice(protocol.PendingChoiceView{ID: choiceID, Kind: "pick_target", Chooser: seatID(0).String(),
			Source: src.InstanceID, Reason: "target card in a graveyard",
			SharedTargetKey: "oracle|triggered|0|" + returnRow + "|step0",
			PickTarget:      &protocol.LegalTargetsView{Min: 1, Max: 1, Cards: ids}}))
	return input(0, v, moves...)
}

func spellCard(id string, seat int, name, cost string, pu *protocol.PurposeView) protocol.CardView {
	return protocol.CardView{InstanceID: id, Name: name, Owner: seatID(seat).String(), Controller: seatID(seat).String(),
		TypeLine: "Instant", ManaCost: cost, Purpose: pu, KnownByYou: true}
}

func TestReturnedCardIsPricedByWhatItDoes(t *testing.T) {
	merchant := creature(cardID(3), 0, "Gray Merchant", 2, 4)
	merchant.ManaCost, merchant.Purpose = "{3}{B}{B}", &protocol.PurposeView{DevotionDrain: "B"}
	brute := creature(cardID(4), 0, "Brute", 4, 4)
	brute.ManaCost = "{3}{R}"

	lumra := creature(cardID(5), 0, "Lumra", 0, 0)
	lumra.ManaCost, lumra.Purpose = "{4}{G}{G}", &protocol.PurposeView{SizeCounts: "land"}
	mikaeus := creature(cardID(6), 0, "Mikaeus", 0, 0)
	mikaeus.ManaCost = "{X}{W}"
	mikaeus.Purpose = &protocol.PurposeView{EntryCounters: &[]protocol.EntryCounterView{{Kind: "+1/+1", AmountIsX: true}}}
	mikaeus.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: "a"}, {Kind: "activated", Label: "b"}}
	bear := creature(cardID(7), 0, "Elf", 0, 1)
	bear.ManaCost = "{G}"

	ghalta := creature(cardID(8), 0, "Ghalta", 9, 9)
	ghalta.ManaCost = "{9}{G}{G}{G}"

	drain := spellCard(cardID(9), 1, "Mana Drain", "{U}{U}", &protocol.PurposeView{TargetsSpell: true, Answers: &[]string{"remove"}})
	draw := spellCard(cardID(10), 1, "Concentrate", "{2}{U}{U}", &protocol.PurposeView{Draws: 3})

	reanimates := protocol.TargetPurposeView{Reanimates: true}
	toHand := protocol.TargetPurposeView{ToHand: true}
	meren := protocol.TargetPurposeView{ReturnsWithinExperience: true}
	for _, tc := range []struct {
		name    string
		in      aiseat.Input
		on, off string
	}{
		{"a drain as it enters outbids a bigger body", returnInput(t, reanimates, 0, 5, 0, brute, merchant), "Gray Merchant", "Brute"},
		{"a size that counts lands is counted", returnInput(t, reanimates, 0, 7, 0, brute, lumra), "Lumra", "Brute"},
		{"a creature that enters as a 0/0 dies", returnInput(t, reanimates, 0, 5, 0, mikaeus, bear), "Elf", "Mikaeus"},
		{"a card the bot cannot cast for many turns waits", returnInput(t, toHand, 0, 4, 0, ghalta, brute), "Brute", "Ghalta"},
		{"beyond the experience counters it goes to hand", returnInput(t, meren, 0, 4, 4, ghalta, brute), "Brute", "Ghalta"},
		{"a counterspell has nothing to counter", returnInput(t, protocol.TargetPurposeView{CastsFree: true}, 1, 5, 0, drain, draw), "Concentrate", "Mana Drain"},
		{"cast this turn, by what the spell does", returnInput(t, protocol.TargetPurposeView{CastsThisTurn: true}, 1, 5, 0, drain, draw), "Concentrate", "Mana Drain"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			off := heuristic.DefaultConfig()
			off.PriceReturnedCards = false
			if got := chose(t, tc.in, decide(t, heuristic.NewWithConfig(heuristic.DefaultConfig()), tc.in)); got != tc.on {
				t.Errorf("PriceReturnedCards on: chose %q, want %q", got, tc.on)
			}
			if got := chose(t, tc.in, decide(t, heuristic.NewWithConfig(off), tc.in)); got != tc.off {
				t.Errorf("PriceReturnedCards off: chose %q, want %q", got, tc.off)
			}
		})
	}
}

// A Lightning Bolt is a removal only of what 3 damage kills: against a
// lone 10/10 the destroy spell is the pick (judged-cd4b4f5e-1422-s3).
func TestReturnedDamageSpellNeedsAKill(t *testing.T) {
	remove := &[]string{"remove"}
	bolt := spellCard(cardID(3), 1, "Lightning Bolt", "{R}", &protocol.PurposeView{Answers: remove, Targets: &[]protocol.TargetPurposeView{{Damage: 3}}})
	grasp := spellCard(cardID(4), 1, "Infernal Grasp", "{1}{B}", &protocol.PurposeView{Answers: remove})
	in := returnInput(t, protocol.TargetPurposeView{CastsThisTurn: true}, 1, 5, 0, bolt, grasp)
	in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, creature(cardID(60), 1, "The Ur-Dragon", 10, 10))
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(heuristic.DefaultConfig()), in)); got != "Infernal Grasp" {
		t.Errorf("chose %q, want Infernal Grasp", got)
	}
}

// #6764, judged-7a537e1e-1454-s2: with every source tapped and a land still
// to play, the card to cast this turn is one the land's mana pays for. No
// land, no drop left or a land known to enter tapped leaves nothing castable.
func TestCastThisTurnCountsTheLandDropToCome(t *testing.T) {
	stroke := spellCard(cardID(3), 1, "Concentrate", "{2}{U}", &protocol.PurposeView{Draws: 3})
	one := spellCard(cardID(4), 1, "Sleight", "{U}", &protocol.PurposeView{Draws: 1})
	table := func(hand ...protocol.CardView) aiseat.Input {
		in := returnInput(t, protocol.TargetPurposeView{CastsThisTurn: true}, 1, 0, 0, stroke, one)
		in.View.Seats[0].Hand = protocol.ZoneView{Kind: "hand", Owner: seatID(0).String(), Count: len(hand), Cards: hand}
		in.View.Seats[0].LandDropsPerTurn = 1
		return in
	}
	off := heuristic.DefaultConfig()
	off.CastPickCountsLandDrop = false
	in := table(land(cardID(20), 0))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Sleight" {
		t.Errorf("with a land to play the heuristic picked %q, want the one-mana spell", got)
	}
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "Concentrate" {
		t.Errorf("with CastPickCountsLandDrop off it picked %q; the test no longer shows the difference", got)
	}
	tapped := land(cardID(20), 0)
	tapped.Purpose = &protocol.PurposeView{LandEntry: "tapped"}
	played := table(land(cardID(20), 0))
	played.View.Seats[0].LandsPlayedThisTurn = 1
	for name, in := range map[string]aiseat.Input{"a tapped land": table(tapped), "no land": table(), "the drop is used": played} {
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Concentrate" {
			t.Errorf("%s: picked %q, want the first card listed, since none can be cast", name, got)
		}
	}
}

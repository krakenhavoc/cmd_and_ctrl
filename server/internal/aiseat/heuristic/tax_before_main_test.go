package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tax_before_main_test.go pins #3615's draw-step tax
// (tax_before_main.go). Arena game seed 1003, table A, turn 9: an
// opponent's Smothering Tithe asked "pay {2}?" in the bot's draw step,
// with four lands untapped and a four-mana creature in hand. The bot
// paid, and the creature waited a turn.

func titheWindow(t *testing.T, untapped int, hand ...protocol.CardView) aiseat.Input {
	t.Helper()
	const choiceID = "choice-tithe"
	tithe := protocol.CardView{InstanceID: cardID(40), Name: "Smothering Tithe", Owner: seatID(1).String(),
		Controller: seatID(1).String(), TypeLine: "Enchantment", ManaCost: "{3}{W}",
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Label: "Treasure unless that player pays {2}",
			Purpose: &protocol.PurposeView{Tokens: 1}}}}
	bf := []protocol.CardView{tithe}
	for i := 0; i < untapped; i++ {
		bf = append(bf, land(cardID(100+i), 0))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1), newSeat(2), newSeat(3)},
		withTurn(9, 0, "draw"), withBattlefield(bf...),
		withChoice(protocol.PendingChoiceView{
			ID: choiceID, Kind: "pay_unless", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
			Source: cardID(40), Reason: "Smothering Tithe — pay {2}?", PayCost: "{2}",
		}))
	yes, no := true, false
	return input(0, v,
		choiceMove(t, 0, choiceID, "pay", map[string]any{"apply": yes}),
		choiceMove(t, 0, choiceID, "decline", map[string]any{"apply": no}))
}

func TestTitheInTheDrawStepIsDeclinedWhenItCostsACast(t *testing.T) {
	ogre := creature(cardID(1), 0, "Hill Giant", 4, 4)
	ogre.ManaCost = "{3}{R}"
	in := titheWindow(t, 4, ogre)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "decline" {
		t.Errorf("chose %q, want the mana kept for the four-drop", got)
	}
	off := heuristic.DefaultConfig()
	off.PriceTaxBeforeMain = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "pay" {
		t.Errorf("PriceTaxBeforeMain off chose %q, want the old answer", got)
	}
}

func TestTitheInTheDrawStepIsPaidWithSpareMana(t *testing.T) {
	bear := creature(cardID(1), 0, "Grizzly Bears", 2, 2)
	bear.ManaCost = "{1}{R}"
	in := titheWindow(t, 6, bear)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "pay" {
		t.Errorf("chose %q, want it paid: the Bears still fit", got)
	}
}

// carpetTitheWindow is judged-b0b81a40-684-s1's board (seed 7565904,
// round 4): Forest, Plains, Mountain and Carpet of Flowers, Karplusan
// Forest and Seize the Spoils in hand, and an opponent's Smothering Tithe
// asking for {2} beside its Hallowed Fountain. The frozen
// position is in the suite; here the rest of the hand is `extra`.
func carpetTitheWindow(t *testing.T, islands int, extra ...protocol.CardView) aiseat.Input {
	t.Helper()
	karplusan := basic(cardID(2), "Karplusan Forest", "{R|G}")
	karplusan.TypeLine = "Land"
	seize := sorcery(cardID(1), 0, "Seize the Spoils", "{2}{R}", &protocol.PurposeView{Draws: 2, Tokens: 1})
	seize.AdditionalCost = &protocol.AdditionalCostView{DiscardCards: 1}
	in := titheWindow(t, 0, append([]protocol.CardView{seize, karplusan}, extra...)...)
	own := func(c protocol.CardView) protocol.CardView {
		c.Owner, c.Controller = seatID(0).String(), seatID(0).String()
		return c
	}
	carpet := own(protocol.CardView{InstanceID: cardID(60), Name: "Carpet of Flowers", TypeLine: "Enchantment", ManaCost: "{G}",
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered",
			Label: "Carpet of Flowers — you may add X mana of any one color, where X is the number of Islands target opponent controls"}}})
	bf := append(in.View.Battlefield.Cards,
		own(basic(cardID(100), "Forest", "{G}")), own(basic(cardID(101), "Plains", "{W}")), own(basic(cardID(102), "Mountain", "{R}")), carpet)
	for i := 0; i < islands; i++ {
		f := basic(cardID(110+i), "Hallowed Fountain", "{W|U}")
		f.TypeLine = "Land — Plains Island"
		f.Owner, f.Controller = seatID(1).String(), seatID(1).String()
		bf = append(bf, f)
	}
	in.View.Battlefield.Cards = bf
	return in
}

func taxFlat() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.TaxReadsMainPhase = false
	return heuristic.NewWithConfig(cfg)
}

// #7501, the window as filed: after {2} the Mountain, the land drop and
// the Carpet's mana still cast Seize the Spoils.
func TestTitheIsPaidWhenCarpetOfFlowersStillCastsTheHand(t *testing.T) {
	bear := creature(cardID(3), 0, "Grizzly Bears", 2, 2, withCost("{1}{W}"))
	divination := sorcery(cardID(4), 0, "Red Divination", "{2}{R}", &protocol.PurposeView{Draws: 2})
	for name, extra := range map[string][]protocol.CardView{
		"nothing else to discard": nil,
		"a Bear to discard":       {bear},
		"a cast with no discard":  {divination},
	} {
		in := carpetTitheWindow(t, 1, extra...)
		d := decide(t, heuristic.New(), in)
		if got := chose(t, in, d); got != "pay" {
			t.Errorf("%s: chose %q (%s), want the Tithe paid", name, got, d.Reason)
		}
		if got := chose(t, in, decide(t, taxFlat(), in)); got != "decline" {
			t.Errorf("%s: TaxReadsMainPhase off chose %q, want the old answer", name, got)
		}
	}
}

// With no Island out the Carpet adds nothing, so only the casts decide.
func TestTitheCreditsOnlyTheCastsTheMainPhaseMakes(t *testing.T) {
	// A cast worth making is still a reason to decline.
	divination := sorcery(cardID(4), 0, "Red Divination", "{2}{R}", &protocol.PurposeView{Draws: 2})
	in := carpetTitheWindow(t, 0, divination)
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != "decline" {
		t.Errorf("a castable draw spell: chose %q (%s), want the mana kept", chose(t, in, d), d.Reason)
	}
	// Held instant removal keeps its card price: its mana may be wanted
	// after the main phase.
	bolt := spell(cardID(4), 0, "Instant Murder", "{2}{R}")
	in = carpetTitheWindow(t, 0, bolt)
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != "decline" {
		t.Errorf("a held instant: chose %q (%s), want the mana kept", chose(t, in, d), d.Reason)
	}
	// Seize the Spoils that would discard a Dragon is no cast the bot
	// makes, and neither is removal with nothing to aim at.
	dragon := creature(cardID(4), 0, "Shivan Dragon", 5, 5, withCost("{4}{R}{R}"))
	murder := sorcery(cardID(4), 0, "Sorcery Murder", "{2}{R}", &protocol.PurposeView{Answers: &[]string{"remove"}})
	murder.LegalTargets = &protocol.LegalTargetsView{Min: 1, Max: 1}
	for name, extra := range map[string][]protocol.CardView{
		"only a Dragon to discard": {dragon},
		"removal with no target":   {murder},
	} {
		in := carpetTitheWindow(t, 0, extra...)
		if d := decide(t, heuristic.New(), in); chose(t, in, d) != "pay" {
			t.Errorf("%s: chose %q (%s), want the Tithe paid", name, chose(t, in, d), d.Reason)
		}
		if got := chose(t, in, decide(t, taxFlat(), in)); got != "decline" {
			t.Errorf("%s: TaxReadsMainPhase off chose %q, want the old answer", name, got)
		}
	}
}

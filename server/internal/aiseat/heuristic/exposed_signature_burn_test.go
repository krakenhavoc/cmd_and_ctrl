package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// exposed_signature_burn_test.go pins Config.ExposedLoyaltyBestLine and
// Config.SignatureBurnReach (#8691, exposed_loyalty.go): at an Oathbreaker
// table an opponent's castable damage signature spell is reach on the
// bot's walker, and a minus is charged against the loyalty the walker's
// best plus would reach this turn.

const (
	oathGarrukPlus   = "+1: Untap two target lands."
	oathGarrukMinus  = "−1: Create a 3/3 green Beast creature token."
	oathLilianaPlus  = "+1: Create a 2/2 black Zombie creature token. Mill two cards."
	oathLilianaMinus = "−3: Return target creature card from your graveyard to the battlefield."
)

// signatureBolt is seat's Lightning Bolt in its command zone, a signature
// spell; cantCast stamps the rule 906.11 refusal.
func signatureBolt(seat int, cantCast string) protocol.CardView {
	return protocol.CardView{
		InstanceID: cardID(40 + seat), Name: "Lightning Bolt", TypeLine: "Instant", ManaCost: "{R}",
		Owner: seatID(seat).String(), Controller: seatID(seat).String(), KnownByYou: true,
		IsCommander: true, IsSignatureSpell: true, CantCast: cantCast,
		Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Damage: 3}}},
	}
}

// oathWalkerWindow is seat 0's main phase with its Oathbreaker on loyalty,
// offered the plus and the minus, beside seat 1's Chandra holding `bolt` in
// its command zone.
func oathWalkerWindow(t *testing.T, name string, loyalty int, plus, minus string, plusN, minusN int, minusPurpose *protocol.PurposeView, bolt *protocol.CardView, own ...protocol.CardView) aiseat.Input {
	t.Helper()
	w := walkerView(cardID(1), 0, loyalty)
	w.Name, w.IsCommander = name, true
	w.ActivatedAbilities = []protocol.ActivatedAbilityView{
		{Index: 0, Ref: "own:0", Label: plus, SorcerySpeed: true, LoyaltyCost: loyaltyp(plusN)},
		{Index: 1, Ref: "own:1", Label: minus, SorcerySpeed: true, LoyaltyCost: loyaltyp(minusN), Purpose: minusPurpose},
	}
	chandra := walkerView(cardID(2), 1, 4)
	chandra.Name, chandra.IsCommander = "Chandra, Torch of Defiance", true
	opp := newSeat(1)
	if bolt != nil {
		opp.Command.Cards = []protocol.CardView{*bolt}
		opp.Command.Count = 1
	}
	v := newView([]protocol.PlayerView{newSeat(0, func(p *protocol.PlayerView) { p.Life = 20 }), opp},
		withBattlefield(append([]protocol.CardView{w, chandra}, own...)...), withTurn(8, 0, "precombat_main"))
	return input(0, v, passMove(0), walkerRow(t, w, 0, plusN, plus), walkerRow(t, w, 1, minusN, minus))
}

// burnOn is today's heuristic with both #8691 switches on, the arena's
// `heuristic-with:ExposedLoyaltyBestLine+SignatureBurnReach`; burnOff is
// today's heuristic, where both are off.
func burnOn() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.ExposedLoyaltyBestLine, cfg.SignatureBurnReach = true, true
	return heuristic.NewWithConfig(cfg)
}

func burnOff() *heuristic.Policy { return heuristic.New() }

// Both switches are off in DefaultConfig: measured, they did not beat noise.
func TestSignatureBurnSwitchesAreOffByDefault(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	if cfg.ExposedLoyaltyBestLine || cfg.SignatureBurnReach {
		t.Fatal("an #8691 switch is on in DefaultConfig; the measurement page says why they are off")
	}
}

func garrukWindow(t *testing.T, bolt *protocol.CardView) aiseat.Input {
	beast := &protocol.PurposeView{Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 3, CreatureTokenToughness: 3}
	return oathWalkerWindow(t, "Garruk Wildspeaker", 3, oathGarrukPlus, oathGarrukMinus, 1, -1, beast, bolt)
}

// Seed 85656, round 4, seat 1: Garruk Wildspeaker on 3 beside Chandra with
// her signature Bolt castable. The −1 leaves him on 2, inside the Bolt; the
// +1 takes him to 4, out of it. The −1 is charged for that, and the +1 wins.
func TestGarrukOnThreeBesideASignatureBoltTakesThePlus(t *testing.T) {
	bolt := signatureBolt(1, "")
	in := garrukWindow(t, &bolt)
	on, off := rankValue(t, burnOn(), in, oathGarrukMinus), rankValue(t, burnOff(), in, oathGarrukMinus)
	if on >= off-0.5 {
		t.Errorf("Garruk's −1 to 2 beside a castable Bolt is %.2f, with both switches off %.2f: want a charge", on, off)
	}
	if got := chose(t, in, decide(t, burnOff(), in)); got != oathGarrukMinus {
		t.Errorf("with both switches off chose %q, want the −1 seed 85656 played", got)
	}
	if got := chose(t, in, decide(t, burnOn(), in)); got != oathGarrukPlus {
		t.Errorf("chose %q, want the +1 that moves Garruk out of the Bolt's reach", got)
	}
}

// Each switch alone is not enough: the Bolt is no reach without
// SignatureBurnReach, and without ExposedLoyaltyBestLine Garruk on 3 is
// "already in reach", so the −1 changes nothing.
func TestGarrukNeedsBothReadings(t *testing.T) {
	bolt := signatureBolt(1, "")
	in := garrukWindow(t, &bolt)
	off := rankValue(t, burnOff(), in, oathGarrukMinus)
	for _, sw := range []string{"ExposedLoyaltyBestLine", "SignatureBurnReach"} {
		cfg := heuristic.DefaultConfig()
		cfg.ExposedLoyaltyBestLine, cfg.SignatureBurnReach = true, true
		if sw == "ExposedLoyaltyBestLine" {
			cfg.ExposedLoyaltyBestLine = false
		} else {
			cfg.SignatureBurnReach = false
		}
		if got := rankValue(t, heuristic.NewWithConfig(cfg), in, oathGarrukMinus); !nearly(got, off) {
			t.Errorf("without %s the −1 is %.2f, want %.2f as with both off", sw, got, off)
		}
	}
}

// A Bolt its owner can't cast (its Oathbreaker is off the battlefield,
// rule 906.11) and no Bolt at all are no reach: the −1 is not charged.
func TestASignatureBoltThatCantBeCastIsNoReach(t *testing.T) {
	locked := signatureBolt(1, "You can cast your signature spell only while your Oathbreaker is on the battlefield under your control")
	for name, bolt := range map[string]*protocol.CardView{"locked": &locked, "none": nil} {
		in := garrukWindow(t, bolt)
		if on, off := rankValue(t, burnOn(), in, oathGarrukMinus), rankValue(t, burnOff(), in, oathGarrukMinus); !nearly(on, off) {
			t.Errorf("%s: the −1 is %.2f, want %.2f as with the switches off", name, on, off)
		}
	}
}

// Seed 85612, round 9, seat 0: Liliana, Death's Majesty on 6 used her −3
// and stayed on 3, and the next player Bolted her. The −3 is charged for
// the Bolt's reach, measured from the 7 her +1 would reach.
func TestLilianaOnSixBesideASignatureBoltIsCharged(t *testing.T) {
	bolt := signatureBolt(1, "")
	reanimate := &protocol.PurposeView{Answers: &[]string{"value"}}
	in := oathWalkerWindow(t, "Liliana, Death's Majesty", 6, oathLilianaPlus, oathLilianaMinus, 1, -3, reanimate, &bolt)
	on, off := rankValue(t, burnOn(), in, oathLilianaMinus), rankValue(t, burnOff(), in, oathLilianaMinus)
	if on >= off-0.5 {
		t.Errorf("Liliana's −3 to 3 beside a castable Bolt is %.2f, with both switches off %.2f: want a charge", on, off)
	}
}

// A walker with no plus on offer (it used its loyalty ability this turn, or
// prints none) is measured from its loyalty now, as before.
func TestBestLineWithoutAPlusIsTheLoyaltyNow(t *testing.T) {
	in := exposedWindow(t, 7, cardID(30), creature(cardID(20), 1, "Bear", 2, 2))
	if on, off := rankValue(t, burnOn(), in, exposedMinus), rankValue(t, burnOff(), in, exposedMinus); !nearly(on, off) {
		t.Errorf("the −3 from 7 with no plus on offer is %.2f, want %.2f as with the switches off", on, off)
	}
}

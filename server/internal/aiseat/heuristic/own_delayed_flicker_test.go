package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

const venserPlus = "Venser, the Sojourner: +2: Exile target permanent you own. Return it to the battlefield under your control at the beginning of the next end step."

// venserTable is seat 0 in its main phase with Venser, the Sojourner on 3
// loyalty, offered his +2 on its own Clue token, its own Mountain or its
// own Cloudblazer, whose "when this enters, you gain 2 life and draw two
// cards" the end-step return sets off again (#8029, bot80 seed 9 turn 5).
// declared is whether the +2 declares its delayed return.
func venserTable(t *testing.T, declared bool) aiseat.Input {
	t.Helper()
	clue := protocol.CardView{
		InstanceID: cardID(10), Name: "Clue", IsToken: true,
		Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Token Artifact — Clue", KnownByYou: true,
		ActivatedAbilities: []protocol.ActivatedAbilityView{{Index: 0, Ref: "own:0", Label: "{2}, Sacrifice this artifact: Draw a card.", ManaCost: "{2}"}},
	}
	mountain := land(cardID(11), 0)
	blazer := creature(cardID(12), 0, "Cloudblazer", 2, 2)
	blazer.ManaCost = "{3}{W}{U}"
	blazer.TypeLine = "Creature — Human Scout"
	blazer.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "When this creature enters, you gain 2 life and draw two cards.", Enters: true}}
	blazer.Purpose = &protocol.PurposeView{Draws: 2, LifeGain: 2}
	plus := protocol.ActivatedAbilityView{Index: 0, Ref: "own:0", Label: "+2: Exile target permanent you own. Return it to the battlefield under your control at the beginning of the next end step.",
		SorcerySpeed: true, LoyaltyCost: loyaltyp(2), TargetMode: "permanent"}
	if declared {
		plus.Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, FlickersLater: true}}}
	}
	w := protocol.CardView{
		InstanceID: cardID(1), Name: "Venser, the Sojourner",
		Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Legendary Planeswalker — Venser", ManaCost: "{3}{W}{U}",
		KnownByYou: true, Counters: map[string]int{"loyalty": 3}, StartingLoyalty: 3,
		ActivatedAbilities: []protocol.ActivatedAbilityView{plus},
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHandCount(3)), newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4))},
		withBattlefield(w, clue, mountain, blazer), withTurn(9, 0, "precombat_main"),
	)
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0),
		walkerRow(t, w, 0, 1, venserPlus+" targeting Clue", cardTarget(clue.InstanceID)),
		walkerRow(t, w, 0, 1, venserPlus+" targeting Mountain", cardTarget(mountain.InstanceID)),
		walkerRow(t, w, 0, 1, venserPlus+" targeting Cloudblazer", cardTarget(blazer.InstanceID)))
}

// TestOwnDelayedFlickerRepeatsEnters is #8029's Venser row: the +2 at the
// bot's own Cloudblazer draws two again at the end step, at a Mountain it
// gains nothing, and at a Clue token it loses the Clue (CR 111.7). Off,
// the three picks tie at the flat own-permanent price.
func TestOwnDelayedFlickerRepeatsEnters(t *testing.T) {
	const onBlazer = venserPlus + " targeting Cloudblazer"
	in := venserTable(t, true)
	off := heuristic.DefaultConfig()
	off.OwnDelayedFlickersPriced = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got == onBlazer {
		t.Fatalf("with OwnDelayedFlickersPriced off the heuristic chose %q already: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != onBlazer {
		t.Errorf("Cloudblazer's enters trigger fires again at the end step; the heuristic chose %q, want the +2 on Cloudblazer", got)
	}
}

// TestOwnDelayedFlickerOfATokenCostsIt: with only the Clue and the
// Mountain on offer the +2 does not take the Clue, which never comes back.
func TestOwnDelayedFlickerOfATokenCostsIt(t *testing.T) {
	in := venserTable(t, true)
	in.Moves = in.Moves[:3]
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == venserPlus+" targeting Clue" {
		t.Errorf("the heuristic exiled its own Clue token with Venser's +2 (%q); a token never returns", got)
	}
}

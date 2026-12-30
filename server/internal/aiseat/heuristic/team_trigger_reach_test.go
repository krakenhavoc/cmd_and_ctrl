package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// team_trigger_reach_test.go pins #10272 (data181, Emperor seed
// 18120800): two of the bot's own trigger picks that #8643's seam never
// read, so every candidate was the flat +0.40 and the tie went to the
// first listed, its own side's permanent.

// gristSource is Grist, the Hunger Tide as the wire shows it: its −2's
// reflexive destroy is declared on an ACTIVATED row's sacrifice payoff,
// and Grist has no triggered row.
func gristSource(id string) protocol.CardView {
	purpose := &protocol.PurposeView{SacrificePayoff: &protocol.SacrificePayoffView{DestroysCreatureOrPlaneswalker: true}}
	label := "−2: You may sacrifice a creature. When you do, destroy target creature or planeswalker."
	return creature(id, 0, "Grist, the Hunger Tide", 0, 0, func(c *protocol.CardView) {
		c.TypeLine, c.ManaCost = "Legendary Planeswalker — Grist", "{1}{B}{G}"
		c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 1, Label: label, Ref: "own:1", Purpose: purpose}}
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: label, Purpose: purpose}}
	})
}

// Round 9, decision seq 3779: Grist's reflexive destroy (CR 603.12) had
// to take a permanent of its own side: seat 2's range of influence held
// no opposing creature or planeswalker. All 15 picks were +0.40, and it
// took the first listed, Gonti, Canny Acquisitor, its emperor's
// commander. It now takes the cheapest loss, the emperor's Eldrazi Scion.
func TestGristsForcedReflexiveDestroyTakesTheCheapestOfItsTeam(t *testing.T) {
	grist := gristSource(cardID(1))
	gonti := creature(cardID(2), 1, "Gonti, Canny Acquisitor", 5, 5, func(c *protocol.CardView) {
		c.TypeLine, c.ManaCost, c.IsCommander = "Legendary Creature — Aetherborn Rogue", "{2}{U}{B}", true
	})
	scion := creature(cardID(3), 1, "Eldrazi Scion", 1, 1, func(c *protocol.CardView) {
		c.TypeLine, c.ManaCost, c.IsToken = "Token Creature — Eldrazi Scion", "", true
	})
	v := newView(emperorSeats(), withBattlefield(grist, gonti, scion), withTurn(9, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "pick", Kind: "pick_target", Chooser: seatID(0).String(), Reason: "target creature or planeswalker",
			Source: grist.InstanceID, PickTarget: &protocol.LegalTargetsView{Min: 1, Max: 1},
		}))
	in := input(0, v,
		choiceMove(t, 0, "pick", "the emperor's Gonti", map[string]any{"target": cardTarget(gonti.InstanceID)}),
		choiceMove(t, 0, "pick", "the emperor's Scion", map[string]any{"target": cardTarget(scion.InstanceID)}),
	)
	if got := chose(t, in, decide(t, triggerLossPolicy(true), in)); got != "the emperor's Scion" {
		t.Errorf("chose %q, want the emperor's Scion, the smallest loss", got)
	}
}

// A free-for-all table: with only its own commander and its own token to
// take, the forced destroy takes the token.
func TestGristsForcedReflexiveDestroyTakesItsCheapestOwn(t *testing.T) {
	grist := gristSource(cardID(1))
	cmdr := creature(cardID(2), 0, "Atraxa, Praetors' Voice", 4, 4, func(c *protocol.CardView) {
		c.TypeLine, c.ManaCost, c.IsCommander = "Legendary Creature — Phyrexian Angel Horror", "{G}{W}{U}{B}", true
	})
	tok := creature(cardID(3), 0, "Zombie", 2, 2, func(c *protocol.CardView) {
		c.TypeLine, c.ManaCost, c.IsToken = "Token Creature — Zombie", "", true
	})
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withBattlefield(grist, cmdr, tok), withTurn(9, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "pick", Kind: "pick_target", Chooser: seatID(0).String(), Reason: "target creature or planeswalker",
			Source: grist.InstanceID, PickTarget: &protocol.LegalTargetsView{Min: 1, Max: 1},
		}))
	in := input(0, v,
		choiceMove(t, 0, "pick", "its own commander", map[string]any{"target": cardTarget(cmdr.InstanceID)}),
		choiceMove(t, 0, "pick", "its own token", map[string]any{"target": cardTarget(tok.InstanceID)}),
	)
	if got := chose(t, in, decide(t, triggerLossPolicy(true), in)); got != "its own token" {
		t.Errorf("chose %q, want its own token, the smaller loss", got)
	}
}

// uginOnStack is Ugin, Eye of the Storms being cast: its cast trigger's
// source is the spell on the stack, not a permanent.
func uginOnStack(id string) protocol.CardView {
	return protocol.CardView{
		InstanceID: id, Name: "Ugin, Eye of the Storms", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Legendary Planeswalker — Ugin", ManaCost: "{7}", KnownByYou: true,
	}
}

// uginPick is the bot's pick for Ugin's cast trigger, as the engine keys
// it, on the given seats and battlefield.
func uginPick(seats []protocol.PlayerView, ugin protocol.CardView, bf ...protocol.CardView) protocol.GameView {
	key := "5c58353a-fd60-4528-bf0d-669626cda0b2|triggered|0|Ugin, Eye of the Storms — exile a colored permanent|step0"
	return newView(seats, withBattlefield(bf...), withStack(ugin), withTurn(10, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "pick", Kind: "pick_target", Chooser: seatID(0).String(), Reason: "up to one target permanent that's one or more colors",
			Source: ugin.InstanceID, SharedTargetKey: key, PickTarget: &protocol.LegalTargetsView{Min: 0, Max: 1},
		}))
}

func kiora(id string, controller int) protocol.CardView {
	return creature(id, controller, "Kiora, Behemoth Beckoner", 0, 0, func(c *protocol.CardView) {
		c.TypeLine, c.ManaCost, c.Colors = "Legendary Planeswalker — Kiora", "{2}{G/U}", []string{"G", "U"}
	})
}

// With an opposing colored permanent on offer, Ugin's cast exile takes
// it over the bot's own.
func TestUginsCastExileSparesItsOwnPlaneswalker(t *testing.T) {
	ugin := uginOnStack(cardID(1))
	mine := kiora(cardID(2), 0)
	theirs := creature(cardID(3), 3, "Silver-Fur Master", 2, 2, func(c *protocol.CardView) { c.Colors = []string{"U", "B"} })
	in := input(0, uginPick(emperorSeats(), ugin, mine, theirs),
		choiceMove(t, 0, "pick", "its own Kiora", map[string]any{"target": cardTarget(mine.InstanceID)}),
		choiceMove(t, 0, "pick", "the opposing creature", map[string]any{"target": cardTarget(theirs.InstanceID)}),
		noPick(t),
	)
	if got := chose(t, in, decide(t, triggerLossPolicy(true), in)); got != "the opposing creature" {
		t.Errorf("chose %q, want the opposing creature", got)
	}
}

// Round 10, decision seq 4201: every colored permanent in reach was its
// own or its emperor's, and the cast exile took the first listed, its own
// Kiora, at +0.40. "Up to one" now takes nothing.
func TestUginsCastExileTakesNothingFromItsOwnTeam(t *testing.T) {
	ugin := uginOnStack(cardID(1))
	mine := kiora(cardID(2), 0)
	emperors := creature(cardID(3), 1, "Thieving Varmint", 2, 2, func(c *protocol.CardView) { c.Colors = []string{"U"} })
	in := input(0, uginPick(emperorSeats(), ugin, mine, emperors),
		choiceMove(t, 0, "pick", "its own Kiora", map[string]any{"target": cardTarget(mine.InstanceID)}),
		choiceMove(t, 0, "pick", "the emperor's creature", map[string]any{"target": cardTarget(emperors.InstanceID)}),
		noPick(t),
	)
	if got := chose(t, in, decide(t, triggerLossPolicy(true), in)); got != noTarget {
		t.Errorf("chose %q, want no target", got)
	}
	// Off, the pick keeps its old flat price and the tie takes the first.
	if got := chose(t, in, decide(t, triggerLossPolicy(false), in)); got != "its own Kiora" {
		t.Errorf("switch off chose %q, want the tie's first pick; the test no longer shows the difference", got)
	}
}

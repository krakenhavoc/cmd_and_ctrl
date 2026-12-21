package heuristic_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// free_before_hold_test.go is #7060's Config.FreeBeforeHold
// (free_before_hold.go). Each test fails with the switch off.

func noFreeBeforeHold() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.FreeBeforeHold = false
	return heuristic.NewWithConfig(c)
}

// plusWalker is a planeswalker of seat 0's whose +1 makes `tokens` 1/1
// creature tokens.
func plusWalker(id, name string, tokens int) protocol.CardView {
	one := 1
	return protocol.CardView{
		InstanceID: id, Name: name,
		Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Legendary Planeswalker — Test", ManaCost: "{4}{W}{W}",
		KnownByYou: true, Counters: map[string]int{"loyalty": 4},
		ActivatedAbilities: []protocol.ActivatedAbilityView{{
			Index: 0, Ref: "own:0", Label: "+1: Create creature tokens.", LoyaltyCost: &one,
			Purpose: &protocol.PurposeView{Tokens: tokens, CreatureTokens: tokens, CreatureTokenPower: 1, CreatureTokenToughness: 1},
		}},
	}
}

func plusMove(t *testing.T, w protocol.CardView, label string) legal.Move {
	t.Helper()
	return legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: label, Source: uuid.MustParse(w.InstanceID),
		Params: mustJSON(t, map[string]any{"source_card_id": w.InstanceID, "ability_index": 0}),
		Cost:   &legal.MoveCost{Loyalty: 1},
	}
}

// checkFreeBeforeHold asserts the switch off passes with a hold and on
// activates `label` first, naming the hold.
func checkFreeBeforeHold(t *testing.T, in aiseat.Input, label string) {
	t.Helper()
	d := decide(t, noFreeBeforeHold(), in)
	if got := chose(t, in, d); got != "Pass priority" {
		t.Fatalf("with FreeBeforeHold off chose %q (%q), want the hold's pass: the test shows nothing", got, d.Reason)
	}
	held := d.Reason
	d = decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != label {
		t.Fatalf("chose %q (%q), want %q before the hold", got, d.Reason, label)
	}
	if !strings.HasSuffix(d.Reason, held) {
		t.Errorf("reason %q does not keep the hold's %q", d.Reason, held)
	}
}

// judged16 65d743b3-1024 (T1 81111, turn 28): esper-control holds
// Archivist of Oghma, a flash creature, for the opponents' turns and
// passed with Elspeth, Sun's Champion's +1 unused.
func TestLoyaltyAbilityBeforeAHeldFlashCreature(t *testing.T) {
	elspeth := plusWalker(cardID(1), "Elspeth, Sun's Champion", 1)
	const label = "Elspeth, Sun's Champion: +1: Create three 1/1 white Soldier creature tokens."
	in := flashTable(t, commando(cardID(20)), 0, "precombat_main", elspeth)
	in.Moves = append(in.Moves, plusMove(t, elspeth, label))
	checkFreeBeforeHold(t, in, label)
}

// judged16 3bde76d6-794 (T4 81412, turn 21): orzhov-aristocrats held 4
// mana up and passed with Sorin, Lord of Innistrad's +1 unused. Here
// the hold is Teferi's Protection against an attack that could kill.
func TestLoyaltyAbilityBeforeHoldingUpMana(t *testing.T) {
	sorin := plusWalker(cardID(2), "Sorin, Lord of Innistrad", 1)
	const label = "Sorin, Lord of Innistrad: +1: Create a 1/1 black Vampire creature token with lifelink."
	giants := []protocol.CardView{creature(cardID(5), 1, "Giant", 6, 6), creature(cardID(6), 1, "Giant", 6, 6), sorin}
	in := holdUpTable(t, shield(cardID(20)), 10, giants...)
	in.Moves = append(in.Moves, plusMove(t, sorin, label))
	checkFreeBeforeHold(t, in, label)
}

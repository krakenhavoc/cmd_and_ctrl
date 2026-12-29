package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// boast_eot_test.go is data164's boast bar (boast_eot.go).

const liberatorBoast = "Fearless Liberator: Boast — {2}{R}: Create a 2/1 red Dwarf Berserker creature token."

// liberatorTable is seat 0 with an attacking Fearless Liberator and three
// untapped Mountains, in seat `active`'s `step`, offered the boast. With
// blocked set, a 3/3 of seat 1's blocks it. hand is seat 0's hand.
func liberatorTable(t *testing.T, active int, step string, blocked string, hand ...protocol.CardView) aiseat.Input {
	t.Helper()
	lib := creature(cardID(1), 0, "Fearless Liberator", 2, 1)
	lib.TypeLine = "Creature — Dwarf Berserker"
	lib.AttackingTarget = seatID(1).String()
	lib.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: "Boast — {2}{R}: Create a 2/1 red Dwarf Berserker creature token.", ManaCost: "{2}{R}",
		Purpose: &protocol.PurposeView{Answers: &[]string{"makes_blocker"}},
	}}
	cards := []protocol.CardView{lib, land(cardID(90), 0), land(cardID(91), 0), land(cardID(92), 0)}
	if blocked != "" {
		z := creature(cardID(20), 1, "Zombie", 3, 3)
		z.BlockingTarget = lib.InstanceID
		cards = append(cards, z)
	}
	seat0 := newSeat(0)
	if len(hand) > 0 {
		seat0 = newSeat(0, withHand(hand...))
	}
	v := newView(
		[]protocol.PlayerView{seat0, newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4))},
		withBattlefield(cards...), withTurn(8, active, step),
	)
	v.Turn.PriorityHolder = 0
	boast := legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: liberatorBoast, Source: uuid.MustParse(lib.InstanceID),
		Params: mustJSON(t, map[string]any{"source_card_id": lib.InstanceID, "ability_index": 0}),
		Cost:   &legal.MoveCost{Mana: "{2}{R}"},
	}
	return input(0, v, passMove(0), boast)
}

// The logged miss: blocked to death, and later in the end step, the
// attack's boast is spent with mana nothing else wants. Without the
// switch the heuristic passes, as it did in all 35 windows it was offered.
func TestBoastIsUsedBeforeItIsLost(t *testing.T) {
	for _, tc := range []struct{ step, blocked string }{
		{"declare_blockers", "blocked"}, {"combat_damage", "blocked"}, {"declare_blockers", ""}, {"end", ""},
	} {
		in := liberatorTable(t, 0, tc.step, tc.blocked)
		off := heuristic.DefaultConfig()
		off.LoyaltyInEndStep = false
		if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "Pass priority" {
			t.Fatalf("%s %s: without the switch the heuristic chose %q: the test shows nothing", tc.step, tc.blocked, got)
		}
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != liberatorBoast {
			t.Errorf("%s %s: the heuristic chose %q, want the boast", tc.step, tc.blocked, got)
		}
	}
}

// Before blocks the bot waits: the boast stays on offer for the rest of
// the turn, and the blocks may yet make it the last chance.
func TestBoastWaitsForTheBlocks(t *testing.T) {
	in := liberatorTable(t, 0, "declare_attackers", "")
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("in the declare attackers step the heuristic chose %q, want to wait", got)
	}
}

// The bar is for spare mana only: a creature in hand that the three
// Mountains would cast after combat keeps the mana.
func TestBoastKeepsTheMainPhasesMana(t *testing.T) {
	bear := creature(cardID(40), 0, "Hill Giant", 3, 3)
	bear.ManaCost = "{3}{R}"
	ogre := creature(cardID(41), 0, "Ogre", 3, 3)
	ogre.ManaCost = "{2}{R}"
	in := liberatorTable(t, 0, "declare_blockers", "", ogre, bear)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("with a three-mana creature in hand the heuristic chose %q, want to keep the mana for it", got)
	}
}

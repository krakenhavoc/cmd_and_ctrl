package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// idle_crew_test.go — #6615. A seat with Thopter Fabricator crewed it
// 26 times in an opponent's end step, a fresh Thopter each time, until
// the CR 732 breaker named the Crew ability and the lockstep table
// stopped. A crew that can neither attack nor block this turn is now
// priced below passing.

// vehicle is a Thopter Fabricator as the wire sends it: a non-creature
// artifact with a Crew 2 row. crewed makes it the creature crewing made.
func vehicle(id string, controller int, crewed bool) protocol.CardView {
	c := protocol.CardView{
		InstanceID: id, Name: "Thopter Fabricator", TypeLine: "Artifact — Vehicle",
		Owner: seatID(controller).String(), Controller: seatID(controller).String(),
		ManaCost: "{2}{U}", Power: 4, Toughness: 4, KnownByYou: true,
		ActivatedAbilities: []protocol.ActivatedAbilityView{{Index: 0, Ref: "own:0", Label: "Crew 2", CrewCost: 2}},
	}
	if crewed {
		c.TypeLine = "Artifact Creature — Vehicle"
	}
	return c
}

func crewMove(t *testing.T, seat int, src, crew string) legal.Move {
	return legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(seat), Kind: legal.KindActivate,
		Label: "Thopter Fabricator: Crew 2", Source: uuid.MustParse(src),
		Params: mustJSON(t, map[string]any{"source_card_id": src, "ability_index": 0, "crew_ids": []string{crew}}),
	}
}

func TestTheBotDoesNotCrewWithNoCombatLeft(t *testing.T) {
	for _, tc := range []struct {
		name     string
		active   int
		step     string
		crewed   bool
		upcoming []string
	}{
		{"an opponent's end step", 1, "end", false, []string{"cleanup"}},
		{"an opponent's postcombat main", 1, "postcombat_main", false, []string{"end", "cleanup"}},
		{"its own end step", 0, "end", false, []string{"cleanup"}},
		{"its own declare blockers", 0, "declare_blockers", false, []string{"first_strike_damage", "combat_damage", "end_combat", "postcombat_main", "end", "cleanup"}},
		{"a Vehicle crewed already", 0, "begin_combat", true, []string{"declare_attackers", "declare_blockers", "combat_damage", "end_combat", "postcombat_main", "end", "cleanup"}},
	} {
		v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
			withBattlefield(vehicle(cardID(1), 0, tc.crewed), creature(cardID(2), 0, "Thopter", 2, 2), creature(cardID(5), 1, "Bear", 2, 2)),
			withTurn(8, tc.active, tc.step), withUpcoming(tc.upcoming...))
		v.Turn.PriorityHolder = 0
		in := input(0, v, passMove(0), crewMove(t, 0, cardID(1), cardID(2)))
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != passMove(0).Label {
			t.Errorf("%s: the bot chose %q: a crew there can neither attack nor block (#6615)", tc.name, got)
		}
	}
}

// The controls: the rule is about the combat left, not about crew. Off,
// the bot takes the end-step crew as before; on, a crew before its own
// attack is still on offer to the rest of the policy.
func TestTheIdleCrewPriceIsAboutTheCombatLeft(t *testing.T) {
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(vehicle(cardID(1), 0, false), creature(cardID(2), 0, "Thopter", 2, 2), creature(cardID(5), 1, "Bear", 2, 2)),
		withTurn(8, 1, "end"), withUpcoming("cleanup"))
	v.Turn.PriorityHolder = 0
	move := crewMove(t, 0, cardID(1), cardID(2))
	in := input(0, v, passMove(0), move)
	off := withConfig(func(c *heuristic.Config) { c.PriceIdleCrew = false })
	if got := chose(t, in, decide(t, off, in)); got != move.Label {
		t.Fatalf("with PriceIdleCrew off the bot chose %q; the control needs the old end-step crew", got)
	}

	before := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(vehicle(cardID(1), 0, false), creature(cardID(2), 0, "Thopter", 2, 2), creature(cardID(5), 1, "Bear", 2, 2)),
		withTurn(8, 0, "begin_combat"), withUpcoming("declare_attackers", "declare_blockers", "combat_damage", "end_combat", "postcombat_main", "end", "cleanup"))
	in = input(0, before, passMove(0), move)
	on := heuristic.New()
	offP := withConfig(func(c *heuristic.Config) { c.PriceIdleCrew = false })
	if got, want := chose(t, in, decide(t, on, in)), chose(t, in, decide(t, offP, in)); got != want {
		t.Errorf("before its own attack the bot chose %q with the price on and %q with it off: the price must not touch a crew that can attack", got, want)
	}
}

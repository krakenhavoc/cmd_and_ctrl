package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// protection_combat_color_test.go is #7641's Config.ProtectionReadsCombat:
// the colour of a protection grant on a creature in combat comes from the
// opponent it is fighting, not from the biggest permanent on the table.

func protectionPick(t *testing.T, on bool, step string, seats []protocol.PlayerView, items []protocol.StackItemView, stack []protocol.CardView, cards ...protocol.CardView) string {
	t.Helper()
	mother := colored(creature(cardID(1), 0, "Mother", 1, 1, tapped()), "W")
	grant := protocol.StackItemView{ID: "grant", Kind: "activated", Controller: seatID(0).String(), Owner: seatID(0).String(),
		SourceCardID: mother.InstanceID, Targets: []protocol.TargetRefView{{Kind: "card", ID: cardID(2)}}}
	v := newView(seats,
		withBattlefield(append([]protocol.CardView{mother}, cards...)...),
		withStack(stack...), withStackItems(append(items, grant)...),
		withTurn(3, 0, step),
		withChoice(protocol.PendingChoiceView{ID: colorChoiceID, Kind: "choose_color",
			Chooser: seatID(0).String(), FromPlayer: seatID(0).String(), Count: 1, Source: mother.InstanceID,
			Reason: "choose a color", ColorOptions: []string{"W", "U", "B", "R", "G"}, ColorPurpose: "protect"}))
	cfg := heuristic.DefaultConfig()
	cfg.ProtectionReadsCombat = on
	in := input(0, v, colorMoves(t, 0)...)
	return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

func TestProtectionColourReadsTheCombat(t *testing.T) {
	hero := func(opts ...cardOpt) protocol.CardView {
		return colored(creature(cardID(2), 0, "Hero", 4, 4, opts...), "W")
	}
	// Seat 2's blue 7/7 is the biggest permanent, and in no combat here.
	leviathan := colored(creature(cardID(3), 2, "Leviathan", 7, 7), "U")
	forest := land(cardID(4), 1, func(c *protocol.CardView) {
		c.Name, c.TypeLine = "Forest", "Basic Land — Forest"
		c.ManaAbilities = []protocol.ManaAbilityView{{TapCost: true, Produced: "{G}"}}
	})
	blackItem := func(target string) ([]protocol.StackItemView, []protocol.CardView) {
		return []protocol.StackItemView{{ID: "murder", Kind: "spell", Controller: seatID(2).String(), Owner: seatID(2).String(),
				SourceCardID: cardID(9), Targets: []protocol.TargetRefView{{Kind: "card", ID: target}}}},
			[]protocol.CardView{colored(spell(cardID(9), 2, "Murder", "{1}{B}{B}"), "B")}
	}
	seats := []protocol.PlayerView{newSeat(0), newSeat(1, withHandCount(3)), newSeat(2, withHandCount(3))}
	redBlocker := colored(creature(cardID(5), 1, "Ogre", 3, 3), "R")
	atHero, murder := blackItem(cardID(2))
	atMother, _ := blackItem(cardID(1))

	for _, tc := range []struct {
		name    string
		step    string
		items   []protocol.StackItemView
		stack   []protocol.CardView
		cards   []protocol.CardView
		on, off string
	}{
		{"the defender's untapped blocker", "declare_attackers", nil, nil,
			[]protocol.CardView{hero(attacking(1)), leviathan, redBlocker}, "choose R", "choose U"},
		{"the defender's open mana", "declare_attackers", nil, nil,
			[]protocol.CardView{hero(attacking(1)), leviathan, forest}, "choose G", "choose U"},
		{"the attacker it blocks", "declare_blockers", nil, nil,
			[]protocol.CardView{hero(blocking(cardID(5))), leviathan,
				colored(creature(cardID(5), 1, "Ogre", 3, 3, attacking(0), tapped()), "R")}, "choose R", "choose U"},
		{"removal aimed at it, ahead of the blocker", "declare_attackers", atHero, murder,
			[]protocol.CardView{hero(attacking(1)), leviathan, redBlocker}, "choose B", "choose B"},
		{"removal aimed at another creature", "declare_attackers", atMother, murder,
			[]protocol.CardView{hero(attacking(1)), leviathan, redBlocker}, "choose R", "choose B"},
		// Out of combat the rule does not apply.
		{"a creature at home", "declare_attackers", nil, nil,
			[]protocol.CardView{hero(), leviathan, redBlocker, forest}, "choose U", "choose U"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := protectionPick(t, true, tc.step, seats, tc.items, tc.stack, tc.cards...); got != tc.on {
				t.Errorf("with the switch %q, want %q", got, tc.on)
			}
			if got := protectionPick(t, false, tc.step, seats, tc.items, tc.stack, tc.cards...); got != tc.off {
				t.Errorf("without the switch %q, want %q", got, tc.off)
			}
		})
	}
}

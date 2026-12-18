package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// fling_kill_test.go is #6724's Config.FlingKills, cut down from
// judged-2a7bade5-1417-s0: Ziatora's end step over Birds of Paradise, a
// 5/5 and a 4/4, with an opponent at 2.

const ziatoraReason = "Ziatora, the Incinerator — sacrifice another creature to deal damage equal to its power and make three Treasures?"

func noFlingKills() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.FlingKills = false
	return heuristic.NewWithConfig(c)
}

func ziatoraInput(t *testing.T, oppLife int, reason string) func(*heuristic.Policy) string {
	t.Helper()
	zia := creature(cardID(1), 0, "Ziatora, the Incinerator", 6, 6)
	birds := creature(cardID(2), 0, "Birds of Paradise", 0, 1)
	// Jegantha is a 5/5 that taps for five mana: worth more than the
	// flyer, though its body is bigger and it is tapped.
	big := creature(cardID(3), 0, "Jegantha, the Wellspring", 5, 5, tapped(), func(c *protocol.CardView) {
		c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{W}{U}{B}{R}{G}"}}
	})
	dragon := creature(cardID(4), 0, "Lurking Green Dragon", 4, 4, func(c *protocol.CardView) { c.Abilities = []string{"flying"} })
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(oppLife)), newSeat(2)},
		withBattlefield(zia, birds, big, dragon),
		withTurn(9, 0, "end"),
		withChoice(protocol.PendingChoiceView{
			ID: "zia", Kind: "own_permanents", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
			Source: zia.InstanceID, Reason: reason,
			Options: []protocol.CardView{birds, big, dragon}, ChooseMax: 1,
		}))
	in := input(0, v,
		choiceMove(t, 0, "zia", "choose nothing", map[string]any{}),
		choiceMove(t, 0, "zia", "choose Birds", map[string]any{"card_ids": []string{birds.InstanceID}}),
		choiceMove(t, 0, "zia", "choose Jegantha", map[string]any{"card_ids": []string{big.InstanceID}}),
		choiceMove(t, 0, "zia", "choose Dragon", map[string]any{"card_ids": []string{dragon.InstanceID}}),
	)
	return func(p *heuristic.Policy) string { return chose(t, in, decide(t, p, in)) }
}

func TestZiatoraFlingsTheCheapestCreatureThatKills(t *testing.T) {
	pick := ziatoraInput(t, 4, ziatoraReason)
	if got := pick(heuristic.New()); got != "choose Dragon" {
		t.Errorf("the heuristic chose %q, want the 4/4 that kills the seat at 4", got)
	}
	if got := pick(noFlingKills()); got != "choose nothing" {
		t.Errorf("with FlingKills off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

func TestZiatoraKeepsItsCreaturesWhenNoFlingKills(t *testing.T) {
	if got := ziatoraInput(t, 6, ziatoraReason)(heuristic.New()); got != "choose nothing" {
		t.Errorf("no creature kills the seat at 6, but the heuristic chose %q", got)
	}
}

func TestACreatureOnlyFlingIsNotAKill(t *testing.T) {
	bolg := "Bolg of the North — sacrifice another creature to deal damage equal to its power to another target creature?"
	if got := ziatoraInput(t, 2, bolg)(heuristic.New()); got != "choose nothing" {
		t.Errorf("Bolg's damage goes to a creature, but the heuristic chose %q", got)
	}
}

package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// mv_animate_equipment_test.go pins #10153 (data169): Karn, the Great
// Creator's +1 at the bot's own or its teammate's attached Equipment is
// priced below no pick, because the animated Equipment falls off its
// creature (CR 301.5c, CR 704.5n).

func noMVAnimateTappedOwn(c *heuristic.Config) { c.ManaValueAnimateTappedOwn = false }

// bootsOn is a Swiftfoot Boots that seat controls, attached to host.
func bootsOn(seat int, id, host string) protocol.CardView {
	c := artifactOf(seat, id, "Swiftfoot Boots", "{2}")
	c.TypeLine = "Artifact — Equipment"
	c.AttachedTo = &protocol.TargetRefView{Kind: "card", ID: host}
	return c
}

// karnAt is Karn's +1 activated by seat, at target or at nothing.
func karnAt(t *testing.T, seat int, src string, target *protocol.CardView) legal.Move {
	params := map[string]any{"source_card_id": src, "ability_index": 0, "ref": "own:0"}
	label := "Karn, the Great Creator: " + karnPlusOne
	if target != nil {
		params["targets"] = []map[string]string{{"kind": "card", "id": target.InstanceID}}
		label += " targeting " + target.Name
	}
	return activate(t, seat, src, label, params)
}

// karnEmperorInput is the captured window: the emperor (seat 1) holds
// Karn, and its general (seat 0) has Swiftfoot Boots on its creature.
func karnEmperorInput(t *testing.T) aiseat.Input {
	k := karn(cardID(1))
	k.Owner, k.Controller = seatID(1).String(), seatID(1).String()
	bear := creature(cardID(2), 0, "Grizzly Bears", 2, 2)
	boots := bootsOn(0, cardID(3), bear.InstanceID)
	v := newView(emperorSeats(), withBattlefield(k, bear, boots), withTurn(37, 1, "precombat_main"))
	v.Turn.PriorityHolder = 1
	return input(1, v, passMove(1), karnAt(t, 1, k.InstanceID, nil), karnAt(t, 1, k.InstanceID, &boots))
}

// Seed 16920604, round 7, seq 2330: the emperor's +1 went at its
// general's Swiftfoot Boots (+1.10) over no pick (+0.70), and the Boots
// fell off the general's creature.
func TestKarnPlusOneLeavesTheTeammatesBootsOnItsCreature(t *testing.T) {
	in := karnEmperorInput(t)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Karn, the Great Creator: "+karnPlusOne {
		t.Errorf("the heuristic chose %q, want the +1 with no target", got)
	}
	if got := chose(t, in, decide(t, withConfig(noMVAnimateTappedOwn), in)); got != "Karn, the Great Creator: "+karnPlusOne+" targeting Swiftfoot Boots" {
		t.Errorf("with the switch off the heuristic chose %q, want the old pick, the teammate's Boots", got)
	}
}

// The bot's own Boots on its own creature, at a free-for-all table.
func TestKarnPlusOneLeavesTheBotsOwnBootsOnItsCreature(t *testing.T) {
	bear := creature(cardID(2), 0, "Grizzly Bears", 2, 2)
	boots := bootsOn(0, cardID(3), bear.InstanceID)
	k := karn(cardID(1))
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(k, bear, boots), withTurn(35, 0, "precombat_main"))
	v.Turn.PriorityHolder = 0
	in := input(0, v, passMove(0), karnMove(t, k.InstanceID, nil), karnMove(t, k.InstanceID, &boots))
	none := rankValue(t, heuristic.New(), in, "Karn, the Great Creator: "+karnPlusOne)
	on := rankValue(t, heuristic.New(), in, "Karn, the Great Creator: "+karnPlusOne+" targeting Swiftfoot Boots")
	if on >= none {
		t.Errorf("the bot's own attached Boots: %.2f, no pick %.2f; want below no pick", on, none)
	}
}

// Guard: the bot's own Boots attached to nothing keep the ordinary price,
// a body that can attack or block, as an untapped Sol Ring does.
func TestKarnPlusOneStillAnimatesTheBotsUnattachedBoots(t *testing.T) {
	boots := artifactOf(0, cardID(2), "Swiftfoot Boots", "{2}")
	boots.TypeLine = "Artifact — Equipment"
	in := karnInput(t, boots)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Karn, the Great Creator: "+karnPlusOne+" targeting Swiftfoot Boots" {
		t.Errorf("the heuristic chose %q, want the +1 at the unattached Boots", got)
	}
}

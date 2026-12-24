package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attach_turn_creature_test.go — #7833: an Equipment's host that is a
// creature only until this turn ends keeps it for this turn's attack
// only.

// thisTurnOnly marks a permanent a creature only until this turn ends.
func thisTurnOnly() cardOpt {
	return func(c *protocol.CardView) { c.CreatureThisTurnOnly = true }
}

// judged58's judged-33aa5414-1133-s3 (seed 8058301, round 7), cut down:
// blc-animated-army's Lightning Greaves went on Ghirapur Orrery, a 4/4
// with indestructible and haste on Bello's turn only, over Bello, the
// commander that animates it.
func belloGreaves(orreryTemporary bool) protocol.GameView {
	orrery := []cardOpt{keywords("indestructible", "haste")}
	if orreryTemporary {
		orrery = append(orrery, thisTurnOnly())
	}
	o := creature(cardID(2), 0, "Ghirapur Orrery", 4, 4, orrery...)
	o.TypeLine = "Artifact Creature — Elemental"
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(
			o,
			creature(cardID(1), 0, "Bello, Bard of the Brambles", 3, 3, commander()),
			liveGreaves(cardID(4)),
			creature(cardID(20), 1, "Grizzly Bears", 2, 2),
			land(cardID(10), 0),
		))
	return v
}

func TestGreavesSkipsAHostThatIsACreatureThisTurnOnly(t *testing.T) {
	v := belloGreaves(true)
	in := input(0, v, passMove(0),
		equipOnto(t, cardID(4), cardID(2), "Orrery"),
		equipOnto(t, cardID(4), cardID(1), "Bello"))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Equip onto Bello" {
		t.Errorf("the bot chose %q: the Orrery stops being a creature at the end of Bello's turn and the Greaves fall off (#7833)", got)
	}
	c := heuristic.DefaultConfig()
	c.AttachHostsLastTheTurn = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(c), in)); got != "Equip onto Orrery" {
		t.Errorf("with AttachHostsLastTheTurn off the bot chose %q, want the judged window's Orrery", got)
	}
}

// A printed artifact creature of the same size keeps the Greaves: only
// the flag changes the pick.
func TestGreavesStillGoOnALastingArtifactCreature(t *testing.T) {
	v := belloGreaves(false)
	in := input(0, v, passMove(0),
		equipOnto(t, cardID(4), cardID(2), "Orrery"),
		equipOnto(t, cardID(4), cardID(1), "Bello"))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Equip onto Orrery" {
		t.Errorf("the bot chose %q: without the flag the bigger body keeps its shield price", got)
	}
}

// The audit's seed 7862000 game (blc-animated-army, turn 9): a Blood
// token's Equip {2} moved its +2/+0 off Bello onto Rolling Hamsphere, a
// 4/4 on Bello's turn only, where it falls off at the end of the turn.
// Cut down to a Craw Wurm the Wurm-sized move rule would let it go to.
func TestAnEquipmentStaysOffAHostThatIsACreatureThisTurnOnly(t *testing.T) {
	ham := creature(cardID(2), 0, "Rolling Hamsphere", 6, 4, keywords("indestructible", "haste"), thisTurnOnly())
	ham.TypeLine = "Artifact Creature — Elemental"
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(
			creature(cardID(1), 0, "Bello, Bard of the Brambles", 3, 3, commander()),
			ham,
			greaves(cardID(3), 0, attachedToCard(cardID(1))),
			land(cardID(10), 0),
		))
	move := equipMove(t, 0, cardID(3), cardID(2))
	in := input(0, v, passMove(0), move)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != passMove(0).Label {
		t.Errorf("the bot chose %q: the Hamsphere drops the Equipment when Bello's turn ends (#7833)", got)
	}
	c := heuristic.DefaultConfig()
	c.AttachHostsLastTheTurn = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(c), in)); got != move.Label {
		t.Errorf("with AttachHostsLastTheTurn off the bot chose %q, want the move the value rule allows", got)
	}
}

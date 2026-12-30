package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// host_attack_pump_test.go is Config.CommanderReadsHostPump (#10293): an
// opposing commander's next hit counts its Equipment's attack pump.

// ripperBoard is seed 13510202's round 5 in small: Satya, Aetherflux
// Genius (3/5, her attack gives {E}{E}) has dealt the bot `dealt`
// commander damage, Razorfield Ripper is attached to her, and her seat
// has `energy`. Her seat's 7/7 Hydra token outprices her when the pump
// isn't read. The bot on 26 holds a Murder.
func ripperBoard(t *testing.T, dealt, energy int, attached bool) aiseat.Input {
	t.Helper()
	satya := creature(cardID(1), 1, "Satya, Aetherflux Genius", 3, 5, commander(), keywords("menace", "haste"))
	satya.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "attacks",
		Purpose: &protocol.PurposeView{Fires: "self_attacks", Energy: 2}}}
	ripper := permanent(cardID(2), "Razorfield Ripper", "Artifact — Equipment Rhino")
	ripper.Controller, ripper.Owner = seatID(1).String(), seatID(1).String()
	ripper.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "You get {E}, then it gets +X/+X", HostTrigger: "attacks",
		Purpose: &protocol.PurposeView{Fires: "host_attacks", Energy: 1, AttackerPump: &protocol.PumpView{}, AttackerPumpPerEnergy: true}}}
	if attached {
		ripper.AttachedTo = &protocol.TargetRefView{Kind: "card", ID: satya.InstanceID}
	}
	hydra := creature(cardID(3), 1, "Hydra", 7, 7)
	hydra.IsToken = true
	bf := append([]protocol.CardView{satya, ripper, hydra}, manaLands(6, 0, 100)...)
	me := newSeat(0, withHand(mySorceryRemoval(cardID(20))))
	me.Life = 26
	me.CommanderDamage = map[string]int{satya.InstanceID: dealt}
	them := newSeat(1, withHandCount(2))
	them.Energy = energy
	v := newView([]protocol.PlayerView{me, them}, withBattlefield(bf...), withTurn(10, 0, "precombat_main"))
	return input(0, v, passMove(0),
		castMove(t, 0, cardID(20), "Murder Satya", cardTarget(satya.InstanceID)),
		castMove(t, 0, cardID(20), "Murder the Hydra", cardTarget(hydra.InstanceID)))
}

func hostPump(on bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.CommanderReadsHostPump = on
	return heuristic.NewWithConfig(c)
}

// 11 dealt, 5 energy: the attack makes X = 5 + 2 + 1 = 8, an 11-power hit
// and 22 commander damage. Removing Satya is the pick.
func TestRemovalGoesAtACommanderHerEquipmentPumpMakesLethal(t *testing.T) {
	in := ripperBoard(t, 11, 5, true)
	if got := chose(t, in, decide(t, hostPump(false), in)); got != "Murder the Hydra" {
		t.Fatalf("with CommanderReadsHostPump off the heuristic chose %q; the test no longer shows the difference", got)
	}
	if got := chose(t, in, decide(t, hostPump(true), in)); got != "Murder Satya" {
		t.Errorf("the heuristic chose %q with Ripper's +8/+8 making Satya's next hit lethal, want Satya", got)
	}
}

// Short of lethal, or with the Ripper unattached, the read is unchanged.
func TestHostPumpShortOfLethalChangesNothing(t *testing.T) {
	for _, tc := range []struct {
		name          string
		dealt, energy int
		attached      bool
	}{{"4 dealt", 4, 5, true}, {"no energy, 11 dealt", 11, 0, true}, {"unattached", 11, 5, false}} {
		in := ripperBoard(t, tc.dealt, tc.energy, tc.attached)
		if on, off := rankValue(t, hostPump(true), in, "Murder Satya"), rankValue(t, hostPump(false), in, "Murder Satya"); on != off {
			t.Errorf("%s: removing Satya priced %.3f with the switch, %.3f without; want the same", tc.name, on, off)
		}
	}
}

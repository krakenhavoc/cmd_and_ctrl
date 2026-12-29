package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crack_life_doublers_test.go — #10114 (Config.CrackBackLifeDoublers):
// the crack-back reads an opponent's swing under its own-turn life
// doublers and its lifelink drains.

func noCrackLifeDoublers() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.CrackBackLifeDoublers = false
	return heuristic.NewWithConfig(cfg)
}

// look29's seed 2929302 in small: the bot is on 20 with one ground
// blocker, a 4/4. mardu-vampires (on 30) swung last turn, so its two
// 5/5s and Bloodletter of Aclazotz (2/4 flier) are tapped through the
// bot's turn, and the 4/4 can hit mardu for 4 unblocked. Sent, it leaves
// mardu's swing at 12 printed, under 20, but Bloodletter doubles it to
// 24 on mardu's turn. At home it blocks a 5/5: 7 doubled is 14.
func TestTheBlockerStaysHomeUnderAnOwnTurnLifeDoubler(t *testing.T) {
	build := func(doubler bool) (protocol.GameView, []legal.Move) {
		bl := bloodletter(cardID(60), 1)
		if !doubler {
			bl.Purpose = nil
		}
		bl.Tapped = true
		brute := creature(cardID(61), 1, "Vampire Brute", 5, 5)
		brute.Tapped = true
		brute2 := creature(cardID(62), 1, "Vampire Brute", 5, 5)
		brute2.Tapped = true
		v := newView([]protocol.PlayerView{newSeat(0, withLife(20)), newSeat(1, withLife(30))},
			withBattlefield(
				creature(cardID(10), 0, "Siege Guard", 4, 4),
				bl, brute, brute2,
			), withTurn(20, 0, "declare_attackers"))
		return v, []legal.Move{passMove(0), attackMove(t, 0, cardID(10), 1)}
	}
	v, moves := build(true)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 0 {
		t.Fatalf("sent the lone blocker into a doubled crack-back of 24 at 20: %s", why)
	}
	v, moves = build(true)
	if i, why := decideOn(t, noCrackLifeDoublers(), v, moves...); i != 1 {
		t.Errorf("with CrackBackLifeDoublers off the 4/4 should attack as on develop: %s", why)
	}
	// Without the doubler the swing is 12 at 20: the attack is unchanged.
	v, moves = build(false)
	on, _ := decideOn(t, heuristic.New(), v, moves...)
	v, moves = build(false)
	off, _ := decideOn(t, noCrackLifeDoublers(), v, moves...)
	if on != off {
		t.Errorf("no doubler in play, but the attack changed: on %d, off %d", on, off)
	}
	if heuristic.BaselineConfig().CrackBackLifeDoublers || !heuristic.DefaultConfig().CrackBackLifeDoublers {
		t.Error("want CrackBackLifeDoublers on in DefaultConfig and off in BaselineConfig")
	}
}

// The drain half: the bot is on 20. One of the opponent's two 5/5s has
// lifelink, and it controls Vito, Thorn of the Dusk Rose (1/3) and
// Sanguine Bond. Sent, the 4/4 leaves 5 + 5 + 1 = 11 through, under 20,
// but the lifelinker's 5 come back once through Vito and once through
// the Bond: 21. At home it blocks the lifelinker, and 6 get through.
func TestTheBlockerStaysHomeAgainstALifelinkDrain(t *testing.T) {
	build := func(drain bool) (protocol.GameView, []legal.Move) {
		v1 := vito(cardID(60))
		v1.Controller = seatID(1).String()
		v1.Owner = v1.Controller
		v1.ActivatedAbilities = nil
		if !drain {
			v1.AbilityRows = nil
		}
		v1.Tapped = true
		brute := creature(cardID(61), 1, "Vampire Brute", 5, 5, keywords("lifelink"))
		brute.Tapped = true
		brute2 := creature(cardID(62), 1, "Vampire Brute", 5, 5)
		brute2.Tapped = true
		bond := protocol.CardView{InstanceID: cardID(63), Name: "Sanguine Bond", TypeLine: "Enchantment",
			Controller: v1.Controller, Owner: v1.Owner, ManaCost: "{3}{B}{B}", AbilityRows: v1.AbilityRows}
		v := newView([]protocol.PlayerView{newSeat(0, withLife(20)), newSeat(1, withLife(30))},
			withBattlefield(
				creature(cardID(10), 0, "Siege Guard", 4, 4),
				v1, brute, brute2, bond,
			), withTurn(20, 0, "declare_attackers"))
		return v, []legal.Move{passMove(0), attackMove(t, 0, cardID(10), 1)}
	}
	v, moves := build(true)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 0 {
		t.Fatalf("sent the lone blocker into a drained crack-back of 21 at 20: %s", why)
	}
	v, moves = build(true)
	if i, why := decideOn(t, noCrackLifeDoublers(), v, moves...); i != 1 {
		t.Errorf("with CrackBackLifeDoublers off the 4/4 should attack as on develop: %s", why)
	}
	v, moves = build(false)
	on, _ := decideOn(t, heuristic.New(), v, moves...)
	v, moves = build(false)
	off, _ := decideOn(t, noCrackLifeDoublers(), v, moves...)
	if on != off {
		t.Errorf("no drain row in play, but the attack changed: on %d, off %d", on, off)
	}
}

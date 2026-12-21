package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// race_power_test.go — #7064 (Config.RaceNeedsPower): the race and
// attrition plans keep a 0-power mana creature home.

func noRaceNeedsPower() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.RaceNeedsPower = false
	return heuristic.NewWithConfig(cfg)
}

// raceDeclared plays seat 0's declare-attackers step out with pol: each
// chosen attacker is marked attacking seat 1 and its move withdrawn,
// until the bot passes. It returns the names sent and the reasons.
func raceDeclared(t *testing.T, pol *heuristic.Policy, v protocol.GameView, ids []string) (sent []string, reasons []string) {
	t.Helper()
	left := append([]string(nil), ids...)
	for range ids {
		in := input(0, v, attackAll(t, left)...)
		d := decide(t, pol, in)
		if d.Index == 0 {
			break
		}
		i := indexOfCard(v, in.Moves[d.Index])
		c := &v.Battlefield.Cards[i]
		c.AttackingTarget = seatID(1).String()
		c.Tapped = true
		sent = append(sent, c.Name)
		reasons = append(reasons, d.Reason)
		for j, id := range left {
			if id == c.InstanceID {
				left = append(left[:j], left[j+1:]...)
				break
			}
		}
	}
	return sent, reasons
}

// judged16 `48a95535-836` in small: Birds of Paradise is the attacker no
// blocker can answer, so evasiveFirst tried it first, and the race sent
// it beside the Drake the race is built on. It deals nothing.
func TestRaceKeepsAZeroPowerManaCreatureHome(t *testing.T) {
	birds := creature(cardID(90), 0, "Birds of Paradise", 0, 1, keywords("flying", "shadow"))
	birds.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{G}"}}
	build := func() (protocol.GameView, []string) {
		v, mine := raceBoard(7, 6, 6, 6, birds)
		return v, append(mine, birds.InstanceID)
	}
	v, ids := build()
	sent, reasons := raceDeclared(t, heuristic.New(), v, ids)
	raced := false
	for i, n := range sent {
		raced = raced || strings.Contains(reasons[i], raceLabel)
		if n == "Birds of Paradise" {
			t.Errorf("the race sent Birds of Paradise (%s); sent %v", reasons[i], sent)
		}
	}
	if !raced {
		t.Fatalf("no two-turn race on the leftover Drake: sent %v (%v)", sent, reasons)
	}
	v, ids = build()
	sent, _ = raceDeclared(t, noRaceNeedsPower(), v, ids)
	found := false
	for _, n := range sent {
		found = found || n == "Birds of Paradise"
	}
	if !found {
		t.Errorf("RaceNeedsPower off should send the Birds as before: sent %v", sent)
	}
}

// Mixed M5 seed 76006 (dimir-ninjas): an unblocked Ornithopter was
// returned for Ninja of the Deep Hours. With a ninjutsu card in hand the
// 0-power flier is an enabler, and the race may still send it.
func TestRaceKeepsTheZeroPowerFlierForNinjutsu(t *testing.T) {
	birds := creature(cardID(90), 0, "Ornithopter", 0, 2, keywords("flying", "shadow"))
	ninja := creature(cardID(91), 0, "Ninja of the Deep Hours", 2, 2)
	ninja.ManaCost = "{3}{U}"
	ninja.ZoneAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: "Ninjutsu {1}{U}", ManaCost: "{1}{U}"}}
	v, mine := raceBoard(7, 6, 6, 6, birds)
	for i := range v.Seats {
		if v.Seats[i].Seat == 0 {
			v.Seats[i].Hand.Cards = []protocol.CardView{ninja}
		}
	}
	sent, _ := raceDeclared(t, heuristic.New(), v, append(mine, birds.InstanceID))
	for _, n := range sent {
		if n == "Ornithopter" {
			return
		}
	}
	t.Errorf("with a Ninja in hand the race should still send the 0-power flier: sent %v", sent)
}

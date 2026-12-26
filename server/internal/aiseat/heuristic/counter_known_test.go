package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_known_test.go is #8425: bot155's seed 1552005, round 7, cut
// down. The bot knows the azorius-counters seat holds Dovin's Veto ({W}{U},
// "counter target noncreature spell") and that seat has an Island and a
// Plains untapped and three cards in hand. The per-card share alone reads
// the table's risk at 9%, under ADR 0246's 40% bar, so the key spell was
// cast into the Veto. Here the key spell is the bot's noncreature
// commander, Lord Windgrace as the planeswalker it is.

type knownCounterTable struct {
	creature bool   // the commander is a creature spell
	plains   bool   // the counter seat's Plains is open
	veto     bool   // the bot knows the Veto is in that hand
	cost     string // the Veto's cost, "{W}{U}" when empty
}

func (tc knownCounterTable) input(t *testing.T) aiseat.Input {
	t.Helper()
	in := waryTable{openIslands: 1, oppHand: 3, oppBlue: true}.input(t)
	v := &in.View
	if !tc.creature {
		for i := range v.Seats[0].Command.Cards {
			c := &v.Seats[0].Command.Cards[i]
			c.TypeLine, c.Power, c.Toughness = "Legendary Planeswalker — Windgrace", 0, 0
		}
	}
	if tc.plains {
		pl := land(cardID(80), 1)
		pl.Name, pl.TypeLine = "Plains", "Basic Land — Plains"
		pl.ManaAbilities = []protocol.ManaAbilityView{{TapCost: true, Produced: "{W}"}}
		v.Battlefield.Cards = append(v.Battlefield.Cards, pl)
	}
	if tc.veto {
		cost := tc.cost
		if cost == "" {
			cost = "{W}{U}"
		}
		veto := spell(cardID(81), 1, "Dovin's Veto", cost)
		veto.TargetMode = "stack_spell"
		veto.Purpose = &protocol.PurposeView{TargetsSpell: true, Answers: &[]string{"remove"}}
		v.Seats[1].Hand.Cards = []protocol.CardView{veto}
	}
	return in
}

func knownCounterPolicy(on bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.ReadKnownCounters = on
	return heuristic.NewWithConfig(c)
}

func TestKeySpellWaitsOutAKnownCounter(t *testing.T) {
	const cast = "Cast Lord Windgrace"
	for _, tc := range []struct {
		name    string
		tab     knownCounterTable
		on, off string // "" is the pass
	}{
		{"known Veto, Island and Plains open", knownCounterTable{plains: true, veto: true}, "", cast},
		{"no Plains open: the Veto can't be paid", knownCounterTable{veto: true}, cast, cast},
		{"a Veto that costs three", knownCounterTable{plains: true, veto: true, cost: "{1}{W}{U}"}, cast, cast},
		{"the Veto not known", knownCounterTable{plains: true}, cast, cast},
		{"a creature spell: the Veto may not reach it", knownCounterTable{plains: true, veto: true, creature: true}, cast, cast},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := tc.tab.input(t)
			d := decide(t, knownCounterPolicy(true), in)
			if got := chose(t, in, d); !matches(got, tc.on) {
				t.Errorf("on: chose %q (%s), want %q", got, d.Reason, orPass(tc.on))
			} else {
				t.Logf("on: %q (%s)", got, d.Reason)
			}
			d = decide(t, knownCounterPolicy(false), in)
			if got := chose(t, in, d); !matches(got, tc.off) {
				t.Errorf("off: chose %q (%s), want %q", got, d.Reason, orPass(tc.off))
			}
		})
	}
	if heuristic.BaselineConfig().ReadKnownCounters {
		t.Fatal("BaselineConfig must leave ReadKnownCounters off")
	}
}

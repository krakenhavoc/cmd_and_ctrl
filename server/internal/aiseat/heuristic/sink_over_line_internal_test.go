package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// judged145 (#10204): a mana sink priced above the whole line the
// decision starts goes first when the line would strand its mana. Both
// windows are strength positions, as the decision logs recorded them.
func TestSinkOverLineGoesFirst(t *testing.T) {
	cases := []struct {
		file, sink, logged string
	}{
		// Seed 14510102, round 6, seq 596: Zacama's {2}{R} ping at the
		// opponent's commander Bello (+10.00) against the plan Otepec
		// Huntmaster then Pantlaza (+6.88), which spends the eight lands.
		{"judged-02a86256-596-s0", "Zacama, Primal Calamity: {2}{R}: Zacama deals 3 damage to target creature. targeting Bello", "Cast Otepec Huntmaster"},
		// Seed 14510101, round 3, seq 263: Bronzebeak Foragers' X=4 at
		// the exiled Karn (+6.80) against the plan Otepec Huntmaster then
		// Curious Altisaur (+5.38) on five lands.
		{"judged-809cabc1-263-s1", "Bronzebeak Foragers: {X}{W}: Put target card with mana value X exiled with this creature into its owner's graveyard.", "Cast Otepec Huntmaster"},
	}
	for _, c := range cases {
		t.Run(c.file, func(t *testing.T) {
			in := loadTestdataInput(t, "../suite/testdata/strength/"+c.file+".json.gz")
			if got := decideLabel(t, DefaultConfig(), in); !strings.HasPrefix(got, c.sink) {
				t.Errorf("switch on: chose %q, want the sink %q", got, c.sink)
			}
			off := DefaultConfig()
			off.KillSinkFirst = false
			if got := decideLabel(t, off, in); got != c.logged {
				t.Errorf("KillSinkFirst off: chose %q, want the logged %q", got, c.logged)
			}
		})
	}
}

// The check alone, on the Zacama window: it fires over the plan's line,
// not over a line that is itself the sink, nor outside the bot's main
// phase with an empty stack, nor with SinkManaLast off (no sink is taken
// last then).
func TestSinkOverLineCheck(t *testing.T) {
	in := loadTestdataInput(t, "../suite/testdata/strength/judged-02a86256-596-s0.json.gz")
	p := NewWithConfig(DefaultConfig())
	moves := in.Moves
	ping, otepec, pantlaza, pass := -1, -1, -1, -1
	for i, m := range moves {
		switch {
		case strings.Contains(m.Label, "Zacama deals 3 damage") && strings.HasSuffix(m.Label, "Bello, Bard of the Brambles"):
			ping = i
		case m.Label == "Cast Otepec Huntmaster":
			otepec = i
		case strings.HasPrefix(m.Label, "Cast Pantlaza"):
			pantlaza = i
		case m.Kind == legal.KindPass:
			pass = i
		}
	}
	if ping < 0 || otepec < 0 || pantlaza < 0 || pass < 0 {
		t.Fatalf("moves not found: ping %d otepec %d pantlaza %d pass %d", ping, otepec, pantlaza, pass)
	}
	// The window's logged prices of the three moves.
	st := p.newState(in)
	st.generalVals = make([]float64, len(moves))
	st.generalVals[ping], st.generalVals[otepec], st.generalVals[pantlaza] = 10, 1.32, 5.56
	plan := []aiseat.PlanMember{{Index: otepec}, {Index: pantlaza}}
	d := aiseat.Decision{Index: otepec, Reason: "plan"}
	if got, ok := p.sinkOverLine(st, moves, d, plan); !ok || got.Index != ping {
		t.Errorf("plan line: got %d %v, want the ping %d", got.Index, ok, ping)
	}
	// Worth less than the line: the casts go first.
	st.generalVals[ping] = 6.5
	if _, ok := p.sinkOverLine(st, moves, d, plan); ok {
		t.Error("ping below the plan's +6.88: want the plan kept")
	}
	st.generalVals[ping] = 10
	if _, ok := p.sinkOverLine(st, moves, aiseat.Decision{Index: ping}, nil); ok {
		t.Error("the decision is the sink: want it kept")
	}
	if _, ok := p.sinkOverLine(st, moves, aiseat.Decision{Index: pass}, nil); ok {
		t.Error("a pass: want it kept")
	}
	cfg := DefaultConfig()
	cfg.SinkManaLast = false
	if _, ok := NewWithConfig(cfg).sinkOverLine(st, moves, d, plan); ok {
		t.Error("SinkManaLast off: want no change")
	}
	opp := *st
	opp.myTurn = false
	if _, ok := p.sinkOverLine(&opp, moves, d, plan); ok {
		t.Error("not the bot's turn: want no change")
	}
}

package heuristic

import (
	"context"
	"testing"
)

// edict_last_outlet_internal_test.go is #9261 (judged114): an edict's
// pick keeps the bot's only free sacrifice outlet beside its death
// payoffs, as KeepLastOutlet's cost path already does.

func TestAnEdictKeepsTheLastOutlet9261(t *testing.T) {
	const (
		seer     = "Sacrifice a nontoken creature: choose Viscera Seer"
		marauder = "Sacrifice a nontoken creature: choose Accursed Marauder"
	)
	for _, id := range []string{"judged-09f6d6b1-778-s2", "judged-e3f7eafe-2422-s0"} {
		t.Run(id, func(t *testing.T) {
			in := loadStrengthPosition(t, id)
			labels := make([]string, len(in.Moves))
			for i, m := range in.Moves {
				labels[i] = m.Label
			}
			decide := func(cfg Config) string {
				d, err := NewWithConfig(cfg).Decide(context.Background(), in)
				if err != nil {
					t.Fatal(err)
				}
				return labels[d.Index]
			}
			if got := decide(DefaultConfig()); got != marauder {
				t.Errorf("the edict took %q, want the spent Accursed Marauder", got)
			}
			off := DefaultConfig()
			off.EdictKeepsLastOutlet = false
			if got := decide(off); got != seer {
				t.Errorf("with EdictKeepsLastOutlet off it chose %q; the test no longer shows the difference", got)
			}
		})
	}
}

// TestAnEdictGivesUpAnOutletBesideAnother9261: with a second outlet out,
// the Seer is no longer the last, and its pick price is its body.
func TestAnEdictGivesUpAnOutletBesideAnother9261(t *testing.T) {
	in := loadStrengthPosition(t, "judged-09f6d6b1-778-s2")
	p := New()
	st := p.newState(in)
	var seerID string
	for id, c := range st.bf {
		if c.Name == "Viscera Seer" && c.Controller == st.me {
			seerID = id
		}
	}
	if seerID == "" {
		t.Fatal("no Viscera Seer")
	}
	// Konrad stays, beside the Marauder and Konrad: 0.60 × 1 × 2.
	if got, want := p.lastOutletKeep(st, st.bf[seerID], []string{seerID}), p.cfg.DeathPayoff*2; got != want {
		t.Errorf("the last outlet keeps %.2f, want %.2f", got, want)
	}
	for _, c := range st.bf {
		if c.Name == "Accursed Marauder" && c.Controller == st.me {
			c.AbilityRows = append(c.AbilityRows, c.AbilityRows[0])
			c.AbilityRows[len(c.AbilityRows)-1].SacrificeOutlet = true
			c.AbilityRows[len(c.AbilityRows)-1].Kind = "activated"
		}
	}
	if got := p.lastOutletKeep(st, st.bf[seerID], []string{seerID}); got != 0 {
		t.Errorf("beside another outlet the Seer keeps %.2f, want 0", got)
	}
}

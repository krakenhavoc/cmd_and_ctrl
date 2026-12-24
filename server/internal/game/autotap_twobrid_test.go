package game

import "testing"

// autotap_twobrid_test.go — #7675: a {2/R} pip is paid with two plain
// mana before a second point of life or a second Treasure.

// twobridSources is every source the boards below use, with abilities
// shaped like the printed cards'.
var twobridSources = map[string]struct {
	typeLine string
	shape    []ManaAbilityShape
}{
	"Forest":   {"Basic Land — Forest", []ManaAbilityShape{{TapCost: true, Produced: "{G}", Label: "Add {G}"}}},
	"Island":   {"Basic Land — Island", []ManaAbilityShape{{TapCost: true, Produced: "{U}", Label: "Add {U}"}}},
	"Mountain": {"Basic Land — Mountain", []ManaAbilityShape{{TapCost: true, Produced: "{R}", Label: "Add {R}"}}},
	"Sol Ring": {"Artifact", []ManaAbilityShape{{TapCost: true, Produced: "{C}{C}", Label: "Add {C}{C}"}}},
	"Karplusan Forest": {"Land", []ManaAbilityShape{
		{TapCost: true, Produced: "{C}", Label: "Add {C}"},
		{TapCost: true, Produced: "{R|G}", Label: "Add {R} or {G}", RiderSelfDamage: 1},
	}},
	"Mana Confluence": {"Land", []ManaAbilityShape{{TapCost: true, LifeCost: 1, Produced: "{W|U|B|R|G}", Label: "Pay 1 life: Add one mana of any color"}}},
	"Treasure":        {"Token Artifact — Treasure", []ManaAbilityShape{{TapCost: true, SacrificeCost: true, Produced: "{W|U|B|R|G}", Label: "Sacrifice: Add one mana of any color"}}},
}

// twobridPlan pays `cost` from the named permanents and returns how many
// of each it taps.
func twobridPlan(t *testing.T, cost string, held [][3]string, names ...string) map[string]int {
	t.Helper()
	g, p := heldTimingBoard(t, true)
	for _, n := range names {
		pushIntrinsicPermanent(g, p, n, twobridSources[n].typeLine, twobridSources[n].shape, nil)
	}
	for _, h := range held {
		pushHandSpell(p, h[0], h[1], h[2])
	}
	c := NewCard("Flame Javelin", p.ID)
	c.TypeLine, c.ManaCost = "Instant", cost
	p.Hand.PushTop(c)
	life := p.Life
	entries, ok := g.AutoTapPlanToppingUp(p.ID, costFor(t, cost), 0, ManaSpendForCast(c).PaidBy(p.ID), nil, 0)
	if !ok {
		t.Fatalf("no plan for %s from %v", cost, names)
	}
	out := map[string]int{}
	for _, e := range entries {
		out[e.Name]++
	}
	// The payment itself takes the plan the preview shows.
	if err := g.CastSpell(p.ID, c.InstanceID, CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("auto-pay %s from %v: %v", cost, names, err)
	}
	if paid := out["Karplusan Forest"] + out["Mana Confluence"]; life-p.Life > paid {
		t.Errorf("paid %d life from %v", life-p.Life, out)
	}
	return out
}

func sameCounts(a, b map[string]int) bool {
	if len(a) != len(b) {
		return false
	}
	for k, n := range a {
		if b[k] != n {
			return false
		}
	}
	return true
}

// The two boards of the issue, in both orders, and the guards.
func TestAutoTapPaysATwobridPipWithTwoPlainMana(t *testing.T) {
	const javelin = "{2/R}{2/R}{2/R}"
	for _, tc := range []struct {
		name, cost string
		names      []string
		held       [][3]string
		want       map[string]int
	}{
		{"Sol Ring for a second point of life", javelin,
			[]string{"Karplusan Forest", "Mana Confluence", "Sol Ring", "Treasure"}, nil,
			map[string]int{"Karplusan Forest": 1, "Sol Ring": 1, "Treasure": 1}},
		{"two lands for a third Treasure", javelin,
			[]string{"Forest", "Island", "Treasure", "Treasure", "Treasure"}, nil,
			map[string]int{"Forest": 1, "Island": 1, "Treasure": 2}},
		{"four lands for two Treasures", javelin,
			[]string{"Forest", "Island", "Forest", "Island", "Treasure", "Treasure", "Treasure"}, nil,
			map[string]int{"Forest": 2, "Island": 2, "Treasure": 1}},
		{"only Treasures", javelin,
			[]string{"Treasure", "Treasure", "Treasure"}, nil,
			map[string]int{"Treasure": 3}},
		{"red lands pay the pips", javelin,
			[]string{"Mountain", "Mountain", "Mountain", "Sol Ring", "Treasure"}, nil,
			map[string]int{"Mountain": 3}},
		{"a plain {R} pip", "{R}{R}",
			[]string{"Karplusan Forest", "Forest", "Island", "Treasure"}, nil,
			map[string]int{"Karplusan Forest": 1, "Treasure": 1}},
		// The two lands cast the held card and one Treasure does not, so
		// the third Treasure pays, as before.
		{"a held card needs the two lands", javelin,
			[]string{"Forest", "Island", "Treasure", "Treasure", "Treasure"}, [][3]string{{"Growth Spiral", "Instant", "{G}{U}"}},
			map[string]int{"Treasure": 3}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			back := make([]string, len(tc.names))
			for i, n := range tc.names {
				back[len(back)-1-i] = n
			}
			for _, names := range [][]string{tc.names, back} {
				if got := twobridPlan(t, tc.cost, tc.held, names...); !sameCounts(got, tc.want) {
					t.Errorf("from %v: tapped %v, want %v", names, got, tc.want)
				}
			}
		})
	}
}

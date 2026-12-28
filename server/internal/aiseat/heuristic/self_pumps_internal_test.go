package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// self_pumps_internal_test.go pins the counting half of #9101's
// Config.ActivatedSelfPumps (self_pumps.go).

func firebreathRow(cost string) protocol.ActivatedAbilityView {
	return protocol.ActivatedAbilityView{Label: "{R}: This creature gets +1/+0 until end of turn.", ManaCost: cost,
		Purpose: &protocol.PurposeView{Pump: &protocol.PumpView{Power: 1}}}
}

func sourceOf(produced string) *protocol.CardView {
	return &protocol.CardView{TypeLine: "Land", ManaAbilities: []protocol.ManaAbilityView{{TapCost: true, Produced: produced}}}
}

// How often a self pump's cost is paid, by colour.
func TestSelfPumpTimes(t *testing.T) {
	r, g, any := sourceOf("{R}"), sourceOf("{G}"), sourceOf("{W|U|B|R|G}")
	cases := []struct {
		name    string
		cost    string
		sources []*protocol.CardView
		want    int
	}{
		{"three Mountains pay {R} three times", "{R}", []*protocol.CardView{r, r, r}, 3},
		{"Forests pay no {R}", "{R}", []*protocol.CardView{g, g, g}, 0},
		{"one red source in three", "{R}", []*protocol.CardView{r, g, g}, 1},
		{"{1}{R} from four, two red", "{1}{R}", []*protocol.CardView{r, r, g, g}, 2},
		{"{B}{B} needs two black each", "{B}{B}", []*protocol.CardView{any, any, any}, 1},
		{"generic only", "{2}", []*protocol.CardView{g, g, g, g, g}, 2},
		{"a hybrid symbol is left out", "{R/G}", []*protocol.CardView{r, r}, 0},
	}
	for _, tc := range cases {
		if got := selfPumpTimes(tc.cost, tc.sources); got != tc.want {
			t.Errorf("%s: %d, want %d", tc.name, got, tc.want)
		}
	}
}

// Which rows count as a repeatable self pump paid with mana.
func TestSelfPumpRow(t *testing.T) {
	edit := func(f func(*protocol.ActivatedAbilityView)) *protocol.ActivatedAbilityView {
		ab := firebreathRow("{R}")
		f(&ab)
		return &ab
	}
	if _, ok := selfPumpRow(edit(func(*protocol.ActivatedAbilityView) {})); !ok {
		t.Error("firebreathing is not read as a self pump")
	}
	for name, ab := range map[string]*protocol.ActivatedAbilityView{
		"a tap cost":       edit(func(a *protocol.ActivatedAbilityView) { a.TapCost = true }),
		"X":                edit(func(a *protocol.ActivatedAbilityView) { a.ManaCost = "{X}{R}" }),
		"no mana":          edit(func(a *protocol.ActivatedAbilityView) { a.ManaCost = "" }),
		"sorcery speed":    edit(func(a *protocol.ActivatedAbilityView) { a.SorcerySpeed = true }),
		"a life cost":      edit(func(a *protocol.ActivatedAbilityView) { a.LifeCost = 2 }),
		"once only, spent": edit(func(a *protocol.ActivatedAbilityView) { a.OnceUsed = true }),
		"toughness only": edit(func(a *protocol.ActivatedAbilityView) {
			a.Purpose = &protocol.PurposeView{Pump: &protocol.PumpView{Toughness: 1}}
		}),
	} {
		if _, ok := selfPumpRow(ab); ok {
			t.Errorf("%s: read as a self pump", name)
		}
	}
}

// The crack-back grows the opponent's Shivan Dragon by what its lands pay
// on its next turn, and leaves the rest of its team alone.
func TestCrackBackCountsAnOpposingSelfPump(t *testing.T) {
	dragon := protocol.CardView{InstanceID: "shivan", TypeLine: "Creature — Dragon", Power: 5, Toughness: 5,
		ActivatedAbilities: []protocol.ActivatedAbilityView{firebreathRow("{R}")}}
	bear := protocol.CardView{InstanceID: "bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2}
	lands := growthMana(6, true)
	for i := range lands {
		lands[i].ManaAbilities = []protocol.ManaAbilityView{{TapCost: true, Produced: "{R}"}}
	}
	st := growthState(0, append([]protocol.CardView{dragon, bear}, lands...)...)
	st.selfPumps = true
	theirs := []*protocol.CardView{st.bf["shivan"], st.bf["bear"]}
	got := st.activatedGrown("opp", theirs)
	if got[0].Power != 11 || got[1].Power != 2 {
		t.Fatalf("grown to %d and %d, want the Dragon at 5+6 and the Bear at 2", got[0].Power, got[1].Power)
	}
	if theirs[0].Power != 5 {
		t.Fatal("the view was written")
	}
	st.selfPumps = false
	if got := st.activatedGrown("opp", theirs); got[0].Power != 5 {
		t.Fatalf("switch off: the Dragon grew to %d", got[0].Power)
	}
}

// A team row that adds more wins over a self pump: the mana goes once.
func TestCrackBackTakesTheBiggerRow(t *testing.T) {
	dragon := protocol.CardView{InstanceID: "shivan", TypeLine: "Creature — Dragon", Power: 5, Toughness: 5,
		ActivatedAbilities: []protocol.ActivatedAbilityView{firebreathRow("{R}")}}
	var team []protocol.CardView
	for _, id := range []string{"a", "b", "c", "d"} {
		team = append(team, protocol.CardView{InstanceID: id, TypeLine: "Creature — Goblin", Power: 1, Toughness: 1})
	}
	cards := append(append([]protocol.CardView{dragon, purphorosRow()}, team...), growthMana(9, false)...)
	st := growthState(0, cards...)
	st.selfPumps = true
	theirs := []*protocol.CardView{st.bf["shivan"], st.bf["a"], st.bf["b"], st.bf["c"], st.bf["d"]}
	got := st.activatedGrown("opp", theirs)
	// Purphoros three times is +3 on five creatures (15); the Dragon's
	// nine is less, so the team row is the one counted.
	if got[0].Power != 8 || got[1].Power != 4 {
		t.Fatalf("grown to %d and %d, want the team row: 8 and 4", got[0].Power, got[1].Power)
	}
}

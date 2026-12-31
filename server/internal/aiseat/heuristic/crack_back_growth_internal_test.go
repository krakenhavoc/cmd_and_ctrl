package heuristic

import (
	"fmt"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// growthState is a two-seat table where "opp" controls cards.
func growthState(active int, cards ...protocol.CardView) *state {
	v := &protocol.GameView{Seats: []protocol.PlayerView{{ID: "me", Life: 20}, {ID: "opp", Life: 20}}}
	v.Turn.ActiveSeat = active
	v.Battlefield.Cards = cards
	st := &state{me: "me", view: v, crackGrowth: true, crackOwnTurn: true, bf: map[string]*protocol.CardView{}, seat: &v.Seats[0],
		myEval: &SeatEval{ID: "me", Life: 20}, opps: []*SeatEval{{ID: "opp", Life: 20}}}
	for i := range v.Battlefield.Cards {
		if c := &v.Battlefield.Cards[i]; c.Controller == "" {
			c.Controller = "opp"
		}
		st.bf[v.Battlefield.Cards[i].InstanceID] = &v.Battlefield.Cards[i]
	}
	return st
}

func growthMana(n int, tapped bool) []protocol.CardView {
	out := make([]protocol.CardView, n)
	for i := range out {
		out[i] = protocol.CardView{InstanceID: fmt.Sprintf("land%d", i), TypeLine: "Land", Tapped: tapped}
	}
	return out
}

func purphorosRow() protocol.CardView {
	return protocol.CardView{InstanceID: "purph", TypeLine: "Legendary Enchantment",
		ActivatedAbilities: []protocol.ActivatedAbilityView{{ManaCost: "{2}{R}", Purpose: &protocol.PurposeView{TeamPump: &protocol.PumpView{Power: 1}}}}}
}

// How often a row can be paid for, by its costs and whose turn it is.
func TestGrowthTimes(t *testing.T) {
	olivia := func(treasures int) []protocol.CardView {
		so := &protocol.LegalTargetsView{Min: 2, Max: 2}
		cards := []protocol.CardView{}
		for i := range treasures {
			id := fmt.Sprintf("tr%d", i)
			so.Cards = append(so.Cards, id)
			cards = append(cards, protocol.CardView{InstanceID: id, TypeLine: "Token Artifact — Treasure",
				ManaAbilities: []protocol.ManaAbilityView{{TapCost: true, SacrificeCost: true, Produced: "{W|U|B|R|G}"}}})
		}
		return append([]protocol.CardView{{InstanceID: "olivia", TypeLine: "Legendary Creature — Vampire Assassin", Power: 3, Toughness: 3,
			ActivatedAbilities: []protocol.ActivatedAbilityView{{ManaCost: "{3}", SacrificeOptions: so, Purpose: &protocol.PurposeView{TeamCounters: 2}}}}}, cards...)
	}
	purph := func(edit func(*protocol.ActivatedAbilityView)) []protocol.CardView {
		c := purphorosRow()
		if edit != nil {
			edit(&c.ActivatedAbilities[0])
		}
		return []protocol.CardView{c}
	}
	one := "{R}"
	dork := protocol.CardView{InstanceID: "dork", TypeLine: "Creature — Elf Druid", Power: 1,
		ManaAbilities: []protocol.ManaAbilityView{{TapCost: true, Produced: "{G}"}}}
	cases := []struct {
		name   string
		active int
		cards  []protocol.CardView
		want   int
	}{
		{"nine lands pay {2}{R} three times", 0, append(purph(nil), growthMana(9, false)...), 3},
		{"tapped lands untap for their turn", 0, append(purph(nil), growthMana(9, true)...), 3},
		{"on their own turn the tapped lands are spent", 1, append(purph(nil), growthMana(9, true)...), 0},
		{"a mana creature attacks, so it does not pay", 0, append(append(purph(nil), dork), growthMana(2, false)...), 0},
		{"a tap cost is paid once", 0, append(purph(func(a *protocol.ActivatedAbilityView) { a.TapCost = true }), growthMana(9, false)...), 1},
		{"the charged cost, not the printed one", 0, append(purph(func(a *protocol.ActivatedAbilityView) { a.ChargedManaCost = &one }), growthMana(4, false)...), 4},
		{"a spent exhaust row", 0, append(purph(func(a *protocol.ActivatedAbilityView) { a.Exhausted = true }), growthMana(9, false)...), 0},
		{"an unmet condition", 0, append(purph(func(a *protocol.ActivatedAbilityView) { a.ConditionUnmet = true }), growthMana(9, false)...), 0},
		{"a your-turn condition is met on their turn", 0, append(purph(func(a *protocol.ActivatedAbilityView) {
			a.ConditionUnmet, a.Label = true, "Activate only during your turn."
		}), growthMana(9, false)...), 3},
		{"Treasures bound Olivia", 0, append(olivia(2), growthMana(9, false)...), 1},
		{"no Treasures, no growth", 0, append(olivia(0), growthMana(9, false)...), 0},
		{"a sacrificed Treasure makes no mana", 0, append(olivia(5), growthMana(6, false)...), 2},
		{"the Treasure left over pays", 0, append(olivia(3), growthMana(2, false)...), 1},
	}
	for _, c := range cases {
		st := growthState(c.active, c.cards...)
		src := &st.view.Battlefield.Cards[0]
		if got := st.growthTimes("opp", src, &src.ActivatedAbilities[0], nil); got != c.want {
			t.Errorf("%s: paid %d times, want %d", c.name, got, c.want)
		}
	}
}

// The grown attackers are copies, a row narrowed by subtype reaches only
// that subtype, and a row whose source is gone grows nothing.
func TestGrownTeamReach(t *testing.T) {
	src := purphorosRow()
	src.ActivatedAbilities[0].Purpose = &protocol.PurposeView{TeamPump: &protocol.PumpView{Power: 2, Toughness: 1, Keywords: []string{"trample"}}, TeamPumpSubtype: "Goblin"}
	goblin := protocol.CardView{InstanceID: "g", TypeLine: "Creature — Goblin", Power: 1, Toughness: 1}
	bear := protocol.CardView{InstanceID: "b", TypeLine: "Creature — Bear", Power: 2, Toughness: 2}
	st := growthState(0, append([]protocol.CardView{src, goblin, bear}, growthMana(6, false)...)...)
	theirs := []*protocol.CardView{st.bf["g"], st.bf["b"]}
	out := st.grownTeam("opp", theirs)
	if g := out[0]; g.Power != 5 || g.Toughness != 3 || !hasKeyword(g, "trample") {
		t.Errorf("the Goblin is %d/%d %v, want 5/3 with trample", g.Power, g.Toughness, g.Abilities)
	}
	if out[1] != theirs[1] {
		t.Errorf("the Bear is %d/%d; the row does not reach it", out[1].Power, out[1].Toughness)
	}
	if st.bf["g"].Power != 1 || hasKeyword(st.bf["g"], "trample") {
		t.Errorf("the view's Goblin was changed")
	}
	if out := st.grownTeam("opp", theirs, map[string]bool{"purph": true}); out[0] != theirs[0] {
		t.Errorf("a row whose source is gone still grew the team")
	}
	st.crackGrowth = false
	if out := st.grownTeam("opp", theirs); out[0] != theirs[0] {
		t.Errorf("with the switch off the team grew")
	}
}

// The race's crack-back, the attrition wait and the "her swing kills me"
// removal read all see the growth: a 4/4 with nine lands under Purphoros
// swings for 7.
func TestGrowthReachesEveryCrackBack(t *testing.T) {
	ogre := protocol.CardView{InstanceID: "o", TypeLine: "Legendary Creature — Ogre", Power: 4, Toughness: 4, IsCommander: true}
	st := growthState(0, append([]protocol.CardView{purphorosRow(), ogre}, growthMana(9, false)...)...)
	{
		c := struct{ life, on, off int }{20, 7, 4}
		if _, crack := st.raceAfter(st.opps[0], nil, answer{}); crack != c.on {
			t.Errorf("the race's crack-back is %d, want %d", crack, c.on)
		}
		next, ok := st.afterWait()
		if !ok || next.myEval.Life != c.life-c.on {
			t.Errorf("after a turn's wait the bot is on %d (alive %v), want %d", next.myEval.Life, ok, c.life-c.on)
		}
		st.crackGrowth = false
		if _, crack := st.raceAfter(st.opps[0], nil, answer{}); crack != c.off {
			t.Errorf("switch off: the race's crack-back is %d, want %d", crack, c.off)
		}
		st.crackGrowth = true
	}
	st.seat.Life = 6
	if !st.commanderMakesSwingLethal(st.bf["o"]) {
		t.Errorf("at 6 life the grown commander's swing is lethal")
	}
	if !st.stopsNextKill(6, map[string]bool{"o": true}, true) {
		t.Errorf("at 6 life stopping the grown Ogre stops the kill")
	}
	st.crackGrowth = false
	if st.commanderMakesSwingLethal(st.bf["o"]) || st.stopsNextKill(6, map[string]bool{"o": true}, true) {
		t.Errorf("switch off: 4 power is not lethal at 6 life")
	}
}

package game

import (
	"strings"
	"testing"
)

// autotap_tap60_costed_pair_test.go — #8466: the costed planner books
// one costed source where another, or a chain of two, keeps the held
// cards payable. A bounce land's spare mana funds a Signet, or one
// filter land funds another. Boards from tap59's audit (seeds 592–594),
// each with the payment the brute force found: no more permanents
// tapped, nothing dearer spent, and more held cards left payable.
func TestAutoTapKeepsHeldCardsWithASecondCostedSource(t *testing.T) {
	cases := []struct {
		name, board, cost string
		held              []string
		taps, payable     int
	}{
		{"592/717", "Mystic Gate,Island,Desolate Mire,Dimir Aqueduct,Island", "{2}{W}{U}", []string{"{U/W}", "{W}{B}", "{U}{W}"}, 3, 2},
		{"593/948", "Orzhov Signet,Orzhov Signet,Fetid Heath,Fetid Heath,Sunken Ruins,Azorius Signet", "{2}{W}{U}", []string{"{U}{W}", "{1}{U}"}, 4, 2},
		{"593/2579", "Mystic Gate,Talisman of Dominance,Azorius Chancery,Orzhov Signet", "{2}{B}", []string{"{1}{B}", "{U}{W}", "{B}{B}"}, 2, 2},
		{"594/249", "Azorius Chancery,Plains,Mystic Gate,Mystic Gate,Azorius Signet", "{2}{W}{U}", []string{"{W}{W}", "{1}{W}{U}"}, 3, 1},
		{"594/1906", "Adarkar Wastes,Sunken Ruins,Sunken Ruins,Sunken Hollow,Orzhov Signet", "{1}{U}{U}", []string{"{U}{W}"}, 3, 1},
		{"594/2347", "Talisman of Dominance,Fetid Heath,Orzhov Signet,Swamp,Sunken Hollow,Scrubland", "{2}{B}", []string{"{U}{U}", "{1}{B}", "{W}{W}"}, 3, 3},
		{"594/2929", "Azorius Chancery,Adarkar Wastes,Azorius Signet,Fetid Heath,Fetid Heath", "{2}{W}{U}", []string{"{1}{W}", "{B}{B}", "{U}"}, 3, 3},
	}
	for _, tc := range cases {
		g, p, _ := board7247(t, tc.board)
		for i, c := range tc.held {
			pushHandSpell(p, "Held "+string(rune('A'+i)), "Instant", c)
		}
		taps := pay7247(t, g, p, tc.cost)
		payable := 0
		for _, h := range tc.held {
			if topUpPays(g, p.ID, costFor(t, h)) {
				payable++
			}
		}
		var tapped []string
		for _, c := range g.Battlefield.Cards {
			if c.Controller == p.ID && c.Tapped {
				tapped = append(tapped, c.Name)
			}
		}
		if taps > tc.taps || payable < tc.payable {
			t.Errorf("%s: %s from %s, %s held: tapped %d (%s), %d held payable; want at most %d tapped and %d payable",
				tc.name, tc.cost, tc.board, strings.Join(tc.held, " "), taps, strings.Join(tapped, ", "), payable, tc.taps, tc.payable)
		}
	}
}

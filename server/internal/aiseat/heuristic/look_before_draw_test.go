package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// look_before_draw_test.go — #7647: a free scry or surveil is taken in the
// bot's upkeep, before the draw it can choose.

const surveilLabel = "{T}: Surveil 1."

// lookArtifact is a noncreature artifact of seat 0 with one {T} row.
func lookArtifact(label string) protocol.CardView {
	return protocol.CardView{InstanceID: cardID(1), Name: "Locker", TypeLine: "Artifact", KnownByYou: true,
		Owner: seatID(0).String(), Controller: seatID(0).String(),
		ActivatedAbilities: []protocol.ActivatedAbilityView{{Index: 0, Label: label, TapCost: true,
			Purpose: &protocol.PurposeView{Answers: &[]string{"value"}}}}}
}

func TestFreeLookBeforeTheDraw(t *testing.T) {
	off := withConfig(func(c *heuristic.Config) { c.LookBeforeDraw = false })
	edit := func(c protocol.CardView, f func(*protocol.CardView)) protocol.CardView { f(&c); return c }
	surveil := lookArtifact(surveilLabel)
	body := creature(cardID(1), 0, "Starfish", 0, 4)
	body.ActivatedAbilities = surveil.ActivatedAbilities
	upkeep := []string{"draw", "precombat_main", "end"}
	for _, tc := range []struct {
		name     string
		policy   *heuristic.Policy
		src      protocol.CardView
		active   int
		step     string
		upcoming []string
		library  int
		stack    bool
		want     bool
	}{
		{"surveil in the upkeep", heuristic.New(), surveil, 0, "upkeep", upkeep, 60, false, true},
		{"switch off", off, surveil, 0, "upkeep", upkeep, 60, false, false},
		{"scry 2", heuristic.New(), lookArtifact("{T}: Scry 2."), 0, "upkeep", upkeep, 60, false, true},
		{"the draw is past", heuristic.New(), surveil, 0, "draw", upkeep[1:], 60, false, false},
		{"no draw step this turn", heuristic.New(), surveil, 0, "upkeep", upkeep[1:], 60, false, false},
		{"an opponent's upkeep", heuristic.New(), surveil, 1, "upkeep", upkeep, 60, false, false},
		{"something on the stack", heuristic.New(), surveil, 0, "upkeep", upkeep, 60, true, false},
		{"four cards left in the library", heuristic.New(), surveil, 0, "upkeep", upkeep, 4, false, false},
		{"an empty library", heuristic.New(), surveil, 0, "upkeep", upkeep, 0, false, false},
		{"a creature that would tap", heuristic.New(), body, 0, "upkeep", upkeep, 60, false, false},
		{"a mana rock", heuristic.New(), edit(surveil, func(c *protocol.CardView) {
			c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0}}
		}), 0, "upkeep", upkeep, 60, false, false},
		{"a row that costs mana", heuristic.New(), edit(surveil, func(c *protocol.CardView) {
			c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: "{2}, {T}: Surveil 1.", TapCost: true, ManaCost: "{2}",
				Purpose: &protocol.PurposeView{Answers: &[]string{"value"}}}}
		}), 0, "upkeep", upkeep, 60, false, false},
		{"a row that also costs a counter", heuristic.New(), lookArtifact("{T}, Blight 1: Surveil 1."), 0, "upkeep", upkeep, 60, false, false},
		{"a row that draws", heuristic.New(), edit(lookArtifact("{T}: Scry 1, then draw a card."), func(c *protocol.CardView) {
			c.ActivatedAbilities[0].Purpose.Draws = 1
			c.ActivatedAbilities[0].Purpose.Scry = 1
		}), 0, "upkeep", upkeep, 60, false, false},
		{"Temple Bell", heuristic.New(), lookArtifact("{T}: Each player draws a card"), 0, "upkeep", upkeep, 60, false, false},
		{"a row that does not look", heuristic.New(), lookArtifact("{T}: Each creature card in your graveyard gains escape."), 0, "upkeep", upkeep, 60, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2)},
				withBattlefield(append([]protocol.CardView{tc.src}, manaLands(3, 0, 100)...)...),
				withTurn(9, tc.active, tc.step), withUpcoming(tc.upcoming...))
			v.Seats[0].Library.Count = tc.library
			if tc.stack {
				v.StackItems = []protocol.StackItemView{{ID: cardID(50), Kind: "triggered", Controller: seatID(1).String()}}
			}
			label := tc.src.ActivatedAbilities[0].Label
			in := input(0, v, passMove(0), activateMove(t, 0, tc.src.InstanceID, label, nil))
			if got := chose(t, in, decide(t, tc.policy, in)) == label; got != tc.want {
				t.Errorf("looked: %v, want %v", got, tc.want)
			}
		})
	}
}

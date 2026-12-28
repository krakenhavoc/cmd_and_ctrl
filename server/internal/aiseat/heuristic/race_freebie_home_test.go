package heuristic_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// race_freebie_home_test.go pins #9019 (Config.RaceKeepsFreebiesHome): a
// two-turn race that holds without an attacker a free block kills keeps
// that attacker home.

func sendsFreebies(c *heuristic.Config) { c.RaceKeepsFreebiesHome = false }

var junkWinder = cardID(3)

// winderBoard is bot242's t3, seed 2420304, turn 36, cut down: my Zinnia
// 10/3 and Emeria Angel 3/3 in the air, Junk Winder 5/6 and six Soldiers,
// at a seat on 24 behind Octavia 8/8. I am on 16. edit changes the Winder
// and their life.
func winderBoard(t *testing.T, edit func(winder *protocol.CardView, life *int)) (protocol.GameView, []legal.Move) {
	t.Helper()
	winder := creature(junkWinder, 0, "Junk Winder", 5, 6)
	life := 24
	if edit != nil {
		edit(&winder, &life)
	}
	cards := []protocol.CardView{
		creature(cardID(1), 0, "Zinnia, Valley's Voice", 10, 3, keywords("flying")),
		creature(cardID(2), 0, "Emeria Angel", 3, 3, keywords("flying")),
		winder,
	}
	for i := range 6 {
		cards = append(cards, creature(cardID(10+i), 0, "Soldier", 1, 1, func(c *protocol.CardView) { c.IsToken = true }))
	}
	ids := make([]string, len(cards))
	for i, c := range cards {
		ids[i] = c.InstanceID
	}
	cards = append(cards, creature(cardID(900), 1, "Octavia, Living Thesis", 8, 8))
	return newView([]protocol.PlayerView{newSeat(0, withLife(16)), newSeat(1, withLife(life))},
		withBattlefield(cards...), withTurn(13, 0, "declare_attackers")), attackAll(t, ids)
}

func TestTheRaceKeepsTheWinderHome(t *testing.T) {
	v, moves := winderBoard(t, nil)
	got := raceDeclares(t, v, moves, nil)
	if slices.Contains(got, junkWinder) {
		t.Errorf("declared %v; want Junk Winder home from Octavia", got)
	}
	if !slices.Contains(got, cardID(1)) || len(got) != 8 {
		t.Errorf("declared %v; want the race with Zinnia, the Angel and the six Soldiers", got)
	}
	v, moves = winderBoard(t, nil)
	if got := raceDeclares(t, v, moves, sendsFreebies); !slices.Contains(got, junkWinder) {
		t.Errorf("switch off: declared %v; want Junk Winder in the race, as before", got)
	}
}

// The guards: an attacker the race needs (18 now + 18 next without the
// Winder), one that must attack, one its attack rewards and one
// Octavia can't kill go along as they do without the switch.
func TestTheRaceStillSendsTheWinder(t *testing.T) {
	for name, edit := range map[string]func(w *protocol.CardView, life *int){
		"the race needs it": func(_ *protocol.CardView, life *int) { *life = 37 },
		"it must attack":    func(w *protocol.CardView, _ *int) { w.MustAttack = true },
		"its attack pays": func(w *protocol.CardView, _ *int) {
			w.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{Fires: "self_attacks", Draws: 1}}}
		},
		"Octavia can't kill it": func(w *protocol.CardView, _ *int) { w.Abilities = append(w.Abilities, "indestructible") },
	} {
		t.Run(name, func(t *testing.T) {
			v, moves := winderBoard(t, edit)
			on := raceDeclares(t, v, moves, nil)
			v, moves = winderBoard(t, edit)
			off := raceDeclares(t, v, moves, sendsFreebies)
			if !slices.Contains(on, junkWinder) || strings.Join(on, ",") != strings.Join(off, ",") {
				t.Errorf("declared %v, and %v with the switch off; want the Winder in both", on, off)
			}
		})
	}
}

// A commander that dies blocking the Winder is a trade, not a free kill,
// though it is cast again.
func TestTheRaceStillSendsTheWinderIntoACommanderItKills(t *testing.T) {
	v, moves := winderBoard(t, nil)
	for i := range v.Battlefield.Cards {
		if c := &v.Battlefield.Cards[i]; c.InstanceID == cardID(900) {
			c.Toughness, c.IsCommander, c.ManaCost = 5, true, "" // free to cast again
		}
	}
	if got := raceDeclares(t, v, moves, nil); !slices.Contains(got, junkWinder) {
		t.Errorf("declared %v; want Junk Winder in the race", got)
	}
}

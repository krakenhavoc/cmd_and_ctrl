package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #7631, Config.CountUntappedEntries (tapped_entries.go).

func amulet(id string, controller int) protocol.CardView {
	return protocol.CardView{
		InstanceID: id, Name: "Amulet of Vigor", TypeLine: "Artifact", ManaCost: "{1}", KnownByYou: true,
		Owner: seatID(controller).String(), Controller: seatID(controller).String(),
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Label: "Untap it", Purpose: &protocol.PurposeView{UntapsTappedEntries: "permanents"}}},
	}
}

func withoutUntappedEntries() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.CountUntappedEntries = false
	return heuristic.NewWithConfig(cfg)
}

// cultivateBoard is n untapped Forests, a Cultivate and a creature of the
// given cost, the land drop spent.
func cultivateBoard(t *testing.T, n int, cost string, landsUntapped int, extra ...protocol.CardView) aiseat.Input {
	t.Helper()
	grow := spell(cardID(1), 0, "Cultivate", "{2}{G}")
	grow.TypeLine = "Sorcery"
	grow.Purpose = &protocol.PurposeView{Lands: 1, LandsUntapped: landsUntapped, Tutors: 1}
	body := creature(cardID(2), 0, "Body", 3, 3)
	body.ManaCost = cost
	seat := newSeat(0, withHand(grow, body))
	seat.LandDropsPerTurn, seat.LandsPlayedThisTurn = 1, 1
	v := newView([]protocol.PlayerView{seat, newSeat(1)},
		withTurn(5, 0, "precombat_main"), withBattlefield(append(forests(n, 100), extra...)...))
	return input(0, v, passMove(0),
		stampedCast(t, grow.InstanceID, "Cast Cultivate", "{2}{G}"),
		stampedCast(t, body.InstanceID, "Cast Body", cost))
}

func plansBoth(t *testing.T, pol *heuristic.Policy, in aiseat.Input) bool {
	t.Helper()
	r := decide(t, pol, in).Reason
	return strings.Contains(r, "Cultivate") && strings.Contains(r, "Body")
}

func TestPlanCountsALandTheAmuletUntaps(t *testing.T) {
	explorer := creature(cardID(51), 0, "Horizon Explorer", 2, 4)
	explorer.Purpose = &protocol.PurposeView{UntapsTappedEntries: "lands"}
	island := planIsland(cardID(60))
	islands := []protocol.CardView{amulet(cardID(50), 0), island, planIsland(cardID(61)), planIsland(cardID(62))}
	for _, tc := range []struct {
		name     string
		forests  int
		cost     string
		untapped int
		extra    []protocol.CardView
		want     bool
	}{
		{"the found land pays the sixth", 5, "{2}{G}", 0, []protocol.CardView{amulet(cardID(50), 0)}, true},
		{"a permanent whose lands enter untapped", 5, "{2}{G}", 0, []protocol.CardView{explorer}, true},
		{"no Amulet", 5, "{2}{G}", 0, nil, false},
		{"an opponent's Amulet", 5, "{2}{G}", 0, []protocol.CardView{amulet(cardID(50), 1)}, false},
		{"two Amulets give one mana", 4, "{2}{G}", 0, []protocol.CardView{amulet(cardID(50), 0), amulet(cardID(52), 0)}, false},
		{"a land that enters untapped gains nothing", 4, "{2}{G}", 1, []protocol.CardView{amulet(cardID(50), 0)}, false},
		{"a colour no basic of the bot's makes", 5, "{2}{U}", 0, []protocol.CardView{amulet(cardID(50), 0)}, false},
		{"two basic types: it pays generic beside an Island", 2, "{2}{U}", 0, islands, true},
		{"two basic types: it is not counted as blue", 2, "{1}{U}{U}", 0, islands, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := cultivateBoard(t, tc.forests, tc.cost, tc.untapped, tc.extra...)
			if got := plansBoth(t, heuristic.New(), in); got != tc.want {
				t.Errorf("plans both = %v, want %v (%s)", got, tc.want, decide(t, heuristic.New(), in).Reason)
			}
			if plansBoth(t, withoutUntappedEntries(), in) {
				t.Error("plans both with the switch off")
			}
		})
	}
}

// The land drop: a tapland that taps for the hand's colour is played over an
// untapped land that does not, once the Amulet untaps it.
func TestLandDropCountsATaplandTheAmuletUntaps(t *testing.T) {
	tapland := basicOf(cardID(10), "Tapland", "{R}")
	tapland.TypeLine = "Land"
	tapland.Purpose = &protocol.PurposeView{LandEntry: "tapped"}
	forest := planForest(cardID(11))
	bear := creature(cardID(12), 0, "Two-drop", 2, 2)
	bear.ManaCost = "{G}{R}"
	board := func(extra ...protocol.CardView) aiseat.Input {
		v := newView([]protocol.PlayerView{newSeat(0, withHand(forest, tapland, bear)), newSeat(1)},
			withBattlefield(append([]protocol.CardView{planForest(cardID(20))}, extra...)...), withTurn(2, 0, "precombat_main"))
		return input(0, v, []legal.Move{passMove(0), landMove(t, 0, forest.InstanceID), landMove(t, 0, tapland.InstanceID)}...)
	}
	reason := func(pol *heuristic.Policy, in aiseat.Input) string {
		d := decide(t, pol, in)
		return in.Moves[d.Index].Source.String() + " " + d.Reason
	}
	in := board(amulet(cardID(50), 0))
	on, off, none := reason(heuristic.New(), in), reason(withoutUntappedEntries(), in), reason(heuristic.New(), board())
	if !strings.HasPrefix(on, tapland.InstanceID) || strings.Contains(on, "goes unused") {
		t.Errorf("under the Amulet: %s, want the tapland as mana this turn", on)
	}
	if on == off {
		t.Errorf("the switch changes nothing: %s", on)
	}
	if none != off {
		t.Errorf("without an Amulet the drop changed: %s, want %s", none, off)
	}
}

// The search agrees with the plan: the land that casts a card now is found,
// though next turn's untap would cast the card without it.
func TestSearchTakesTheLandTheAmuletMakesManaNow(t *testing.T) {
	seat := newSeat(0, withHand(spell(cardID(1), 0, "Golgari Spell", "{B}{G}")))
	seat.LandDropsPerTurn, seat.LandsPlayedThisTurn = 1, 1
	spent := planSwamp(cardID(21))
	spent.Tapped = true
	board := func(extra ...protocol.CardView) aiseat.Input {
		bf := append([]protocol.CardView{planForest(cardID(20)), spent}, extra...)
		return searchTo(t, seat, bf, "Cultivate — basic land onto the battlefield tapped", "battlefield", true)
	}
	gain := func(pol *heuristic.Policy, in aiseat.Input, label string) float64 {
		return rankValue(t, pol, in, label) - rankValue(t, withoutUntappedEntries(), in, label)
	}
	under := board(amulet(cardID(50), 0))
	if d := gain(heuristic.New(), under, "take Swamp"); d <= 0 {
		t.Errorf("the Swamp casts the spell now, and its price moved by %+.2f", d)
	}
	if d := gain(heuristic.New(), under, "take Forest"); d != 0 {
		t.Errorf("the Forest casts nothing, and its price moved by %+.2f", d)
	}
	if d := gain(heuristic.New(), board(), "take Swamp"); d != 0 {
		t.Errorf("without an Amulet the Swamp's price moved by %+.2f", d)
	}
}

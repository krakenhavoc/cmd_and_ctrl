package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// populate_new_token_test.go is #7150's Config.PopulateMakesNewToken
// (populate_new_token.go).

const (
	trostaniRow = "{1}{G}{W}, {T}: Populate."
	xavierRow   = "{T}, Remove a counter from another permanent you control: Populate. Activate only as a sorcery."
)

func populatesAsItStands() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.PopulateMakesNewToken = false })
}

func populator(name, label, mana string) protocol.CardView {
	c := creature(cardID(1), 0, name, 2, 5)
	c.TypeLine = "Legendary Creature — Dryad"
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: label, ManaCost: mana, TapCost: true,
		Purpose: &protocol.PurposeView{Answers: &[]string{"makes_blocker"}, Populate: 1}}}
	return c
}

func creatureToken(n int, name string, power, toughness int, edit ...cardOpt) protocol.CardView {
	c := creature(cardID(n), 0, name, power, toughness, edit...)
	c.IsToken = true
	c.TypeLine = "Token Creature — " + name
	return c
}

func plusCounters(n int) cardOpt {
	return func(c *protocol.CardView) { c.Counters = map[string]int{"+1/+1": n} }
}

func trostaniInput(t *testing.T, step string, board ...protocol.CardView) aiseat.Input {
	t.Helper()
	board = append(append(manaLands(3, 0, 90), populator("Trostani, Selesnya's Voice", trostaniRow, "{1}{G}{W}")), board...)
	return input(0, newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withBattlefield(board...), withTurn(9, 0, step)),
		passMove(0), activateMove(t, 0, cardID(1), "Trostani, Selesnya's Voice: "+trostaniRow, &legal.MoveCost{Mana: "{1}{G}{W}"}))
}

// Trostani populates when a token is worth copying and passes when a copy
// would be nothing: no creature token, one that lives on its counters
// (CR 704.5f), or a legendary one (CR 704.5j).
func TestTrostaniPopulatesOnlyWhatIsWorthCopying(t *testing.T) {
	opposing := creatureToken(5, "Dragon", 6, 6)
	opposing.Controller, opposing.Owner = seatID(1).String(), seatID(1).String()
	legend := creatureToken(5, "Marit Lage", 20, 20)
	legend.TypeLine = "Legendary Token Creature — Avatar"
	for _, tc := range []struct {
		name      string
		board     []protocol.CardView
		populates bool
	}{
		{"a 1/1 token", []protocol.CardView{creatureToken(5, "Myr", 1, 1)}, true},
		{"a 0/1 Plant with counters beside a Myr", []protocol.CardView{creatureToken(5, "Plant", 2, 3, plusCounters(2)), creatureToken(6, "Myr", 1, 1)}, true},
		{"no token", []protocol.CardView{creature(cardID(5), 0, "Bear", 2, 2)}, false},
		{"an opponent's token", []protocol.CardView{opposing}, false},
		{"a 0/0 with counters", []protocol.CardView{creatureToken(5, "Hydra", 6, 6, plusCounters(6))}, false},
		{"a legendary token", []protocol.CardView{legend}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := trostaniInput(t, "precombat_main", tc.board...)
			d := decide(t, heuristic.New(), in)
			if got := chose(t, in, d) != "Pass priority"; got != tc.populates {
				t.Errorf("populated = %v, want %v (%s)", got, tc.populates, d.Reason)
			}
		})
	}
	// Off, the 0/0 is copied for nothing.
	in := trostaniInput(t, "precombat_main", creatureToken(5, "Hydra", 6, 6, plusCounters(6)))
	if got := chose(t, in, decide(t, populatesAsItStands(), in)); got == "Pass priority" {
		t.Error("with the switch off it passed too; the test shows nothing")
	}
}

// The price is the copy's: the counters on the original add nothing.
func TestPopulatePriceIgnoresTheOriginalsCounters(t *testing.T) {
	label := "Trostani, Selesnya's Voice: " + trostaniRow
	plain := trostaniInput(t, "postcombat_main", creatureToken(5, "Plant", 1, 1))
	grown := trostaniInput(t, "postcombat_main", creatureToken(5, "Plant", 5, 5, plusCounters(4)))
	if a, b := rankValue(t, heuristic.New(), plain, label), rankValue(t, heuristic.New(), grown, label); !nearly(a, b) {
		t.Errorf("a 1/1 populates at %.2f, the same token with four counters at %.2f; want one price", a, b)
	}
	if a, b := rankValue(t, populatesAsItStands(), plain, label), rankValue(t, populatesAsItStands(), grown, label); b <= a {
		t.Errorf("switch off: %.2f and %.2f; the test no longer shows the difference", a, b)
	}
}

// The prompt names the token whose copy is worth the most, wherever it is
// listed.
func TestPopulatePicksTheBestCopy(t *testing.T) {
	grown := creatureToken(5, "Plant", 5, 6, plusCounters(5))
	bird := creatureToken(6, "Bird", 1, 1, keywords("flying"))
	centaur := creatureToken(7, "Centaur", 3, 3)
	tokens := []protocol.CardView{grown, bird, centaur}
	var moves []legal.Move
	for _, c := range tokens {
		moves = append(moves, choiceMove(t, 0, "populate", "copy "+c.Name, map[string]any{"card_ids": []string{c.InstanceID}}))
	}
	in := input(0, newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withBattlefield(tokens...), withTurn(9, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{ID: "populate", Kind: "choose_cards", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
			Reason: "Populate — choose a creature token you control to copy", ChooseDestination: "copy",
			Options: tokens, ChooseMin: 1, ChooseMax: 1})), moves...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "copy Centaur" {
		t.Errorf("populated %q, want the Centaur", got)
	}
	if got := chose(t, in, decide(t, populatesAsItStands(), in)); got != "copy Plant" {
		t.Errorf("with the switch off it populated %q, want the first listed", got)
	}
}

// Xavier Sal pays a counter from another permanent: he keeps a counter worth
// more than the copy and spends one that is worth less.
func TestXavierSalChargesTheCounterHePaysWith(t *testing.T) {
	xavierInput := func(token protocol.CardView, kind string, paid protocol.CardView) aiseat.Input {
		row := populator("Xavier Sal, Infested Captain", xavierRow, "")
		row.ActivatedAbilities[0].Purpose.Answers = nil
		m := activateMove(t, 0, cardID(1), "Xavier Sal, Infested Captain: "+xavierRow, nil)
		m.Params = mustJSON(t, map[string]any{"source_card_id": cardID(1), "ability_index": 0,
			"counter_source_ids": []string{paid.InstanceID}, "counter_kind": kind})
		return input(0, newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
			withBattlefield(row, token, paid), withTurn(9, 0, "postcombat_main")), passMove(0), m)
	}
	walker := creature(cardID(8), 0, "Walker", 0, 0)
	walker.TypeLine = "Legendary Planeswalker — Test"
	walker.Counters = map[string]int{"loyalty": 1}
	lone := creature(cardID(8), 0, "Hangarback", 1, 1, plusCounters(1))
	withered := creature(cardID(8), 0, "Withered", 3, 3)
	withered.Counters = map[string]int{"-1/-1": 1}
	big := creature(cardID(8), 0, "Big", 6, 6, plusCounters(2))
	myr := creatureToken(5, "Myr", 1, 1)
	for _, tc := range []struct {
		name      string
		kind      string
		paid      protocol.CardView
		token     protocol.CardView
		populates bool
	}{
		{"a planeswalker's last loyalty", "loyalty", walker, myr, false},
		{"the counter a 0/0 lives on", "+1/+1", lone, myr, false},
		{"a -1/-1 counter", "-1/-1", withered, myr, true},
		{"one of a big creature's counters for a 3/3", "+1/+1", big, creatureToken(5, "Centaur", 3, 3), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := xavierInput(tc.token, tc.kind, tc.paid)
			d := decide(t, heuristic.New(), in)
			if got := chose(t, in, d) != "Pass priority"; got != tc.populates {
				t.Errorf("populated = %v, want %v (%s)", got, tc.populates, d.Reason)
			}
		})
	}
}

// The switch is on by default and off in the frozen baseline.
func TestPopulateMakesNewTokenSwitch(t *testing.T) {
	if !heuristic.DefaultConfig().PopulateMakesNewToken || heuristic.BaselineConfig().PopulateMakesNewToken {
		t.Error("PopulateMakesNewToken must be on in DefaultConfig and off in BaselineConfig")
	}
}

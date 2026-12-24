package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// keyword_choice_test.go is Config.PriceKeywordChoices (#7554).

const ceratopsRow = "{G}: This creature gains your choice of reach, trample, or haste until end of turn."

var ceratopsKeywords = []string{"reach", "trample", "haste"}

func ceratops() protocol.CardView {
	c := creature(cardID(1), 0, "Shifting Ceratops", 5, 4)
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: ceratopsRow, ManaCost: "{G}",
		Purpose: &protocol.PurposeView{Answers: &[]string{"pump"}, Pump: &protocol.PumpView{OneOf: ceratopsKeywords}}}}
	return c
}

func keywordChoicesOff() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.PriceKeywordChoices = false })
}

// ceratopsRowInput offers the row or a pass, in `active`'s turn.
func ceratopsRowInput(t *testing.T, active int, step string, cards ...protocol.CardView) aiseat.Input {
	return input(0, newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(append(cards, manaLands(1, 0, 100)...)...), withTurn(7, active, step)),
		passMove(0), activateMove(t, 0, cardID(1), "Shifting Ceratops: "+ceratopsRow, nil))
}

// ceratopsPrompt asks which keyword of kws card id gains.
func ceratopsPrompt(t *testing.T, active int, step, id string, kws []string, cards ...protocol.CardView) aiseat.Input {
	ch := protocol.PendingChoiceView{ID: cardID(90), Chooser: seatID(0).String(), Kind: "option_pick", Source: id}
	var moves []legal.Move
	for i, kw := range kws {
		ch.PickOptions = append(ch.PickOptions, protocol.PickOptionView{Label: kw, Grants: kw, GrantsTo: []string{id}})
		moves = append(moves, choiceMove(t, 0, ch.ID, kw, map[string]any{"option_index": i}))
	}
	return input(0, newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(cards...), withTurn(7, active, step), withChoice(ch)), moves...)
}

func attackingMe(c protocol.CardView) protocol.CardView {
	c.AttackingTarget = seatID(0).String()
	c.Tapped = true
	return c
}

// data53's seed 7573200: after its own combat no keyword does anything, so
// the bot keeps its mana. Off, it spends it.
func TestCeratopsKeywordWaitsAfterCombat(t *testing.T) {
	attacked := ceratops()
	attacked.Tapped = true
	in := ceratopsRowInput(t, 0, "postcombat_main", attacked)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to pass", got)
	}
	if got := chose(t, in, decide(t, keywordChoicesOff(), in)); got == "Pass priority" {
		t.Error("with the switch off the heuristic passed too; the test shows nothing")
	}
}

// The same card with an attack or a block to gain.
func TestCeratopsKeywordIsBoughtWhenItDoesSomething(t *testing.T) {
	sick := ceratops()
	sick.SummoningSick = true
	healthy := ceratops()
	drake := attackingMe(creature(cardID(2), 1, "Drake", 3, 3, keywords("flying")))
	dragon := attackingMe(creature(cardID(2), 1, "Dragon Egg", 1, 1, keywords("flying", "deathtouch")))
	bear := attackingMe(creature(cardID(2), 1, "Bear", 2, 2))
	for _, tc := range []struct {
		name   string
		active int
		step   string
		cards  []protocol.CardView
		buys   bool
	}{
		{"haste to attack an open seat", 0, "precombat_main", []protocol.CardView{sick}, true},
		{"already able to attack an open seat", 0, "precombat_main", []protocol.CardView{healthy}, false},
		{"reach to block a flier", 1, "declare_attackers", []protocol.CardView{healthy, drake}, true},
		{"reach for a trade it does not want", 1, "declare_attackers", []protocol.CardView{healthy, dragon}, false},
		{"it can block a ground creature already", 1, "declare_attackers", []protocol.CardView{healthy, bear}, false},
		{"an opponent's main phase", 1, "precombat_main", []protocol.CardView{healthy}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := ceratopsRowInput(t, tc.active, tc.step, tc.cards...)
			d := decide(t, heuristic.New(), in)
			if got := chose(t, in, d) != "Pass priority"; got != tc.buys {
				t.Errorf("activated = %v, want %v (%s)", got, tc.buys, d.Reason)
			}
		})
	}
}

// The answer to the question is the keyword that does something now, not
// the first.
func TestKeywordChoicePicksWhatHelpsNow(t *testing.T) {
	sick := ceratops()
	sick.SummoningSick = true
	attacker := ceratops()
	attacker.AttackingTarget = seatID(1).String()
	attacker.Tapped = true
	chump := creature(cardID(2), 1, "Goblin", 1, 1)
	chump.BlockingTarget = cardID(1)
	blocker := ceratops()
	blocker.Power, blocker.Toughness = 1, 1
	blocker.BlockingTarget = cardID(2)
	giant := attackingMe(creature(cardID(2), 1, "Giant", 6, 6))
	for _, tc := range []struct {
		name   string
		active int
		step   string
		kws    []string
		cards  []protocol.CardView
		want   string
	}{
		{"summoning-sick before combat", 0, "precombat_main", ceratopsKeywords, []protocol.CardView{sick}, "haste"},
		{"chump-blocked", 0, "declare_blockers", ceratopsKeywords, []protocol.CardView{attacker, chump}, "trample"},
		{"a flier attacks", 1, "declare_attackers", []string{"haste", "trample", "reach"},
			[]protocol.CardView{ceratops(), attackingMe(creature(cardID(2), 1, "Drake", 3, 3, keywords("flying")))}, "reach"},
		{"blocking a giant", 1, "declare_blockers", []string{"flying", "vigilance", "deathtouch"}, []protocol.CardView{blocker, giant}, "deathtouch"},
		{"unblocked", 0, "declare_blockers", []string{"flying", "first strike", "lifelink"}, []protocol.CardView{attacker}, "lifelink"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := ceratopsPrompt(t, tc.active, tc.step, cardID(1), tc.kws, tc.cards...)
			d := decide(t, heuristic.New(), in)
			if got := chose(t, in, d); got != tc.want {
				t.Errorf("chose %q, want %q (%s)", got, tc.want, d.Reason)
			}
			if got := chose(t, in, decide(t, keywordChoicesOff(), in)); got != tc.kws[0] {
				t.Errorf("with the switch off it chose %q, want the first, %q", got, tc.kws[0])
			}
		})
	}
}

// One activation waits on the stack: a second would be paid for before the
// first keyword is known.
func TestCeratopsWaitsForItsActivationOnTheStack(t *testing.T) {
	sick := ceratops()
	sick.SummoningSick = true
	in := ceratopsRowInput(t, 0, "precombat_main", sick)
	in.View.StackItems = append(in.View.StackItems, protocol.StackItemView{ID: "item", Kind: "activated", Controller: seatID(0).String(), SourceCardID: cardID(1)})
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != "Pass priority" {
		t.Errorf("activated again over its own activation: %s", d.Reason)
	}
}

// A targeted row's grant of a keyword of choice (Golem Artisan) is worth
// the best of them on its target.
func TestTargetedKeywordChoiceReadsItsKeywords(t *testing.T) {
	const row = "{2}: Target artifact creature gains your choice of flying, trample, or haste until end of turn."
	artisan := creature(cardID(1), 0, "Golem Artisan", 3, 3)
	artisan.Tapped = true
	artisan.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: row, ManaCost: "{2}",
		Purpose: &protocol.PurposeView{Answers: &[]string{"combat_grant"}, Targets: &[]protocol.TargetPurposeView{{
			UntilEndOfTurn: "benefit", Pump: &protocol.PumpView{OneOf: []string{"flying", "trample", "haste"}}}}}}}
	for _, step := range []string{"precombat_main", "postcombat_main"} {
		golem := creature(cardID(2), 0, "Golem", 6, 6)
		golem.SummoningSick = true
		in := input(0, newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
			withBattlefield(append([]protocol.CardView{artisan, golem}, manaLands(2, 0, 100)...)...), withTurn(7, 0, step)),
			passMove(0), activateMove(t, 0, cardID(1), "Golem Artisan: "+row, nil, map[string]string{"kind": "card", "id": cardID(2)}))
		d := decide(t, heuristic.New(), in)
		if got, want := strings.HasPrefix(chose(t, in, d), "Golem Artisan"), step == "precombat_main"; got != want {
			t.Errorf("%s: activated = %v, want %v (%s)", step, got, want, d.Reason)
		}
	}
}

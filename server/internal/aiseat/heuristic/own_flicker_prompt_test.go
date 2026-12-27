package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

const soulherderRow = "Exile another target creature you control, then return that card to the battlefield under its owner's control"

// flickerPrompt is what the bot answers Soulherder's "you may", its trigger
// aimed at target, with rest beside them. declared is whether the trigger
// declares its flicker.
func flickerPrompt(t *testing.T, on, declared bool, target protocol.CardView, stack ...viewOpt) string {
	t.Helper()
	herder := creature(cardID(1), 0, "Soulherder", 1, 1, func(c *protocol.CardView) {
		row := protocol.AbilityRowView{Kind: "triggered", Label: soulherderRow}
		if declared {
			row.Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Flickers: true}}}
		}
		c.AbilityRows = []protocol.AbilityRowView{row}
	})
	item := protocol.StackItemView{ID: cardID(90), Kind: "triggered", SourceCardID: herder.InstanceID, Controller: seatID(0).String(),
		Label: "Soulherder — " + soulherderRow, Targets: []protocol.TargetRefView{{Kind: "card", ID: target.InstanceID}}}
	opts := append([]viewOpt{withBattlefield(herder, target), withTurn(6, 0, "end"),
		withChoice(protocol.PendingChoiceView{ID: "may", Kind: "trigger_prompt", Chooser: seatID(0).String(), Source: herder.InstanceID, Reason: "Soulherder — exile it?"}),
	}, stack...)
	opts = append(opts, func(v *protocol.GameView) { v.StackItems = append(v.StackItems, item) })
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, opts...)
	in := input(0, v,
		choiceMove(t, 0, "may", "Yes", map[string]any{"apply": true}),
		choiceMove(t, 0, "may", "No", map[string]any{"apply": false}))
	cfg := heuristic.DefaultConfig()
	cfg.DeclineOwnFlicker = on
	return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

// #8223: a trigger takes a target even when every one loses something, and
// the "you may" is where the bot can still refuse.
func TestAFlickerAtALossIsDeclined(t *testing.T) {
	bear := creature(cardID(20), 0, "Bear", 2, 2)
	drawer := creature(cardID(20), 0, "Cloudblazer", 2, 2, func(c *protocol.CardView) {
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "When this creature enters, you gain 2 life and draw two cards.", Enters: true}}
		c.Purpose = &protocol.PurposeView{Draws: 2, LifeGain: 2}
	})
	walker := creature(cardID(20), 0, "Hangarback Walker", 3, 3, withCounters("+1/+1", 3))
	token := creature(cardID(20), 0, "Thopter", 1, 1, func(c *protocol.CardView) { c.IsToken = true })
	for _, tc := range []struct {
		name         string
		target       protocol.CardView
		on, declared bool
		want         string
	}{
		{"a body made of counters", walker, true, true, "No"},
		{"a body made of counters, switch off", walker, false, true, "Yes"},
		{"a trigger that declares nothing", walker, true, false, "Yes"},
		{"a token", token, true, true, "No"},
		{"an enters trigger again", drawer, true, true, "Yes"},
		{"nothing lost", bear, true, true, "Yes"},
	} {
		if got := flickerPrompt(t, tc.on, tc.declared, tc.target); got != tc.want {
			t.Errorf("%s: the bot answered %q, want %q", tc.name, got, tc.want)
		}
	}
	// Counters are lost either way when a removal spell is waiting.
	herded := creature(cardID(20), 0, "Champion", 5, 5, withCounters("+1/+1", 1))
	c, it := removal(1, cardID(50), herded.InstanceID)
	if got := flickerPrompt(t, true, true, herded); got != "No" {
		t.Fatalf("with an empty stack the bot answered %q, want No", got)
	}
	if got := flickerPrompt(t, true, true, herded, withStack(c), withStackItems(it)); got != "Yes" {
		t.Errorf("under a removal spell the bot answered %q, want Yes: the flicker saves it", got)
	}
}

// A flickered planeswalker enters with its printed loyalty (CR 306.5b).
func TestAFlickerResetsLoyalty(t *testing.T) {
	jace := func(n int) protocol.CardView {
		return protocol.CardView{InstanceID: cardID(20), Name: "Jace", TypeLine: "Legendary Planeswalker — Jace", ManaCost: "{2}{U}{U}",
			Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true, StartingLoyalty: 4, Counters: map[string]int{"loyalty": n}}
	}
	if got := flickerPrompt(t, true, true, jace(7)); got != "No" {
		t.Errorf("a walker above its printed loyalty: %q, want No", got)
	}
	if got := flickerPrompt(t, true, true, jace(1)); got != "Yes" {
		t.Errorf("a walker below its printed loyalty: %q, want Yes", got)
	}
	low, full := jace(1), jace(4)
	full.InstanceID = cardID(21)
	src := creature(cardID(1), 0, "Felidar Guardian", 1, 4, func(c *protocol.CardView) {
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Exile up to one other target permanent you control, then return it",
			Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Flickers: true}}}}}
	})
	in := upToInput(t, protocol.LegalTargetsView{Max: 1}, src.InstanceID, []protocol.CardView{src, full, low}, full, low)
	pick := func(on bool) string {
		cfg := heuristic.DefaultConfig()
		cfg.OwnFlickerResetsLoyalty = on
		d := decide(t, heuristic.NewWithConfig(cfg), in)
		return string(in.Moves[d.Index].Params)
	}
	if on, off := pick(true), pick(false); on == off {
		t.Errorf("the pick is %s with and without the switch, want the walker on 1 loyalty with it", on)
	}
}

// Brago's flicker is worth a tapped rock, which comes back untapped, and not
// a creature's counters. An untapped rock gains nothing.
func TestATriggersFlickerUntapsARock(t *testing.T) {
	brago := creature(cardID(1), 0, "Brago", 2, 4, func(c *protocol.CardView) {
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Exile any number of target nonland permanents you control, then return them",
			Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Flickers: true}}}}}
	})
	herder := creature(cardID(2), 0, "Soulherder", 3, 3, withCounters("+1/+1", 2))
	ring := rock(cardID(3), 0, "Sol Ring", "{1}", protocol.ManaAbilityView{TapCost: true, Produced: "{C}{C}"})
	ring.Tapped = true
	pick := func(cands ...protocol.CardView) string {
		in := upToInput(t, protocol.LegalTargetsView{Max: 1}, brago.InstanceID, append([]protocol.CardView{brago}, cands...), cands...)
		return chose(t, in, decide(t, heuristic.New(), in))
	}
	if got := pick(herder, ring); got != "Sol Ring" {
		t.Errorf("the bot chose %q, want the tapped Sol Ring", got)
	}
	if got := pick(herder); got != noTarget {
		t.Errorf("with only a creature's counters to lose the bot chose %q, want %q", got, noTarget)
	}
	loot := creature(cardID(4), 0, "Cloudblazer", 2, 2, func(c *protocol.CardView) {
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "When this creature enters, you gain 2 life and draw two cards.", Enters: true}}
		c.Purpose = &protocol.PurposeView{Draws: 2, LifeGain: 2}
	})
	if got := pick(ring, loot); got != "Cloudblazer" {
		t.Errorf("the bot chose %q, want Cloudblazer's two cards over an untap", got)
	}
}

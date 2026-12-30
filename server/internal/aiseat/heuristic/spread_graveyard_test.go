package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// spread_graveyard_test.go pins #10230's half of Config.SpreadTriggerPicks:
// a trigger of the bot's own does not pick a card in its graveyard that a
// batch-mate already announced, since the first return takes the card
// and the repeat is countered by game rules (CR 608.2b), Scions and all.

const spawnbedLabel = "Spawnbed Protector — return up to one Eldrazi creature card to your hand, create two Eldrazi Scions"

// spawnbedPickInput is seed 17710003's end-step prompt at T11 (seat 2's
// m3c-eldrazi-incursion, here seat 0): an "up to one" pick over the
// graveyard's Eldrazi, with `pending` announced in the batch before it.
func spawnbedPickInput(t *testing.T, gy []protocol.CardView, pending []protocol.StackItemView) aiseat.Input {
	t.Helper()
	const choiceID = "choice-spawnbed"
	protector := creature(cardID(60), 0, "Spawnbed Protector", 6, 8)
	protector.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: spawnbedLabel}}
	var cards []string
	var moves []legal.Move
	for _, c := range gy {
		cards = append(cards, c.InstanceID)
		moves = append(moves, choiceMove(t, 0, choiceID, c.Name, map[string]any{"target": map[string]any{"kind": "card", "id": c.InstanceID}}))
	}
	moves = append(moves, choiceMove(t, 0, choiceID, "choose no target", map[string]any{"targets": []any{}}))
	v := newView([]protocol.PlayerView{newSeat(0, withGraveyard(gy...)), newSeat(1), newSeat(2), newSeat(3)},
		withTurn(11, 0, "end"), withBattlefield(protector),
		withChoice(protocol.PendingChoiceView{ID: choiceID, Kind: "pick_target", Chooser: seatID(0).String(),
			Source: protector.InstanceID, Reason: "up to one target Eldrazi creature card from your graveyard",
			SharedTargetKey: "256a7f54-0e8e-4d22-a0f7-ff2830e8884e|triggered|0|" + spawnbedLabel + "|step0",
			PickTarget:      &protocol.LegalTargetsView{Min: 0, Max: 1, Cards: cards}}))
	v.PendingTriggers = pending
	return input(0, v, moves...)
}

func eldraziCard(id int, name, cost string, p, tough int) protocol.CardView {
	c := creature(cardID(id), 0, name, p, tough)
	c.TypeLine = "Creature — Eldrazi"
	c.ManaCost = cost
	return c
}

func spawnbedPending(n int, target string) []protocol.StackItemView {
	protector := creature(cardID(60), 0, "Spawnbed Protector", 6, 8)
	var out []protocol.StackItemView
	for i := range n {
		it := pendingAt(protector, spawnbedLabel, target)
		it.ID += string(rune('a' + i))
		out = append(out, it)
	}
	return out
}

// TestSecondGraveyardReturnTakesAnotherCard is the T11 end step: two
// batch-mates have announced Hideous Taskmaster, so the third trigger
// takes the next-best Eldrazi, not the Taskmaster again.
func TestSecondGraveyardReturnTakesAnotherCard(t *testing.T) {
	taskmaster := eldraziCard(70, "Hideous Taskmaster", "{5}{C}", 6, 6)
	skulker := eldraziCard(71, "Deepfathom Skulker", "{5}{U}", 4, 4)
	cultist := eldraziCard(72, "Mutated Cultist", "{2}{B}", 3, 2)
	gy := []protocol.CardView{taskmaster, skulker, cultist}
	in := spawnbedPickInput(t, gy, spawnbedPending(2, taskmaster.InstanceID))
	if got := spreadChosen(t, false, in); got != taskmaster.Name {
		t.Fatalf("switch off took %q; the test wants the old pick, the Taskmaster, to show the repeat", got)
	}
	got := spreadChosen(t, true, in)
	if got == taskmaster.Name || got == "choose no target" {
		t.Errorf("third return took %q, want another Eldrazi: the Taskmaster is already taken", got)
	}
	// With nothing announced the first trigger still takes its best card.
	if got := spreadChosen(t, true, spawnbedPickInput(t, gy, nil)); got != taskmaster.Name {
		t.Errorf("first return took %q, want Hideous Taskmaster", got)
	}
}

// TestSecondGraveyardReturnWithNothingLeftPicksNone is the T10 end step:
// one Eldrazi in the graveyard and a batch-mate already returning it. The
// "up to one" trigger picks none, so its two Scions are still made.
func TestSecondGraveyardReturnWithNothingLeftPicksNone(t *testing.T) {
	taskmaster := eldraziCard(70, "Hideous Taskmaster", "{5}{C}", 6, 6)
	in := spawnbedPickInput(t, []protocol.CardView{taskmaster}, spawnbedPending(1, taskmaster.InstanceID))
	if got := spreadChosen(t, false, in); got != taskmaster.Name {
		t.Fatalf("switch off took %q; the test wants the old pick, the Taskmaster, to show the repeat", got)
	}
	if got := spreadChosen(t, true, in); got != "choose no target" {
		t.Errorf("second return took %q, want no target: a repeat is countered with its Scions", got)
	}
}

// TestGraveyardPickOfAnOpponentsItemStays: only the bot's own items count.
// An opponent's trigger at the same card says nothing about the bot's
// return resolving.
func TestGraveyardPickOfAnOpponentsItemStays(t *testing.T) {
	taskmaster := eldraziCard(70, "Hideous Taskmaster", "{5}{C}", 6, 6)
	pending := spawnbedPending(1, taskmaster.InstanceID)
	pending[0].Controller = seatID(1).String()
	in := spawnbedPickInput(t, []protocol.CardView{taskmaster}, pending)
	if got := spreadChosen(t, true, in); got != taskmaster.Name {
		t.Errorf("return took %q, want Hideous Taskmaster: the other item is an opponent's", got)
	}
}

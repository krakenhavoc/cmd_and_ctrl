package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// spread_triggers_test.go pins Config.SpreadTriggerPicks (#7025): a
// trigger of the bot's own does not aim at a pick a batch-mate already
// announced with an effect that does not stack.

// batchPickInput is src's pick_target prompt over the board's cards and
// the players given, with `pending` announced in the batch before it.
func batchPickInput(t *testing.T, src protocol.CardView, key string, harmful bool, board []protocol.CardView, pending []protocol.StackItemView, players ...int) aiseat.Input {
	t.Helper()
	const choiceID = "choice-batch"
	bf := append([]protocol.CardView{src}, board...)
	var cards []string
	var moves []legal.Move
	for _, c := range board {
		cards = append(cards, c.InstanceID)
		moves = append(moves, choiceMove(t, 0, choiceID, c.Name, map[string]any{"target": map[string]any{"kind": "card", "id": c.InstanceID}}))
	}
	var ps []string
	for _, i := range players {
		ps = append(ps, seatID(i).String())
		moves = append(moves, choiceMove(t, 0, choiceID, "Seat"+string(rune('0'+i)), map[string]any{"target": map[string]any{"kind": "player", "id": seatID(i).String()}}))
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(47)), newSeat(2), newSeat(3)},
		withTurn(28, 1, "declare_attackers"), withBattlefield(bf...),
		withChoice(protocol.PendingChoiceView{ID: choiceID, Kind: "pick_target", Chooser: seatID(0).String(),
			Source: src.InstanceID, Reason: "choose a target", SharedTargetKey: key,
			PickTarget: &protocol.LegalTargetsView{Min: 1, Max: 1, Cards: cards, Players: ps, Harmful: harmful}}))
	v.PendingTriggers = pending
	return input(0, v, moves...)
}

func pendingAt(src protocol.CardView, label string, target string) protocol.StackItemView {
	return protocol.StackItemView{ID: "pending-" + target, Kind: "triggered", Controller: seatID(0).String(),
		Owner: seatID(0).String(), SourceCardID: src.InstanceID, Label: label,
		Targets: []protocol.TargetRefView{{Kind: "card", ID: target}}}
}

func spreadChosen(t *testing.T, on bool, in aiseat.Input) string {
	t.Helper()
	c := heuristic.DefaultConfig()
	c.SpreadTriggerPicks = on
	return chose(t, in, decide(t, heuristic.NewWithConfig(c), in))
}

// TestSecondBounceGoesElsewhere is 53010 B turn 28: Hullbreaker Horror's
// first bounce is announced at Mondrak, Glory Dominus; the second goes at
// the attacking Meren, not at Mondrak again.
func TestSecondBounceGoesElsewhere(t *testing.T) {
	horror := creature(cardID(60), 0, "Hullbreaker Horror", 7, 8)
	horror.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Hullbreaker Horror — choose up to one"}}
	mondrak := creature(cardID(70), 1, "Mondrak, Glory Dominus", 4, 4)
	mondrak.ManaCost = "{2}{W}{W}"
	meren := creature(cardID(71), 1, "Meren of Clan Nel Toth", 3, 4)
	meren.ManaCost = "{2}{B}{G}"
	board := []protocol.CardView{mondrak, meren}
	key := "hullbreaker|triggered|0|Hullbreaker Horror — choose up to one|step0"
	pending := []protocol.StackItemView{pendingAt(horror, "Hullbreaker Horror — choose up to one", mondrak.InstanceID)}
	in := batchPickInput(t, horror, key, true, board, pending)
	if got := spreadChosen(t, false, in); got != mondrak.Name {
		t.Fatalf("switch off bounced %q; the test wants the old pick, Mondrak, to show the repeat", got)
	}
	if got := spreadChosen(t, true, in); got != meren.Name {
		t.Errorf("second bounce went at %q, want Meren: Mondrak is already bounced", got)
	}
	// With nothing announced the first bounce still takes Mondrak.
	if got := spreadChosen(t, true, batchPickInput(t, horror, key, true, board, nil)); got != mondrak.Name {
		t.Errorf("first bounce went at %q, want Mondrak", got)
	}
}

// TestSecondPingSparesADeadWalker is 53106 A turn 47: Omnath's first 3 is
// announced at The Eternal Wanderer, which it kills (1 loyalty there, 3
// here so that the Wanderer is the better pick on its own); the next 3
// goes at Elspeth, not at the Wanderer the first already kills.
func TestSecondPingSparesADeadWalker(t *testing.T) {
	omnath := creature(cardID(60), 0, "Omnath, Locus of Rage", 5, 5)
	label := "Omnath, Locus of Rage — 3 damage to any target"
	targets := []protocol.TargetPurposeView{{Slot: 0, Damage: 3}}
	omnath.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: label, Purpose: &protocol.PurposeView{Targets: &targets}}}
	wanderer := walkerCard(cardID(70), 1, "The Eternal Wanderer", 3)
	wanderer.ManaCost = "{4}{W}{W}"
	elspeth := walkerCard(cardID(71), 3, "Elspeth, Sun's Champion", 1)
	elspeth.ManaCost = "{2}{W}"
	board := []protocol.CardView{wanderer, elspeth}
	key := "omnath|triggered|0|" + label + "|step0"
	pending := []protocol.StackItemView{pendingAt(omnath, label, wanderer.InstanceID)}
	in := batchPickInput(t, omnath, key, false, board, pending)
	if got := spreadChosen(t, false, in); got != wanderer.Name {
		t.Fatalf("switch off pinged %q; the test wants the old pick, the Wanderer, to show the repeat", got)
	}
	if got := spreadChosen(t, true, in); got != elspeth.Name {
		t.Errorf("second ping went at %q, want Elspeth: the Wanderer is already dead", got)
	}
}

// TestSecondStealTakesAnotherCreature is 54106 A turn 29: Coercive
// Recruiter's first steal is announced at Thassa; the second takes Hakbal.
func TestSecondStealTakesAnotherCreature(t *testing.T) {
	recruiter := creature(cardID(60), 0, "Coercive Recruiter", 3, 3)
	label := "Coercive Recruiter — gain control of target creature"
	recruiter.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: label}}
	thassa := creature(cardID(70), 1, "Thassa, God of the Sea", 5, 5)
	thassa.ManaCost = "{2}{U}"
	thassa.TypeLine = "Legendary Enchantment Creature — God"
	hakbal := creature(cardID(71), 1, "Hakbal of the Surging Soul", 4, 4)
	hakbal.ManaCost = "{2}{G}{U}"
	board := []protocol.CardView{thassa, hakbal}
	key := "recruiter|triggered|0|" + label + "|step0"
	pending := []protocol.StackItemView{pendingAt(recruiter, label, thassa.InstanceID)}
	in := batchPickInput(t, recruiter, key, false, board, pending)
	if got := spreadChosen(t, false, in); got != thassa.Name {
		t.Fatalf("switch off took %q; the test wants the old pick, Thassa, to show the repeat", got)
	}
	if got := spreadChosen(t, true, in); got != hakbal.Name {
		t.Errorf("second steal took %q, want Hakbal: Thassa is already taken", got)
	}
}

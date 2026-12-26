package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tutor_search_dest_test.go — #8411: a creature's own tutor trigger to hand
// is priced as a card in hand, by the prompt's search_dest.

var tutorDestBlind = func(c *heuristic.Config) { c.TutorPicksReadSearchDest = false }

// triggerTutor is seat 0's search window for a trigger of source (on the
// battlefield, nothing on the stack) that puts one card into dest, over
// opts, with bf and hand.
func triggerTutor(t *testing.T, source protocol.CardView, reason, dest string, bf, hand []protocol.CardView, opts ...protocol.CardView) aiseat.Input {
	t.Helper()
	ch := libraryChoice("trigger-tutor", reason, 0, 1, opts...)
	ch.Kind = "search_library"
	ch.Source = source.InstanceID
	ch.SearchMax, ch.SearchMin, ch.SearchDest = 1, 1, dest
	seats := []protocol.PlayerView{newSeat(0, withLibrary(opts...), withHand(hand...)), newSeat(1), newSeat(2), newSeat(3)}
	in := input(0, newView(seats, withBattlefield(append(bf, source)...), withTurn(3, 0, "precombat_main"), withChoice(ch)))
	for _, o := range opts {
		in.Moves = append(in.Moves, choiceMove(t, 0, ch.ID, "take "+o.Name, ids(o.InstanceID)))
	}
	return in
}

func goblinCreatures() (siege, instigator, goliath, rabble protocol.CardView) {
	siege = creature(cardID(1), 0, "Siege-Gang Commander", 2, 2, withCost("{3}{R}{R}"))
	siege.Purpose = &protocol.PurposeView{Tokens: 3, CreatureTokens: 3}
	instigator = creature(cardID(2), 0, "Goblin Instigator", 1, 1, withCost("{1}{R}"))
	instigator.Purpose = &protocol.PurposeView{Tokens: 1, CreatureTokens: 1}
	goliath = creature(cardID(3), 0, "Goblin Goliath", 5, 4, withCost("{4}{R}{R}"))
	rabble = creature(cardID(4), 0, "Goblin Rabblemaster", 2, 2, withCost("{2}{R}"))
	return siege, instigator, goliath, rabble
}

// Goblin Matron's trigger on three Mountains with no land in hand: the
// board-piece price cuts a card more than a mana short by one flat step,
// so the six-mana Goblin Goliath, three turns of land drops away, beat the
// Rabblemaster it can cast now (seeds 1562003, 1562006: Matron picks were
// priced this way).
func TestGoblinMatronTakesACastableGoblinOverASixDrop(t *testing.T) {
	matron := creature(cardID(80), 0, "Goblin Matron", 1, 1, withCost("{2}{R}"))
	_, _, goliath, rabble := goblinCreatures()
	in := triggerTutor(t, matron, "Goblin Matron — a Goblin card, revealed, to hand", "hand",
		mountains(3, 30), nil, goliath, rabble)
	checkPick(t, in, withConfig(tutorDestBlind), "take Goblin Goliath")
	checkPick(t, in, heuristic.New(), "take Goblin Rabblemaster")
}

// Imperial Recruiter's reason names no destination (seed 1563007 turn 7).
// On three Mountains with Impact Tremors out and two Mountains in hand,
// Siege-Gang Commander is cast in two turns, and the board-piece price,
// which reads no lands in hand, took Goblin Instigator.
func TestImperialRecruiterCountsTheLandsInHand(t *testing.T) {
	recruiter := creature(cardID(80), 0, "Imperial Recruiter", 1, 1, withCost("{2}{R}"))
	tremors := enchantment(cardID(81), 0, "Impact Tremors", "{1}{R}")
	tremors.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "1 damage to each opponent",
		Purpose: &protocol.PurposeView{CreatureEnterPayoff: &protocol.CreatureEnterPayoffView{DamageEachOpponent: 1}}}}
	siege, instigator, _, _ := goblinCreatures()
	bf := append(mountains(3, 30), tremors)
	in := triggerTutor(t, recruiter, "Imperial Recruiter — a creature with power 2 or less", "hand",
		bf, mountains(2, 60), siege, instigator)
	checkPick(t, in, withConfig(tutorDestBlind), "take Goblin Instigator")
	checkPick(t, in, heuristic.New(), "take Siege-Gang Commander")
	// With no land in hand, the two-drop.
	in = triggerTutor(t, recruiter, "Imperial Recruiter — a creature with power 2 or less", "hand",
		bf, nil, siege, instigator)
	checkPick(t, in, heuristic.New(), "take Goblin Instigator")
}

// One card on top reads the same way; a search onto the battlefield, one
// with no stated destination and a pile of several cards for the library
// keep the search pricing.
func TestSearchDestPricesOnlyOneCardToHandOrTop(t *testing.T) {
	matron := creature(cardID(80), 0, "Goblin Matron", 1, 1, withCost("{2}{R}"))
	_, _, goliath, rabble := goblinCreatures()
	for _, tc := range []struct {
		name, dest, want string
	}{
		{"top", "library", "take Goblin Rabblemaster"},
		{"battlefield", "battlefield", "take Goblin Goliath"},
		{"unstated", "", "take Goblin Goliath"},
	} {
		in := triggerTutor(t, matron, "Goblin Matron — a Goblin card", tc.dest, mountains(3, 30), nil, goliath, rabble)
		t.Run(tc.name, func(t *testing.T) { checkPick(t, in, heuristic.New(), tc.want) })
	}
	in := triggerTutor(t, matron, "Gifts — up to four cards", "library", mountains(3, 30), nil, goliath, rabble)
	in.View.PendingChoices[0].SearchMax = 4
	checkPick(t, in, heuristic.New(), "take Goblin Goliath")
}

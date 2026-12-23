package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tutor_board_test.go — #7411: a tutor's pick reads what the board needs.

var tutorFlat = func(c *heuristic.Config) { c.TutorReadsBoard = false }

// tutorPick is a pick window for seat 0 at a table of seats, one answer
// per option.
func tutorPick(t *testing.T, seats []protocol.PlayerView, bf []protocol.CardView, step string, ch protocol.PendingChoiceView) aiseat.Input {
	t.Helper()
	in := input(0, newView(seats, withBattlefield(bf...), withTurn(12, 0, step), withChoice(ch)))
	for _, o := range ch.Options {
		in.Moves = append(in.Moves, choiceMove(t, 0, ch.ID, "take "+o.Name, ids(o.InstanceID)))
	}
	return in
}

func removalSpell(id, name, cost, mode string, returns *protocol.TargetReturnView) protocol.CardView {
	c := spell(id, 0, name, cost)
	c.TargetMode = mode
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	if returns != nil {
		c.Purpose.Targets = &[]protocol.TargetPurposeView{{Returns: returns}}
	}
	return c
}

// judged-2e1b3885-3335-s0 (seed 1382003): Diabolic Tutor with both live
// opponents' boards empty, five answers in hand and 15 Swamps takes the
// Exsanguinate that, with Y'shtola's 2, kills the seat at 14, not Utter
// End.
func TestDiabolicTutorTakesTheKillOverIdleRemoval(t *testing.T) {
	utter := removalSpell(cardID(1), "Utter End", "{2}{W}{B}", "permanent", nil)
	ex := sorcery(cardID(2), 0, "Exsanguinate", "{X}{B}{B}", &protocol.PurposeView{LoseLifeEachOpponentX: true})
	var hand []protocol.CardView
	for i := range 5 {
		hand = append(hand, removalSpell(cardID(10+i), "Doom Blade", "{1}{B}", "creature", nil))
	}
	yshtola := creature(cardID(20), 0, "Y'shtola, Night's Blessed", 2, 4)
	yshtola.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "2 damage to each opponent",
		Purpose: &protocol.PurposeView{CastPayoff: &protocol.CastPayoffView{Spells: "noncreature", MinManaValue: 3, DamageEachOpponent: 2}}}}
	tutor := func(life int, oppBoard ...protocol.CardView) aiseat.Input {
		seats := []protocol.PlayerView{
			newSeat(0, withLibrary(utter, ex), withHand(hand...)),
			newSeat(1, withLife(life)),
			newSeat(2, withLife(30)),
			newSeat(3, withEliminated()),
		}
		ch := libraryChoice("tutor", "Diabolic Tutor — search your library for a card", 1, 1, utter, ex)
		ch.Kind = "search_library"
		bf := append(swamps(15, 40), yshtola)
		return tutorPick(t, seats, append(bf, oppBoard...), "precombat_main", ch)
	}
	checkPick(t, tutor(14), heuristic.New(), "take Exsanguinate")
	checkPick(t, tutor(14), withConfig(tutorFlat), "take Utter End")
	// One short of the kill, the empty boards alone still leave Utter End
	// idle: the drain is the better card.
	checkPick(t, tutor(16), heuristic.New(), "take Exsanguinate")
	// With a threat to answer and no kill, Utter End.
	titan := creature(cardID(30), 1, "Grave Titan", 6, 6, withCost("{4}{B}{B}"))
	checkPick(t, tutor(40, titan), heuristic.New(), "take Utter End")
}

// judged-152dd73e-834-s2 (seed 1380902): Transmute with mana to spare takes
// Mana Drain, not Ornithopter of Paradise. Short of mana, the mana creature
// keeps its price.
func TestTransmuteTakesTheAnswerOverSpareRamp(t *testing.T) {
	bird := creature(cardID(1), 0, "Ornithopter of Paradise", 2, 2, withCost("{2}"), keywords("flying"))
	bird.TypeLine = "Artifact Creature — Thopter"
	bird.ManaAbilities = []protocol.ManaAbilityView{{TapCost: true, Produced: "{W|U|B|R|G}"}}
	drain := spell(cardID(2), 0, "Mana Drain", "{U}{U}")
	drain.TargetMode = "stack_spell"
	drain.Purpose = &protocol.PurposeView{Answers: &[]string{"counter"}}
	transmute := func(lands int, inHand ...protocol.CardView) aiseat.Input {
		seats := []protocol.PlayerView{newSeat(0, withLibrary(bird, drain), withHand(inHand...)), newSeat(1), newSeat(2)}
		ch := libraryChoice("transmute", "Transmute — a card with mana value two, to your hand", 1, 1, bird, drain)
		ch.Kind = "search_library"
		return tutorPick(t, seats, islands(lands), "precombat_main", ch)
	}
	spare := []protocol.CardView{manaLand(cardID(10), 0, "Island", "Basic Land — Island", "{U}"), manaLand(cardID(11), 0, "Island", "Basic Land — Island", "{U}")}
	checkPick(t, transmute(4, spare...), heuristic.New(), "take Mana Drain")
	checkPick(t, transmute(7), heuristic.New(), "take Mana Drain")
	checkPick(t, transmute(4, spare...), withConfig(tutorFlat), "take Ornithopter of Paradise")
	checkPick(t, transmute(3), heuristic.New(), "take Ornithopter of Paradise")
}

// judged-07d9ad78-896-s1 (seed 1381010): Dragonlord Ojutai's look takes
// Swords to Plowshares, not the Rapid Hybridization that leaves the
// opponent a 3/3.
func TestOjutaiTakesTheCleanRemoval(t *testing.T) {
	hybrid := removalSpell(cardID(1), "Rapid Hybridization", "{U}", "creature",
		&protocol.TargetReturnView{CreatureTokens: 1, TokenPower: 3, TokenToughness: 3})
	swords := removalSpell(cardID(2), "Swords to Plowshares", "{W}", "creature",
		&protocol.TargetReturnView{LifeEqualToPower: true})
	konrad := creature(cardID(30), 1, "Syr Konrad, the Grim", 5, 4, withCost("{3}{B}{B}"))
	var bf []protocol.CardView
	for i := range 4 {
		bf = append(bf, manaLand(cardID(40+i), 0, "Island", "Basic Land — Island", "{U}"),
			manaLand(cardID(50+i), 0, "Plains", "Basic Land — Plains", "{W}"))
	}
	seats := []protocol.PlayerView{newSeat(0, withLibrary(hybrid, swords)), newSeat(1), newSeat(2)}
	ch := libraryChoice("look", "Dragonlord Ojutai — put one of them into your hand", 1, 1, hybrid, swords)
	in := tutorPick(t, seats, append(bf, konrad), "combat_damage", ch)
	checkPick(t, in, heuristic.New(), "take Swords to Plowshares")
	checkPick(t, in, withConfig(tutorFlat), "take Rapid Hybridization")
}

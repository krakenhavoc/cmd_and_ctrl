package protocol

import "testing"

// trig60: combat-damage triggers that read a hand as they resolve (CR
// 608.2h). Labels are the engine's, ability texts the printed lines.

var (
	trig60WarAndPeace = [2]string{"Sword of War and Peace — damage to that player equal to the cards in their hand, and you gain 1 life for each card in your hand",
		"Whenever equipped creature deals combat damage to a player, Sword of War and Peace deals damage to that player equal to the number of cards in their hand and you gain 1 life for each card in your hand."}
	trig60FeastAndFamine = [2]string{"Sword of Feast and Famine — discard, untap your lands",
		"Whenever equipped creature deals combat damage to a player, that player discards a card and you untap all lands you control."}
	trig60FireAndIce = [2]string{"Sword of Fire and Ice — 2 damage, draw a card",
		"Whenever equipped creature deals combat damage to a player, Sword of Fire and Ice deals 2 damage to any target and you draw a card."}
	trig60Ohran = [2]string{"Ohran Frostfang — draw a card",
		"Whenever a creature you control deals combat damage to a player, draw a card."}
	trig60Looter = [2]string{"Looter — draw a card, then discard a card",
		"Whenever this creature deals combat damage to a player, draw a card, then discard a card."}
	trig60Hypnotic = [2]string{"Hypnotic Specter — that player discards a card at random",
		"Whenever this creature deals damage to an opponent, that player discards a card at random."}
)

func TestSuggestTriggerOrderACountOfAnOpponentsHandBeforeTheirDiscard(t *testing.T) {
	wantFirst(t, 40, trig60WarAndPeace, trig60FeastAndFamine, "a count of an opponent's hand before they discard")
	wantFirst(t, 40, trig60WarAndPeace, trig60Hypnotic, "a count of an opponent's hand before they discard")
	// Two discards, or a discard beside a draw, keep their place.
	wantUnsorted(t, 40, trig60FeastAndFamine, trig60Hypnotic)
	wantUnsorted(t, 40, trig60FeastAndFamine, trig60Ohran)
}

func TestSuggestTriggerOrderDrawsBeforeACountOfYourHand(t *testing.T) {
	wantFirst(t, 40, trig60FireAndIce, trig60WarAndPeace, "draws before what counts your hand")
	wantFirst(t, 40, trig60Ohran, trig60WarAndPeace, "draws before what counts your hand")
	// A loot ends with as many cards as it began: it keeps its place.
	wantUnsorted(t, 40, trig60Looter, trig60WarAndPeace)
	if tr := traitsOf(trig60FeastAndFamine); tr.Discards || tr.CountsOwnHand {
		t.Errorf("Feast and Famine's opponent discard was read as its controller's: %+v", tr)
	}
}

// All three Swords on one creature: Fire and Ice draws, War and Peace
// counts both hands, then Feast and Famine's discard.
func TestSuggestTriggerOrderThreeSwords(t *testing.T) {
	for _, batch := range [][3][2]string{
		{trig60FeastAndFamine, trig60WarAndPeace, trig60FireAndIce},
		{trig60WarAndPeace, trig60FeastAndFamine, trig60FireAndIce},
		{trig60FeastAndFamine, trig60FireAndIce, trig60WarAndPeace},
	} {
		got, _ := suggestFor(40, batch[0], batch[1], batch[2])
		names := []string{batch[got[0]][0], batch[got[1]][0], batch[got[2]][0]}
		if names[0] != trig60FireAndIce[0] || names[1] != trig60WarAndPeace[0] || names[2] != trig60FeastAndFamine[0] {
			t.Errorf("suggested %q", names)
		}
	}
}

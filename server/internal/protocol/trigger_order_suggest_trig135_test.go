package protocol

import "testing"

// trig135: the precon trigger-order audit. Promise of Aclazotz's "you may
// sacrifice a non-Demon creature. If you do, populate" and Encore's
// "sacrifice the tokens" trigger at the same end step (lcc-blood-rites).
// The forced sacrifice takes the Encore tokens either way, so the choice
// first can spend one of them and populate can copy another.

var (
	trig135Promise = [2]string{"Promise of Aclazotz — you may sacrifice a non-Demon creature; if you do, populate",
		"At the beginning of your end step, you may sacrifice a non-Demon creature. If you do, populate. (Create a token that's a copy of a creature token you control.)"}
	trig135Encore     = [2]string{"Encore — sacrifice the tokens", ""}
	trig135Mobilize   = [2]string{"Mobilize — sacrifice the Warriors", ""}
	trig135Chitter    = [2]string{"Chitterspitter — sacrifice a token, put an acorn counter on it", "At the beginning of your upkeep, you may sacrifice a token. If you do, put an acorn counter on this artifact."}
	trig135Stench     = [2]string{"Stenchskipper — sacrifice this creature", "At the beginning of the end step, if you control no Goblins, sacrifice this creature."}
	trig135Taskmaster = [2]string{"Demonic Taskmaster — sacrifice a creature other than this creature", "At the beginning of your upkeep, sacrifice a creature other than this creature."}
)

func TestSuggestTriggerOrderChosenSacrificeBeforeForcedSacrifice(t *testing.T) {
	const rule = "a sacrifice of your choice before your forced sacrifice"
	for _, first := range [][2]string{trig135Promise, trig135Chitter, trig135Taskmaster} {
		for _, then := range [][2]string{trig135Encore, trig135Mobilize, trig135Stench} {
			wantFirst(t, 30, first, then, rule)
		}
	}
}

// Two forced sacrifices, or two of the player's choice, keep their order:
// neither can spend what the other takes.
func TestSuggestTriggerOrderKeepsTwoSacrificesOfOneKind(t *testing.T) {
	wantUnsorted(t, 30, trig135Encore, trig135Mobilize)
	wantUnsorted(t, 30, trig135Chitter, trig135Taskmaster)
}

// trig135: Rotting Regisaur's upkeep "discard a card" beside Phyrexian
// Arena's draw. With a card in hand the draw goes first, for the wider
// choice; with none, the discard goes first and takes nothing, where the
// draw first hands it the card drawn.
var (
	trig135Arena     = [2]string{"Phyrexian Arena — draw a card, lose 1 life", "At the beginning of your upkeep, you draw a card and lose 1 life."}
	trig135Regisaur  = [2]string{"Rotting Regisaur — discard a card", "At the beginning of your upkeep, discard a card."}
	trig135Goblin    = [2]string{"Ultimate Green Goblin — discard a card, then create a Treasure token", "At the beginning of your upkeep, discard a card, then create a Treasure token."}
	trig135AetherRft = [2]string{"Aether Rift — discard a card at random", "At the beginning of your upkeep, discard a card at random. If you discard a creature card this way, return it from your graveyard to the battlefield unless any player pays 5 life."}
	trig135Shadow    = [2]string{"Shadow of the Goblin — discard a card; if you do, draw a card", "At the beginning of your first main phase, discard a card. If you do, draw a card."}
	trig135Loot      = [2]string{"Merfolk Looter — draw a card, then discard a card", "Whenever this creature attacks, draw a card, then discard a card."}
)

// suggestFirstWithHand is the label the pre-sort puts first for a and b,
// harvested in that order, with the hand empty or not.
func suggestFirstWithHand(a, b [2]string, empty bool) (string, string) {
	tr := []TriggerTraits{traitsOf(a), traitsOf(b)}
	tr[0].HandEmpty, tr[1].HandEmpty = empty, empty
	order, _ := SuggestTriggerOrder(tr, 30)
	pair := [2][2]string{a, b}
	return pair[order[0]][0], TriggerOrderSuggestedWhy([]TriggerTraits{tr[order[0]], tr[order[1]]}, 30)
}

func TestSuggestTriggerOrderDiscardsFirstWithAnEmptyHand(t *testing.T) {
	for _, discard := range [][2]string{trig135Regisaur, trig135Goblin} {
		if !traitsOf(discard).DiscardsForNothing {
			t.Errorf("%q does not read as a discard for nothing", discard[0])
		}
		for _, p := range [][2][2]string{{trig135Arena, discard}, {discard, trig135Arena}} {
			if first, why := suggestFirstWithHand(p[0], p[1], true); first != discard[0] || why != "a discard before your draws while your hand is empty" {
				t.Errorf("empty hand, %q harvested first: %q first (why %q), want the discard", p[0][0], first, why)
			}
			if first, why := suggestFirstWithHand(p[0], p[1], false); first != trig135Arena[0] || why != "draws before discards" {
				t.Errorf("a card in hand, %q harvested first: %q first (why %q), want the draw", p[0][0], first, why)
			}
		}
	}
}

// A discard that pays for the card it takes, or that draws too, still
// waits for the draw with an empty hand; a loot beside the discard keeps
// its place.
func TestSuggestTriggerOrderKeepsTheDrawFirstForADiscardThatPays(t *testing.T) {
	for _, discard := range [][2]string{trig135AetherRft, trig135Shadow} {
		if traitsOf(discard).DiscardsForNothing {
			t.Errorf("%q reads as a discard for nothing", discard[0])
		}
		for _, p := range [][2][2]string{{trig135Arena, discard}, {discard, trig135Arena}} {
			if first, _ := suggestFirstWithHand(p[0], p[1], true); first != trig135Arena[0] {
				t.Errorf("empty hand, %q harvested first: %q first, want the draw", p[0][0], first)
			}
		}
	}
	for _, p := range [][2][2]string{{trig135Loot, trig135Regisaur}, {trig135Regisaur, trig135Loot}} {
		tr := []TriggerTraits{traitsOf(p[0]), traitsOf(p[1])}
		tr[0].HandEmpty, tr[1].HandEmpty = true, true
		if why := TriggerOrderSuggestedWhy(tr, 30); why == "a discard before your draws while your hand is empty" {
			t.Errorf("%q then %q: the loot was moved by the empty-hand rule", p[0][0], p[1][0])
		}
	}
}

// #9895: Necrogoyf's "at the beginning of each player's upkeep, that
// player discards a card" is its controller's own discard on their own
// upkeep (OnOwnUpkeep), and another player's on anyone else's.
var (
	trig135Necrogoyf = [2]string{"Necrogoyf — that player discards a card", "At the beginning of each player's upkeep, that player discards a card."}
	trig135Pit       = [2]string{"Bottomless Pit — that player discards a card at random", "At the beginning of each player's upkeep, that player discards a card at random."}
	trig135Sword     = [2]string{"Sword of Feast and Famine — that player discards a card and you untap all lands you control",
		"Whenever equipped creature deals combat damage to a player, that player discards a card and you untap all lands you control."}
)

func TestSuggestTriggerOrderReadsAnEachUpkeepDiscardOnYourOwnUpkeep(t *testing.T) {
	for _, discard := range [][2]string{trig135Necrogoyf, trig135Pit} {
		tr := traitsOf(discard)
		if !tr.EachUpkeepDiscard || !tr.OpponentDiscards || tr.Discards {
			t.Fatalf("%q: traits %+v, want an each-upkeep discard read as another player's", discard[0], tr)
		}
		for _, p := range [][2][2]string{{trig135Arena, discard}, {discard, trig135Arena}} {
			for _, empty := range []bool{false, true} {
				tr := []TriggerTraits{traitsOf(p[0]), traitsOf(p[1])}
				for i := range tr {
					tr[i].HandEmpty = empty
					tr[i].OnOwnUpkeep()
				}
				order, _ := SuggestTriggerOrder(tr, 30)
				want := trig135Arena[0]
				if empty {
					want = discard[0]
				}
				if got := p[order[0]][0]; got != want {
					t.Errorf("own upkeep, empty hand %v, %q harvested first: %q first, want %q", empty, p[0][0], got, want)
				}
			}
			// On another player's upkeep the discard is theirs: no order.
			if got, sorted := suggestFor(30, p[0], p[1]); sorted {
				t.Errorf("another player's upkeep, %q harvested first: reordered to %v", p[0][0], got)
			}
		}
	}
	if tr := traitsOf(trig135Sword); tr.EachUpkeepDiscard {
		t.Errorf("Sword of Feast and Famine's discard reads as an each-upkeep discard")
	}
}

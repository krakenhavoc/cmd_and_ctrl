package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_shock_prompt_test.go is Config.ShockTappedOnlyIfPromptTaps (#9462):
// the land drop's "a shockland tapped costs one mana and no life" holds only
// while the pay-life prompt would enter it tapped.

func hallowedFountain(id string) protocol.CardView {
	c := namedLand(id, "Hallowed Fountain", "Land — Plains Island", tapsFor("{W|U}"))
	c.Purpose = &protocol.PurposeView{LandEntry: "pay_life"}
	return c
}

func instantCard(id, name, cost string) protocol.CardView {
	c := spell(id, 0, name, cost)
	c.TypeLine = "Instant"
	return c
}

// #9462, seed 8710005, seat 3, turn 7, cut down: six lands untapped and a
// hand of instants. The Island adds one mana value this turn, so the
// Fountain was the drop on the colour tie-break, and its prompt paid 2 life
// for the mana the Island makes for free.
func TestShocklandIsNotTheDropWhenItsPromptPaysForTheBasicsMana(t *testing.T) {
	island := untappedLand(cardID(1), "Island", "Basic Land — Island", "{U}")
	fountain := hallowedFountain(cardID(2))
	hand := []protocol.CardView{
		island, fountain,
		instantCard(cardID(3), "An Offer You Can't Refuse", "{U}"),
		instantCard(cardID(4), "Withering Torment", "{2}{B}"),
		instantCard(cardID(5), "Void Rend", "{W}{U}{B}"),
	}
	bf := []protocol.CardView{
		untappedLand(cardID(10), "Isolated Chapel", "Land", "{W|B}"),
		untappedLand(cardID(11), "Island", "Basic Land — Island", "{U}"),
		untappedLand(cardID(12), "Plains", "Basic Land — Plains", "{W}"),
		untappedLand(cardID(13), "Path of Ancestry", "Land", "{W|U|B|R|G}"),
		untappedLand(cardID(14), "Glacial Fortress", "Land", "{W|U}"),
		untappedLand(cardID(15), "Swamp", "Basic Land — Swamp", "{B}"),
	}
	moves := []legal.Move{passMove(0), landMove(t, 0, island.InstanceID), landMove(t, 0, fountain.InstanceID)}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(32), withHand(hand...)), newSeat(1)},
		withTurn(7, 0, "precombat_main"), withBattlefield(bf...))
	chooses(t, heuristic.New(), moves, v, island.InstanceID)
	off := heuristic.DefaultConfig()
	off.ShockTappedOnlyIfPromptTaps = false
	chooses(t, heuristic.NewWithConfig(off), moves, v, fountain.InstanceID)
	// City of Brass is not the free Island: its mana costs life each tap
	// (seed 8710001's Breeding Pool beside it), so the old reading stands.
	brass := untappedLand(cardID(6), "City of Brass", "Land", "{W|U|B|R|G}")
	brass.ManaAbilities[0].Label = "{T}: Add one mana of any color. City of Brass deals 1 damage to you."
	withBrass := []legal.Move{passMove(0), landMove(t, 0, brass.InstanceID), landMove(t, 0, fountain.InstanceID)}
	bv := newView([]protocol.PlayerView{newSeat(0, withLife(32), withHand(append([]protocol.CardView{brass}, hand[1:]...)...)), newSeat(1)},
		withTurn(7, 0, "precombat_main"), withBattlefield(bf...))
	chooses(t, heuristic.New(), withBrass, bv, fountain.InstanceID)
	// And the prompt would pay: the reason the Fountain was a bad drop.
	if got := shockPick(t, heuristic.New(), hand[2:], nil); got != "pay" {
		t.Fatalf("the prompt chose %q with a one-drop in hand; the test no longer shows the inconsistency", got)
	}
}

// Where the prompt would enter the shockland tapped (here near death, where
// 2 life is dear), the exception stands: the Tomb tapped costs the turn one
// mana and no life.
func TestShocklandTappedStillGoesFirstWhenThePromptWouldNotPay(t *testing.T) {
	woods, tomb := forest(cardID(10)), overgrownTomb(cardID(11))
	moves := []legal.Move{passMove(0), landMove(t, 0, woods.InstanceID), landMove(t, 0, tomb.InstanceID)}
	frog := creature(cardID(13), 0, "Spore Frog", 1, 1, withCost("{G}"))
	v := newView([]protocol.PlayerView{newSeat(0, withLife(3), withHand(woods, tomb, frog)), newSeat(1)}, withTurn(4, 0, "precombat_main"),
		withBattlefield(untappedLand(cardID(20), "Swamp", "Basic Land — Swamp", "{B}")))
	chooses(t, heuristic.New(), moves, v, tomb.InstanceID)
}

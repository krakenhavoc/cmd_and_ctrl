package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// library_pick_answer_test.go covers Config.LookPicksPriceAnswers (#7623):
// removal taken from a look into hand is worth what it removes.

func answersByMana(c *heuristic.Config) { c.LookPicksPriceAnswers = false }

// lookFor is Dragonlord Ojutai's look at opts with `sources` Islands out,
// the bot at `life`, and `theirs` across the table.
func lookFor(t *testing.T, sources, life int, theirs, hand []protocol.CardView, opts ...protocol.CardView) aiseat.Input {
	t.Helper()
	seat := newSeat(0, withLibrary(opts...), withHand(hand...))
	seat.Life = life
	seat.CommanderDamage = map[string]int{cardID(50): 8}
	ch := libraryChoice("look", "Dragonlord Ojutai — put one of them into your hand", 1, 1, opts...)
	return pickOne(t, seat, append(islands(sources), theirs...), "combat_damage", ch)
}

func lookSentinel() protocol.CardView {
	return creature(cardID(1), 0, "Esper Sentinel", 2, 2, withCost("{W/U}"))
}

func lookPongify() protocol.CardView {
	return removalSpell(cardID(2), "Pongify", "{U}", "creature", &protocol.TargetReturnView{CreatureTokens: 1, TokenPower: 3, TokenToughness: 3})
}

func lookSwords() protocol.CardView {
	return removalSpell(cardID(3), "Swords", "{U}", "creature", nil)
}

func TestALookTakesTheAnswerToABigThreat(t *testing.T) {
	flier := creature(cardID(40), 1, "Baneslayer", 5, 5, withAbilities("flying", "lifelink"))
	in := lookFor(t, 7, 30, []protocol.CardView{flier}, nil, lookSentinel(), lookSwords())
	checkPick(t, in, heuristic.New(), "take Swords")
	checkPick(t, in, withConfig(answersByMana), "take Esper Sentinel")
}

// judged-391e1346-1611-s3: a commander that has hit the bot and kills it in
// three more hits is worth answering though it comes back.
func TestALookAnswersACommanderOnALifeClock(t *testing.T) {
	aurelia := creature(cardID(50), 1, "Aurelia", 4, 4, withAbilities("flying", "vigilance", "haste"))
	aurelia.IsCommander = true
	theirs := []protocol.CardView{aurelia}
	checkPick(t, lookFor(t, 7, 12, theirs, nil, lookSentinel(), lookPongify()), heuristic.New(), "take Pongify")
	checkPick(t, lookFor(t, 7, 12, theirs, nil, lookSentinel(), lookPongify()), withConfig(answersByMana), "take Esper Sentinel")
	// At 40 life it is ten hits away, and only a 3/3 and a recast are won.
	checkPick(t, lookFor(t, 7, 40, theirs, nil, lookSentinel(), lookPongify()), heuristic.New(), "take Esper Sentinel")
}

// What must not change: with nothing across the table worth the card, with
// the only threat already answered from hand or out of the spell's reach,
// or with the bot short of its next land, the pick is the old one.
func TestALookLeavesTheseAnswersAlone(t *testing.T) {
	flier := creature(cardID(40), 1, "Baneslayer", 5, 5, withAbilities("flying", "lifelink"))
	hexproof := creature(cardID(40), 1, "Baneslayer", 5, 5, withAbilities("flying", "lifelink", "hexproof"))
	held := lookSwords()
	held.InstanceID = cardID(4)
	bolt := removalSpell(cardID(5), "Shock", "{U}", "any", nil)
	bolt.Purpose.Targets = &[]protocol.TargetPurposeView{{Damage: 2}}
	naturalize := removalSpell(cardID(6), "Naturalize", "{U}", "permanent", nil)
	bounce := lookSwords()
	bounce.Name, bounce.Purpose.RemovesByBounce = "Unsummon", true
	one := func(c protocol.CardView) []protocol.CardView { return []protocol.CardView{c} }
	for name, in := range map[string]aiseat.Input{
		"a 1/1":             lookFor(t, 7, 30, one(creature(cardID(40), 1, "Elf", 1, 1)), nil, lookSentinel(), lookSwords()),
		"already answered":  lookFor(t, 7, 30, one(flier), one(held), lookSentinel(), lookSwords()),
		"hexproof":          lookFor(t, 7, 30, one(hexproof), nil, lookSentinel(), lookSwords()),
		"damage too small":  lookFor(t, 7, 30, one(flier), nil, lookSentinel(), bolt),
		"unknown permanent": lookFor(t, 7, 30, one(flier), nil, lookSentinel(), naturalize),
		"bounce":            lookFor(t, 7, 30, one(flier), nil, lookSentinel(), bounce),
	} {
		t.Run(name, func(t *testing.T) { checkPick(t, in, heuristic.New(), "take Esper Sentinel") })
	}
	island := manaLand(cardID(7), 0, "Island", "Basic Land — Island", "{U}")
	checkPick(t, lookFor(t, 3, 30, one(flier), nil, island, lookSwords()), heuristic.New(), "take Island")
	checkPick(t, lookFor(t, 7, 30, one(flier), nil, island, lookSwords()), heuristic.New(), "take Swords")
}

func TestLookPicksPriceAnswersSwitch(t *testing.T) {
	if heuristic.BaselineConfig().LookPicksPriceAnswers || !heuristic.DefaultConfig().LookPicksPriceAnswers {
		t.Error("want LookPicksPriceAnswers on in DefaultConfig and off in BaselineConfig")
	}
}

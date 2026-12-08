package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Darigaaz, Shivan Champion — {2}{B}{R}{G} Legendary Creature — Dragon 5/5
// (Alchemy: Dominaria, GAP9 batch h001, #6479):
//
//	"Flying
//	 At the beginning of your end step, conjure a random card from
//	 Darigaaz, Shivan Champion's spellbook into exile face down with three
//	 egg counters on it. It gains 'At the beginning of your upkeep, if this
//	 card is exiled, remove an egg counter from it. Then if it has no egg
//	 counters on it, put it onto the battlefield.'"
//
// One name is drawn from the checked-in spellbook on the keyed pick stream
// (S7-18) and conjured into exile face down (ConjureSpec.FaceDown: the
// FaceDownExiled kind, which nobody may look at, and a log line that names no
// card) with three egg counters placed as it lands. The upkeep trigger is an
// exile bundle this card registers, given to the conjured card by the
// resolving trigger (Card.ExileGrants, ADR 0219), not perpetually, so it is
// lost when the card leaves exile (CR 400.7); the declared-zone harvest fires
// it from exile (S8-02). "Your upkeep" is the card's owner's, who conjured
// it. The intervening "if" is checked as it triggers and as it resolves
// (CR 603.4); an egg counter is removed if there is one, and if none is left
// the card is put onto the battlefield under its owner's control, turning
// face up as it leaves exile.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "c10723bf-e007-4ae9-9db1-a9fc6a824a26",
		Name:            "Darigaaz, Shivan Champion",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Grants: []effects.AbilityGrant{{
			Key:  darigaazShivanEggGrant,
			Zone: game.ZoneExile,
			Triggered: []game.TriggeredAbility{
				effects.InExile(effects.AtYourUpkeep("Darigaaz's egg — remove an egg counter; then if it has none, put it onto the battlefield",
					darigaazShivanHatch)),
			},
			Text: "At the beginning of your upkeep, if this card is exiled, remove an egg counter from it. Then if it has no egg counters on it, put it onto the battlefield.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.AtYourEndStep("Darigaaz, Shivan Champion — conjure a random card from its spellbook into exile face down with three egg counters",
				darigaazShivanConjure),
		},
	})
}

// darigaazShivanEggGrant is the exile bundle's key. An on-disk identity.
const darigaazShivanEggGrant = "darigaaz-shivan-champion/egg-upkeep"

// darigaazShivanEgg is the counter kind.
const darigaazShivanEgg = "egg"

func darigaazShivanConjure(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	names := effects.DrawFromSpellbook(ctx, effects.CheckSpellbook("Darigaaz, Shivan Champion"), 1)
	if len(names) == 0 {
		return nil
	}
	_, err := g.ConjureForEffect(game.ConjureSpec{
		Player:   ctx.Controller(),
		Source:   ctx.Source(),
		Names:    names,
		Zone:     game.ZoneExile,
		FaceDown: true,
		Counters: map[string]int{darigaazShivanEgg: 3},
		Then:     ctx.Tail(darigaazShivanLanded),
	})
	return err
}

// darigaazShivanLanded gives the conjured card the upkeep trigger. An
// on-disk key: never renamed, never reused.
var darigaazShivanLanded = effects.CardTail("then/darigaaz-shivan-champion-egg", func(ctx *effects.Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		ctx.Game.GrantAbilityToExiledCardForEffect(id, ctx.Source(), ctx.Controller(), darigaazShivanEggGrant)
	}
	return nil
})

// darigaazShivanHatch is the granted trigger's body, on the exiled card.
func darigaazShivanHatch(g *game.Game, item *game.StackItem) error {
	id := item.SourceCardID
	if g.Exile == nil || !g.Exile.Contains(id) {
		return nil
	}
	c, ok := g.LookupCardForEffect(id)
	if !ok {
		return nil
	}
	left := c.Counters[darigaazShivanEgg]
	if left > 0 {
		if err := g.AddCounterForEffect(id, darigaazShivanEgg, -1); err != nil {
			return err
		}
		left--
	}
	if left > 0 {
		return nil
	}
	_, err := g.ReturnFromExileToBattlefieldForEffect(id, c.Owner, false)
	return err
}

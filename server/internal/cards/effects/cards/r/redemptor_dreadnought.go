package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const redemptorDreadnoughtName = "Redemptor Dreadnought"

// Redemptor Dreadnought — Artifact Creature — Astartes Dreadnought {5},
// 4/4 (Warhammer 40,000 Commander, #6092):
//
//	"Fallen Warrior — As an additional cost to cast this spell, you may
//	 exile a creature card from your graveyard.
//	 Trample
//	 Plasma Incinerator — Whenever this creature attacks, if a card is
//	 exiled with it, it gets +X/+X until end of turn, where X is the power
//	 of the exiled card."
//
// Fallen Warrior is an optional cost (OptionalExileFromGraveyardLinked):
// taking it names one creature card in the caster's graveyard on
// cast_spell's exile_ids, and the card is exiled linked to the spell and
// then to the permanent it becomes (CR 607.2q), so a countered Dreadnought
// links nothing and a Dreadnought that left and came back is a new object
// with no claim on it (CR 400.7). Plasma Incinerator carries an intervening
// "if" (CR 603.4), checked as it triggers and again as it resolves, and X
// is the exiled card's power as it is in exile, its own characteristic-
// defining ability applied (CR 604.3, PowerAnywhereForEffect).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "bcd48403-7c4b-4b57-8a28-4007b36fe4d7",
		Name:            redemptorDreadnoughtName,
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		OptionalCosts: []game.AdditionalCost{
			effects.OptionalExileFromGraveyardLinked(1, "a creature card", func(c game.Card) bool { return c.IsCreature() }),
		},
		Triggered: []game.TriggeredAbility{
			effects.InterveningIf(effects.Cmdr2S36CondCardExiledWithThis{},
				effects.On(game.EventAttack, effects.Cmdr2S36ThisAttackedWithAnExiledCard,
					"Plasma Incinerator — Whenever this creature attacks, if a card is exiled with it, it gets +X/+X until end of turn, where X is the power of the exiled card.",
					redemptorDreadnoughtPump)),
		},
	})
}

// redemptorDreadnoughtPump is Plasma Incinerator's resolution: this
// creature gets +X/+X, X the power of the card exiled with it.
func redemptorDreadnoughtPump(g *game.Game, item *game.StackItem) error {
	src, ok := g.LookupCardForEffect(item.SourceCardID)
	if !ok {
		return nil
	}
	linked := effects.Cmdr2S36CardsExiledWithThis(g, &src)
	if len(linked) == 0 {
		return nil
	}
	x := 0
	for _, c := range linked {
		x += g.PowerAnywhereForEffect(*c)
	}
	return effects.BoostUntilEOT{Target: item.SourceCardID, Power: x, Toughness: x, Label: redemptorDreadnoughtName + " — +X/+X"}.Apply(effects.NewContext(g, item))
}

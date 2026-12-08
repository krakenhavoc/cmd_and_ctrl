package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Etali, Primal Garden — Legendary Creature — Elder Dinosaur {6}{G}, 7/7
// (Alchemy: Aetherdrift, S82 GAP9 h026, seam S9-15, #6479):
//
//	"Actualize — This spell costs {1} less to cast for each spell you've
//	 cast this game that wasn't from your starting deck.
//	 Trample
//	 Whenever Etali enters or attacks, conjure a random Dinosaur card into
//	 exile. You may cast that card this turn without paying its mana cost."
//
// Actualize is an ability word (CR 207.2c). The count is the game-long
// Player.NonDeckSpellsCast that Echogoyfs reads (S7-06's provenance), read
// as the spell is priced. The trigger draws one catalog card with the
// Dinosaur subtype (the owner's answer to Q2) on the keyed pick stream and
// conjures it into exile (S9-15 opened the exile door of the random
// conjure); a free-cast permission ({0}, X locked at 0, cast only) lasts
// until end of turn and keeps the card's own timing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "7e8e28e4-8df4-45bf-a338-e5a6a30348e7",
		Name:            "Etali, Primal Garden",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		SelfCostModifiers: []game.CostModifier{
			effects.CostsLessEach(func(q game.CostQuery) int {
				return q.Game.SpellsNotFromStartingDeckCastForEffect(q.Controller)
			}, "Actualize — This spell costs {1} less to cast for each spell you've cast this game that wasn't from your starting deck."),
		},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEntersOrAttacks("Etali, Primal Garden — conjure a random Dinosaur card into exile; you may cast it this turn without paying its mana cost",
				effects.Do(effects.Instruction(etaliPrimalGardenConjure))),
		},
	})
}

func etaliPrimalGardenConjure(ctx *effects.Context) error {
	ids, err := effects.ConjureRandomCardFor(ctx, ctx.Controller(), game.ZoneExile, false, game.CatalogCardFilter{Subtype: "Dinosaur"})
	if err != nil || len(ids) == 0 {
		return err
	}
	effects.GrantFreeCasts(ctx.Game, ctx.Controller(), ctx.Source(), "Etali, Primal Garden", game.TimingNormal, "", ids)
	return nil
}

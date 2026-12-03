package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Saint Elenda — Legendary Creature — Vampire Cleric {4}{W}{W}{W}, 4/7
// (Alchemy: Outlaws of Thunder Junction, Arena; S82 gap7 batch f211,
// #6479):
//
//	"Lifelink
//	 When Saint Elenda enters, conjure a card of your choice from Saint
//	 Elenda's spellbook into your hand. You may cast that card this turn
//	 without paying its mana cost.
//	 At the beginning of your end step, if you gained life this turn,
//	 create an X/X white Avatar creature token, where X is the amount of
//	 life you gained this turn."
//
// The conjure offers the whole checked-in spellbook (the S7-18 seam,
// spellbooks.go, ConjureFromSpellbookOfYourChoice); its keyed tail grants
// a free cast of that object from the hand until end of turn (an
// alternative cost of {0}, CR 118.9, at the card's normal timing).
//
// The end-step trigger is an intervening if (CR 603.4), checked as the
// step begins and again as it resolves; X is the turn's life-gained total
// (CR 119.9) read on resolution. No Avatar token card was printed for it,
// so the token is built as the text says: X/X, white, Avatar.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "8aad5f6d-45f8-4e03-adab-6b8edbfafd95",
		Name:            "Saint Elenda",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"lifelink"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Saint Elenda — conjure a card of your choice from Saint Elenda's spellbook into your hand; you may cast it this turn without paying its mana cost",
				effects.Do(effects.ConjureFromSpellbookOfYourChoice{Book: effects.CheckSpellbook("Saint Elenda"), Zone: game.ZoneHand, ThenTail: saintElendaFreeCast})),
			effects.On(game.EventBeginEndStep, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.B24YourEndStepAndYouGainedLifeThisTurn(ev, source, g)
			}, "Saint Elenda — create an X/X white Avatar creature token, where X is the amount of life you gained this turn",
				func(g *game.Game, item *game.StackItem) error {
					x := effects.B15LifeGainedThisTurn(g, item.Controller)
					if x <= 0 {
						return nil
					}
					return g.CreateTokenForEffect(item.Controller, effects.NewContext(g, item).TextToken(game.Card{
						Name:      "Avatar",
						TypeLine:  "Token Creature — Avatar",
						Power:     x,
						Toughness: x,
						Colors:    []string{"W"},
					}), 1)
				}),
		},
	})
}

// saintElendaFreeCast is "You may cast that card this turn without paying
// its mana cost", on the conjured object in the hand. An on-disk key:
// never renamed, never reused.
var saintElendaFreeCast = effects.CardTail("spellbook/saint-elenda-free-cast", func(ctx *effects.Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		c, ok := ctx.Game.LookupCardForEffect(id)
		if !ok {
			continue
		}
		ctx.Game.GrantCastPermissionToCardsForEffect(game.CastPermission{
			Player:     ctx.Controller(),
			Zone:       game.ZoneHand,
			Duration:   ctx.Game.UntilEndOfTurnDuration(),
			Cost:       "{0}",
			AltCostKey: game.AltCostKeyGrantedCost,
			CastOnly:   true,
			Source:     ctx.Source(),
			SourceName: "Saint Elenda",
			Label:      "Saint Elenda — cast " + c.Name + " without paying its mana cost",
		}, []game.Card{c})
	}
	return nil
})

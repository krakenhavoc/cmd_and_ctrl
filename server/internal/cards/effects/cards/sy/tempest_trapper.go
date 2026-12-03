package cardssy

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tempest Trapper — Creature — Otter Wizard {2}{U}, 2/4 (Alchemy: Bloomburrow):
//
//	"{T}: Add two mana in any combination of colors. Spend this mana only to
//	 cast instant or sorcery spells.
//	 Whenever you cast your third spell each turn, exile a random card from your
//	 library. Until end of turn, you may play that card without paying its mana
//	 cost."
//
// The mana is Flamebraider's two independent any-colour slots with a cast-only
// restriction to instants and sorceries. The trigger fires on the third spell
// the controller has cast this turn (the cast tally, Emeritus of Conflict's
// count): a random card of the library is drawn from the keyed pick stream,
// exiled, and its owner gets a free play of it until end of turn (a land
// counts as played, not cast).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8c886160-4895-40d1-a08d-10d5251ea512",
		Name:         "Tempest Trapper",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:         effects.ManaAbilityCost{Tap: true},
			Produced:     effects.AnyCombinationOfColors(2),
			Label:        "{T}: Add two mana in any combination of colors. Spend this mana only to cast instant or sorcery spells.",
			Restrictions: []string{effects.ManaRestrictCast, effects.ManaRestrictAnyType("Instant", "Sorcery")},
		}},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, effects.R37YouCastYourThirdSpellEachTurn,
				"Tempest Trapper — exile a random card from your library; until end of turn you may play it without paying its mana cost",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					p := g.PlayerByIDForEffect(ctx.Controller())
					if p == nil || p.Library == nil || len(p.Library.Cards) == 0 {
						return nil
					}
					ids := make([]uuid.UUID, 0, len(p.Library.Cards))
					for _, c := range p.Library.Cards {
						ids = append(ids, c.InstanceID)
					}
					picked := g.ChooseAtRandomForEffect(effects.RandomDraw(ctx), ids, 1)
					if len(picked) == 0 {
						return nil
					}
					window := effects.DurationUntilEndOfTurn(ctx)
					perm := effects.ExileTopWithPermission{Free: true, Window: &window}.Permission()
					perm.Player = ctx.Controller()
					perm.Label = "Tempest Trapper — play the exiled card without paying its mana cost this turn"
					return g.ExileCardWithPermissionForEffect(picked[0], perm)
				}),
		},
	})
}

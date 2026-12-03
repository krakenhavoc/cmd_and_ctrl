package cardsdi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Diminished Returner — Creature — Phyrexian Skeleton {1}{B}{B}, 4/3
// (Alchemy: Dominaria United, S82 GAP7 f120, #6479):
//
//	"Diminished Returner enters tapped.
//	 {B}{B}: Diminished Returner perpetually gets -1/-1, then return it to the
//	 battlefield. Activate only if Diminished Returner is in your graveyard and
//	 its toughness is 2 or greater."
//
// An ability of a card in your graveyard (you are its owner there, CR 108.4).
// The restriction is read as it is activated (a toughness of 2 or more, counting
// every earlier perpetual -1/-1); the change is the card's own (S7-04), so the
// returned creature is a 3/2, then a 2/1 the next time, and then the ability
// can no longer be activated.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d8ef2c24-1620-42a4-a2ba-884623e089a4",
		Name:         "Diminished Returner",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.SelfEntersTapped()},
		Activated: []effects.ActivatedAbility{{
			Label: "{B}{B}: Diminished Returner perpetually gets -1/-1, then return it to the battlefield. Activate only if Diminished Returner is in your graveyard and its toughness is 2 or greater.",
			Cost:  effects.ManaCost("{B}{B}"),
			// It returns tapped (it enters tapped): no blocker, nothing answered.
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Zones:   []game.ZoneKind{game.ZoneGraveyard},
			Condition: func(g *game.Game, _ uuid.UUID, source uuid.UUID) bool {
				c, ok := g.LookupCardForEffect(source)
				z := g.FindCardZoneForEffect(source)
				return ok && z != nil && z.Kind == game.ZoneGraveyard && c.Effective().Toughness >= 2
			},
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				id := item.SourceCardID
				if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneGraveyard {
					return nil
				}
				if err := effects.PerpetuallyModifyCard(ctx, id, game.ModifyPTMod(-1, -1)); err != nil {
					return err
				}
				return effects.ReturnFromGraveyard{Target: id, Dest: game.ZoneBattlefield}.Apply(ctx)
			},
		}},
	})
}

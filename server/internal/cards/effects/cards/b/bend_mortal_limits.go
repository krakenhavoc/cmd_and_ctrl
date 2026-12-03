package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Bend Mortal Limits — Sorcery {B} (Alchemy: Foundations; S82 GAP7 batch
// f185, #6479):
//
//	"Look at all creature and planeswalker cards in target player's hand.
//	 You may exile one of those cards. If you do, conjure a duplicate of
//	 that card into your graveyard."
//
// The look is ChooseFromRevealedHand's Look narrowed to the cards the
// filter passes (LookOnlyMatching): the caster learns the creature and
// planeswalker cards in that hand and no other card. The exile is the
// pick's own move; "if you do" is the card having reached exile, and the
// duplicate (S7-13) is the exiled card's printed card and its perpetual
// changes, conjured into the caster's graveyard and owned by the caster.
// The target may be the caster.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bc16970c-610e-498f-990e-71dba8a7eb5c",
		Name:         "Bend Mortal Limits",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target player"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.ChooseFromRevealedHand{
				Player:           effects.TargetedPlayer(ctx),
				Filter:           effects.Or(effects.Creature(), effects.Planeswalker()),
				Label:            "creature or planeswalker card",
				Look:             true,
				LookOnlyMatching: true,
				Optional:         true,
				Exile:            true,
				Then:             bendMortalLimitsExiled,
			}.Apply(ctx)
		},
	})
}

// bendMortalLimitsExiled is "If you do, conjure a duplicate of that card
// into your graveyard", told the chosen card once it has moved. An on-disk
// key.
var bendMortalLimitsExiled = effects.RevealedPickThen("revealed-pick/s82-gap7-f185-bend-mortal-limits-exiled",
	func(ctx *effects.Context, pick game.RevealedPick) error {
		if len(pick.Chosen) == 0 {
			return nil
		}
		id := pick.Chosen[0].InstanceID
		if z := ctx.Game.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneExile {
			return nil
		}
		_, err := effects.ConjureDuplicates(ctx, ctx.Controller(), game.ZoneGraveyard, game.KeyedTail{}, id)
		return err
	})

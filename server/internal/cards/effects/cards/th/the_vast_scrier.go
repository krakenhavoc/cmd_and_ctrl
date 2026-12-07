package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Vast Scrier — Legendary Creature — Human Cleric {1}{R}{W}{B}, 2/2
// (Unknown Event):
//
//	"Flying
//	 Whenever The Vast Scrier attacks a player, you may put a Soldier,
//	 Warrior, or Wizard creature card from your hand onto the battlefield
//	 tapped and attacking that player. If it has any "Whenever this
//	 creature attacks" triggers, those trigger. If you don't put a card
//	 onto the battlefield this way, scry 2."
//
// Kaalia of the Vast's shape (the same pick and the same put), then the
// S9-14 piece: the creature that entered attacking was never declared, so
// its own "whenever this creature attacks" abilities trigger only because
// the card says so (Game.TriggerOwnAttackTriggersForEffect), as though it
// had been declared attacking that player. Declining, having no such card,
// or a put that landed nothing is "you don't put a card onto the
// battlefield this way": scry 2.
//
// No simplification.
func init() {
	const label = "The Vast Scrier — you may put a Soldier, Warrior, or Wizard creature card from your hand onto the battlefield tapped and attacking that player"
	effects.Register(effects.Spec{
		OracleID:        "173d63fa-c467-4871-b2e1-6507cf3fb2c2",
		Name:            "The Vast Scrier",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Purpose:         game.Purpose{Scry: 2},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventAttack, func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
				return effects.ThisAttacked(ev, source, lki, g) && g.ClassifyAttackTargetForEffect(ev.Target) == game.AttackTargetPlayer
			}, label, func(g *game.Game, item *game.StackItem) error {
				defender := effects.TriggerAttackTarget(item)
				cands := effects.HandCardsMatching(g, item.Controller,
					effects.And(effects.Creature(), effects.Or(effects.Subtype("Soldier"), effects.Subtype("Warrior"), effects.Subtype("Wizard"))))
				if len(cands) == 0 {
					return effects.Scry{N: 2}.Apply(effects.NewContext(g, item))
				}
				g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
					Destination: game.ChooseOntoBattlefieldTapped,
					Chooser:     item.Controller,
					Source:      item.SourceCardID,
					Question:    label,
					Cards:       cands,
					Min:         0,
					Max:         1,
					ThenKey:     vastScrierPick,
					LiveZone:    game.ZoneHand,
					Carry:       []uuid.UUID{defender},
					Asked:       game.NewAskedItem(item),
				})
				return nil
			}),
		},
	})
}

// vastScrierPick puts the chosen card onto the battlefield tapped and
// attacking the player The Vast Scrier attacked, or scries 2 when nothing
// was chosen. An on-disk key: never renamed, never reused.
var vastScrierPick = game.RegisterChooseCardsThen("choose-cards/the-vast-scrier-put",
	func(g *game.Game, r game.CardsChosen) error {
		if r.Asked == nil {
			return nil
		}
		ctx := effects.NewContext(g, r.Asked)
		if !r.Answered || len(r.Picked) == 0 || len(r.Carry) == 0 {
			return effects.Scry{N: 2}.Apply(ctx)
		}
		card := r.Picked[0]
		if z := g.FindCardZoneForEffect(card); z == nil || z.Kind != game.ZoneHand {
			return effects.Scry{N: 2}.Apply(ctx)
		}
		attacking := uuid.Nil
		for _, ref := range g.AttackTargetsForEffect(r.Asked.Controller) {
			if ref.ID == r.Carry[0] {
				attacking = ref.ID
			}
		}
		then := ctx.ItemTail(vastScrierEntered)
		then.Carry = []uuid.UUID{attacking}
		return g.PutFromHandOntoBattlefieldKeyedForEffect(card, game.HandEntryOptions{
			Controller: r.Asked.Controller,
			Tapped:     true,
			Attacking:  attacking,
		}, then)
	})

// vastScrierEntered is "If it has any 'Whenever this creature attacks'
// triggers, those trigger. If you don't put a card onto the battlefield
// this way, scry 2." An on-disk key: never renamed, never reused.
var vastScrierEntered = effects.CardTail("the-vast-scrier/entered", func(ctx *effects.Context, o game.TailOutcome) error {
	var entered uuid.UUID
	for _, id := range o.IDs {
		if z := ctx.Game.FindCardZoneForEffect(id); z != nil && z.Kind == game.ZoneBattlefield {
			entered = id
		}
	}
	if entered == uuid.Nil {
		return effects.Scry{N: 2}.Apply(ctx)
	}
	defender := uuid.Nil
	if len(o.Tail.Carry) > 0 {
		defender = o.Tail.Carry[0]
	}
	ctx.Game.TriggerOwnAttackTriggersForEffect(entered, defender)
	return nil
})

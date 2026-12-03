package cardsj

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Kari Zev, Crew of Two — Legendary Creature — Human Pirate {2}{R}{R}, 3/3
// (Year of the Dragon, Arena Alchemy; #6479):
//
//	"Menace, haste
//	 Whenever Kari Zev attacks while you don't control a legendary Monkey,
//	 conjure a card named Ragavan, Nimble Pilferer onto the battlefield tapped
//	 and attacking. At the beginning of the next end step, if that card is on the
//	 battlefield, return it to its owner's hand."
//
// The trigger fires only if no legendary Monkey is under the controller's
// control as the attack is declared, and it is an intervening "if" (CR 603.4)
// checked again as it resolves. The conjured Ragavan enters tapped and is then
// put into the attack against the player Kari Zev attacks (it was never
// declared as an attacker, CR 508.4, so nothing that triggers on attacking sees
// it). The delayed trigger is scheduled for the next end step and returns that
// object (CR 400.7) to its owner's hand only if it is still on the battlefield.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "ce35dc1a-0142-464e-95b2-05c9dcf0bb5a",
		Name:            "Kari Zev, Crew of Two",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"menace", "haste"},
		Triggered: []game.TriggeredAbility{
			effects.InterveningIf(effects.CondBoard{Name: "you don't control a legendary Monkey", Test: kariZevNoLegendaryMonkey},
				effects.WheneverThisAttacks("Kari Zev — conjure a card named Ragavan, Nimble Pilferer onto the battlefield tapped and attacking; return it to its owner's hand at the beginning of the next end step",
					kariZevConjureRagavan)),
		},
	})
}

// kariZevConjureRagavan conjures Ragavan tapped, carrying the player (or
// planeswalker or battle) Kari Zev attacks to the tail that puts it into the attack.
func kariZevConjureRagavan(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	effects.CheckConjure("Kari Zev, Crew of Two", effects.Conjure{Names: []string{"Ragavan, Nimble Pilferer"}, Zone: game.ZoneBattlefield})
	defender := uuid.Nil
	if item.Trigger != nil {
		defender = item.Trigger.Event.Target
	}
	_, err := g.ConjureForEffect(game.ConjureSpec{
		Player: ctx.Controller(), Source: ctx.Source(), Names: []string{"Ragavan, Nimble Pilferer"},
		Zone: game.ZoneBattlefield, Tapped: true,
		Then: effects.WithCarry(ctx.ItemTail(kariZevRagavanAttacks), defender),
	})
	return err
}

// kariZevNoLegendaryMonkey is "you don't control a legendary Monkey".
func kariZevNoLegendaryMonkey(ctx *effects.Context) bool {
	monkey := "Monkey"
	if c, ok := ctx.Game.LookupCardForEffect(ctx.Source()); ok {
		monkey = c.TextSubtype("Monkey")
	}
	for _, c := range ctx.Game.BattlefieldCardsForEffect() {
		if c.Controller == ctx.Controller() && c.IsLegendary() && c.HasSubtype(monkey) {
			return false
		}
	}
	return true
}

// kariZevRagavanAttacks puts the conjured Ragavan into the attack on the player
// Kari Zev attacks and schedules its return. An on-disk key: never renamed,
// never reused.
var kariZevRagavanAttacks = effects.CardTail("conjure/kari-zev-ragavan-attacks", func(ctx *effects.Context, o game.TailOutcome) error {
	defender := effects.TailCarry0(o)
	for _, id := range o.IDs {
		if defender != uuid.Nil {
			ctx.Game.PutOnBattlefieldAttackingForEffect(id, defender)
		}
		c, ok := ctx.Game.LookupCardForEffect(id)
		if !ok {
			continue
		}
		if err := (effects.ScheduleDelayedTrigger{
			At:     game.StepEnd,
			Label:  "Kari Zev — return Ragavan to its owner's hand if it is on the battlefield",
			Cards:  []uuid.UUID{id},
			Body:   kariZevReturnBody,
			Params: game.EffectParams{Object: game.ObjectRef{ID: id, Epoch: c.ObjectEpoch}},
		}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
})

// kariZevReturnBody is "if that card is on the battlefield, return it to its
// owner's hand": the object the delayed trigger names (CR 603.7c), if it is still
// that object on the battlefield. An on-disk key: never renamed, never reused.
var kariZevReturnBody = game.DelayedBody("return/kari-zev-ragavan-to-hand", func(g *game.Game, item *game.StackItem, p game.EffectParams) error {
	c, ok := g.LookupCardForEffect(p.Object.ID)
	if !ok || c.ObjectEpoch != p.Object.Epoch || !effects.OnBattlefield(g, p.Object.ID) {
		return nil
	}
	return effects.NothingIfGone(g.BounceToHandForEffect(p.Object.ID))
})

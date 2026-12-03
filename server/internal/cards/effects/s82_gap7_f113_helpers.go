package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f113_helpers.go — S82 GAP7 batches f113 to f117 (#6479): the
// shared vocabulary of the perpetual-change cards (seam S7-04).

// Gap7ChooseInHand is "choose a <kind> card in your hand. It perpetually
// <does something>": the controller picks one matching card in their hand as
// the ability resolves (a choice, not a target, hidden from the table) and
// `apply` changes it. A hand with no matching card asks nothing. `key` is
// the pick's on-disk identity ("choose-cards/<card>-<what>"): never renamed,
// never reused. Call it from the card's init, once.
func Gap7ChooseInHand(key, question string, match func(c game.Card) bool, apply func(g *game.Game, id uuid.UUID) error) Effect {
	return gap7ChooseInHand(key, question, 1, match, apply)
}

// Gap7MayChooseInHand is Gap7ChooseInHand for "you may choose": the pick
// has a minimum of none, so the player may decline.
func Gap7MayChooseInHand(key, question string, match func(c game.Card) bool, apply func(g *game.Game, id uuid.UUID) error) Effect {
	return gap7ChooseInHand(key, question, 0, match, apply)
}

func gap7ChooseInHand(key, question string, minPicks int, match func(c game.Card) bool, apply func(g *game.Game, id uuid.UUID) error) Effect {
	then := game.RegisterChooseCardsThen(key, func(g *game.Game, r game.CardsChosen) error {
		if len(r.Picked) == 0 {
			return nil
		}
		return apply(g, r.Picked[0])
	})
	return func(g *game.Game, item *game.StackItem) error {
		var ids []uuid.UUID
		if p := g.PlayerByIDForEffect(item.Controller); p != nil && p.Hand != nil {
			for _, c := range p.Hand.Cards {
				if match(c) {
					ids = append(ids, c.InstanceID)
				}
			}
		}
		if len(ids) == 0 {
			return nil
		}
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser:    item.Controller,
			FromPlayer: item.Controller,
			Source:     item.SourceCardID,
			Question:   question,
			Cards:      ids,
			Min:        minPicks,
			Max:        1,
			ThenKey:    then,
			LiveZone:   game.ZoneHand,
		})
		return nil
	}
}

// Gap7CreatureCard is the quality "a creature card".
func Gap7CreatureCard(c game.Card) bool { return c.IsCreature() }

// Gap7PerpetualMods is `apply` for a pick that gets the same perpetual
// changes: "It perpetually gets +2/+2".
func Gap7PerpetualMods(sourceName string, mods ...game.Mod) func(g *game.Game, id uuid.UUID) error {
	return func(g *game.Game, id uuid.UUID) error {
		return g.PerpetuallyModifyForEffect(id, sourceName, mods...)
	}
}

// Gap7PerpetualKeyword is `apply` for "It perpetually gains <keyword>".
func Gap7PerpetualKeyword(keyword string) func(g *game.Game, id uuid.UUID) error {
	return func(g *game.Game, id uuid.UUID) error {
		return g.GainKeywordPerpetuallyForEffect(id, keyword)
	}
}

// Gap7ReturnThen is the delayed body of "At the beginning of the next end
// step, return that creature to its owner's hand. If you do, <then>": the
// listed creature goes back to its owner's hand if it is still on the
// battlefield, and `then` runs only for a card that really reached a hand
// (CR 400.7). It registers the body under `key` and its tail under
// key+"/tail".
func Gap7ReturnThen(key string, then game.TailFunc) game.BodyRef {
	tail := game.RegisterTail(key+"/tail", then)
	return game.SimpleDelayedBody(key, func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		for _, t := range item.Targets {
			if t.Kind != game.TargetCard {
				continue
			}
			if z := g.FindCardZoneForEffect(t.ID); z == nil || z.Kind != game.ZoneBattlefield {
				continue
			}
			if err := (BounceToHand{Target: t.ID, ThenTail: game.KeyedTail{Ref: tail, Player: item.Controller, Source: ctx.Source()}}).Apply(ctx); err != nil {
				return err
			}
		}
		return nil
	})
}

// Gap7ReturnThenPerpetual is Gap7ReturnThen where "if you do" is "it
// perpetually gets <mods>".
func Gap7ReturnThenPerpetual(key, sourceName string, mods ...game.Mod) game.BodyRef {
	return Gap7ReturnThen(key, func(g *game.Game, o game.TailOutcome) error {
		for _, id := range o.IDs {
			if err := g.PerpetuallyModifyForEffect(id, sourceName, mods...); err != nil {
				return err
			}
		}
		return nil
	})
}

// Gap7AttackingCreatureTrigger is "Whenever you attack, up to one target
// attacking creature can't be blocked this turn. At the beginning of the
// next end step, return that creature to its owner's hand. If you do …"
// (the Alora of Alchemy: Baldur's Gate): the can't-be-blocked is applied as
// it resolves and `body` is scheduled for the next end step.
func Gap7AttackingCreatureTrigger(name, label string, body game.BodyRef) game.TriggeredAbility {
	return OncePerBatch(Targeting(
		On(game.EventAttack, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
			return AttackDeclaredByYou(ev, source.Controller)
		}, label, func(g *game.Game, item *game.StackItem) error {
			ctx := NewContext(g, item)
			for _, t := range ctx.LegalTargets() {
				if t.Kind != game.TargetCard {
					continue
				}
				if err := (RestrictUntilEOT{Target: t.ID, Restrictions: game.CantBeBlocked, Label: name + " — can't be blocked"}).Apply(ctx); err != nil {
					return err
				}
				return ScheduleDelayedTrigger{
					Label: name + " — return it to its owner's hand",
					Cards: []uuid.UUID{t.ID},
					Body:  body,
				}.Apply(ctx)
			}
			return nil
		}),
		TargetCreature("up to one target attacking creature", AttackingCreature()).WithCount(0, 1)))
}

// Gap7HookHorrorMolt is Hook Horror's death trigger: the card, if it is
// still in its owner's graveyard, perpetually gets -1/-1, and if its
// toughness is then 1 or greater it returns to the battlefield under its
// owner's control.
func Gap7HookHorrorMolt(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	id := ctx.Source()
	z := g.FindCardZoneForEffect(id)
	if z == nil || z.Kind != game.ZoneGraveyard || !SameGraveyardObject(z, item) {
		return nil
	}
	if err := PerpetuallyModifyCard(ctx, id, game.ModifyPTMod(-1, -1)); err != nil {
		return err
	}
	c, ok := g.LookupCardForEffect(id)
	if !ok || c.Effective().Toughness < 1 {
		return nil
	}
	return ReturnFromGraveyard{Target: id, Dest: game.ZoneBattlefield}.Apply(ctx)
}

// Gap7ChaosBalorDiscardSeek is Chaos Balor's first bullet: the target
// player discards their whole hand, then seeks as many nonland cards as
// they discarded.
func Gap7ChaosBalorDiscardSeek(_ *game.StackItem, ctx *Context, occ int) error {
	t, ok := ModeTarget(ctx, occ)
	if !ok || t.Kind != game.TargetPlayer {
		return nil
	}
	n, err := DiscardWholeHand(ctx.Game, t.ID)
	if err != nil || n == 0 {
		return err
	}
	return Seek{Player: t.ID, N: n, Match: SeekNonland}.Apply(ctx)
}

// Gap7ChaosBalorDamageTreasures is the second bullet: 2 damage to the
// target player, and that player creates two Treasure tokens.
func Gap7ChaosBalorDamageTreasures(_ *game.StackItem, ctx *Context, occ int) error {
	t, ok := ModeTarget(ctx, occ)
	if !ok || t.Kind != game.TargetPlayer {
		return nil
	}
	if err := (DealDamage{Source: ctx.Source(), Target: t.ID, Amount: 2}).Apply(ctx); err != nil {
		return err
	}
	return CreateToken{Controller: t.ID, Template: TreasureToken(), N: 2}.Apply(ctx)
}

// Gap7ChaosBalorDamageCreatures is the third bullet: 2 damage to each
// creature the target player controls as it resolves, which then
// perpetually get +2/+0.
func Gap7ChaosBalorDamageCreatures(_ *game.StackItem, ctx *Context, occ int) error {
	t, ok := ModeTarget(ctx, occ)
	if !ok || t.Kind != game.TargetPlayer {
		return nil
	}
	ids := CreaturesControlledByPlayer(ctx.Game, t.ID)
	return DealDamageToEachThen(ctx, ids, 2, ctx.ItemTail(gap7ChaosBalorPump))
}

// gap7ChaosBalorPump is "those creatures perpetually get +2/+0", told each
// creature once its damage has settled. An on-disk key: never renamed,
// never reused.
var gap7ChaosBalorPump = RecipientTail("recipient/gap7-f113-chaos-balor-pump", func(ctx *Context, target uuid.UUID, _ int, _ game.TailOutcome) error {
	if target == uuid.Nil {
		return nil
	}
	return PerpetuallyModifyCard(ctx, target, game.ModifyPTMod(2, 0))
})

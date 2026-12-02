package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// YourCreatureBecameBlocked is "whenever a creature you control becomes
// blocked" (CR 509.3c): the attacker the event names is a creature the
// source's controller controls.
func YourCreatureBecameBlocked(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventBecomesBlocked {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.Target)
	return ok && c.IsCreature() && c.Controller == source.Controller
}

// MayUntapAndRemoveFromCombat is the Gustcloak creatures' trigger: "you may
// untap <it> and remove it from combat" for a creature that became blocked.
// When is the printed condition (this creature, or a creature you control);
// the creature acted on is the attacker the event names, if it is still the
// object that was blocked (CR 400.7). Optional as it resolves (CR 603.5);
// accepting untaps it and removes it from combat (CR 506.4).
func MayUntapAndRemoveFromCombat(name string, when When) game.TriggeredAbility {
	return Optional(On(game.EventBecomesBlocked, when,
		name+" — you may untap it and remove it from combat",
		func(g *game.Game, item *game.StackItem) error {
			if item == nil || item.Trigger == nil {
				return nil
			}
			id := item.Trigger.Event.Target
			if id == uuid.Nil {
				id = item.Trigger.Event.CardID
			}
			if !OnBattlefield(g, id) {
				return nil
			}
			if id == item.SourceCardID && !SourceIsStillThisPermanent(g, item) {
				return nil
			}
			if err := g.UntapTargetForEffect(id); err != nil {
				return err
			}
			return g.RemoveFromCombatForEffect(id)
		}),
		name+" — untap it and remove it from combat?")
}

// DamagedPlayerDiscards is "that player discards N cards": the damaged
// player (the combat damage event's target) chooses and discards N cards
// (CR 701.9a). A player who has left the game discards nothing.
func DamagedPlayerDiscards(g *game.Game, item *game.StackItem, n int, name string) error {
	if item == nil || item.Trigger == nil {
		return nil
	}
	victim := item.Trigger.Event.Target
	if g.PlayerByIDForEffect(victim) == nil {
		return nil
	}
	g.QueueDiscardChoiceForEffect(game.DiscardPrompt{
		Player:   victim,
		Source:   item.SourceCardID,
		N:        n,
		Question: name + " — discard cards",
		Asked:    game.NewAskedItem(item),
	})
	return nil
}

// ChooseTypeOtherThanWallBecomes is "choose a creature type other than Wall.
// Target creature becomes that type until end of turn" (Unnatural Selection's
// clause): the type is chosen as the ability resolves (CR 608.2d) and sets the
// creature's creature types (CR 205.1a, 613.1d) until end of turn (CR 611.2c).
// A target that has left by then is not affected (CR 400.7).
func ChooseTypeOtherThanWallBecomes(name string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		id, ok := B16FirstLegalTargetCard(ctx)
		if !ok {
			return nil
		}
		g.QueueCreatureTypeChoiceThenForEffect(game.CreatureTypePrompt{
			Chooser:  item.Controller,
			Source:   item.SourceCardID,
			Question: name + " — choose a creature type other than Wall",
			Except:   []string{"Wall"},
			ThenTail: WithCarry(ctx.ItemTail(oldD045TypeChosen), id),
		})
		return nil
	}
}

// oldD045TypeChosen makes the carried creature the chosen type until end of
// turn. An on-disk key: never renamed, never reused.
var oldD045TypeChosen = CreatureTypeChosen("then/old-d045-type-other-than-wall-chosen", func(ctx *Context, t string, o game.TailOutcome) error {
	target := TailCarry0(o)
	if c, ok := ctx.Game.LookupCardForEffect(target); !ok || !OnBattlefield(ctx.Game, c.InstanceID) {
		return nil
	}
	return UntilEndOfTurn(ctx, target, nil, "becomes a "+t+" until end of turn", game.SetCreatureTypesMod(t))
})

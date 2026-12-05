package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// OldF089ShadowheartEndStep is the clause every Shadowheart shares: "At the
// beginning of your end step, <this> deals 1 damage to each player." The
// damage is dealt by the permanent itself, to every player in turn order
// (CR 120.3), and the controller is a player too.
func OldF089ShadowheartEndStep(name string) game.TriggeredAbility {
	return AtYourEndStep(name+" — deals 1 damage to each player",
		func(g *game.Game, item *game.StackItem) error {
			return B38DamageEachPlayer(NewContext(g, item), 1)
		})
}

// YouLostLifeOnYourTurn is the condition of "Whenever you lose life during
// your turn": the event took life from the trigger's controller (a drain or
// damage that really cost life, CR 119.3, 120.3a) while it is that player's
// turn. One event is one trigger.
func YouLostLifeOnYourTurn(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if !IsYourTurn(g, source.Controller) {
		return false
	}
	_, lost := S22PlayerLostLife(ev, source.Controller, g)
	return lost
}

// OldF089YouLoseLifeOnYourTurn is "Whenever you lose life during your turn,
// <effect>" for an effect that does not read how much was lost.
func OldF089YouLoseLifeOnYourTurn(label string, effect Effect) game.TriggeredAbility {
	return OnAny([]game.EventKind{game.EventChangeLife, game.EventDealDamage}, YouLostLifeOnYourTurn, label, effect)
}

// OldF089YouLoseLifeOnYourTurnThatMuch is the same trigger for "that much":
// the life just lost rides the item (Params.Amount).
func OldF089YouLoseLifeOnYourTurnThatMuch(label string, effect Effect) game.TriggeredAbility {
	t := OldF089YouLoseLifeOnYourTurn(label, effect)
	t.Build = func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		amount, _ := S22PlayerLostLife(ev, source.Controller, g)
		item := game.NewTriggeredItem(source, label)
		item.Params.Amount = amount
		return item
	}
	return t
}

// OldF089DamageEachOpponentThatMuch is "<this> deals that much damage to
// each opponent", the amount being the life just lost (OldF089YouLoseLife...).
func OldF089DamageEachOpponentThatMuch(g *game.Game, item *game.StackItem) error {
	return DamageEachOpponent{N: item.Params.Amount}.Apply(NewContext(g, item))
}

// OldF089SkanosAttack is the Skanos Vassals' attack trigger: "Whenever this
// creature attacks, another target attacking creature <rider> and gets +X/+0
// until end of turn, where X is this creature's power." X is the Vassal's
// power as the trigger resolves, or its last-known power if it has left (CR
// 608.2h); the rider runs first so a target that is gone gets nothing (CR
// 608.2b). keyword "" is the Green Vassal's "untap ... It gets" with untap.
func OldF089SkanosAttack(label, keyword string, untap bool) game.TriggeredAbility {
	attack := WheneverThisAttacks(label, func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		target := FirstLegalBattlefieldTarget(ctx)
		if target == uuid.Nil {
			return nil
		}
		if untap {
			if err := (UntapTarget{Target: target}).Apply(ctx); err != nil {
				return err
			}
		}
		if keyword != "" {
			if err := (GrantKeywordUntilEOT{Target: target, Keywords: []string{keyword}, Label: label}).Apply(ctx); err != nil {
				return err
			}
		}
		x := max(SourcePowerNow(ctx), 0)
		if x == 0 {
			return nil
		}
		return BoostUntilEOT{Target: target, Power: x, Label: label}.Apply(ctx)
	})
	attack.Targets = Another(TargetCreature("another target attacking creature", AttackingCreature()))
	return attack
}

// OldF089SarevokCombat is Sarevok, Mighty Usurper's "At the beginning of
// combat on your turn, target creature you control gains trample and gets
// +X/+0 until end of turn, where X is the number of creature cards in your
// graveyard." X is counted as the ability resolves.
func OldF089SarevokCombat(label string) game.TriggeredAbility {
	t := AtBeginningOfYourCombat(label, func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		target := FirstLegalBattlefieldTarget(ctx)
		if target == uuid.Nil {
			return nil
		}
		if err := (GrantKeywordUntilEOT{Target: target, Keywords: []string{"trample"}, Label: label}).Apply(ctx); err != nil {
			return err
		}
		x := CreatureCardsInGraveyard(g, ctx.Controller())
		if x == 0 {
			return nil
		}
		return BoostUntilEOT{Target: target, Power: x, Label: label}.Apply(ctx)
	})
	t.Targets = TargetCreature("target creature you control", YouControl())
	return t
}

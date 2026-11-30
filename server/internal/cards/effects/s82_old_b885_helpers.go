package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b885_helpers.go — Antiquities, damage cards, batch 885 (S82 OLD, #5640).

// OldB885ControlledSinceYourMostRecentTurnBegan is Rocket Launcher's "Activate only if you've
// controlled this artifact continuously since the beginning of your most recent turn": the source
// came under its controller's control before that player's most recent upkeep began. The untap
// step has no priority, so the upkeep's start is the first moment anything can arrive after the
// turn began (Card.ControlledSinceUpkeep is the controller's UpkeepsBegun when it arrived, so an
// arrival during the most recent upkeep or later fails, one before it passes). A player who has
// not begun a turn has no "most recent turn" and fails.
func OldB885ControlledSinceYourMostRecentTurnBegan() ActivationCondition {
	return func(g *game.Game, controller, source uuid.UUID) bool {
		c, ok := g.LookupCardForEffect(source)
		if !ok || c.Controller != controller {
			return false
		}
		return c.ControlledSinceUpkeep < g.UpkeepsBegunFor(controller)
	}
}

// OldB885SourceDealsDamageThenDestroyAtEndStep is Rocket Launcher's "This artifact deals N damage
// to any target. Destroy this artifact at the beginning of the next end step."
func OldB885SourceDealsDamageThenDestroyAtEndStep(amount int, label string) Effect {
	deal := SourceDealsDamageToEachLegalTarget(amount)
	return func(g *game.Game, item *game.StackItem) error {
		if err := deal(g, item); err != nil {
			return err
		}
		return OldB755DestroyAtNextEndStep(NewContext(g, item), item.SourceCardID, label)
	}
}

// oldB885DamageYouThenTap is the decline of an upkeep "this creature deals N damage to you unless
// <payment>": the creature deals the damage as it last existed if it has left (CR 608.2h) and, when
// `onlyIfDealt`, taps only if the damage was actually dealt (prevented damage leaves it untapped).
func oldB885DamageYouThenTap(ctx *Context, r game.PayUnlessAnswer, amount int, onlyIfDealt bool) error {
	g := ctx.Game
	ref, ok := g.PermanentRefForEffect(r.Source)
	if !ok {
		return DealDamage{Source: r.Source, Target: r.Chooser, Amount: amount}.Apply(ctx)
	}
	before := g.DamageDealtToPlayerThisTurnByObjectForEffect(ref, r.Chooser)
	if err := (DealDamage{Source: r.Source, Target: r.Chooser, Amount: amount}).Apply(ctx); err != nil {
		return err
	}
	if onlyIfDealt && g.DamageDealtToPlayerThisTurnByObjectForEffect(ref, r.Chooser) <= before {
		return nil
	}
	if OnBattlefield(g, r.Source) {
		return g.TapTargetForEffect(r.Source)
	}
	return nil
}

// oldB885WarMachineDamage is Mishra's War Machine's decline: 3 damage to you, and if it was dealt, tap
// the creature. An on-disk key: never renamed, never reused.
var oldB885WarMachineDamage = PayUnlessElse("pay-unless/s82-old-b885-mishras-war-machine-damage", func(ctx *Context, r game.PayUnlessAnswer) error {
	return oldB885DamageYouThenTap(ctx, r, 3, true)
})

// oldB885DemonDamage is Yawgmoth Demon's decline: tap it and it deals 2 damage to you. An on-disk
// key: never renamed, never reused.
var oldB885DemonDamage = PayUnlessElse("pay-unless/s82-old-b885-yawgmoth-demon-damage", func(ctx *Context, r game.PayUnlessAnswer) error {
	return oldB885DamageYouThenTap(ctx, r, 2, false)
})

// OldB885MishrasWarMachineUpkeep is "At the beginning of your upkeep, this creature deals 3 damage
// to you unless you discard a card. If it deals damage to you this way, tap it."
func OldB885MishrasWarMachineUpkeep(g *game.Game, item *game.StackItem) error {
	if !OnBattlefield(g, item.SourceCardID) || SourceIsNewObject(g, item) {
		return nil
	}
	pay := DiscardPayment(1)
	return UpkeepPayUnless{
		Chooser:  item.Controller,
		Cost:     pay.Words,
		Action:   pay.Action,
		Question: "Mishra's War Machine — discard a card, or take 3 damage?",
		Else:     oldB885WarMachineDamage,
	}.Apply(NewContext(g, item))
}

// OldB885YawgmothDemonUpkeep is "At the beginning of your upkeep, you may sacrifice an artifact. If
// you don't, tap this creature and it deals 2 damage to you." A controller with no artifact (or who
// declines) takes the else branch.
func OldB885YawgmothDemonUpkeep(g *game.Game, item *game.StackItem) error {
	if !OnBattlefield(g, item.SourceCardID) || SourceIsNewObject(g, item) {
		return nil
	}
	pay := SacrificePayment(1, "artifact", "artifacts", QueryType("artifact"))
	return UpkeepPayUnless{
		Chooser:  item.Controller,
		Cost:     pay.Words,
		Action:   pay.Action,
		Question: "Yawgmoth Demon — sacrifice an artifact, or tap it and take 2 damage?",
		Else:     oldB885DemonDamage,
	}.Apply(NewContext(g, item))
}

// OldB885HauntingWindWhen is Haunting Wind's trigger condition: an artifact became tapped, or a
// player activated an artifact's ability (a mana ability too, CR 605.3) whose cost has no {T}
// (CR 107.5). The artifact is read as it was on the battlefield, so a cost that sacrificed it
// still counts (CR 603.10).
func OldB885HauntingWindWhen(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
	switch ev.Kind {
	case game.EventTapCard:
	case game.EventActivateAbility, game.EventManaAbilityActivated:
		if ev.TapSymbol {
			return false
		}
	default:
		return false
	}
	if c, ok := g.LookupCardForEffect(ev.CardID); ok && g.Battlefield.Contains(ev.CardID) {
		return c.HasCardType("artifact")
	}
	if info, ok := g.LastKnownPermanentForEffect(ev.CardID); ok {
		for _, t := range info.Characteristic.Types {
			if t == "artifact" {
				return true
			}
		}
	}
	return false
}

// OldB885HauntingWindBuild fixes the damaged player as the trigger is put on the stack: the
// artifact's controller as it last existed (CR 608.2h). Artifact Possession (S82 OLD b887) shares it.
func OldB885HauntingWindBuild(label string) func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
	return func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		if c, ok := g.LookupCardForEffect(ev.CardID); ok && g.Battlefield.Contains(ev.CardID) {
			item.Params.Player = c.Controller
		} else if info, ok := g.LastKnownPermanentForEffect(ev.CardID); ok {
			item.Params.Player = info.Controller
		}
		return item
	}
}

// OldB885HauntingWindDamage is "this enchantment deals 1 damage to that artifact's controller".
func OldB885HauntingWindDamage(g *game.Game, item *game.StackItem) error {
	if item.Params.Player == uuid.Nil || g.PlayerByIDForEffect(item.Params.Player) == nil {
		return nil
	}
	return DealDamage{Source: item.SourceCardID, Target: item.Params.Player, Amount: 1}.Apply(NewContext(g, item))
}

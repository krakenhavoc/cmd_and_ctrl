package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d087_helpers.go — the shared parts of Future Sight gap batch d087
// (#5594): the Spellshaper tokens of Goldmeadow Lookout, Gibbering Descent's
// hellbent upkeep skip, and the damage an Aura deals to what it enchants.

// --- Goldmeadow Harrier ---

// OldD087GoldmeadowHarrierToken is the 1/1 white Kithkin Soldier Goldmeadow
// Lookout makes: "It has '{W}, {T}: Tap target creature.'"
func OldD087GoldmeadowHarrierToken() game.Card {
	return TokenFromCatalog(printedOldD087GoldmeadowHarrierToken)
}

// printedOldD087GoldmeadowHarrierToken is that token as PRINTED. Its slug is
// an on-disk identity.
func printedOldD087GoldmeadowHarrierToken() TokenTemplate {
	return TokenTemplate{
		Slug: "goldmeadow-harrier",
		Card: game.Card{
			Name:      "Goldmeadow Harrier",
			TypeLine:  "Token Creature — Kithkin Soldier",
			Power:     1,
			Toughness: 1,
			Colors:    []string{"W"},
		},
		Text: "{W}, {T}: Tap target creature.",
		Activated: ActivatedShapes([]ActivatedAbility{{
			Label:   "{W}, {T}: Tap target creature.",
			Purpose: TapsCreature(),
			Cost:    Plus(ManaCost("{W}"), TapCost()),
			Targets: TargetCreature("target creature"),
			Effect:  TapChosenPermanent,
		}}),
	}
}

// --- Gibbering Descent ---

// OldD087SkipYourUpkeepWhileHellbent is "Hellbent — Skip your upkeep step if
// you have no cards in hand" (CR 500.11, 614.10): the upkeep of the
// permanent's controller is replaced by nothing while that player's hand is
// empty as the step would begin.
func OldD087SkipYourUpkeepWhileHellbent() game.ReplacementEffect {
	r := SkipYourDrawStep()
	r.AppliesTo = func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
		if ev.Kind != game.RepEventStepTransition || ev.StepTransitionStep != game.StepUpkeep || src == nil {
			return false
		}
		if !seatIsPlayer(g, ev.StepTransitionSeat, src.Controller) {
			return false
		}
		p := g.PlayerByIDForEffect(src.Controller)
		return p != nil && p.Hand != nil && len(p.Hand.Cards) == 0
	}
	r.Label = "Hellbent — skip your upkeep step if you have no cards in hand"
	return r
}

// OldD087EachUpkeepLoseLifeAndDiscard is "At the beginning of each player's
// upkeep, that player loses 1 life and discards a card" (Gibbering Descent):
// the life first, then the discard the player chooses (CR 701.9).
func OldD087EachUpkeepLoseLifeAndDiscard(g *game.Game, item *game.StackItem) error {
	p := TriggeringActor(item)
	if p == uuid.Nil {
		return nil
	}
	if err := g.ChangePlayerLifeForEffect(item.SourceCardID, p, -1); err != nil {
		return err
	}
	g.QueueDiscardChoiceForEffect(game.DiscardPrompt{Player: p, Source: item.SourceCardID, N: 1})
	return nil
}

// --- Auras that hurt what they enchant (Fatal Attraction) ---

// OldD087DamageEnchanted is "this Aura deals N damage to enchanted creature"
// as an ability's whole effect: the Aura is the damage source, and nothing
// happens once it has left or enchants nothing.
func OldD087DamageEnchanted(n int) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		src, ok := g.LookupCardForEffect(item.SourceCardID)
		if !ok || src.AttachedTo.Kind != game.TargetCard || !OnBattlefield(g, item.SourceCardID) || SourceIsNewObject(g, item) {
			return nil
		}
		return DealDamage{Source: item.SourceCardID, Target: src.AttachedTo.ID, Amount: n}.Apply(NewContext(g, item))
	}
}

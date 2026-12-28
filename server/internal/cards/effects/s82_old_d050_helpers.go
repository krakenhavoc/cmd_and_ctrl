package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d050_helpers.go — shared bodies for the Onslaught cards of GAP5
// batch d050 (#5610).

// PreventCombatDamageToAndByEnchanted is "Prevent all combat damage that would
// be dealt to and dealt by enchanted creature" (Gaseous Form, Sandskin): a
// CR 615.1a prevention of any combat damage event whose source or recipient
// is the creature this Aura is attached to, read as the damage would be
// dealt. Noncombat damage is untouched.
func PreventCombatDamageToAndByEnchanted(label string) game.ReplacementEffect {
	return game.ReplacementEffect{
		Watches:         []game.EventKind{game.EventDealDamage},
		Prevention:      true,                                  // CR 615.1a — "prevent"; CR 615.12 reads it
		PreventionNames: game.PreventionNamesSourceOrRecipient, // CR 801.13b
		PreventsAll:     true,
		AppliesTo: func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) bool {
			if src == nil || ev.Kind != game.RepEventDamage || !ev.IsCombatDamage || ev.DamageAmount <= 0 || src.AttachedTo.ID == uuid.Nil {
				return false
			}
			return ev.DamageSource == src.AttachedTo.ID || ev.DamageTarget == src.AttachedTo.ID
		},
		Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
			ev.Cancel()
			return nil
		},
		Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
			return src.Controller
		},
		Label: label,
	}
}

// PumpPerOtherAttackingOfType is "Whenever this creature attacks, it gets
// +<power>/+0 until end of turn for each other attacking <subtype>": the
// attacking creatures of the subtype other than the source, counted as the
// trigger resolves, through the layered view. The subtype is a word of the
// source's text (CR 612.2).
func PumpPerOtherAttackingOfType(subtype string, power int, label string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		n := 0
		word := g.TextReaderForEffect(item).TextSubtype(subtype)
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			if !g.SeesForEffect(item.Controller, c) {
				continue
			}
			if c.InstanceID != item.SourceCardID && c.IsCreature() && c.HasSubtype(word) && c.AttackingTarget != uuid.Nil {
				n++
			}
		}
		if n == 0 {
			return nil
		}
		return BoostUntilEOT{Target: item.SourceCardID, Power: n * power, Label: label}.Apply(NewContext(g, item))
	}
}

// EachPlayerLosesLifePerPermanentOfType is "Each player loses 1 life for each
// <subtype> on the battlefield": the count is taken once, as the ability
// resolves, over every permanent of the subtype whoever controls it.
func EachPlayerLosesLifePerPermanentOfType(subtype string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		n := 0
		word := g.TextReaderForEffect(item).TextSubtype(subtype)
		for _, c := range g.BattlefieldCardsForEffect() {
			if !g.SeesForEffect(item.Controller, &c) {
				continue
			}
			if c.HasSubtype(word) {
				n++
			}
		}
		if n == 0 {
			return nil
		}
		return EachPlayerLifeChanges(NewContext(g, item), -n)
	}
}

// TheDamagedPlayerDiscards is "that player discards <n> cards" for a "whenever
// this creature deals combat damage to a player" trigger (Okiba-Gang Shinobi,
// Silent Specter): the damaged player is the event's target and chooses the
// cards (CR 701.9b); a hand of fewer cards discards what it has.
func TheDamagedPlayerDiscards(n int) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		if item.Trigger == nil {
			return nil
		}
		g.QueueDiscardChoiceForEffect(game.DiscardPrompt{
			Player: item.Trigger.Event.Target,
			Source: item.SourceCardID,
			N:      n,
		})
		return nil
	}
}

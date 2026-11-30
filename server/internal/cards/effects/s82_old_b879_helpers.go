package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// OldB879InvokePrejudice is Invoke Prejudice's trigger: "Whenever an opponent
// casts a creature spell that doesn't share a color with a creature you
// control, counter that spell unless that player pays {X}, where X is its mana
// value." The colours are read as the spell is cast and again as the trigger
// is put on the stack from the creatures its controller controls then; a
// colourless spell shares none. The price is the spell's mana value on the
// stack (CR 202.3e).
func OldB879InvokePrejudice(label string) game.TriggeredAbility {
	return On(game.EventCast, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		if ev.CardID == uuid.Nil || ev.Actor == uuid.Nil || ev.Actor == source.Controller {
			return false
		}
		spell, ok := g.LookupCardForEffect(ev.CardID)
		if !ok || !spell.IsCreature() {
			return false
		}
		for _, c := range g.BattlefieldCardsForEffect() {
			if c.Controller != source.Controller || !c.IsCreature() {
				continue
			}
			for _, col := range spell.EffectiveColors() {
				if c.HasColor(col) {
					return false
				}
			}
		}
		return true
	}, label, func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		ev := ctx.Trigger().Event
		spell, ok := g.LookupCardForEffect(ev.CardID)
		if !ok || g.StackItemForEffect(ev.CardID) == nil {
			return nil
		}
		return CounterUnlessPaid{StackID: ev.CardID, Cost: PayTheSpellsManaValue(g, spell), Question: label}.Apply(ctx)
	})
}

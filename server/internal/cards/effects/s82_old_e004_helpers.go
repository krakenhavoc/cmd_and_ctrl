package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_e004_helpers.go — shared shapes of S82 GAP6 batch e004 (#6479).

var (
	// S82OldE004AnyAttackerHasSubtype is "whenever a [type] attacks this turn",
	// whoever controls it: an attack event whose attacker has the creature type
	// in the params' Name (the card's word read through its text, CR 612.2) as
	// it attacks. Without OncePerBatch it fires once for each such creature
	// (CR 603.2c). An on-disk key: never renamed, never reused.
	S82OldE004AnyAttackerHasSubtype = game.DelayedCondition("attack/any-attacker-has-subtype",
		func(ev game.Event, _ *game.DelayedTrigger, g *game.Game, p game.EffectParams) bool {
			if ev.Kind != game.EventAttack || p.Name == "" {
				return false
			}
			c, ok := g.LookupCardForEffect(ev.CardID)
			return ok && c.IsCreature() && c.HasSubtype(p.Name)
		})

	// S82OldE004ConsumingRageBody gives the attacker +2/+0 until end of turn and
	// schedules its destruction at the beginning of the end of combat step.
	S82OldE004ConsumingRageBody = game.SimpleDelayedBody("s82-old-e004/consuming-rage-attacker", func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		for _, id := range ctx.PayloadCards() {
			if !OnBattlefield(g, id) {
				continue
			}
			if err := (BoostUntilEOT{Target: id, Power: 2, Label: "Consuming Rage — +2/+0"}).Apply(ctx); err != nil {
				return err
			}
			if err := (ScheduleDelayedTrigger{
				At:    game.StepEndCombat,
				Label: "Consuming Rage — destroy that creature",
				Cards: []uuid.UUID{id},
				Body:  S82OldE004DestroyListedBody,
			}).Apply(ctx); err != nil {
				return err
			}
		}
		return nil
	})

	// S82OldE004DestroyListedBody destroys each listed card still on the
	// battlefield at the end of combat.
	S82OldE004DestroyListedBody = game.SimpleDelayedBody("s82-old-e004/destroy-listed-at-end-of-combat", func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		var ids []uuid.UUID
		for _, t := range item.Targets {
			if t.Kind != game.TargetCard || t.ID == uuid.Nil || !OnBattlefield(g, t.ID) {
				continue
			}
			ids = append(ids, t.ID)
		}
		ctx.Game.DestroyPermanentsForEffect(ids)
		return nil
	}).PinsCards(game.ZoneBattlefield)
)

package cardsto

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Tragda, the Burner — Legendary Creature — Dragon Human {4}{R}{R}{R}, 6/6
// (Unknown Event, S82 gap7 f079, #6479):
//
//	"Flying
//	 Whenever a land card is put into a graveyard from anywhere, put two +1/+1
//	 counters on Tragda.
//	 Whenever Tragda attacks, choose one —
//	 • Burn the village — Destroy target land.
//	 • Burn the peasants — Tragda deals 4 damage to target creature."
//
// The first trigger is Centaur Vinecrasher's "a land card is put into a
// graveyard from anywhere" (every graveyard, anyone's land card, never a
// token), watching the battlefield exit, a mill and a discard as well as any
// other move. One land card is one trigger, so a land that emits two events
// still counts once. The attack trigger is a modal one (Appa's shape): each
// bullet declares its own target group, so only the chosen bullet targets.
//
// No simplification.
func init() {
	attack := effects.WheneverThisAttacks("Tragda, the Burner — choose one",
		func(*game.Game, *game.StackItem) error { return nil })
	attack.Modes = effects.ChooseOne(
		effects.ModeDoing("Burn the village — Destroy target land.",
			effects.TargetPermanent("target land", effects.Land()),
			func(_ *game.StackItem, ctx *effects.Context, occ int) error {
				t, ok := effects.ModeTarget(ctx, occ)
				if !ok || t.Kind != game.TargetCard {
					return nil
				}
				return effects.DestroyTarget{Target: t.ID}.Apply(ctx)
			}),
		effects.ModeWithPurpose(effects.ModeDoing("Burn the peasants — Tragda deals 4 damage to target creature.",
			effects.TargetCreature("target creature"),
			func(_ *game.StackItem, ctx *effects.Context, occ int) error {
				t, ok := effects.ModeTarget(ctx, occ)
				if !ok {
					return nil
				}
				return effects.DealDamage{Source: ctx.Source(), Target: t.ID, Amount: 4}.Apply(ctx)
			}), game.Purpose{Targets: game.ForTargets(effects.DamageToTarget(0, 4))}),
	)
	effects.Register(effects.Spec{
		OracleID:        "f4fd0f03-dc91-4bf8-96bc-8e2233223a48",
		Name:            "Tragda, the Burner",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.OnAny([]game.EventKind{game.EventZoneMove, game.EventMill, game.EventDiscardCard},
				tragdaLandCardPutIntoAGraveyard,
				"Tragda, the Burner — put two +1/+1 counters on it",
				func(g *game.Game, item *game.StackItem) error {
					return effects.AddCounter{Target: item.SourceCardID, Kind: game.CounterPlusOne, N: 2}.Apply(effects.NewContext(g, item))
				}),
			attack,
		},
	})
}

// tragdaLandCardPutIntoAGraveyard is "a land card is put into a graveyard from
// anywhere": the move's destination is a graveyard it did not come from, and
// the card is a land card (never a token, which is not a card).
func tragdaLandCardPutIntoAGraveyard(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.NewZone != game.ZoneGraveyard || ev.OldZone == game.ZoneGraveyard || ev.CardID == uuid.Nil {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.IsLand() && !c.IsToken()
}

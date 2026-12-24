package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Doctor's Tomb — Plane — Trenzalore (Doctor Who, S82 #5473):
//
//	"If a creature would die, instead exile it and that creature's
//	 controller loses 2 life.
//	 Whenever chaos ensues, redistribute any number of players' life
//	 totals. (Each of those players gets one life total back.)"
//
// A plane (ADR 0216 §6): its replacement effect functions from the command
// zone while it is face up (CR 901.7), the planar controller ordering it
// against other replacements (CR 616.1). It is Ravenous Slime's replacement
// over every creature, tokens included: the creature is exiled instead of
// dying (CR 700.4, so no dies trigger fires), and its controller as it last
// was on the battlefield (CR 608.2h), read as the replacement applies while
// the creature is still there, loses 2 life. The chaos ability is Reverse
// the Sands' redistribution prompt.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fc621e94-e7c7-49ea-9547-4ab041ea39f3",
		Name:         "The Doctor's Tomb",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{{
			Watches: []game.EventKind{game.EventZoneMove},
			AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, _ *game.Card) bool {
				if ev.Kind != game.RepEventMove || ev.OldZone != game.ZoneBattlefield || ev.NewZone != game.ZoneGraveyard {
					return false
				}
				c, ok := g.LookupCardForEffect(ev.CardID)
				return ok && c.IsCreature()
			},
			Replace: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) error {
				dying, ok := g.LookupCardForEffect(ev.CardID)
				if !ok {
					return nil
				}
				ev.NewZone = game.ZoneExile
				ev.NewZoneOwner = uuid.Nil
				return g.ChangePlayerLifeForEffect(src.InstanceID, dying.Controller, -2)
			},
			Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
				return src.Controller
			},
			StopsDeaths: game.DeathStop{Whose: game.DeathStopAll},
			Label:       "The Doctor's Tomb: exile instead of dying, and its controller loses 2 life",
		}},
		Triggered: []game.TriggeredAbility{
			effects.WheneverChaosEnsues("The Doctor's Tomb — redistribute any number of players' life totals",
				func(g *game.Game, item *game.StackItem) error {
					g.AskRedistributeLifeForEffect(item.Controller, item.SourceCardID,
						"The Doctor's Tomb — redistribute any number of players' life totals")
					return nil
				}),
		},
	})
}

package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Elvish House Party — Creature — Elf Rogue {4}{G}{G}, */* (Unhinged, S82 gap7 batch f267, #6479):
//
//	"Elvish House Party's power and toughness are each equal to the current hour, using the
//	 twelve-hour system."
//
// A characteristic-defining ability (layer 7a, CR 604.3) that reads the hour of the day on the
// server's clock in UTC (Q11 (a), game/calendar_clock.go): 1 through 12, with the hour after
// midnight and the hour after noon both 12. The hour moves with no game event, so the static declares
// DependsOnCalendarHour and the layer pass is re-run when the hour changes (game/calendar_hour_watch.go).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2d48f809-b229-4945-b106-b62ed8d6b19b",
		Name:         "Elvish House Party",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label:                 "Elvish House Party's power and toughness are each equal to the current hour, using the twelve-hour system.",
			Layer:                 game.Layer7PT,
			SubLayer:              game.SubLayer7A_CDA,
			AppliesTo:             effects.SelfOnly,
			DependsOnCalendarHour: true,
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, _ *game.Card) {
				n := game.CalendarHourTwelve(g.CalendarNowForEffect())
				c.Power, c.Toughness = n, n
			},
		}},
	})
}

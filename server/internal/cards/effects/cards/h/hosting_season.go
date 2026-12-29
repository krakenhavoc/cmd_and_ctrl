package cardsh

import (
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hosting Season — Enchantment {4}{W} (Unknown Event, S82 gap7 batch f267, #6479):
//
//	"While it's October 25th, 2024, whenever you cast your commander, create a token that's a copy of
//	 it except it isn't legendary.
//	 While it's October 26th or 27th, 2024, if one or more tokens would be created under your
//	 control, instead twice that many tokens are created and each of them enters with a +1/+1
//	 counter on it.
//	 On any other date, both abilities apply. (Because why not?)"
//
// The date is the server's (Q11 (a), game/calendar_clock.go: UTC), read whenever the trigger would
// trigger and whenever a creation is replaced. So the copy ability is off only on 26 and 27
// October 2024 and the doubling is off only on 25 October 2024. Any date this server can read is
// after those, so in play both apply. "Your commander" is a commander you own (CR 903.3), cast from
// anywhere; the copy is made when the cast trigger resolves, from the commander as it was cast, and is
// a token, so it is not legendary and the legend rule does not see it. The doubling is the CR 614
// replacement of Parallel Lives on tokens made under your control, and every token of every group
// enters with one more +1/+1 counter, through the counter pipeline.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "78eacdce-347f-47fa-914a-71e73dac964f",
		Name:         "Hosting Season",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.Actor != source.Controller || !hostingSeasonCopies(g.CalendarNowForEffect()) {
					return false
				}
				spell, ok := g.LookupCardForEffect(ev.CardID)
				return ok && spell.CommanderForEffect() && spell.CommanderPlayer() == source.Controller
			}, "Hosting Season — create a token that's a copy of your commander, except it isn't legendary",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return effects.CreateTokenCopy{
						Copy: ctx.Trigger().Event.CardID,
						N:    1,
						Except: func(tok *game.Card) {
							tok.TypeLine = effects.RemoveLegendaryFromTypeLine(tok.TypeLine)
						},
					}.Apply(ctx)
				}),
		},
		Replacements: []game.ReplacementEffect{{
			Watches:                   []game.EventKind{game.EventTokenCreated},
			TokensUnderControllerOnly: true, // #10130
			AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
				return ev.Kind == game.RepEventCreateTokens && ev.TokenCount() > 0 &&
					ev.TokenController == src.Controller && hostingSeasonDoubles(g.CalendarNowForEffect())
			},
			Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
				ev.MultiplyTokens(2)
				for i := range ev.TokenGroups {
					counters := make(map[string]int, len(ev.TokenGroups[i].Entry.Counters))
					for k, n := range ev.TokenGroups[i].Entry.Counters {
						counters[k] = n
					}
					counters[game.CounterPlusOne]++
					ev.TokenGroups[i].Entry.Counters = counters
				}
				return nil
			},
			Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
				return src.Controller
			},
			Label: "Hosting Season: twice that many tokens, each with a +1/+1 counter",
		}},
	})
}

// hostingSeasonCopies is whether the first ability applies on day t: always except 26 and 27 October
// 2024.
func hostingSeasonCopies(t time.Time) bool { return !hostingSeasonOn(t, 26, 27) }

// hostingSeasonDoubles is whether the second ability applies on day t: always except 25 October 2024.
func hostingSeasonDoubles(t time.Time) bool { return !hostingSeasonOn(t, 25) }

// hostingSeasonOn is whether t falls on one of the given days of October 2024.
func hostingSeasonOn(t time.Time, days ...int) bool {
	if t.Year() != 2024 || t.Month() != time.October {
		return false
	}
	for _, d := range days {
		if t.Day() == d {
			return true
		}
	}
	return false
}

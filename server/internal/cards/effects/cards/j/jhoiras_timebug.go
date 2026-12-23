package cardsj

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Jhoira's Timebug — Artifact Creature — Insect {2}, 1/2 (Time Spiral, #5596):
//
//	"{T}: Choose target permanent you control or suspended card you own. If
//	 that permanent or card has a time counter on it, you may remove a time
//	 counter from it or put another time counter on it."
//
// Clockspinning's target (a permanent, or a card in exile with suspend and a
// time counter, CR 702.62b) narrowed to the activator's own, and its counter
// prompt narrowed to time counters: no time counter, nothing to choose; with
// one, the controller picks "do nothing", "remove one" or "put another" as the
// ability resolves (CR 608.2b re-checks the target). {T} keeps a summoning-sick
// Timebug from using it (CR 302.6).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "afe11d79-1edd-4175-9cdd-11e475240e7a",
		Name:         "Jhoira's Timebug",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label: "{T}: Choose target permanent you control or suspended card you own. If that permanent or card has a time counter on it, you may remove a time counter from it or put another time counter on it.",
			Cost:  effects.TapCost(),
			Targets: &game.TargetSpec{
				Mode:  "any",
				Label: "target permanent you control or suspended card you own",
				Zones: []game.ZoneKind{game.ZoneBattlefield, game.ZoneExile},
				CardOK: func(_ *game.Game, chooser uuid.UUID, c game.Card, zone game.ZoneKind) bool {
					if zone == game.ZoneBattlefield {
						return c.Controller == chooser
					}
					return zone == game.ZoneExile && c.Owner == chooser && game.CardHasSuspend(c) && c.Counters[game.CounterTime] > 0
				},
				Min: 1, Max: 1,
			},
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				for _, t := range ctx.LegalTargets() {
					if t.Kind != game.TargetCard {
						continue
					}
					c, ok := g.LookupCardForEffect(t.ID)
					if !ok || c.Counters[game.CounterTime] <= 0 {
						return nil
					}
					return effects.PickOption{
						Question: "Jhoira's Timebug — remove a time counter from " + c.PublicName() + " or put another time counter on it?",
						Options: []game.ChoiceOption{
							{Label: "Do nothing"},
							{Label: "Remove a time counter from " + c.PublicName()},
							{Label: "Put another time counter on " + c.PublicName()},
						},
						ThenKey:  timebugAnswered,
						Carry:    []uuid.UUID{t.ID},
						WithItem: true,
					}.Apply(ctx)
				}
				return nil
			},
		}},
	})
}

// timebugAnswered applies the pick: 1 removes a time counter, 2 adds one, 0
// does nothing. An on-disk key: never renamed, never reused.
var timebugAnswered = effects.OptionPickThen("option-pick/jhoiras-timebug-time-counter", func(ctx *effects.Context, r game.OptionPicked) error {
	if len(r.Carry) != 1 || r.Index < 1 {
		return nil
	}
	delta := -1
	if r.Index == 2 {
		delta = 1
	}
	return ctx.Game.AddCounterByForEffect(r.Chooser, r.Carry[0], game.CounterTime, delta)
})

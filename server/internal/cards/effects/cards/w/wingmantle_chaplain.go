package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Wingmantle Chaplain — Creature — Human Cleric {3}{W}, 0/3 (Tarkir: Dragonstorm Commander):
//
//	"Defender
//	 When this creature enters, create a 1/1 white Bird creature token
//	 with flying for each creature with defender you control.
//	 Whenever another creature you control with defender enters, create a
//	 1/1 white Bird creature token with flying."
//
// The count is taken as the first ability resolves, the Chaplain itself
// included (the printed ruling). The second ability triggers once for
// each OTHER defender that enters, the Chaplain's own entry excluded.
// A creature has defender as it enters, read through the layers.
//
// No simplification.
func init() {
	bird := effects.TokenCard("1/1 white Bird with flying")
	another := effects.On(game.EventETB, func(ev game.Event, source *game.Card, ch game.Characteristic, g *game.Game) bool {
		if !effects.AnotherCreatureEnteredUnderYourControl(ev, source, ch, g) {
			return false
		}
		c, ok := g.LookupCardForEffect(ev.CardID)
		return ok && game.HasKeyword(&c, "defender")
	}, "Wingmantle Chaplain — create a 1/1 white Bird creature token with flying",
		effects.Do(effects.CreateToken{Template: bird, N: 1}))
	// It sees only creatures with defender entering under its controller,
	// so the trigger-order check doesn't read it as reacting to a Bird or
	// a Thopter (#8990).
	another.EntryWatch = game.EntryWatch{Creature: true, YourControl: true, Keyword: "defender"}
	effects.Register(effects.Spec{
		OracleID:        "99e24041-910e-4ae2-a55b-b938d752eeff",
		Name:            "Wingmantle Chaplain",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"defender"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Wingmantle Chaplain — create a Bird for each creature with defender you control",
				effects.Do(effects.CreateTokensForEachDefenderYouControl{Template: bird})),
			another,
		},
	})
}

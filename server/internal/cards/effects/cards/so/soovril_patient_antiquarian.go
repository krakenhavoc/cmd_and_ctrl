package cardsso

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Soovril, Patient Antiquarian — Legendary Creature — Orc Cleric {R}{W}, 2/3
// (Alchemy: Secrets of Strixhaven, S82 GAP7 f100, #6479):
//
//	"Vigilance
//	 {T}: Put two time counters on target nonland card in exile that was put
//	 there from your graveyard this turn. If it doesn't have suspend, it gains
//	 suspend."
//
// The target is a nonland card in exile that you own (your graveyard) and that
// the turn's event log shows moving from a graveyard to exile (any cause, this
// turn). The counters go on first and a card that doesn't have suspend is then
// given it (GainSuspendForEffect, Kang Prime's seam); a card that left exile in
// response is left alone (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "569ca952-f0a6-4cd9-9a00-9c00cb403000",
		Name:            "Soovril, Patient Antiquarian",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"vigilance"},
		Activated: []effects.ActivatedAbility{{
			Label: "{T}: Put two time counters on target nonland card in exile that was put there from your graveyard this turn. If it doesn't have suspend, it gains suspend.",
			Cost:  effects.TapCost(),
			Targets: effects.TargetCardInExile("target nonland card in exile that was put there from your graveyard this turn",
				effects.Nonland(), effects.YouOwn(), soovrilFromYourGraveyardThisTurn),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				id, ok := effects.B16FirstLegalTargetCard(ctx)
				if !ok {
					return nil
				}
				return g.GainSuspendForEffect(item.Controller, id, 2)
			},
		}},
	})
}

// soovrilFromYourGraveyardThisTurn reads the turn's event log for a move of
// the card from a graveyard to exile.
func soovrilFromYourGraveyardThisTurn(g *game.Game, _ uuid.UUID, c game.Card) bool {
	for _, ev := range g.EventsThisTurn() {
		if ev.Kind == game.EventZoneMove && ev.CardID == c.InstanceID &&
			ev.OldZone == game.ZoneGraveyard && ev.NewZone == game.ZoneExile {
			return true
		}
	}
	return false
}

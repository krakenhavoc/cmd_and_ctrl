package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Teysa, Orzhov Scion Avatar — Vanguard (MTGO Vanguard, hand +0, life -2):
//
//	"Whenever a nontoken creature dies, create a 1/1 white Spirit creature
//	 token with flying."
//
// A trigger of a vanguard, working from its owner's command zone (CR 902.7,
// ADR 0232). Any nontoken creature, whoever controls it, that is put into a
// graveyard from the battlefield (CR 700.4) makes its owner's vanguard create
// the Spirit (CR 603.10a: it is read as it last existed, so a creature that
// was a token does not count). The vanguard's owner gets the token. No
// simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0c1892ca-ca9c-4c5a-9db1-c100a7b67ea4",
		Name:         "Teysa, Orzhov Scion Avatar",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WatchingCreaturesLeave(effects.On(game.EventLTB, func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
				dead, ok := effects.DiedCreature(ev, g)
				return ok && !effects.IsToken(dead)
			}, "Teysa, Orzhov Scion Avatar — create a 1/1 white Spirit creature token with flying",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 white Spirit with flying"), N: 1}))),
		},
	})
}

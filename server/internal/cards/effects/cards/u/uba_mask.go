package cardsu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Uba Mask — Artifact {4} (Champions of Kamigawa, #5603):
//
//	"If a player would draw a card, that player exiles that card face up
//	 instead.
//	 Each player may play lands and cast spells from among cards they exiled
//	 with this artifact this turn."
//
// The first ability replaces every draw of every player (Hullbreacher's draw
// substitute shape): the would-be card is the top of the drawer's library and
// is exiled face up with a permission for that player to play it, land or
// spell, this turn; the rest of the draw instruction then goes on. The
// permission is a static ability of the artifact, so it is open only while the
// artifact is on the battlefield (CR 611.3b). An empty library exiles nothing and the
// player does not lose for it (CR 614.11).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "766c644c-04fe-4b01-93dd-09a50d78d01f",
		Name:         "Uba Mask",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{{
			Watches: []game.EventKind{game.EventDrawCard},
			AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, _ *game.Card) bool {
				if ev.Kind != game.RepEventDraw || ev.DrawCount <= 0 {
					return false
				}
				p := g.PlayerByIDForEffect(ev.DrawPlayer)
				return p != nil && !p.Eliminated
			},
			DrawInstead: game.RegisterDrawInstead("uba-mask-exile-instead", ubaMaskExileInstead),
			Controller: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) uuid.UUID {
				return ev.DrawPlayer
			},
			Label: "Uba Mask: exile that card face up instead",
		}},
	})
}

// ubaMaskExileInstead exiles the top card of the drawer's library face up with
// that player's permission to play it this turn, then carries on with the rest
// of the draw. A registered body (an on-disk key).
func ubaMaskExileInstead(g *game.Game, drawer, source uuid.UUID, done game.DrawDone) error {
	tail := game.KeyedTail{Ref: ubaMaskDrawDone, Carry: []uuid.UUID{done.Park(g)}}
	return g.ExileTopWithPermissionKeyedForEffect(drawer, drawer, 1, game.CastPermission{
		Player:     drawer,
		Source:     source,
		SourceName: "Uba Mask",
		Condition:  effects.WhileSourceIsOnBattlefield(g, source),
		Label:      "You may play this card this turn (exiled with Uba Mask)",
	}, tail)
}

// ubaMaskDrawDone resumes the parked draw once the exile has settled. An
// on-disk key.
var ubaMaskDrawDone = game.RegisterTail("uba-mask/then-the-rest-of-the-draw", func(g *game.Game, o game.TailOutcome) error {
	if len(o.Tail.Carry) == 0 {
		return nil
	}
	return game.DrawDoneByID(o.Tail.Carry[0]).Run(g)
})

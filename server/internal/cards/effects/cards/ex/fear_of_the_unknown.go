package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Fear of the Unknown — Enchantment Creature — Nightmare {6}, 6/6 (Unknown
// Event playtest, S82 seam S8-11, #6479):
//
//	"Trample
//	 When you cast this spell, choose a playtest card you own from outside the
//	 game. Exile it. You may cast that card as long as it remains exiled. Mana
//	 of any type can be spent to cast that spell."
//
// The cast trigger (CR 603.2, WhenYouCastThisSpell) asks its controller to
// choose a playtest card (the printing's "playtest" promo type) from their
// outside pool: the sideboard, or the card database for a deck that seated
// none (ADR 0191, ADR 0198). "Choose" is not "you may", so a pool with a
// playtest card in it must give one. The card goes from outside the game to
// exile face up (game.ExileFromOutsideForEffect) and its owner may cast it for
// as long as it stays there, with mana of any type (CR 106.1b, AnyType), a
// cast-only permission over that card object (CR 400.7: once it leaves exile
// the permission is gone). A playtest land is exiled and stays there, since
// the permission casts and a land is played. Trample rides the printed
// keywords.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "de31dc5e-e8ec-40ff-bcd2-9c9a5f000144",
		Name:         "Fear of the Unknown",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouCastThisSpell("Fear of the Unknown — choose a playtest card you own from outside the game and exile it; you may cast it as long as it remains exiled",
				func(g *game.Game, item *game.StackItem) error {
					g.QueueOutsidePickForEffect(game.OutsidePickPrompt{
						Player:   item.Controller,
						Source:   item.SourceCardID,
						Question: "Fear of the Unknown — choose a playtest card you own from outside the game to exile",
						Min:      1,
						Max:      1,
						Keyed:    fearOfTheUnknownPick,
					})
					return nil
				}),
		},
	})
}

// fearOfTheUnknownPick is the playtest pick and its continuation. An on-disk
// key: never renamed, never reused.
var fearOfTheUnknownPick = game.RegisterOutsidePick("outside-pick/s82-seam8-11-fear-of-the-unknown",
	func(c game.Card, _ string) bool { return c.PrintedPlaytest() },
	func(g *game.Game, r game.CardsChosen) error {
		if !r.Answered {
			return nil
		}
		picked := g.StillOutsideForEffect(r.Chooser, r.Picked)
		if len(picked) == 0 {
			return nil
		}
		id := picked[0]
		if !g.ExileFromOutsideForEffect(game.OutsideExile{Player: r.Chooser, CardID: id, Source: r.Source}) {
			return nil
		}
		g.GrantCastPermissionOverCardForEffect(id, game.CastPermission{
			Player:     r.Chooser,
			Zone:       game.ZoneExile,
			Duration:   game.WhileInZoneDuration(),
			AnyColor:   true,
			AnyType:    true,
			CastOnly:   true,
			Source:     r.Source,
			SourceName: "Fear of the Unknown",
			Label:      "Fear of the Unknown — you may cast that card as long as it remains exiled; mana of any type can be spent to cast it",
		})
		return nil
	})

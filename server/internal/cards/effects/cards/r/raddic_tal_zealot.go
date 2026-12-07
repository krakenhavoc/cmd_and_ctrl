package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Raddic, Tal Zealot — Legendary Creature — Human Knight {2}{W}{B}, 4/4
// (Alchemy: Brothers' War, Arena; S82 gap7 batch f207, #6479):
//
//	"Hexproof from white and from black
//	 Whenever one or more Knights you control attack, draft a card from
//	 Raddic, Tal Zealot's spellbook."
//
// Hexproof from a colour is the catalog's token (game.HexproofFromColor,
// CR 702.11d). The trigger is one per declaration of attackers that
// includes a Knight (OncePerBatch over the per-creature attack events, CR
// 603.2c); "Knights" is a word of the source's text, read through the
// layered view (CR 612.2). The draft is the S7-18 seam (spellbooks.go).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "260ddd54-715f-4bbe-8065-466d1f825a76",
		Name:            "Raddic, Tal Zealot",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.HexproofFromColor("W"), game.HexproofFromColor("B")},
		Triggered: []game.TriggeredAbility{
			effects.OncePerBatch(effects.On(game.EventAttack, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if !effects.AttackDeclaredByYou(ev, source.Controller) {
					return false
				}
				c, ok := g.LookupCardForEffect(ev.CardID)
				return ok && c.HasSubtype(source.TextSubtype("Knight"))
			}, "Raddic, Tal Zealot — draft a card from Raddic, Tal Zealot's spellbook",
				effects.Do(effects.DraftFromSpellbook{Book: effects.CheckSpellbook("Raddic, Tal Zealot")}))),
		},
	})
}

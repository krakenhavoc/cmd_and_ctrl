package cardsx

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Xander's Wake — Enchantment {1}{B} (Alchemy: Streets of New Capenna, Arena;
// S82 gap7 batch f212, #6479):
//
//	"Whenever one or more creatures you control die, draft a card from Xander's
//	 Wake's spellbook. This ability triggers only once each turn."
//
// One trigger per batch of deaths (Scavenger's Talent's shape), limited to once a
// turn as it is put on the stack; the draft is the S7-18 seam (spellbooks.go).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a085fea3-ea32-4c84-9276-eab164c03cc5",
		Name:         "Xander's Wake",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WatchingCreaturesLeave(effects.TriggersOnlyOnceEachTurn(effects.OncePerBatch(effects.On(game.EventLTB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				dead, ok := effects.DiedCreature(ev, g)
				return ok && effects.LeftUnderControlOf(ev, dead) == source.Controller
			}, "Xander's Wake — draft a card from Xander's Wake's spellbook",
				effects.Do(effects.DraftFromSpellbook{Book: effects.CheckSpellbook("Xander's Wake")}))))),
		},
	})
}

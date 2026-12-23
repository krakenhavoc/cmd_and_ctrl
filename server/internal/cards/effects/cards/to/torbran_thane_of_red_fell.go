package cardsto

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Torbran, Thane of Red Fell — Legendary Creature — Dwarf Noble,
// {1}{R}{R}{R}, 2/4 (EDHREC rank 1003):
//
//	"If a red source you control would deal damage to an opponent or
//	 a permanent an opponent controls, it deals that much damage plus
//	 2 instead."
//
// The mono-red go-wide commander: every 1/1 Goblin hits for three.
// Twinflame Tyrant's replacement with an addition in place of a
// doubling and one more gate — the source must be RED, read off the
// damage event's snapshot of the source (a creature that has left the
// battlefield is read as it last existed there, #1417 / CR 608.2h, so
// a creature an effect had turned red that dies and then deals its
// damage is still a red source you control). Combat
// and non-combat damage alike, as printed; damage to yourself or to
// your own permanents is untouched. Torbran is himself a red source.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8c3495bf-02e7-4ad9-949d-92eb3d2b662a",
		Name:         "Torbran, Thane of Red Fell",
		Completeness: effects.CompletenessFull,
		// #6638: what it adds, so the bot prices the sources it adds to.
		Purpose: game.Purpose{DamageBonus: &game.DamageBonus{Plus: 2, Colors: "R"}},
		Replacements: []game.ReplacementEffect{{
			Watches: []game.EventKind{game.EventDealDamage},
			AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
				if ev.Kind != game.RepEventDamage || ev.DamageAmount <= 0 || ev.DamageSource == uuid.Nil {
					return false
				}
				// The source as the damage event snapshotted it: a
				// creature that has left deals its damage as the
				// red (or not) source it last was (#1417).
				if !effects.DamageSourceIsRedControlledBy(ev, g, src.Controller, false) {
					return false
				}
				return effects.DamageHitsAnOpponentOf(ev, g, src.Controller)
			},
			Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
				ev.DamageAmount += 2
				return nil
			},
			Modification: game.ModifyAdd(2),
			Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
				return src.Controller
			},
			Label: "Torbran, Thane of Red Fell: +2 damage",
		}},
	})
}

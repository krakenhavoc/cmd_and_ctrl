package cardsr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ral's Vanguard — Vanguard (Mystery Booster 2 playtest vanguard, hand +1,
// life -5):
//
//	"Requirement — Your starting deck contains only instant, sorcery, and
//	 land cards.
//	 If an instant or sorcery spell you cast would cause you to draw one or
//	 more cards, draw an additional card. If an instant or sorcery spell you
//	 cast would deal damage to a permanent or player, it deals 1 additional
//	 damage to that permanent or player."
//
// A vanguard (CR 902.7, ADR 0232) with two replacement effects that work
// from the command zone. The requirement is Spec.VanguardRequirement: a
// seat whose starting deck is not all instants, sorceries and lands is not
// dealt this card. The draw replacement rewrites the whole draw instruction
// of the resolving spell (CR 121.2, as Quantum Riddler's does) and applies
// only when that spell is an instant or sorcery its owner cast; the damage
// replacement adds one to each positive damage the spell would deal (CR
// 614.6, as Fire Servant's doubles it). No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:            "2e48b3d1-0853-409d-b455-ef8f4ec492a8",
		Name:                "Ral's Vanguard",
		Completeness:        effects.CompletenessFull,
		VanguardRequirement: game.VanguardRequireOnlyInstantsSorceriesLands,
		Replacements: []game.ReplacementEffect{
			{
				Watches:              []game.EventKind{game.EventDrawCard},
				DrawInstructionExtra: 1,
				AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
					if ev.Kind != game.RepEventDraw || !ev.DrawInstruction || ev.DrawCount < 1 || src == nil || ev.DrawPlayer != src.Controller {
						return false
					}
					spell, ctl, ok := g.ResolvingSpellKindForEffect()
					return ok && ctl == src.Controller && (spell.IsInstant() || spell.IsSorcery())
				},
				Label: "Ral's Vanguard: an instant or sorcery spell you cast that would cause you to draw cards makes you draw an additional card",
			},
			{
				Watches: []game.EventKind{game.EventDealDamage},
				AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
					if ev.Kind != game.RepEventDamage || ev.DamageAmount <= 0 || ev.DamageSource == uuid.Nil {
						return false
					}
					if ctl, ok := g.DamageSourceSpellControllerForEffect(ev.DamageSource); !ok || ctl != src.Controller {
						return false
					}
					ch, ok := effects.DamageSourceCharacteristics(ev, g)
					return ok && (effects.HasFold(ch.Types, "Instant") || effects.HasFold(ch.Types, "Sorcery"))
				},
				Commutes: game.CommuteDamageAdd,
				Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
					ev.DamageAmount++
					return nil
				},
				Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
					return src.Controller
				},
				Label: "Ral's Vanguard: an instant or sorcery spell you cast deals 1 additional damage",
			},
		},
	})
}

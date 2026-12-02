package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Glimmervoid Basin — Plane — Mirrodin (March of the Machine Commander, S82
// gap7 f001, #6479):
//
//	"Whenever a player casts an instant or sorcery spell with a single
//	 target, that player copies that spell for each other spell, permanent,
//	 card not on the battlefield, and/or player the spell could target. Each
//	 copy targets a different one of them.
//	 Whenever chaos ensues, choose target creature. Each player except that
//	 creature's controller creates a token that's a copy of that creature."
//
// A plane (ADR 0216 §6), its abilities controlled by the planar controller
// (CR 901.6). The first watches every player's cast of an instant or sorcery
// with exactly one target (CR 115.9a); as it resolves, the caster copies the
// spell for each other object or player it could target (CR 707.10d), the
// copies theirs and in their order
// (CopySpellForEachOtherObjectItCouldTarget). The chaos ability (CR 311.7)
// reads the creature's controller and copiable values as it resolves; each
// other player, in APNAP order, creates one token copy (CR 707.2).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "43a23de7-0738-4b03-b87d-5a7d1144825c",
		Name:         "Glimmervoid Basin",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
				spell, ok := g.LookupCardForEffect(ev.CardID)
				return ok && (spell.IsInstant() || spell.IsSorcery()) && effects.SpellHasASingleTarget(g, ev.CardID)
			}, "Glimmervoid Basin — that player copies that spell for each other spell, permanent, card not on the battlefield and player it could target",
				func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil {
						return nil
					}
					effects.CopySpellForEachOtherObjectItCouldTarget(g, item.Trigger.Event.Actor, item.SourceCardID, item.Trigger.Event.CardID, "Glimmervoid Basin")
					return nil
				}),
			effects.Targeting(effects.WheneverChaosEnsues("Glimmervoid Basin — each player except the controller of target creature creates a token that's a copy of it",
				glimmervoidBasinChaos),
				effects.TargetCreature("target creature")),
		},
	})
}

func glimmervoidBasinChaos(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	t, ok := effects.B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	creature, ok := g.LookupCardForEffect(t)
	if !ok {
		return nil
	}
	tmpl, ok := effects.TokenCopyTemplate(g, t)
	if !ok {
		return nil
	}
	for _, p := range effects.ApnapOrder(g, effects.TablePlayers(ctx)) {
		if p == creature.Controller {
			continue
		}
		if err := g.CreateTokensKeyedForEffect(game.TokenCreation{
			Controller: p,
			Source:     item.SourceCardID,
			Groups:     []game.TokenGroup{{Template: effects.CopiedToken(tmpl), Count: 1}},
		}, game.KeyedTail{}); err != nil {
			return err
		}
	}
	return nil
}

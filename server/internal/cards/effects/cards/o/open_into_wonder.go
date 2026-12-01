package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Open into Wonder — Sorcery {X}{U}{U} (Amonkhet, S82 gap batch c010, #5535):
//
//	"X target creatures can't be blocked this turn. Until end of turn, those
//	 creatures gain "Whenever this creature deals combat damage to a player,
//	 draw a card.""
//
// Exactly X targets (a CountFromX clause, Rot-Curse Rakshasa's); with X of
// zero there is nothing to target and nothing happens. Each creature that is
// still a legal target as the spell resolves (CR 608.2b) can't be blocked
// this turn (Distortion Strike's restriction) and gains the draw trigger for
// the turn (Blitzball Stadium's ADR 0093 duration grant), so each creature
// draws once for its own combat damage to a player.
//
// No simplification.
const openIntoWonderGrant = "open-into-wonder/draw-on-combat-damage"

func init() {
	targets := effects.TargetCreature("X target creatures")
	targets.CountFromX = true
	effects.Register(effects.Spec{
		OracleID:     "d9688f6e-7163-408b-b32b-b9645aed1f8c",
		Name:         "Open into Wonder",
		Completeness: effects.CompletenessFull,
		Purpose:      effects.ForTargets(effects.CantBeBlockedUntilEOT(0, 0, 0)),
		Targets:      targets,
		Grants: []effects.AbilityGrant{{
			Key: openIntoWonderGrant,
			Triggered: []game.TriggeredAbility{
				effects.WheneverThisDealsCombatDamageToAPlayer("Open into Wonder — draw a card", effects.Do(effects.DrawCards{N: 1})),
			},
			Text: "Whenever this creature deals combat damage to a player, draw a card.",
		}},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			for _, t := range ctx.LegalTargets() {
				if t.Kind != game.TargetCard {
					continue
				}
				if err := (effects.GrantAbilitiesFor{
					Target: t.ID,
					Keys:   []string{openIntoWonderGrant},
					Label:  "Open into Wonder — draws a card when it deals combat damage to a player",
				}).Apply(ctx); err != nil {
					return err
				}
				if err := (effects.RestrictUntilEOT{Target: t.ID, Restrictions: game.CantBeBlocked, Label: "Open into Wonder — can't be blocked"}).Apply(ctx); err != nil {
					return err
				}
			}
			return nil
		},
	})
}

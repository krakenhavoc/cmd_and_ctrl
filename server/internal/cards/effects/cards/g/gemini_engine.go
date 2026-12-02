package cardsg

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gemini Engine — Artifact Creature — Construct {6}, 3/4 (Darksteel, S82 OLD, #5605):
//
//	"Whenever this creature attacks, create a colorless Construct artifact
//	 creature token named Twin that's attacking. Its power is equal to this
//	 creature's power and its toughness is equal to this creature's toughness.
//	 Sacrifice the token at end of combat."
//
// Brimaz's attacking token (CreateTokensAttackingYourChoice, never declared as an
// attacker, its attack target chosen by you, the Engine's own asked first). The token's
// size is this creature's power and toughness as the trigger resolves, fixed from then
// on (CR 608.2h). The end-of-combat sacrifice is a trigger the token carries (Altaïr's
// shape), so a token that left the battlefield first is simply gone.
//
// No simplification.
const geminiEngineSacrifice = "gemini-engine/sacrifice-at-end-of-combat"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "eab4241d-a0d8-4914-85a4-56bc4ff718f2",
		Name:         "Gemini Engine",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1, CreatureTokens: 1},
		Grants: []effects.AbilityGrant{{
			Key:  geminiEngineSacrifice,
			Text: "Sacrifice this token at end of combat.",
			Triggered: []game.TriggeredAbility{
				effects.AtEachStep(game.StepEndCombat, "Twin — sacrifice this token at end of combat", func(g *game.Game, item *game.StackItem) error {
					return effects.SacrificePermanent{Target: item.SourceCardID}.Apply(effects.NewContext(g, item))
				}),
			},
		}},
		Triggered: []game.TriggeredAbility{
			{
				Watches: []game.EventKind{game.EventAttack},
				AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
					return effects.AttackDeclared(ev, source)
				},
				Key: "Gemini Engine — create an attacking Twin token with this creature's power and toughness",
				Effect: func(g *game.Game, item *game.StackItem) error {
					if effects.SourceIsNewObject(g, item) || !effects.OnBattlefield(g, item.SourceCardID) {
						return nil
					}
					p, t := effects.B31CurrentPowerOf(g, item.SourceCardID), geminiEngineToughness(g, item.SourceCardID)
					tmpl := game.Card{Name: "Twin", TypeLine: "Token Artifact Creature — Construct", Power: p, Toughness: t}
					effects.TokenCopyGainsAbility(&tmpl, geminiEngineSacrifice)
					return effects.CreateTokensAttackingYourChoice{
						Template: tmpl,
						N:        1,
						Prefer:   effects.TriggerAttackTarget(item),
						Label:    "Gemini Engine",
					}.Apply(effects.NewContext(g, item))
				},
			},
		},
	})
}

// geminiEngineToughness is the Engine's toughness as the layers have it now.
func geminiEngineToughness(g *game.Game, id uuid.UUID) int {
	if !effects.OnBattlefield(g, id) {
		return 0
	}
	g.RecomputeLayersIfStaleLocked()
	c, ok := g.LookupCardForEffect(id)
	if !ok {
		return 0
	}
	return c.CurrentToughness()
}

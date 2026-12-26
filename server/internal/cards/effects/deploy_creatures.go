package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// deploy_creatures.go is the card half of CR 804.2, the deploy creatures
// option that every Emperor game uses (CR 809.3b, ADR 0250 §6):
//
//	"Each creature has the ability '{T}: Target teammate gains control of
//	 this creature. Activate only as a sorcery.'"
//
// The rules give the ability, not a card, so the bundle is filed on its
// own under game.GrantKey(game.DeployCreaturesGrantKey), the way a counter
// kind files its bundles (counter_statics.go), from the one init in
// cards/d/deploy_creatures_rule.go. The engine's layer pass
// grants it to every creature at an Emperor table (game/emperor.go).
//
// It is an activated ability: it uses the stack and can be responded to,
// and the teammate is re-checked as it resolves (CR 608.2b). The teammate
// must be within the activating player's range of influence (CR 801.4),
// which the engine's targeting gate enforces. Control changes for good,
// as long as the creature is still the object that was tapped (CR 400.7),
// and the new controller has it with summoning sickness (CR 302.6).

// Teammate is "target teammate" (CR 102.3): another player on the
// caster's team. Never true at a table without teams.
func Teammate() PlayerPredicate {
	return func(g *game.Game, caster uuid.UUID, p *game.Player) bool {
		return g != nil && g.AreTeammates(caster, p.ID)
	}
}

// DeployCreaturesLabel is the deploy ability's text (CR 804.2).
const DeployCreaturesLabel = "{T}: Target teammate gains control of this creature. Activate only as a sorcery."

// DeployCreaturesGrant is the CR 804.2 bundle, which the deploy rule's
// file (cards/d/deploy_creatures_rule.go) files under
// game.GrantKey(game.DeployCreaturesGrantKey).
func DeployCreaturesGrant() AbilityGrant {
	return AbilityGrant{
		Key: game.DeployCreaturesGrantKey,
		Activated: []ActivatedAbility{{
			Label:        DeployCreaturesLabel,
			Cost:         TapCost(),
			Targets:      TargetPlayer("target teammate", Teammate()),
			SorcerySpeed: true,
			Effect:       DeployCreature,
		}},
		Text: DeployCreaturesLabel,
	}
}

// RegisterRulesGrant files a bundle the game's rules give, not a card:
// checked like a card's grants, under game.GrantKey(gr.Key).
func RegisterRulesGrant(name string, gr AbilityGrant) {
	CheckGrants(name, []AbilityGrant{gr})
	FileDef(game.GrantKey(gr.Key), BuildGrantDef(gr))
}

// DeployCreature resolves the deploy ability: the target teammate gains
// control of the creature indefinitely.
func DeployCreature(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	if SourceIsNewObject(g, item) {
		return nil
	}
	for _, t := range ctx.LegalTargets() {
		if t.Kind == game.TargetPlayer {
			g.GainControlForEffect(item.SourceCardID, item.SourceCardID, t.ID, game.IndefiniteDuration(),
				"deployed to a teammate (CR 804.2)")
		}
	}
	return nil
}

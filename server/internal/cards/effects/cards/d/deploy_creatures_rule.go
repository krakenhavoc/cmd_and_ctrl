package cardsd

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"

// The deploy creatures option (CR 804.2, ADR 0250 §6): not a card, but the
// one init that files the bundle every creature at an Emperor table has.
// The bundle and its effect are effects.DeployCreaturesGrant
// (effects/deploy_creatures.go).
func init() {
	effects.RegisterRulesGrant("deploy creatures (CR 804.2)", effects.DeployCreaturesGrant())
}

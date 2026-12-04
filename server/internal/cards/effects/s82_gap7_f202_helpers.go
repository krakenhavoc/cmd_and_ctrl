package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f202_helpers.go — GAP7 batch f202 (#6479).

// sevenDwarvesOracleID is the catalog key of Seven Dwarves, the card Princess
// Snowfall copies by name.
const sevenDwarvesOracleID = "526ca4a9-3f50-4f7a-8169-2bda95792401"

// s82Gap7SnowfallDwarvesBody is "each Dwarf you control deals 1 damage to any
// target": the Dwarves as the reflexive trigger resolves, each a source of its
// own 1 damage to the one target. An on-disk key.
var s82Gap7SnowfallDwarvesBody = game.ReflexiveBody("gap7-f202/princess-snowfall-dwarves", func(g *game.Game, item *game.StackItem, _ game.EffectParams) error {
	if len(item.Targets) == 0 {
		return nil
	}
	ctx := NewContext(g, item)
	if !ctx.IsTargetLegal(item.Targets[0]) {
		return nil
	}
	dwarf := HasSubtype("Dwarf")
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller != item.Controller || !dwarf(g, item.Controller, c) {
			continue
		}
		if err := (DealDamage{Source: c.InstanceID, Target: item.Targets[0].ID, Amount: 1}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}, ConstTargets(TargetAny))

// s82Gap7SnowfallCreated is the tail of the token creation: "when you do",
// made only when a token really landed.
var s82Gap7SnowfallCreated = CardTail("gap7-f202/princess-snowfall-created", func(ctx *Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	return WhenYouDo("Princess Snowfall — each Dwarf you control deals 1 damage to any target", s82Gap7SnowfallDwarvesBody).Apply(ctx)
})

// S82Gap7SnowfallCopy is Princess Snowfall's ability: create a token that is a
// copy of Seven Dwarves (a card outside the game, read from the catalog), and
// when you do, the Dwarves strike.
func S82Gap7SnowfallCopy(g *game.Game, item *game.StackItem) error {
	if game.CatalogCardPool == nil {
		return nil
	}
	tmpl, ok := game.CatalogCardPool.CatalogCardTemplate(sevenDwarvesOracleID)
	if !ok {
		return nil
	}
	return g.CreateTokensKeyedForEffect(game.TokenCreation{
		Controller: item.Controller,
		Source:     item.SourceCardID,
		Groups:     []game.TokenGroup{{Template: CopiedToken(TokenCopyTemplateFromCard(tmpl)), Count: 1}},
	}, game.KeyedTail{Ref: s82Gap7SnowfallCreated, Player: item.Controller, Source: item.SourceCardID})
}

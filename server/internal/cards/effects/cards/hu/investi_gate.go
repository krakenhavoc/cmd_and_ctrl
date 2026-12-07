package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Investi-Gate — {3}{G} Sorcery (Unknown Event, GAP8 batch g010, #6479):
//
//	"Name two Ravnica Guilds. Create two copies that are copies of their
//	 gates. (Ravnica guildgates are lands that enter the battlefield tapped
//	 and tap for the two colors of the guild.)
//	 Investigate."
//
// As it resolves its controller names a guild among the ten, then a second
// guild among the nine left ("two" guilds are two different ones). Each
// guild's gate is its Guildgate, a catalog card, and the spell creates one
// token that's a copy of each (CR 707.2, seam S8-03: the copy's values are
// the catalog template's, CR 707.13), in one creation, so each enters tapped
// by its own replacement. Then its controller investigates (CR 701.16).
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e381b0af-6888-40e2-a86a-d352f7643edf",
		Name:         "Investi-Gate",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 3},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return investiGateAsk(ctx, -1, investiGateFirst)
		},
	})
}

// investiGateGuilds are the ten guilds and their gates, in the order the
// prompt lists them.
var investiGateGuilds = []struct{ guild, gate string }{
	{"Azorius", "ad1712d8-809f-410c-8b91-ffe6fb8a69a1"},
	{"Dimir", "52d14717-0cbc-4d7e-b546-54ea91580338"},
	{"Rakdos", "361f534b-39d1-4421-b5a8-d3813c62f86d"},
	{"Gruul", "d38476e9-2e47-4c0c-8129-483c0bd09ec0"},
	{"Selesnya", "75b235d3-595a-4859-be45-9559d8445db5"},
	{"Orzhov", "57b37df5-fee4-4720-931f-f0cb0a8b338c"},
	{"Izzet", "bf75a3d1-f184-4b48-a913-21caee1db084"},
	{"Golgari", "fa2da325-6859-45bb-b185-35526b01bcc1"},
	{"Boros", "73c423b7-cab8-4e69-8070-9edbf96a6c2c"},
	{"Simic", "e8705df9-6439-4930-91b6-229f818559af"},
}

// investiGateAsk asks for a guild, answered by `then`: the first when first
// < 0, else the second among the guilds but the first. Nums holds the guild
// index of each option shown, then the first guild's index.
func investiGateAsk(ctx *effects.Context, first int, then game.OptionPickThen) error {
	var opts []game.ChoiceOption
	var nums []int
	question := "Investi-Gate — name a Ravnica guild"
	if first >= 0 {
		question = "Investi-Gate — name a second Ravnica guild"
	}
	for i, g := range investiGateGuilds {
		if i == first {
			continue
		}
		opts = append(opts, game.ChoiceOption{Label: g.guild})
		nums = append(nums, i)
	}
	if first >= 0 {
		nums = append(nums, first)
	}
	return effects.PickOption{Question: question, Options: opts, ThenKey: then, Nums: nums}.Apply(ctx)
}

// investiGateGuildPicked is the guild index the answer names: Nums holds the
// guild index of each option shown, in order.
func investiGateGuildPicked(r game.OptionPicked) int {
	if r.Index < 0 || r.Index >= len(r.Nums) {
		return -1
	}
	return r.Nums[r.Index]
}

// investiGateFirst asks for the second guild. An on-disk key: never renamed,
// never reused.
var investiGateFirst = effects.OptionPickThen("option-pick/investi-gate-first-guild", func(ctx *effects.Context, r game.OptionPicked) error {
	first := investiGateGuildPicked(r)
	if first < 0 {
		return effects.Investigate{N: 1}.Apply(ctx)
	}
	return investiGateAsk(ctx, first, investiGateSecond)
})

// investiGateSecond creates the two gates and investigates. The first guild
// is the last of Nums. An on-disk key: never renamed, never reused.
var investiGateSecond = effects.OptionPickThen("option-pick/investi-gate-second-guild", func(ctx *effects.Context, r game.OptionPicked) error {
	picked := []int{}
	if len(r.Nums) > 0 {
		picked = append(picked, r.Nums[len(r.Nums)-1])
	}
	if second := investiGateGuildPicked(r); second >= 0 && second < len(investiGateGuilds) {
		picked = append(picked, second)
	}
	var groups []game.TokenGroup
	for _, i := range picked {
		t, ok := game.CatalogTemplateForEffect(investiGateGuilds[i].gate)
		if !ok {
			continue
		}
		groups = append(groups, game.TokenGroup{Template: effects.CopiedToken(effects.TokenCopyTemplateFromCard(t)), Count: 1})
	}
	if len(groups) > 0 {
		if err := ctx.Game.CreateTokensKeyedForEffect(game.TokenCreation{
			Controller: ctx.Controller(),
			Source:     ctx.Source(),
			Groups:     groups,
		}, game.KeyedTail{}); err != nil {
			return err
		}
	}
	return effects.Investigate{N: 1}.Apply(ctx)
})

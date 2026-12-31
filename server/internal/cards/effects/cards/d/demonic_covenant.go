package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Demonic Covenant — Kindred Enchantment — Demon {4}{B}{B} (Duskmourn
// Commander, #5368):
//
//	"Whenever one or more Demons you control attack a player, you draw a
//	 card and lose 1 life.
//	 At the beginning of your end step, create a 5/5 black Demon creature
//	 token with flying, then mill two cards. If two cards that share all
//	 their card types were milled this way, sacrifice this enchantment."
//
// The attack trigger is Attuma's "attack a player" guard (CR 603.2c, 508.3e):
// one draw and one life per player attacked, however many Demons go at that
// player, and none for an attack at a planeswalker or battle. "Demon" is a
// word of the source's text, read on the attacker as it is now.
//
// The end-step ability is a chain of keyed tails (#4253): the token, then
// the mill of two (the "moved" form, so a card a replacement exiled instead
// still counts as milled, CR 701.17c), then the check over the cards that
// were actually milled. It needs exactly two milled cards whose card types
// are identical sets (a Kindred Enchantment pairs only with another
// Kindred Enchantment, a Land with a Land), and sacrifices the enchantment
// when they are. Library of one card: only one is milled, so no pair, no
// sacrifice.
//
// The attack row declares its draw and its life for the bot (#10396): Fires
// you_attack_player for Demons, a card and 1 life a firing.
//
// The end-step row declares its token for the bot (#8070): one 5/5 flier
// each end step, and its mill of two (#10127), which the bot's library
// floor reads. The sacrifice it may bring is not declared there. For the trigger-order check it declares all three (#8617,
// effects.CreateTokenThenMillMaySacrificeThis).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "393b9d9e-9d71-43e7-aede-eac7f85d2365",
		Name:         "Demonic Covenant",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			// #10396: once for each player its Demons attack, a card and a
			// life, which a seat on 1 life cannot pay before damage.
			effects.TriggerWithPurpose(effects.OncePerBatchPerPlayer(effects.On(game.EventAttack, cmdr2S50DemonAttackAPlayer,
				"Demonic Covenant — you draw a card and lose 1 life",
				effects.Do(effects.DrawCards{N: 1}, effects.Instruction(func(ctx *effects.Context) error {
					return ctx.Game.ChangePlayerLifeForEffect(ctx.Source(), ctx.Controller(), -1)
				})))),
				game.Purpose{Fires: game.FiresYouAttackPlayer, FiresSubtype: "Demon", Draws: 1, ControllerLosesLife: 1}),
			effects.TriggerWithPurpose(effects.AtYourEndStep("Demonic Covenant — create a 5/5 black Demon with flying, then mill two cards; sacrifice this if they share all card types",
				effects.Do(effects.CreateTokenThenMillMaySacrificeThis{
					Template: effects.TokenCard("5/5 black Demon with flying"), Mill: 2, Then: demonicCovenantMill,
				})),
				// #8070: one 5/5 flier at each of its controller's end steps.
				// #10127: and two cards milled off its controller's library
				// each time, which a short library cannot spare.
				game.Purpose{Fires: game.FiresYourEndStep, Tokens: 1, CreatureTokens: 1,
					CreatureTokenPower: 5, CreatureTokenToughness: 5, CreatureTokenKeywords: "flying",
					SelfMills: 2}),
		},
	})
}

// cmdr2S50DemonAttackAPlayer is the When of "whenever one or more Demons you
// control attack a player": a Demon creature the source's controller controls
// was declared attacking a player.
func cmdr2S50DemonAttackAPlayer(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if !effects.B16YouAttackedAPlayer(ev, source, g) {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.IsCreature() && c.HasSubtype(source.TextSubtype("Demon"))
}

// demonicCovenantMill is "then mill two cards", after the token. An on-disk
// key: never renamed, never reused.
var demonicCovenantMill = effects.CardTail("then/demonic-covenant-mill", func(ctx *effects.Context, _ game.TailOutcome) error {
	return ctx.Game.MillToZoneKeyedMovedForEffect(ctx.Controller(), 2, game.ZoneGraveyard, ctx.ItemTail(demonicCovenantMilled))
})

// demonicCovenantMilled is "if two cards that share all their card types were
// milled this way, sacrifice this enchantment", read over the cards milled. An
// on-disk key: never renamed, never reused.
var demonicCovenantMilled = effects.CardTail("then/demonic-covenant-milled", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) != 2 {
		return nil
	}
	a, okA := ctx.Game.LookupCardForEffect(o.IDs[0])
	b, okB := ctx.Game.LookupCardForEffect(o.IDs[1])
	if !okA || !okB || !effects.Cmdr2S50ShareAllCardTypes(a, b) {
		return nil
	}
	return effects.SacrificePermanent{Target: ctx.Item.SourceCardID}.Apply(ctx)
})

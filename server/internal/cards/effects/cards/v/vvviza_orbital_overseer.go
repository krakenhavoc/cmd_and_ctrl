package cardsv

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Vv'viza, Orbital Overseer — Legendary Creature — Jellyfish Advisor
// {1}{G}{W}{U}, 4/4 (Alchemy: Edge of Eternities, Arena; S82 gap7 batch f209,
// #6479):
//
//	"Flying, Vigilance
//	 When Vv'viza enters, conjure a card of your choice from the Planets
//	 Spellbook onto the battlefield.
//	 Whenever you attack, create a Lander token. It becomes a 2/1 artifact
//	 creature and gains flying."
//
// The conjure offers the whole spellbook (S7-18, spellbooks.go). "Whenever you
// attack" is one trigger per declaration. The Lander is the printed token; its
// change has no end (CR 611.2a), a base 2/1 (layer 7b), the creature type
// (layer 4; it is already an artifact) and flying (layer 6), pinned to that
// token object.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "eef3d87e-82b6-4f3c-af1a-38e67133baa1",
		Name:            "Vv'viza, Orbital Overseer",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "vigilance"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Vv'viza — conjure a card of your choice from the Planets Spellbook onto the battlefield",
				effects.Do(effects.ConjureFromSpellbookOfYourChoice{Book: effects.CheckSpellbook("Vv'viza, Orbital Overseer"), Zone: game.ZoneBattlefield})),
			effects.OncePerBatch(effects.On(game.EventAttack, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return effects.AttackDeclaredByYou(ev, source.Controller)
			}, "Vv'viza — create a Lander token; it becomes a 2/1 artifact creature and gains flying",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return g.CreateTokensKeyedForEffect(game.TokenCreation{
						Controller: item.Controller,
						Source:     ctx.Source(),
						Groups:     []game.TokenGroup{{Template: ctx.TextToken(effects.B16LanderToken()), Count: 1}},
					}, ctx.ItemTail(vvvizaLanderBecomes))
				})),
		},
	})
}

// vvvizaLanderBecomes is "It becomes a 2/1 artifact creature and gains flying"
// on each Lander the creation made. An on-disk key: never renamed, never
// reused.
var vvvizaLanderBecomes = effects.CardTail("spellbook/vvviza-lander-becomes", func(ctx *effects.Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		if id == uuid.Nil || !effects.OnBattlefield(ctx.Game, id) {
			continue
		}
		mods := append(game.SetBasePTMods(2, 1), game.AddTypesMod("Creature"), game.AddKeywordsMod("flying"))
		if err := (effects.ScopedEffectFor{
			Target:   id,
			Mods:     mods,
			Duration: ctx.Game.PinnedTo(game.IndefiniteDuration(), id),
			Label:    "Vv'viza — it becomes a 2/1 artifact creature and gains flying",
		}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
})

package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Adeline, Resplendent Cathar — Legendary Creature — Human Knight
// {1}{W}{W}, */4 (EDHREC rank 493):
//
//	"Vigilance
//	 Adeline's power is equal to the number of creatures you control.
//	 Whenever you attack, for each opponent, create a 1/1 white Human
//	 creature token that's tapped and attacking that player or a
//	 planeswalker they control."
//
// Three abilities, all real:
//
//   - Vigilance rides PrintedKeywords.
//   - The power is a Layer 7a characteristic-defining ability
//     (Tarmogoyf's shape): self-only, SETS power to the creature
//     count on every recompute, which includes Adeline herself and
//     every token she just made. The printed "*" is 0 in the card
//     data; the CDA overrides it.
//   - "Whenever you attack" is ONE trigger per attack declaration.
//     The engine emits EventAttack per creature, so OncePerBatch
//     declines every later event of the SAME batch — and one attack
//     declaration is one batch however many DeclareAttacker clicks
//     the sandbox splits it across (see docs/adding-cards.md) — without
//     which a three-creature attack would make three times the
//     tokens, which is the #259 direction.
//
// The tokens really do enter TAPPED AND ATTACKING, all in one creation
// ("for each opponent, create"), one group per opponent. Each group
// names its opponent (TokenGroup.AttackOpponent), so Adeline's
// controller chooses that player or a planeswalker they control as the
// tokens enter (CR 508.4) and is asked only when there is a
// planeswalker to choose. They were never
// DECLARED as attackers, so "whenever a creature attacks" triggers
// (Hellrider) do not fire for them — CR 508.4, as printed. The
// opponents are read when the trigger resolves; a player eliminated
// in response gets no token.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "38515f89-348b-4cf3-b7bd-1f6fe4ce2fba",
		Name:            "Adeline, Resplendent Cathar",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"vigilance"},
		// #6723: her power counts the Humans she makes as she attacks.
		Purpose: game.Purpose{PowerCountsCreatures: true},
		Static: []game.StaticAbility{{
			Label:    "Power is equal to the number of creatures you control.",
			Layer:    game.Layer7PT,
			SubLayer: game.SubLayer7A_CDA,
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.InstanceID == source.InstanceID
			},
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				c.Power = effects.B04CreaturesControlled(g, source.Controller)
			},
		}},
		Triggered: []game.TriggeredAbility{
			// #6659: declared, so a bot pricing her cast counts the
			// Human she makes for each opponent every time it attacks.
			effects.TriggerWithPurpose(effects.OncePerBatch(effects.On(game.EventAttack, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.AttackDeclaredByYou(ev, source.Controller)
			}, "Adeline — a tapped and attacking Human for each opponent", func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				tmpl := ctx.TextToken(effects.TokenCard("1/1 white Human"))
				var groups []game.TokenGroup
				for _, opp := range ctx.Opponents() {
					groups = append(groups, game.TokenGroup{Template: tmpl, Count: 1,
						Entry: game.TokenEntryOptions{Tapped: true}, AttackOpponent: opp})
				}
				if len(groups) == 0 {
					return nil
				}
				return g.CreateTokensKeyedForEffect(game.TokenCreation{
					Controller: item.Controller, Source: item.SourceCardID, Groups: groups,
					Together: true, AttackChoicesLabel: "Adeline, Resplendent Cathar — Human",
				}, game.KeyedTail{})
			})), game.Purpose{Fires: game.FiresYouAttack, Tokens: 1, CreatureTokens: 1, PerOpponent: true}),
		},
	})
}

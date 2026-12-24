package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Saheeli, Jewel of Avishkar — Legendary Creature — Human Artificer
// {2}{U}{R}, 2/4:
//
//	"Thopters you control have haste.
//	 Whenever you cast a noncreature spell, create a 1/1 colorless
//	 Thopter artifact creature token with flying."
//
// The haste is a Layer 6 grant to the controller's Thopters (effective
// subtypes, so a changeling counts). The trigger reads the spell off the
// stack, where its type line is intact.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "83705258-1f42-41db-a32e-de99ffd759eb",
		Name:         "Saheeli, Jewel of Avishkar",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.B16GrantKeywords(func(target *game.Card, _ *game.Game, source *game.Card) bool {
				// "Thopter" is a word of the source's text (CR 612.2, #3984).
				return target.IsCreature() && target.Controller == source.Controller && target.HasSubtype(source.TextSubtype("Thopter"))
			}, "haste"),
		},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.On(game.EventCast, effects.B10NoncreatureSpellCastByYou,
				"Saheeli, Jewel of Avishkar — create a 1/1 Thopter with flying",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 colorless Thopter artifact with flying"), N: 1})),
				// #6696: what each such cast gives.
				game.Purpose{Fires: game.FiresYouCast, CastSpells: game.CastPayoffNoncreature, Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 1, CreatureTokenToughness: 1, CreatureTokenKeywords: "flying"}),
		},
	})
}

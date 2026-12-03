package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Syr Joshua and Syr Saxon — Legendary Creature — Human Knight {G}{W}, 2/3
// (Alchemy: Wilds of Eldraine; S82 GAP7 batch f192, #6479):
//
//	"Double team
//	 If you control exactly two legendary permanents named Syr Joshua and
//	 Syr Saxon, the "legend rule" doesn't apply to them.
//	 Each other creature you control named Syr Joshua and Syr Saxon has
//	 battle cry."
//
// Double team is the engine keyword (S7-15, game/double_team.go): the
// duplicate it conjures is the pair's other half. The exemption is
// LegendRuleExemptYourLegendaryNamedPair (CR 704.5j), read live: it covers
// the two while you control exactly two legendary permanents with the
// name, and a third switches it off.
//
// Battle cry (CR 702.91a: "Whenever this creature attacks, each other
// attacking creature gets +1/+0 until end of turn") is a catalog row, not
// an engine keyword, so the grant is two halves of this one ability: a
// layer-6 static puts the "battle cry" word on each OTHER creature you
// control with the name (so a later "loses all abilities" on it takes the
// word away, CR 613.1f), and this permanent's row triggers whenever such a
// creature that still has the word attacks, pumping each attacking
// creature other than that one. One row per granting permanent is one
// instance per grant, each triggering separately (CR 702.91b): with three
// of them, each attacker has battle cry twice. A permanent that has lost
// its abilities grants nothing and its row does not trigger.
//
// No simplification.
func init() {
	const name = "Syr Joshua and Syr Saxon"
	other := func(target *game.Card, _ *game.Game, source *game.Card) bool {
		return target.IsCreature() && target.InstanceID != source.InstanceID &&
			target.Controller == source.Controller && game.PermanentHasName(*target, name)
	}
	effects.Register(effects.Spec{
		OracleID:        "b7d76572-fa63-4514-ade3-28700c9cfde0",
		Name:            name,
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordDoubleTeam},
		LegendRuleExemptions: []game.LegendRuleExemption{{
			Label: "If you control exactly two legendary permanents named Syr Joshua and Syr Saxon, the \"legend rule\" doesn't apply to them.",
			Whose: game.LegendRuleExemptYourLegendaryNamedPair,
		}},
		Static: []game.StaticAbility{
			effects.KeywordGrant(other, "battle cry"),
		},
		Triggered: []game.TriggeredAbility{
			effects.SyrJoshuaGrantedBattleCry(name),
		},
	})
}

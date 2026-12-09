package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Fearsome Flock — Legendary Creature — Bird {3}{U}, 2/3 (Unknown Event
// playtest, S82 GAP11 seam S11-13, #6479):
//
//	"Flying, split second level up {2}{U} ({2}{U}: Put a level counter on
//	 this. Level up only as a sorcery. This can't be responded to.)
//	 LEVEL 1-3
//	 3/3
//	 Flying
//	 Whenever The Fearsome Flock deals combat damage to a player, gain
//	 control of target noncreature artifact that player controls. It
//	 becomes a Treasure.
//	 LEVEL 4+
//	 3/4
//	 Flying
//	 You may activate abilities of artifacts your opponents control as
//	 though you control them."
//
// A leveler (leveler.go, CR 702.87a, 711.2a, 711.2b). Its level up has split
// second: while the ability is on the stack nobody casts a spell or activates
// a non-mana ability (CR 702.61a, read for an ability: the reminder's "This
// can't be responded to"; ActivatedAbilityShape.SplitSecond).
//
// LEVEL 1-3's trigger is a band self-grant (Lord of Shatterskull Pass's
// shape). The stolen artifact is the trigger controller's for as long as it
// stays the same object (CR 400.7), and it becomes a Treasure under the
// owner's Q30 reading (docs/rulings/un-readings.md): one indefinite layer 4
// record pinned to it loses every artifact type and adds Treasure (CR 205.1a),
// and layer 6 grants the Treasure's "{T}, Sacrifice this artifact: Add one
// mana of any color" (CR 111.10a). It stays a noncreature artifact and keeps
// its other abilities.
//
// LEVEL 4+'s permission is Spec.ActivatesOpponentsArtifacts gated on four
// level counters (game/opponents_artifact_activation.go): every activated and
// mana ability of an artifact an opponent controls is the Flock's
// controller's to activate, paying its costs as though they controlled it
// (CR 609.4).
const (
	theFearsomeFlockSteal    = "the-fearsome-flock/steal"
	theFearsomeFlockTreasure = "the-fearsome-flock/treasure-mana"

	theFearsomeFlockReading = "\"It becomes a Treasure\" replaces the artifact's artifact types with Treasure and gives it \"{T}, Sacrifice this artifact: Add one mana of any color,\" and it stays a noncreature artifact that keeps its other abilities."
)

func init() {
	levelUp := effects.LevelUpKeyword("{2}{U}")
	levelUp.Label = "Split second level up {2}{U}"
	levelUp.SplitSecond = true
	steal := effects.Targeting(effects.WheneverThisDealsCombatDamageToAPlayer(
		"The Fearsome Flock — gain control of target noncreature artifact that player controls; it becomes a Treasure",
		theFearsomeFlockStealAndTreasure),
		effects.ControlledByThatPlayer(effects.TargetPermanent("target noncreature artifact that player controls", effects.Artifact(), effects.Noncreature())))
	effects.Register(effects.Spec{
		OracleID:        "de5b1984-205f-481b-9c42-d72d69e65308",
		Name:            "The Fearsome Flock",
		Completeness:    effects.CompletenessFull,
		Caveats:         []string{theFearsomeFlockReading},
		CaveatIsReading: true,
		PrintedKeywords: []string{"flying", game.KeywordSplitSecond},
		Grants: []effects.AbilityGrant{
			{
				Key:       theFearsomeFlockSteal,
				Triggered: []game.TriggeredAbility{steal},
				Text:      "Whenever The Fearsome Flock deals combat damage to a player, gain control of target noncreature artifact that player controls. It becomes a Treasure.",
			},
			{
				Key: theFearsomeFlockTreasure,
				Mana: []effects.ManaAbility{{
					Cost:     effects.ManaAbilityCost{Tap: true, Sacrifice: true},
					Produced: "{W|U|B|R|G}",
					Label:    "{T}, Sacrifice this artifact: Add one mana of any color",
				}},
				Text: "{T}, Sacrifice this artifact: Add one mana of any color.",
			},
		},
		Activated: []effects.ActivatedAbility{levelUp},
		Static: effects.LevelBands(
			effects.LevelBand{From: 1, To: 3, Power: 3, Toughness: 3, Keywords: []string{"flying"}, Statics: []game.StaticAbility{
				effects.Labelled(effects.GrantAbilities(effects.SelfOnly, theFearsomeFlockSteal),
					`This creature has "Whenever The Fearsome Flock deals combat damage to a player, gain control of target noncreature artifact that player controls. It becomes a Treasure."`),
			}},
			effects.LevelBand{From: 4, Power: 3, Toughness: 4, Keywords: []string{"flying"}},
		),
		ActivatesOpponentsArtifacts: []game.OpponentsArtifactActivation{{
			Label: "Level 4+: You may activate abilities of artifacts your opponents control as though you control them.",
			While: game.CounterThreshold{Kind: game.CounterLevel, AtLeast: 4},
		}},
	})
}

// theFearsomeFlockStealAndTreasure takes the still-legal target for as long
// as it stays the same object and makes it a Treasure for as long.
func theFearsomeFlockStealAndTreasure(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		if err := (effects.GainControl{Target: t.ID, Duration: game.IndefiniteDuration(), Label: "The Fearsome Flock — gain control of target noncreature artifact"}).Apply(ctx); err != nil {
			return err
		}
		return effects.ScopedEffectFor{
			Target: t.ID,
			Mods: []game.Mod{
				game.LoseSubtypesMod(game.ArtifactTypes()...),
				game.AddSubtypesMod(ctx.TextSubtype("Treasure")),
				game.GrantAbilitiesMod(theFearsomeFlockTreasure),
			},
			Duration: g.PinnedTo(game.IndefiniteDuration(), t.ID),
			Label:    "The Fearsome Flock — it becomes a Treasure",
		}.Apply(ctx)
	}
	return nil
}

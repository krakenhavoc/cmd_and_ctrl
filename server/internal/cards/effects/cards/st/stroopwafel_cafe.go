package cardsst

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Stroopwafel Cafe — Plane — Amsterdam (Unknown Event, S82 GAP12, #6479):
//
//	"Players may look at the top card of their library at any time and may
//	 play cards from the top of their library.
//	 The top card of each player's library is a Food artifact. (It's an
//	 artifact with "{2}, {T}, Sacrifice this artifact: You gain 3 life."
//	 Activate this ability from the top of the library.)
//	 Chaos: You may sacrifice a Food. If you do, draw a card, gain three life
//	 and each opponent loses 3 life."
//
// A plane (ADR 0216 §6): its abilities function from the command zone while
// it is face up (CR 901.7) and reach every player (CR 901.13).
//
//   - "Players may look at the top card of their library at any time" is
//     game.LibraryTopOwnerEachPlayer (CR 401.5): each library's top card is
//     visible to its own owner. "And may play cards from the top of their
//     library" is a standing permission for each player over their own
//     library's top card (CastPermission.EachPlayer, TopOfLibraryOnly), play
//     rather than cast, so a land is played from there too.
//   - "The top card of each player's library is a Food artifact" is, as owner
//     answer Q34 (2026-12-10, docs/rulings/un-readings.md) reads it, a
//     layer-4 effect on that card while it is in the library: it becomes a
//     Food artifact (CR 205.1a: no "in addition", so its card types and
//     their subtypes are replaced; an instant or sorcery keeps that type), a
//     static over the library (game/zone_layers.go) that follows the top
//     card (DependsOnLibraryTop). It also has the Food ability, a library
//     zone grant to that same card (game/zone_grants.go). The ability is
//     activated by the card's owner (CR 108.4) from the top of the library,
//     as Q34 reads it: pay {2}, ignore {T} (only a permanent can be tapped,
//     CR 701.26a), and "sacrifice" puts that top card into its owner's
//     graveyard as the cost (game.AbilityCost.GraveyardSelf; only a
//     permanent can be sacrificed, CR 701.21a), so it is usable once per top
//     card; then you gain 3 life. Q34's window is any time you could
//     activate a mana ability, which in this engine is any time the game is
//     active (ActivatedAbility.AnyTime).
//   - "Chaos:" is the chaos ability (CR 311.7), the planar controller's: a
//     Food is a permanent (CR 701.21a), so the top card of a library is not
//     one to sacrifice. "If you do" follows only from a sacrifice.
//
// No simplification.
func init() {
	isTop := func(target *game.Card, g *game.Game, _ *game.Card) bool {
		return StroopwafelCafeIsLibraryTop(g, target)
	}
	effects.Register(effects.Spec{
		OracleID:          StroopwafelCafeOracleID,
		Name:              "Stroopwafel Cafe",
		Completeness:      effects.CompletenessFull,
		LibraryTopVisible: game.LibraryTopOwnerEachPlayer,
		CastPermissions: []game.CastPermission{{
			Zone:             game.ZoneLibrary,
			TopOfLibraryOnly: true,
			EachPlayer:       true,
			Label:            "Stroopwafel Cafe — play cards from the top of your library",
		}},
		Grants: []effects.AbilityGrant{{
			Key:  stroopwafelCafeFoodGrant,
			Zone: game.ZoneLibrary,
			Activated: []effects.ActivatedAbility{{
				Label:   "{2}, {T}, Sacrifice this artifact: You gain 3 life. (Activate this ability from the top of the library.)",
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Cost:    effects.Plus(effects.ManaCost("{2}"), effects.PutThisCardIntoItsOwnersGraveyard()),
				Zones:   []game.ZoneKind{game.ZoneLibrary},
				AnyTime: true,
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.GainLife{Player: item.Controller, Amount: 3}.Apply(effects.NewContext(g, item))
				},
			}},
			Text: "{2}, {T}, Sacrifice this artifact: You gain 3 life. Activate this ability from the top of the library.",
		}},
		Static: []game.StaticAbility{
			{
				Label:               "The top card of each player's library is a Food artifact.",
				Layer:               game.Layer4Type,
				AffectsZones:        []game.ZoneKind{game.ZoneLibrary},
				DependsOnLibraryTop: true,
				AppliesTo:           isTop,
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
					c.SetTypes([]string{"Artifact"}, []string{"Food"})
				},
			},
			stroopwafelCafeGrantStatic(isTop),
		},
		Triggered: []game.TriggeredAbility{
			effects.WheneverChaosEnsues("Stroopwafel Cafe — you may sacrifice a Food; if you do, draw a card, gain 3 life and each opponent loses 3 life",
				func(g *game.Game, item *game.StackItem) error {
					return effects.MaySacrificeOne(g, item, "Stroopwafel Cafe — sacrifice a Food to draw a card, gain 3 life and have each opponent lose 3 life?",
						effects.HasSubtype("Food"), false, stroopwafelCafeSacrificed)
				}),
		},
	})
}

// StroopwafelCafeOracleID is the plane's oracle_id.
const StroopwafelCafeOracleID = "152e7c62-e18b-40a8-b224-9e45732e029b"

// stroopwafelCafeFoodGrant is the on-disk key of the top card's Food
// ability. Never renamed, never reused.
const stroopwafelCafeFoodGrant = "stroopwafel-cafe/food-from-library"

// stroopwafelCafeGrantStatic is the layer-6 zone grant of the Food ability
// to the top card of each library, re-derived whenever a top card changes.
func stroopwafelCafeGrantStatic(isTop func(*game.Card, *game.Game, *game.Card) bool) game.StaticAbility {
	s := effects.Labelled(effects.GrantAbilitiesInZone(game.ZoneLibrary, isTop, stroopwafelCafeFoodGrant),
		"It's an artifact with \"{2}, {T}, Sacrifice this artifact: You gain 3 life.\" Activate this ability from the top of the library.")
	s.DependsOnLibraryTop = true
	return s
}

// StroopwafelCafeIsLibraryTop reports whether `c` is the top card of its
// owner's library.
func StroopwafelCafeIsLibraryTop(g *game.Game, c *game.Card) bool {
	if c == nil || c.Owner == uuid.Nil {
		return false
	}
	top, ok := effects.OldB483TopCardOfYourLibrary(g, c.Owner)
	return ok && top.InstanceID == c.InstanceID
}

// stroopwafelCafeSacrificed is the chaos ability's "If you do, draw a card,
// gain three life and each opponent loses 3 life": keyed.
var stroopwafelCafeSacrificed = effects.RegisterSacrificedOne("prompt-run/stroopwafel-cafe-sacrifice", func(ctx *effects.Context, _ uuid.UUID) error {
	if err := (effects.DrawCards{N: 1}).Apply(ctx); err != nil {
		return err
	}
	if err := (effects.GainLife{Player: ctx.Controller(), Amount: 3}).Apply(ctx); err != nil {
		return err
	}
	return effects.EachOpponentLosesLife{N: 3}.Apply(ctx)
})

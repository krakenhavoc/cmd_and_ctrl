package cardsu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Under-Construction Skyscraper — Land, leveler (Mystery Booster 2
// playtest card, S82 #5465):
//
//	Level up {1} ({1}: Put a level counter on this. Level up only as a
//	sorcery.)
//	{T}: Add {C}.
//	LEVEL 1-7
//	{T}: Add {W}, {B}, {G}, or {C}.
//	LEVEL 8+
//	{T}: Add {W}, {B}, {G}, or {C}. Scry 1.
//
// A leveler that is not a creature: its bands have no power/toughness box
// (LevelBand.NoPowerToughness), so an animated Skyscraper keeps the size
// its animating effect gives it. Each band grants the land its own mana
// ability, as Kazandu Tuskcaller's bands grant theirs. The printed
// "{T}: Add {C}." stays at every level (CR 711.2a: a leveler's abilities
// above the first band are always there).
//
// "Scry 1" is a rider on the level 8+ mana ability: it is still a mana
// ability (CR 605.1a), so the scry happens as the mana is added, with no
// stack object, and the scry prompt is queued then. A source with a
// hand-written rider is never auto-tapped, so the player taps it.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b8d7a2fb-ffc7-4f1f-8121-a7cc6b5e8fcb",
		Name:         "Under-Construction Skyscraper",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Scry: 1},
		Activated:    []effects.ActivatedAbility{effects.LevelUpKeyword("{1}")},
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{C}",
			Label:    "{T}: Add {C}",
		}},
		Grants: []effects.AbilityGrant{
			effects.TapForManaGrant(skyscraperLow, "{W|B|G|C}", "Add {W}, {B}, {G}, or {C}", "{T}: Add {W}, {B}, {G}, or {C}."),
			{
				Key: skyscraperHigh,
				Mana: []effects.ManaAbility{{
					Cost:     effects.ManaAbilityCost{Tap: true},
					Produced: "{W|B|G|C}",
					Label:    "Add {W}, {B}, {G}, or {C}. Scry 1",
					Rider:    scryOneRider,
				}},
				Text: "{T}: Add {W}, {B}, {G}, or {C}. Scry 1.",
			},
		},
		Static: effects.LevelBands(
			effects.LevelBand{From: 1, To: 7, NoPowerToughness: true, Statics: []game.StaticAbility{
				effects.Labelled(effects.GrantAbilities(effects.SelfOnly, skyscraperLow), `This land has "{T}: Add {W}, {B}, {G}, or {C}."`),
			}},
			effects.LevelBand{From: 8, NoPowerToughness: true, Statics: []game.StaticAbility{
				effects.Labelled(effects.GrantAbilities(effects.SelfOnly, skyscraperHigh), `This land has "{T}: Add {W}, {B}, {G}, or {C}. Scry 1."`),
			}},
		),
	})
}

const (
	skyscraperLow  = "under-construction-skyscraper/level-1"
	skyscraperHigh = "under-construction-skyscraper/level-8"
)

// scryOneRider is "Scry 1" after a mana ability's "Add …" clause: the
// controller scries 1 as the mana is added (CR 605.3b, CR 701.22).
func scryOneRider(g *game.Game, controller, source uuid.UUID) error {
	g.ScryForEffect(controller, source, 1)
	return nil
}

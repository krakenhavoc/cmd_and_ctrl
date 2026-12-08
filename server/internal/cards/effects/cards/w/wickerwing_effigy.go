package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wickerwing Effigy — Artifact Creature — Scarecrow {3}, 1/4 (Alchemy:
// Innistrad, S82 GAP8 g056, S8-32, #6479):
//
//	"Defender
//	 You may look at the top card of your library any time.
//	 You may cast creature spells from the top of your library.
//	 Whenever you cast a creature spell from your library, it becomes a
//	 black Bird in addition to its other colors and types, has flying,
//	 and has base power and toughness 1/1."
//
// The look and the permission are Vizier of the Menagerie's
// (LibraryTopOwner, a creature-only play-from-top permission, its costs
// paid). The trigger changes the spell with no duration, Haakon's shape
// (game.ModifySpellForEffect): one record pinned to the spell adds black
// (layer 5) and the Bird type (layer 4) on the stack, grants flying
// (layer 6) and sets base 1/1 (layer 7b), and the spell hands it to the
// permanent it becomes (CR 400.7a), so the creature stays a black 1/1
// flying Bird while it is that object. Counters and pumps still apply on
// top of the base 1/1 (CR 613.4c, 613.4d).
//
// No simplification.
func init() {
	const label = "Wickerwing Effigy — it becomes a black Bird with flying and base power and toughness 1/1"
	effects.Register(effects.Spec{
		OracleID:          "3449b0e5-532c-4b4b-9d1b-1b6672f560d7",
		Name:              "Wickerwing Effigy",
		Completeness:      effects.CompletenessFull,
		PrintedKeywords:   []string{"defender"},
		LibraryTopVisible: game.LibraryTopOwner,
		CastPermissions: []game.CastPermission{
			effects.PlayFromTopOfYourLibrary(
				game.PermissionFilter{CreatureOnly: true},
				"Cast a creature spell from the top of your library (Wickerwing Effigy)"),
		},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, wickerwingCreatureSpellFromYourLibrary, label,
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					g.ModifySpellForEffect(ctx.Source(), ctx.Trigger().Event.CardID,
						[]game.Mod{
							game.AddColorsMod(ctx.TextColor("B")),
							game.AddSubtypesMod(ctx.TextSubtypes("Bird")...),
							game.AddKeywordsMod("flying"),
							game.SetBasePowerMod(1),
							game.SetBaseToughnessMod(1),
						},
						game.IndefiniteDuration(), label)
					return nil
				}),
		},
	})
}

// wickerwingCreatureSpellFromYourLibrary is "Whenever you cast a creature
// spell from your library".
func wickerwingCreatureSpellFromYourLibrary(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventCast || ev.Actor != source.Controller {
		return false
	}
	item := g.StackItemForEffect(ev.CardID)
	if item == nil || item.CastFromZone != game.ZoneLibrary {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.IsCreature()
}

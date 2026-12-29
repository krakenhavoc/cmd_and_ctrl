package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The three objectives of Map to Lorthos's Temple, as printed: each is
// noted for the Map (Card.Notes) when it is checked off.
const (
	mapLorthosDivingGear = "Diving Gear"
	mapLorthosMerfolk    = "Merfolk"
	mapLorthosRitual     = "Ritual"
)

// Map to Lorthos's Temple — Enchantment — Quest {U} (Mystery Booster 2
// playtest, #5465):
//
//	"Whenever you complete one of the following objectives, check it off. If
//	 all three are checked off, sacrifice Map to Lorthos's Temple. If you do,
//	 create a Lorthos, the Tidemaker token.
//	 ☐ Diving Gear — An artifact enters the battlefield under your control.
//	 ☐ Merfolk — A Merfolk enters the battlefield under your control.
//	 ☐ Ritual — You cast an instant or sorcery spell."
//
// Each objective is its own trigger. Checking one off notes its name for the
// Map (Card.Notes, shown on the permanent), which persists on this object
// only (CR 400.7: a Map that leaves and returns starts with empty boxes).
// When all three are noted the Map is sacrificed, and the token follows only
// if it really was (SacrificeThisThen). Completing an objective already
// checked off checks nothing new. The token is the card Lorthos, the
// Tidemaker as a token (effects.LorthosToken), with its attack trigger.
//
// No simplification.
func init() {
	const name = "Map to Lorthos's Temple"
	checkOff := func(objective string) effects.Effect {
		return func(g *game.Game, item *game.StackItem) error {
			if !effects.SourceIsStillThisPermanent(g, item) {
				return nil
			}
			g.AddNoteForEffect(item.SourceCardID, objective)
			notes := g.NotesForEffect(item.SourceCardID)
			for _, o := range []string{mapLorthosDivingGear, mapLorthosMerfolk, mapLorthosRitual} {
				if !game.NotedIn(notes, o) {
					return nil
				}
			}
			return mapLorthosSacrifice(g, item)
		}
	}
	effects.Register(effects.Spec{
		OracleID:     "8ef14bd8-f40a-46cb-adc3-137951ad4e25",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventETB, effects.ArtifactEnteredUnderYourControl,
				name+" — Diving Gear: an artifact entered under your control; check it off", checkOff(mapLorthosDivingGear)),
			// #9829: the filter as data, for the trigger-order check.
			effects.WithEntrySubtypes(effects.On(game.EventETB,
				func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
					c, ok := effects.EnteredUnderYourControl(ev, source, g, false)
					return ok && c.HasSubtype(source.TextSubtype("Merfolk"))
				},
				name+" — Merfolk: a Merfolk entered under your control; check it off", checkOff(mapLorthosMerfolk)), true, "Merfolk"),
			effects.On(game.EventCast,
				func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
					return effects.InstantOrSorceryCastByYou(ev, source, g)
				},
				name+" — Ritual: you cast an instant or sorcery spell; check it off", checkOff(mapLorthosRitual)),
		},
	})
}

// mapLorthosSacrifice is "sacrifice Map to Lorthos's Temple. If you do,
// create a Lorthos, the Tidemaker token". An on-disk key.
var mapLorthosSacrifice = effects.SacrificeThisThen("then/map-to-lorthoss-temple-lorthos", func(ctx *effects.Context) error {
	return effects.CreateToken{Template: effects.LorthosToken(), N: 1}.Apply(ctx)
})

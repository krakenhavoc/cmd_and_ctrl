package cardsh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Happy Yargle Day! — Plane — Secret Lair (Secret Lair playtest planes,
// GAP8 batch g009, #6479; Q1 a):
//
//	"At the beginning of each player's end step, if that player doesn't
//	 control a creature named Yargle, Glutton of Urborg, that player puts a
//	 bargle counter on a creature they control. It becomes a copy of Yargle,
//	 Glutton of Urborg, except it isn't legendary.
//	 Whenever chaos ensues, choose Swords to Plowshares, Opt, Fatal Push,
//	 Anger of the Gods, or Explore at random. Copy the chosen card. You may
//	 cast the copy without paying its mana cost."
//
// The planar controller is the active player (CR 901.6), so the end-step
// trigger is controlled by "that player", who chooses the creature as it
// resolves. The "if" is an intervening if (CR 603.4), checked as the step
// begins and again on resolution. The creature takes a bargle counter and
// then becomes a copy of Yargle's catalog template with no stated duration
// (CR 611.2a, 707.2, seam S8-03), legendary struck from the copied values
// (CR 707.9b). The chaos ability draws one of the five catalog cards on the
// keyed pick stream, copies it outside the game (CR 707.13) and offers the
// planar controller a free cast while it resolves (CR 707.12). No
// simplification.
const happyYargleDayYargle = "ed66cd31-958f-4b28-82a3-e04acc819afc" // Yargle, Glutton of Urborg

func init() {
	noYargle := func(g *game.Game, player uuid.UUID) bool {
		return len(effects.PermanentsControlledByMatching(g, player, func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
			return c.IsCreature() && game.CardNameMatches(c, "Yargle, Glutton of Urborg")
		})) == 0
	}
	effects.Register(effects.Spec{
		OracleID:     "c62f3f46-530d-4002-be8c-d78008dce98a",
		Name:         "Happy Yargle Day!",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.InterveningIf(effects.CondBoard{Name: "that player doesn't control a creature named Yargle, Glutton of Urborg", Test: func(ctx *effects.Context) bool {
				return noYargle(ctx.Game, ctx.Controller())
			}}, effects.On(game.EventBeginEndStep, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return ev.Actor == source.Controller && noYargle(g, ev.Actor)
			}, "Happy Yargle Day! — that player puts a bargle counter on a creature they control; it becomes a copy of Yargle, Glutton of Urborg, except it isn't legendary",
				effects.Do(effects.ChoosePermanents{
					Question:   "Happy Yargle Day! — choose a creature you control to put a bargle counter on; it becomes a copy of Yargle, Glutton of Urborg",
					Candidates: happyYargleDayCreatures,
					Keyed:      happyYargleDayChosen,
				}))),
			effects.WheneverChaosEnsues("Happy Yargle Day! — choose one of five cards at random; you may cast a copy of it without paying its mana cost",
				func(g *game.Game, item *game.StackItem) error {
					return effects.CopyRandomOneOfAndMayCastFree(effects.NewContext(g, item), []string{
						"b1544f21-7e98-461b-aed5-e748b0168c52", // Swords to Plowshares
						"713332c1-5bd8-400f-bfff-c1ca0697a043", // Opt
						"16437a83-be52-44cd-a768-a767c9347eb2", // Fatal Push
						"3a7fe095-8278-4b1d-bec4-19b35bdcdd1b", // Anger of the Gods
						"b8f566ea-8283-4afa-9ac8-737e26419283", // Explore
					})
				}),
		},
	})
}

// happyYargleDayCreatures offers one creature the chooser controls; none
// skips the choice.
func happyYargleDayCreatures(g *game.Game, of uuid.UUID) ([]uuid.UUID, int, int) {
	ids := effects.PermanentsControlledByMatching(g, of, effects.Creature())
	if len(ids) == 0 {
		return nil, 0, 0
	}
	return ids, 1, 1
}

// happyYargleDayChosen puts the bargle counter on the chosen creature and
// makes it a copy of Yargle, except it isn't legendary. An on-disk key:
// never renamed, never reused.
var happyYargleDayChosen = effects.RegisterPermanentsPick("prompt-run/happy-yargle-day-bargle", effects.PermanentsDef{
	Then: func(ctx *effects.Context, picked game.PromptedPicks) error {
		for _, id := range picked.Cards() {
			if !effects.OnBattlefield(ctx.Game, id) {
				continue
			}
			if err := (effects.AddCounter{Target: id, Kind: "bargle", N: 1}).Apply(ctx); err != nil {
				return err
			}
			v, ok := effects.CatalogCopyValues(happyYargleDayYargle)
			if !ok {
				continue
			}
			if err := (effects.BecomeCopy{
				Targets:  []uuid.UUID{id},
				Values:   &v,
				Duration: effects.CopyIndefinite,
				Except:   func(v *game.PrintedValues) { v.RemoveSupertype("Legendary") },
				Label:    "Happy Yargle Day! — a copy of Yargle, Glutton of Urborg, except it isn't legendary",
			}).Apply(ctx); err != nil {
				return err
			}
		}
		return nil
	},
})

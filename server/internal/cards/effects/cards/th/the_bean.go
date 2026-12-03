package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Bean — Plane — Chicago (Unknown Event, S82 #6479):
//
//	"When you planeswalk here, each player chooses a creature they control
//	 and creates a token that's a copy of it, except it's a Reflection in
//	 addition to its other types.
//	 All Reflections have shadow. (They can block or be blocked only by
//	 creatures with shadow.)
//	 Whenever chaos ensues, create a token that's a copy of a creature you
//	 control, except it's a Reflection in addition to its other types."
//
// A plane (ADR 0216 §6). The choices are one keyed run (ADR 0175): every
// player with a creature is asked at once and, once all have answered, each
// creates their token (a copy of the creature they chose, CR 707.2, with the
// Reflection type added as the exception, CR 707.9). A player with no creature
// is not asked and makes nothing. The chaos half is the same run with the
// planar controller alone. "All Reflections have shadow" is a layer-6 keyword
// grant to every creature of the type, whoever controls it (a tribal grant
// with no "you control").
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b977ff66-6c52-4f33-8f25-e310d835be8b",
		Name:         "The Bean",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.TribalKeywordGrant(effects.TribeFilter{Tribes: []string{"Reflection"}}, "shadow"),
		},
		Triggered: []game.TriggeredAbility{
			effects.WhenYouPlaneswalkToThis("The Bean — each player chooses a creature they control and creates a token that's a copy of it, except it's a Reflection in addition to its other types",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					var players []uuid.UUID
					for i := range g.Seats {
						// Turn order, starting with the planar controller.
						at := (g.Turn.ActiveSeat + i) % len(g.Seats)
						if p := g.Seats[at]; p != nil && !p.Eliminated {
							players = append(players, p.ID)
						}
					}
					return theBeanAsk(ctx, players)
				}),
			effects.WheneverChaosEnsues("The Bean — create a token that's a copy of a creature you control, except it's a Reflection in addition to its other types",
				func(g *game.Game, item *game.StackItem) error {
					return theBeanAsk(effects.NewContext(g, item), []uuid.UUID{item.Controller})
				}),
		},
	})
}

// theBeanAsk asks each of `players` that controls a creature to choose one,
// all at once, and hands the picks to theBeanCopies.
func theBeanAsk(ctx *effects.Context, players []uuid.UUID) error {
	g := ctx.Game
	var prompts []game.ChooseCardsPrompt
	var asked []uuid.UUID
	for _, p := range players {
		var ids []uuid.UUID
		for _, c := range g.BattlefieldCardsForEffect() {
			if c.Controller == p && c.IsCreature() {
				ids = append(ids, c.InstanceID)
			}
		}
		if len(ids) == 0 {
			continue
		}
		prompts = append(prompts, game.ChooseCardsPrompt{
			Chooser:    p,
			FromPlayer: p,
			Source:     ctx.Source(),
			Question:   "The Bean — choose a creature you control to copy (the token is a Reflection in addition to its other types)",
			Cards:      ids,
			Min:        1,
			Max:        1,
			Zone:       game.ZoneBattlefield,
		})
		asked = append(asked, p)
	}
	if len(prompts) == 0 {
		return nil
	}
	_, err := g.ChooseCardsRunThenKeyedForEffect(prompts, theBeanCopies, ctx.Source(), ctx.RunData(asked))
	return err
}

// theBeanCopies creates each asked player's Reflection copy of the creature
// they chose. An on-disk key: never renamed, never reused.
var theBeanCopies = effects.RunThen("prompt-run/f013-the-bean-copies", func(ctx *effects.Context, r game.RunDone) error {
	picks := r.Picks()
	for _, p := range r.Carry {
		for _, id := range picks.By(p) {
			if err := (effects.CreateTokenCopy{
				Controller: p,
				Copy:       id,
				N:          1,
				Except: func(t *game.Card) {
					t.TypeLine = effects.WithSubtypeInAddition(t.TypeLine, "Reflection")
				},
			}).Apply(ctx.AsGroupMember()); err != nil {
				return err
			}
		}
	}
	return nil
})

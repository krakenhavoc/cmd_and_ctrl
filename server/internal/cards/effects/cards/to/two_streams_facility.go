package cardsto

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Two Streams Facility — Plane — Apalapucia (Doctor Who, S82 #5473):
//
//	"Whenever you planeswalk to Two Streams Facility and at the beginning of
//	 the first upkeep of the game, each player chooses green anchor or red
//	 waterfall.
//	 Each player who last chose green anchor may play an additional land
//	 during each of their turns.
//	 Creatures controlled by players who last chose red waterfall get +2/+0
//	 and have haste.
//	 Whenever chaos ensues, each player who last chose green anchor chooses
//	 red waterfall, and vice versa."
//
// A plane (ADR 0216 §6). Each player's last choice is a record on the
// face-up plane (Card.PlanarChoices, game.SetPlanarChoiceForEffect): it
// outlives the choosing and ends with the object, since a plane turned
// face down is a new object (CR 901.7a). The first ability is ONE
// triggered ability with two trigger events (OnAny): the planar
// controller's planeswalk to this plane, and the beginning of the game's
// first upkeep (the starting plane, CR 901.5, is face up then; a later
// upkeep of turn one, from an added beginning phase, is not the first).
// Each player chooses in turn order from the active player (CR 101.4), one
// keyed question each, so a table waiting on it is a restore point. The
// statics read the record: an extra land drop for each anchor player
// (ConditionalLandPlays.PlanarChoice), and a layer 7c +2/+0 and a layer 6
// haste grant on each creature a waterfall player controls, read live, so
// a creature that changes hands follows its new controller's choice. The
// chaos ability flips every recorded choice; a player who has not chosen
// is left alone.
//
// No simplification.
func init() {
	waterfall := func(target *game.Card, _ *game.Game, source *game.Card) bool {
		return target.IsCreature() && game.PlanarChoiceOf(source, target.Controller) == twoStreamsRedWaterfall
	}
	effects.Register(effects.Spec{
		OracleID:                           "d8aa7f2d-2280-42d4-b082-1b5d45df77c5",
		Name:                               "Two Streams Facility",
		Completeness:                       effects.CompletenessFull,
		AdditionalLandPlays:                1,
		AdditionalLandPlaysForPlanarChoice: twoStreamsGreenAnchor,
		Purpose:                            game.Purpose{ExtraLandDrops: 1},
		Static: []game.StaticAbility{
			{
				Layer:     game.Layer7PT,
				SubLayer:  game.SubLayer7C_Modify,
				AppliesTo: waterfall,
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
					c.Power += 2
				},
			},
			effects.KeywordGrant(waterfall, "haste"),
		},
		Triggered: []game.TriggeredAbility{
			effects.OnAny([]game.EventKind{game.EventPlaneswalkTo, game.EventBeginUpkeep}, twoStreamsPlaneswalkedOrFirstUpkeep,
				"Two Streams Facility — each player chooses green anchor or red waterfall", twoStreamsEachPlayerChooses),
			effects.WheneverChaosEnsues("Two Streams Facility — each player who last chose green anchor chooses red waterfall, and vice versa",
				func(g *game.Game, item *game.StackItem) error {
					for _, p := range effects.SeatsFromActive(g) {
						switch g.PlanarChoiceForEffect(item.SourceCardID, p) {
						case twoStreamsGreenAnchor:
							g.SetPlanarChoiceForEffect(item.SourceCardID, p, twoStreamsRedWaterfall)
						case twoStreamsRedWaterfall:
							g.SetPlanarChoiceForEffect(item.SourceCardID, p, twoStreamsGreenAnchor)
						}
					}
					return nil
				}),
		},
	})
}

// The two choices, as recorded on the plane.
const (
	twoStreamsGreenAnchor  = "green anchor"
	twoStreamsRedWaterfall = "red waterfall"
)

// twoStreamsPlaneswalkedOrFirstUpkeep is the trigger's two events: the
// planar controller planeswalked to this plane (CR 901.11b), or the first
// upkeep of the game began.
func twoStreamsPlaneswalkedOrFirstUpkeep(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	switch ev.Kind {
	case game.EventPlaneswalkTo:
		return ev.CardID == source.InstanceID && ev.Actor == source.Controller
	case game.EventBeginUpkeep:
		if g.Turn.Seq != 1 {
			return false
		}
		for _, e := range g.EventsThisTurn() {
			if e.Seq >= ev.Seq {
				break
			}
			if e.Kind == game.EventBeginUpkeep {
				return false
			}
		}
		return true
	}
	return false
}

// twoStreamsEachPlayerChooses asks the first player, in turn order from the
// active player; each answer asks the next.
func twoStreamsEachPlayerChooses(g *game.Game, item *game.StackItem) error {
	return twoStreamsAsk(effects.NewContext(g, item), effects.SeatsFromActive(g))
}

func twoStreamsAsk(ctx *effects.Context, players []uuid.UUID) error {
	for len(players) > 0 && !twoStreamsStillIn(ctx.Game, players[0]) {
		players = players[1:]
	}
	if len(players) == 0 {
		return nil
	}
	return effects.PickOption{
		Player:   players[0],
		Question: "Two Streams Facility — choose green anchor or red waterfall",
		Options: []game.ChoiceOption{
			{Label: "Green anchor"},
			{Label: "Red waterfall"},
		},
		ThenKey:  twoStreamsChosen,
		Carry:    append([]uuid.UUID(nil), players[1:]...),
		WithItem: true,
	}.Apply(ctx)
}

// twoStreamsStillIn reports whether the player is still in the game.
func twoStreamsStillIn(g *game.Game, id uuid.UUID) bool {
	for _, p := range g.Seats {
		if p != nil && p.ID == id {
			return !p.Eliminated
		}
	}
	return false
}

// twoStreamsChosen records one answer and asks the next player. An on-disk
// key: never renamed, never reused.
var twoStreamsChosen game.OptionPickThen

func init() {
	twoStreamsChosen = effects.OptionPickThen("option-pick/two-streams-facility", func(ctx *effects.Context, r game.OptionPicked) error {
		choice := twoStreamsGreenAnchor
		if r.Index == 1 {
			choice = twoStreamsRedWaterfall
		}
		ctx.Game.SetPlanarChoiceForEffect(ctx.Source(), r.Chooser, choice)
		return twoStreamsAsk(ctx, r.Carry)
	})
}

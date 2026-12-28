package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Command Zone — Plane — MagicCon (Unknown Event, S82 #6479):
//
//	"When you planeswalk here, each player who controls their commander draws
//	 a card. Other players may put their commander from the command zone onto
//	 the battlefield.
//	 If an ability of your commander would trigger during your turn, that
//	 ability triggers an additional time.
//	 Whenever chaos ensues, the number of times each commander has been cast
//	 from the command zone becomes 0. (This resets commander tax.)"
//
// A plane (ADR 0216 §6). "Controls their commander" is a permanent that is a
// commander its controller owns. The players who do not are each asked, all at
// once (a keyed run, ADR 0175, The Bean's shape), which of the commanders they
// own in their command zone to put onto the battlefield, none or any of them
// (a player with a partner may put one, both or neither); they enter under
// their owner's control. The doubler is the CR 603.2d count modifier of
// Panharmonicon's family, read from the face-up plane (CR 901.7: its static
// abilities function from the command zone; game/trigger_doubling.go walks the
// face-up planar cards beside the battlefield), keyed to the planar controller:
// the ability's source is a commander the planar controller owns and it is
// their turn. The chaos ability empties every player's commander-cast tally,
// so the tax a commander's next cast adds is none (CR 903.8). The put's
// prompt declares that the picks go onto the battlefield (#8324).
//
// No simplification.
func init() {
	doubler := effects.DoublesAbilitiesOf(nil, effects.DoublesAbilitiesOfOptions{
		SkipControllerCheck: true,
		SourceMatch: func(g *game.Game, q game.TriggerDoublingQuery) bool {
			planar := q.Doubler.Controller
			if !q.Source.CommanderForEffect() || q.Source.CommanderPlayer() != planar {
				return false
			}
			at := g.Turn.ActiveSeat
			return at >= 0 && at < len(g.Seats) && g.Seats[at] != nil && g.Seats[at].ID == planar
		},
	})
	doubler.Label = "The Command Zone"
	doubler.NotOnlyPermanents = true // an eminence ability, from the command zone
	doubler.RowLabel = "If an ability of your commander would trigger during your turn, that ability triggers an additional time."
	effects.Register(effects.Spec{
		OracleID:        "eaa5979c-86d3-4647-9a45-fd80ba4bf192",
		Name:            "The Command Zone",
		Completeness:    effects.CompletenessFull,
		TriggerDoublers: []game.TriggerDoubler{doubler},
		Triggered: []game.TriggeredAbility{
			effects.WhenYouPlaneswalkToThis("The Command Zone — each player who controls their commander draws a card; other players may put their commander from the command zone onto the battlefield",
				theCommandZoneArrive),
			effects.WheneverChaosEnsues("The Command Zone — the number of times each commander has been cast from the command zone becomes 0",
				func(g *game.Game, _ *game.StackItem) error {
					for _, p := range g.Seats {
						if p != nil {
							clear(p.CommanderCasts)
						}
					}
					return nil
				}),
		},
	})
}

// theCommandZoneControlsTheirCommander reports whether `p` controls a
// permanent that is a commander they own.
func theCommandZoneControlsTheirCommander(g *game.Game, p uuid.UUID) bool {
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.CommanderForEffect() && c.CommanderPlayer() == p && c.Controller == p {
			return true
		}
	}
	return false
}

func theCommandZoneArrive(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	var others []uuid.UUID
	var live []*game.Player
	for i := range g.Seats {
		// Turn order, starting with the planar controller.
		if p := g.Seats[(g.Turn.ActiveSeat+i)%len(g.Seats)]; p != nil && !p.Eliminated {
			live = append(live, p)
		}
	}
	for _, p := range live {
		if theCommandZoneControlsTheirCommander(g, p.ID) {
			if err := g.DrawNForEffect(p.ID, 1); err != nil {
				return err
			}
			continue
		}
		others = append(others, p.ID)
	}
	var prompts []game.ChooseCardsPrompt
	var asked []uuid.UUID
	for _, id := range others {
		cmds := g.OwnCommandersInCommandZoneForEffect(id)
		if len(cmds) == 0 {
			continue
		}
		prompts = append(prompts, game.ChooseCardsPrompt{
			Chooser:    id,
			FromPlayer: id,
			Source:     ctx.Source(),
			Question:   "The Command Zone — you may put your commander from the command zone onto the battlefield",
			Cards:      cmds,
			Min:        0,
			Max:        len(cmds),
			Zone:       game.ZoneCommand,
			LiveZone:   game.ZoneCommand,
			// #8324: the picks are put, not given up.
			Destination: game.ChooseOntoBattlefield,
		})
		asked = append(asked, id)
	}
	if len(prompts) == 0 {
		return nil
	}
	_, err := g.ChooseCardsRunThenKeyedForEffect(prompts, theCommandZonePut, ctx.Source(), ctx.RunData(asked))
	return err
}

// theCommandZonePut puts each chosen commander onto the battlefield under its
// owner's control. An on-disk key: never renamed, never reused.
var theCommandZonePut = effects.RunThen("prompt-run/f013-the-command-zone-put", func(ctx *effects.Context, r game.RunDone) error {
	picks := r.Picks()
	for _, p := range r.Carry {
		for _, id := range picks.By(p) {
			if _, err := ctx.Game.PutFromCommandZoneOntoBattlefieldForEffect(id, game.ZoneEntryOptions{Controller: p}); err != nil {
				return err
			}
		}
	}
	return nil
})

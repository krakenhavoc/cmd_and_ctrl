package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// opponent_takes_control_choice.go — "an opponent may gain control of a
// creature you control of their choice for as long as this creature remains
// on the battlefield" (Infernal Denizen, S82 #5458): three questions in a row,
// each a keyed prompt so a table waiting on any of them is a restore point.
//
//  1. "an opponent": the ability's controller chooses one opponent
//     (ChoosePlayer among Opponents). In a two-player game there is one; in
//     Commander the card does not say who decides, and the effect is the
//     controller's, so the controller chooses as for any choice the effect
//     leaves open.
//  2. "may … of their choice": that opponent picks a creature the
//     ability's controller controls, or none (ChoosePermanents with a
//     minimum of 0). It is a choice, not a target: hexproof and protection
//     don't stop it.
//  3. The control effect lasts "for as long as this creature remains on the
//     battlefield" (DurationWhileSourceRemains). CR 611.2b: if the source has
//     already left, the duration never starts and the effect does nothing, so
//     nobody is asked anything.

// AnOpponentMayTakeACreatureYouControlWhileThisRemains asks the questions above
// for the resolving ability. `question` heads the opponent prompt.
func AnOpponentMayTakeACreatureYouControlWhileThisRemains(ctx *Context, question string) error {
	if _, ok := DurationWhileSourceRemains(ctx, ctx.Source()); !ok {
		return nil
	}
	return ChoosePlayer{
		Among:    Opponents,
		Question: question + " — choose an opponent",
		ThenKey:  opponentTakesControlOpponentChosen,
	}.Apply(ctx)
}

// opponentTakesControlOpponentChosen hands the chosen opponent the pick of a
// creature the ability's controller controls. An on-disk key.
var opponentTakesControlOpponentChosen = ChoosePlayerThen("option-pick/opponent-takes-control-choose-opponent",
	func(ctx *Context, chosen uuid.UUID, _ []uuid.UUID) error {
		if chosen == uuid.Nil {
			return nil
		}
		if _, ok := DurationWhileSourceRemains(ctx, ctx.Source()); !ok {
			return nil
		}
		return ChoosePermanents{
			Player:     chosen,
			Of:         []uuid.UUID{ctx.Controller()},
			Question:   "You may gain control of a creature this player controls",
			Candidates: UpToOneCreatureOf,
			Keyed:      opponentTakesControlPicked,
			Carry:      []uuid.UUID{chosen},
		}.Apply(ctx)
	})

// UpToOneCreatureOf is a ChoosePermanents candidate walk: every creature the
// board's player `of` controls, of which none or one may be picked ("may …
// a creature", Infernal Denizen's opponent; Cmdr2 S34's "you may put two
// +1/+1 counters on a creature you control").
func UpToOneCreatureOf(g *game.Game, of uuid.UUID) ([]uuid.UUID, int, int) {
	var ids []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == of && c.IsCreature() {
			ids = append(ids, c.InstanceID)
		}
	}
	if len(ids) == 0 {
		return nil, 0, 0
	}
	return ids, 0, 1
}

// opponentTakesControlPicked gives the opponent (the run's carry) control of
// the creature they picked, for as long as the source remains on the
// battlefield. An on-disk key.
var opponentTakesControlPicked = RegisterPermanentsPick("prompt-run/opponent-takes-control-picked", PermanentsDef{
	ThenRun: func(ctx *Context, picked game.PromptedPicks, r game.RunDone) error {
		if len(r.Carry) == 0 || r.Carry[0] == uuid.Nil {
			return nil
		}
		d, ok := DurationWhileSourceRemains(ctx, ctx.Source())
		if !ok {
			return nil
		}
		for _, id := range picked.Cards() {
			if !OnBattlefield(ctx.Game, id) {
				continue
			}
			if err := (GainControl{Target: id, Controller: r.Carry[0], Duration: d, Label: "gains control while the source remains on the battlefield"}).Apply(ctx.AsGroupMember()); err != nil {
				return err
			}
		}
		return nil
	},
})

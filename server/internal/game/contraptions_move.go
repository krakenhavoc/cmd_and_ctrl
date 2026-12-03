package game

import (
	"fmt"

	"github.com/google/uuid"
)

// contraptions_move.go — the two Contraption actions that move something
// that already exists: reassembling a Contraption onto another sprocket
// (Cogmentor) and moving the crank counter on demand (Clock of
// DOOOOOOOOOOOOM!). Like the rest of the Contraptions they are outside the
// Comprehensive Rules (CR 701.45a); the cards' own reminder text is the
// rule ("Reassemble target Contraption you control. (Move it onto another
// one of your sprockets.)"). See contraptions.go.

var (
	// reassembleSprocketChosen is the sprocket's answer. An on-disk key.
	reassembleSprocketChosen OptionPickThen
	// crankMoveChosen is the crank's answer for a card's own move of the
	// crank counter. An on-disk key.
	crankMoveChosen = RegisterChooseCardsThen("contraption/crank-move", crankChosenFn)
)

func init() {
	reassembleSprocketChosen = RegisterOptionPickThen("contraption/reassemble-sprocket", reassembleSprocketChosenFn)
}

// ReassembleContraptionForEffect is "reassemble target Contraption you
// control": its controller moves it onto another of their sprockets,
// chosen as a keyed option pick among the sprockets it is not on. A
// Contraption that is gone, is not one, or is not under that player's
// control does nothing (CR 608.2b).
//
// Caller must hold g.mu.
func (g *Game) ReassembleContraptionForEffect(player, source, contraption uuid.UUID) error {
	var on int
	found := false
	for _, c := range g.Battlefield.Cards {
		if c.InstanceID == contraption && c.Controller == player && IsContraption(c) {
			on, found = c.Sprocket, true
			break
		}
	}
	if !found {
		return nil
	}
	var options []ChoiceOption
	var sprockets []int
	for s := 1; s <= ContraptionSprockets; s++ {
		if s == on {
			continue
		}
		options = append(options, ChoiceOption{Label: fmt.Sprintf("Sprocket %d", s)})
		sprockets = append(sprockets, s)
	}
	g.QueueOptionPickForEffect(OptionPickPrompt{
		Chooser:  player,
		Source:   source,
		Question: "Reassemble a Contraption: choose another of your sprockets",
		Options:  options,
		ThenKey:  reassembleSprocketChosen,
		Carry:    []uuid.UUID{contraption},
		Nums:     sprockets,
	})
	return nil
}

func reassembleSprocketChosenFn(g *Game, r OptionPicked) error {
	if r.Index == NoChoiceIndex || r.Index < 0 || r.Index >= len(r.Nums) || len(r.Carry) == 0 {
		return nil
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.InstanceID == r.Carry[0] && c.Controller == r.Chooser && IsContraption(*c) {
			c.Sprocket = r.Nums[r.Index]
			return nil
		}
	}
	return nil
}

// CrankNextSprocketForEffect is "move the CRANK! counter to your
// Contraption deck's next sprocket and crank any number of that
// sprocket's Contraptions" (Clock of DOOOOOOOOOOOOM!): the same move and
// the same optional crank as the turn-based action of the precombat main
// phase, at the player's own say-so. Source is the card doing it.
//
// Caller must hold g.mu.
func (g *Game) CrankNextSprocketForEffect(player, source uuid.UUID) error {
	p := g.playerByIDLocked(player)
	if p == nil || p.Eliminated {
		return nil
	}
	g.crankNextSprocketLocked(p, source, crankMoveChosen)
	return nil
}

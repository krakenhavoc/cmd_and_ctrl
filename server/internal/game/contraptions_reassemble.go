package game

import (
	"fmt"

	"github.com/google/uuid"
)

// contraptions_reassemble.go — "reassemble" (Unstable, S82 GAP7 f150,
// #6479, seam S7-08): "<Player> reassembles target Contraption. (Gain
// control of it and move it onto one of your sprockets.)"
//
// Contraptions are outside the Comprehensive Rules (see contraptions.go),
// so the Unstable release notes are the rule: a reassembled Contraption is
// not assembled (no card leaves a Contraption deck, so "whenever a
// Contraption is assembled" does not see it), and its new controller
// chooses the sprocket.

// ReassembleContraptionForEffect begins `player` reassembling the
// Contraption `target`: the player chooses one of their sprockets and then
// gains control of it, indefinitely, with the Contraption on that sprocket.
// A target that is not a Contraption on the battlefield is not reassembled;
// that is not an error. The sprocket is a keyed option pick, so a table
// waiting on it is a restore point.
//
// Caller must hold g.mu.
func (g *Game) ReassembleContraptionForEffect(player, source, target uuid.UUID) error {
	p := g.playerByIDLocked(player)
	if p == nil || p.Eliminated {
		return nil
	}
	c, ok := g.battlefieldCardLocked(target)
	if !ok || !IsContraption(*c) {
		return nil
	}
	options := make([]ChoiceOption, ContraptionSprockets)
	for i := range options {
		options[i] = ChoiceOption{Label: fmt.Sprintf("Sprocket %d", i+1)}
	}
	g.QueueOptionPickForEffect(OptionPickPrompt{
		Chooser:  player,
		Source:   source,
		Question: "Reassemble " + c.Name + ": choose one of your sprockets",
		Options:  options,
		ThenKey:  reassembleSprocketChosen,
		Carry:    []uuid.UUID{target},
	})
	return nil
}

// reassembleSprocketChosen is the sprocket's answer: control moves, then
// the Contraption sits on the sprocket. An on-disk key.
var reassembleSprocketChosen = RegisterOptionPickThen("contraption/reassemble-sprocket", func(g *Game, r OptionPicked) error {
	if r.Index == NoChoiceIndex || r.Index < 0 || r.Index >= ContraptionSprockets || len(r.Carry) == 0 {
		return nil
	}
	c, ok := g.battlefieldCardLocked(r.Carry[0])
	if !ok || !IsContraption(*c) {
		return nil
	}
	if !g.GainControlForEffect(r.Source, c.InstanceID, r.Chooser, IndefiniteDuration(), "Reassemble") {
		return nil
	}
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].InstanceID == c.InstanceID {
			g.Battlefield.Cards[i].Sprocket = r.Index + 1
			break
		}
	}
	return nil
})

package game

import (
	"fmt"

	"github.com/google/uuid"
)

// contraptions_reassemble.go — "reassemble" (Unstable, S82 GAP7 f145 and
// f150, #6479, seam S7-08). Two printed forms share it:
//
//   - "Reassemble target Contraption you control. (Move it onto another one
//     of your sprockets.)" (Cogmentor);
//   - "<Player> reassembles target Contraption. (Gain control of it and move
//     it onto one of your sprockets.)" (Suspicious Nanny).
//
// Contraptions are outside the Comprehensive Rules (see contraptions.go),
// so the Unstable release notes and the cards' reminder text are the rule:
// a reassembled Contraption is not assembled (no card leaves a Contraption
// deck, so "whenever a Contraption is assembled" does not see it), and its
// new controller chooses the sprocket.

// ReassembleContraptionForEffect begins `player` reassembling the
// Contraption `target`. A Contraption the player already controls moves
// onto another of their sprockets (the ones it is not on); one another
// player controls comes under the player's control, indefinitely, and sits
// on whichever of their sprockets they choose. A target that is gone or is
// not a Contraption on the battlefield is not reassembled; that is not an
// error (CR 608.2b). The sprocket is a keyed option pick, so a table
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
	own := c.Controller == player
	var options []ChoiceOption
	var sprockets []int
	for s := 1; s <= ContraptionSprockets; s++ {
		if own && s == c.Sprocket {
			continue
		}
		options = append(options, ChoiceOption{Label: fmt.Sprintf("Sprocket %d", s)})
		sprockets = append(sprockets, s)
	}
	question := "Reassemble " + c.Name + ": choose one of your sprockets"
	if own {
		question = "Reassemble " + c.Name + ": choose another of your sprockets"
	}
	g.QueueOptionPickForEffect(OptionPickPrompt{
		Chooser:  player,
		Source:   source,
		Question: question,
		Options:  options,
		ThenKey:  reassembleSprocketChosen,
		Carry:    []uuid.UUID{target},
		Nums:     sprockets,
	})
	return nil
}

// reassembleSprocketChosen is the sprocket's answer: control moves if it
// must, then the Contraption sits on the sprocket. An on-disk key.
var reassembleSprocketChosen = RegisterOptionPickThen("contraption/reassemble-sprocket", func(g *Game, r OptionPicked) error {
	if r.Index == NoChoiceIndex || r.Index < 0 || r.Index >= len(r.Nums) || len(r.Carry) == 0 {
		return nil
	}
	c, ok := g.battlefieldCardLocked(r.Carry[0])
	if !ok || !IsContraption(*c) {
		return nil
	}
	if c.Controller != r.Chooser && !g.GainControlForEffect(r.Source, c.InstanceID, r.Chooser, IndefiniteDuration(), "Reassemble") {
		return nil
	}
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].InstanceID == c.InstanceID {
			g.Battlefield.Cards[i].Sprocket = r.Nums[r.Index]
			break
		}
	}
	return nil
})

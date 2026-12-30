package effects

import (
	"fmt"
	"strconv"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// fabricate_keyword.go — the fabricate keyword (CR 702.123) as a
// constructor a card file spells in one line:
//
//	Triggered: []game.TriggeredAbility{Fabricate("Marionette Apprentice", 1)},
//
// "Fabricate N" is "when this permanent enters, you may put N +1/+1
// counters on it. If you don't, create N 1/1 colorless Servo artifact
// creature tokens." The choice is made as the trigger resolves, and
// CR 702.123a adds the clause this shape depends on: a permanent that
// has left the battlefield by then can't take the counters, so the
// tokens are made without asking.

// Fabricate is the keyword's trigger.
func Fabricate(cardName string, n int) game.TriggeredAbility {
	label := fmt.Sprintf("%s — fabricate %d", cardName, n)
	return WhenThisEnters(label, Do(FabricateStep{N: n, Question: label}))
}

// FabricateStep is fabricate N's resolution as a Do step: the choice
// counters-or-Servos, or the Servos without asking when its source has
// left the battlefield. It declares FootprintFabricate (#10049), so the
// trigger-order check can compare it: both answers, and the decision.
// YesLabel and NoLabel are a card's own words for the answers; empty, they
// are the keyword's.
type FabricateStep struct {
	N                 int
	Question          string
	YesLabel, NoLabel string
}

// Apply asks counters-or-Servos, or makes the Servos when there is
// nothing to put counters on.
func (s FabricateStep) Apply(ctx *Context) error {
	if !OnBattlefield(ctx.Game, ctx.Item.SourceCardID) {
		return fabricateServos(ctx, s.N)
	}
	yes, no := s.YesLabel, s.NoLabel
	if yes == "" {
		yes = fmt.Sprintf("Put %d +1/+1 counter(s) on it", s.N)
	}
	if no == "" {
		no = fmt.Sprintf("Create %d 1/1 colorless Servo artifact creature token(s)", s.N)
	}
	return MayChoice{
		Question: s.Question,
		YesLabel: yes,
		NoLabel:  no,
		Then:     MayFabricate,
		Word:     strconv.Itoa(s.N),
		// #10185: the prompt says what each answer makes, so a policy
		// can keep the Servos for a pending payoff that eats them.
		Counters:      s.N,
		DeclineTokens: s.N,
	}.Apply(ctx)
}

// Footprint is FootprintFabricate: N +1/+1 counters on the source, or the
// N Servos (game/fabricate_footprint_10049.go).
func (s FabricateStep) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintFabricate, N: s.N, Options: []game.FootprintStep{
		game.FootprintTokenStep(game.FootprintCreateToken, s.N, servoToken()),
	}}, s.N > 0
}

// fabricateServos is the "if you don't" half.
func fabricateServos(ctx *Context, n int) error {
	return CreateToken{Template: servoToken(), N: n}.Apply(ctx)
}

// servoToken is fabricate's 1/1 colorless Servo artifact creature token.
func servoToken() game.Card { return TokenCard("1/1 colorless Servo artifact") }

// mayFabricate is fabricate N's choice: "yes" puts N +1/+1 counters on the
// source, "no" creates N Servos (Word is N). Angel of Invention and every
// Fabricate card. Keyed (#4291).
var MayFabricate = MayYesNo("confirm/fabricate", func(ctx *Context, r game.ConfirmAnswer) error {
	return AddCounter{Target: ctx.Item.SourceCardID, Kind: game.CounterPlusOne, N: WordInt(r)}.Apply(ctx)
}, func(ctx *Context, r game.ConfirmAnswer) error { return fabricateServos(ctx, WordInt(r)) })

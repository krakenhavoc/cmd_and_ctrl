package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// delayed_lose_control_of_that.go — "When you lose control of <that object>,
// <do something to it>", the delayed triggered ability a control-changing
// effect creates for the object it took (Magus of the Unseen: "Untap target
// artifact an opponent controls and gain control of it until end of turn. …
// When you lose control of the artifact, tap it.", S82 #5458).
//
// WhenYouLoseControlOfThis (triggers_common.go) is the printed triggered
// ability of the source itself; this is the delayed one about another object,
// created by the resolution (CR 603.7a). "You" is the controller of the
// ability that made it (CR 603.7e). It has no stated duration, so it lasts
// until it triggers, once (CR 603.7b): an IndefiniteDuration, not the turn.
// The until-end-of-turn theft usually ends it in that turn's cleanup step,
// but a second effect that keeps the object under your control keeps the
// trigger waiting.
//
// Leaving the battlefield is losing control too, so the trigger fires then as
// well and its body does nothing to the new object (CR 400.7, 603.7c); that
// also keeps the record from waiting forever on an object that is gone.

// WhenYouLoseControlOfThatTapIt schedules "When you lose control of <id>, tap
// it" for the resolving ability's controller.
func WhenYouLoseControlOfThatTapIt(ctx *Context, id uuid.UUID, label string) error {
	d := game.IndefiniteDuration()
	return DelayedOnEvent{
		Label:     label,
		On:        []game.EventKind{game.EventControlChanged, game.EventLTB},
		Condition: LostControlOfTheListedObject,
		Cards:     []uuid.UUID{id},
		Body:      TapTheListedObjectIfStillThere,
		Duration:  &d,
	}.Apply(ctx)
}

// LostControlOfTheListedObject is "when you lose control of <the object>": the
// first listed card changed controller away from the delayed trigger's
// controller (EventControlChanged's Target is the player who lost it), or
// left the battlefield while they controlled it. An on-disk key.
var LostControlOfTheListedObject = game.DelayedCondition("lose-control-of-that/lost-control",
	func(ev game.Event, dt *game.DelayedTrigger, _ *game.Game, _ game.EffectParams) bool {
		if len(dt.Cards) == 0 || ev.CardID != dt.Cards[0] {
			return false
		}
		switch ev.Kind {
		case game.EventControlChanged:
			return ev.Target == dt.Controller
		case game.EventLTB:
			c, known := ev.LeftUnderControlOf()
			return !known || c == dt.Controller
		}
		return false
	})

// TapTheListedObjectIfStillThere taps the listed permanent if it is still on
// the battlefield as the same object (CR 603.7c). An on-disk key.
var TapTheListedObjectIfStillThere = game.SimpleDelayedBody("lose-control-of-that/tap-it",
	func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		for _, t := range item.Targets {
			if t.Kind != game.TargetCard || !OnBattlefield(g, t.ID) {
				continue
			}
			if err := (TapTarget{Target: t.ID}).Apply(ctx); err != nil {
				return err
			}
		}
		return nil
	})

package effects

import (
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// contraptions.go is the card vocabulary of Contraptions (Unstable; the
// ADR 0207 amendment of 2026-12-02, game/contraptions.go). The engine
// runs assembling (game.AssembleContraptionsForEffect), the turn-based
// crank as each precombat main phase begins, the Contraption deck, the
// sprockets and the scrapheap; a card only has to say what it prints:
//
//	Assemble{N: 1}                     "assemble a Contraption"
//	Assemble{X: true}                  "Assemble X Contraptions."
//	Assemble{X: true, Plus: 1}         "Assemble X plus one Contraptions."
//	Assemble{PerContraption: true}     "assembles a Contraption for each Contraption you control"
//	Assemble{ByThis: true}             "this creature assembles …" (a Rigger's own assemble)
//	WheneverYouCrankThis(name, effect) a Contraption's "Whenever you crank this Contraption, …"
//	Contraption()                      the predicate "Contraption"
//	RegisterAssembleDoubler(oracleID)  Steamflogger Boss's replacement
//
// Contraptions are outside the Comprehensive Rules (CR 701.45a says so);
// game/contraptions.go says which rules it follows.

// Assemble is "<you> assemble N Contraptions": N times, the effect's
// controller chooses one of their sprockets and the top card of their
// Contraption deck enters the battlefield on it. A player with no
// Contraption deck, or an empty one, assembles nothing; that is not an
// error.
//
// The count is N (below one is one), or the spell's X when X is set, or
// the number of Contraptions the controller controls as it resolves when
// PerContraption is set (CR 608.2h).
//
// ByThis says the effect's source is the one assembling ("this creature
// assembles a Contraption"). When that source is a Rigger its controller
// controls, each Steamflogger Boss they control ("If a Rigger you control
// would assemble a Contraption, it assembles two Contraptions instead")
// doubles the count, once per Boss: each Boss's replacement applies once
// to each assemble. The source is read as it is now, or as it last
// existed on the battlefield (CR 608.2h).
type Assemble struct {
	N              int
	X              bool
	PerContraption bool
	ByThis         bool
	// Plus is added to the spell's X when X is set: "Assemble X plus one
	// Contraptions" (Midlife Upgrade). Ignored otherwise.
	Plus int
}

func (a Assemble) Apply(ctx *Context) error {
	n := max(a.N, 1)
	switch {
	case a.X:
		n = ctx.X() + a.Plus
	case a.PerContraption:
		n = CountYouControl(ctx, Contraption())
	}
	if n <= 0 {
		return nil
	}
	if a.ByThis {
		n <<= assembleDoublersFor(ctx)
	}
	return ctx.Game.AssembleContraptionsForEffect(ctx.Controller(), ctx.Source(), n)
}

// assembleDoublerIDs are the oracle IDs of the cards whose replacement
// doubles a Rigger's assemble (Steamflogger Boss). Written by
// RegisterAssembleDoubler during init only.
var assembleDoublerIDs = map[string]bool{}

// RegisterAssembleDoubler records a card printing "If a Rigger you
// control would assemble a Contraption, it assembles two Contraptions
// instead." Call it from the card's init.
func RegisterAssembleDoubler(oracleID string) { assembleDoublerIDs[oracleID] = true }

// assembleDoublersFor is how many times a Rigger's assemble doubles: 0
// unless the effect's source is a Rigger its controller controls (or
// controlled as it last existed), else the number of doublers that
// controller controls now.
func assembleDoublersFor(ctx *Context) int {
	you := ctx.Controller()
	info, ok := ctx.SourcePermanent()
	if !ok || info.Controller != you || !characteristicIsRigger(info.Characteristic) {
		return 0
	}
	n := 0
	for _, c := range ctx.Game.BattlefieldCardsForEffect() {
		if c.Controller == you && assembleDoublerIDs[c.OracleID] && !c.FaceDown {
			n++
		}
	}
	return min(n, 8)
}

// characteristicIsRigger reports the creature type Rigger on an object's
// characteristics, a changeling's every creature type included.
func characteristicIsRigger(ch game.Characteristic) bool {
	if ch.AllCreatureTypes {
		return true
	}
	return slices.ContainsFunc(ch.Subtypes, func(s string) bool { return strings.EqualFold(s, "Rigger") })
}

// thisContraptionCranked is the trigger condition of "whenever you crank
// this Contraption": the engine's crank event naming this object, by its
// controller.
func thisContraptionCranked(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
	return source != nil && ev.Kind == game.EventCrankContraption &&
		ev.CardID == source.InstanceID && ev.Actor == source.Controller
}

// WheneverYouCrankThis is a Contraption's "Whenever you crank this
// Contraption, <effect>". The label is the stack label.
func WheneverYouCrankThis(name string, effect Effect) game.TriggeredAbility {
	return On(game.EventCrankContraption, thisContraptionCranked, name+" — crank", effect)
}

// Contraption is the predicate "Contraption": a permanent with the
// Contraption subtype now.
func Contraption() CardPredicate { return Subtype(game.ContraptionSubtype) }

// FirstCardTargetOf is the first target slot's card, or uuid.Nil.
func FirstCardTargetOf(ctx *Context) uuid.UUID {
	if ref, ok := FirstTargetCard(ctx.Item); ok {
		return ref.ID
	}
	return uuid.Nil
}

// ReassembleTargetContraption is the body of "reassemble target
// Contraption" (Cogmentor: one you control; Suspicious Nanny: one that
// player controls): the resolving item's controller reassembles its first
// target (game.ReassembleContraptionForEffect). A target that is gone does
// nothing.
func ReassembleTargetContraption(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	t, ok := ctx.ClauseTarget(0)
	if !ok {
		return nil
	}
	return g.ReassembleContraptionForEffect(ctx.Controller(), ctx.Source(), t.ID)
}

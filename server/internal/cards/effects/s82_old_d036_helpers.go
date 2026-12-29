package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d036_helpers.go — shared shapes of gap batch d036 (S82 OLD, #5609).
// A file of its own, so concurrent batches never collide.

// OldD036DrawAForEachWizardYouControl is "Draw a card for each Wizard you control"
// (Riptide Director): the Wizards are counted as the ability resolves (CR 608.2h),
// the Director itself included while it is still there.
func OldD036DrawAForEachWizardYouControl(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	n := len(PermanentsControlledByMatching(g, ctx.Controller(), OfCreatureType("Wizard")))
	if n <= 0 {
		return nil
	}
	return DrawCards{Player: ctx.Controller(), N: n}.Apply(ctx)
}

// OldD036BasePowerBecomesTargetsPower is "This creature's base power becomes equal to
// target creature's power. (This effect lasts indefinitely.)" (Riptide Mangler): the
// target's power is read as the ability resolves (CR 608.2h) and the Mangler's base
// power is set to it from now on (layer 7b, CR 613.4b); a target that has left, or a
// Mangler that has, does nothing.
func OldD036BasePowerBecomesTargetsPower(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	id, ok := B16FirstLegalTargetCard(ctx)
	if !ok || !SourceIsStillThisPermanent(g, item) {
		return nil
	}
	target, ok := g.LookupCardForEffect(id)
	if !ok {
		return nil
	}
	return ScopedEffectFor{
		Target:   item.SourceCardID,
		Mods:     []game.Mod{game.SetBasePowerMod(target.CurrentPower())},
		Duration: game.IndefiniteDuration(),
		Label:    "Riptide Mangler — base power becomes equal to " + target.PublicName() + "'s power",
	}.Apply(ctx)
}

// OldD036TurnFaceUpThenSacrificeAtEnd is "Turn target face-down creature you control
// face up. At the beginning of the next end step, sacrifice it." (Skirk Alarmist):
// the turn up is an effect, not the morph special action, so it costs nothing; the
// sacrifice follows whether or not the creature could turn up.
func OldD036TurnFaceUpThenSacrificeAtEnd(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	id, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	if err := (TurnFaceUp{Targets: []uuid.UUID{id}}).Apply(ctx); err != nil {
		return err
	}
	return oldB835SacrificeAtNextEndStep(ctx, id, "Skirk Alarmist")
}

// OldD036AGoblinDied is the When of "Whenever this creature or another Goblin dies"
// (Skirk Drill Sergeant): the source itself, or any other Goblin, whoever controls
// it, as it last existed on the battlefield (CR 603.10a).
func OldD036AGoblinDied(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if selfDiedAsCreature(ev, source, g) {
		return true
	}
	dead, ok := DiedCreature(ev, g)
	return ok && dead.InstanceID != source.InstanceID && LeftAsSubtype(ev, dead, source.TextSubtype("Goblin"))
}

// OldD036DrillSergeantPaid is the paid half of Skirk Drill Sergeant: reveal the top
// card of its controller's library; a Goblin permanent card goes onto the battlefield,
// anything else into their graveyard. An on-disk key: never renamed, never reused.
var OldD036DrillSergeantPaid = PayUnlessBranches("pay-unless/old-d036-skirk-drill-sergeant",
	func(ctx *Context, _ game.PayUnlessAnswer) error {
		goblin := ctx.TextSubtype("Goblin")
		top, err := RevealTopThenPutIfMatch(ctx.Game, ctx.Source(), ctx.Controller(),
			func(c game.Card) bool { return c.HasSubtype(goblin) }, false,
			"Skirk Drill Sergeant — revealed from the top of the library")
		if err != nil || top == uuid.Nil {
			return err
		}
		c, ok := ctx.Game.LookupCardForEffect(top)
		if !ok || IsToken(c) || (IsPermanentCard(c) && c.HasSubtype(goblin)) {
			return nil
		}
		return RestIntoGraveyard(ctx.Game, []uuid.UUID{top})
	}, nil)

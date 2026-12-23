package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d068_helpers.go — GAP5 batch d068 (Darksteel, #5605).

// OldD068SacrificeAnArtifactOrThisAnswer is Vulshok War Boar's tax answered, keyed:
// index 0 asks the controller for an artifact to sacrifice, any other index sacrifices
// the Boar. An on-disk key: never renamed, never reused.
var OldD068SacrificeAnArtifactOrThisAnswer = sacrificeOneOrThisAnswer(
	"option-pick/sacrifice-this-unless-you-sacrifice-an-artifact", "an artifact", Artifact())

// OldD068TearsOfRage is "Attacking creatures you control get +X/+0 until end of turn,
// where X is the number of attacking creatures. Sacrifice those creatures at the
// beginning of the next end step." X counts every attacking creature on the table as
// the spell resolves; the creatures that get the bonus (and are sacrificed) are the
// controller's attackers, the set fixed now (CR 611.2c). Each is sacrificed by its own
// delayed trigger, only if it is still that object under that player's control
// (CR 603.7c, 400.7).
func OldD068TearsOfRage(_ *game.StackItem, ctx *Context) error {
	var mine []uuid.UUID
	attacking := 0
	for _, c := range ctx.Game.BattlefieldCardsForEffect() {
		if !c.IsCreature() || c.AttackingTarget == uuid.Nil {
			continue
		}
		attacking++
		if c.Controller == ctx.Controller() {
			mine = append(mine, c.InstanceID)
		}
	}
	if len(mine) == 0 {
		return nil
	}
	if err := (BoostUntilEOT{
		Match: And(Creature(), YouControl(), IsAttackingCreature()), Power: attacking,
		Label: "Tears of Rage — attacking creatures you control get +X/+0",
	}).Apply(ctx); err != nil {
		return err
	}
	for _, id := range mine {
		c, ok := BattlefieldCardForEffect(ctx.Game, id)
		if !ok {
			continue
		}
		if err := (ScheduleDelayedTrigger{
			At:         game.StepEnd,
			Controller: ctx.Controller(),
			Label:      "Tears of Rage — sacrifice " + c.PublicName(),
			Body:       Cmdr2S12SoulstokeSacrifice,
			Params:     game.EffectParams{Object: game.ObjectRef{ID: id, Epoch: c.ObjectEpoch}},
		}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}

// OldD068Unforge is "Destroy target Equipment. If that Equipment was attached to a
// creature, Unforge deals 2 damage to that creature." The Equipment's host is read
// as the spell resolves, before the destruction unattaches it, and is dealt the
// damage whether or not the Equipment was really destroyed (an indestructible one
// still counts as having been attached).
func OldD068Unforge(item *game.StackItem, ctx *Context) error {
	if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetCard {
		return nil
	}
	gear, ok := ctx.Game.LookupCardForEffect(item.Targets[0].ID)
	if !ok {
		return nil
	}
	host := uuid.Nil
	if gear.AttachedTo.Kind == game.TargetCard {
		if c, found := ctx.Game.LookupCardForEffect(gear.AttachedTo.ID); found && c.IsCreature() {
			host = c.InstanceID
		}
	}
	if err := (DestroyTarget{Target: gear.InstanceID}).Apply(ctx); err != nil {
		return err
	}
	if host == uuid.Nil {
		return nil
	}
	return DealDamage{Source: ctx.Source(), Target: host, Amount: 2}.Apply(ctx)
}

// OldD068Vex is "Counter target spell. That spell's controller may draw a card." The
// spell's controller is read before it leaves the stack, and is asked whether to draw
// whether or not the counter did anything (a spell that can't be countered still lets
// its controller draw).
func OldD068Vex(item *game.StackItem, ctx *Context) error {
	if len(item.Targets) == 0 {
		return nil
	}
	spell := item.Targets[0].ID
	owner := uuid.Nil
	if s := ctx.Game.StackItemForEffect(spell); s != nil {
		owner = s.Controller
	}
	if err := (CounterTarget{StackID: spell}).Apply(ctx); err != nil {
		return err
	}
	if owner == uuid.Nil {
		return nil
	}
	return MayChoice{
		Player:   owner,
		Question: "Vex — draw a card?",
		Draws:    1,
		YesLabel: "Draw",
		NoLabel:  "Decline",
		Then:     OldB814MayDraw,
	}.Apply(ctx)
}

// OldD068ThoughtDissector is Thought Dissector's ability: the target opponent
// reveals cards from the top of their library until an artifact card or X cards are
// revealed, whichever comes first (a token never stops it, CR 108.2). An artifact
// card revealed this way is put onto the battlefield under your control and this
// artifact is sacrificed; the rest of the revealed cards go to that player's
// graveyard. X of zero reveals nothing.
func OldD068ThoughtDissector(g *game.Game, item *game.StackItem, x int) error {
	ctx := NewContext(g, item)
	victim := TargetedPlayerOf(ctx)
	p := ctx.PlayerByID(victim)
	if victim == uuid.Nil || p == nil || p.Library == nil || x < 1 {
		return nil
	}
	run := make([]uuid.UUID, 0, x)
	hit := uuid.Nil
	for i := len(p.Library.Cards) - 1; i >= 0 && len(run) < x; i-- {
		c := p.Library.Cards[i]
		run = append(run, c.InstanceID)
		if !c.IsToken() && c.IsArtifact() {
			hit = c.InstanceID
			break
		}
	}
	if len(run) == 0 {
		return nil
	}
	g.RevealForEffect(game.RevealSpec{Player: victim, Source: ctx.Source(), Reason: "Thought Dissector", Cards: run})
	var rest []uuid.UUID
	for _, id := range run {
		if id != hit {
			rest = append(rest, id)
		}
	}
	if hit != uuid.Nil {
		if _, err := g.PutFromLibraryOntoBattlefieldForEffect(hit, game.LibraryEntryOptions{Controller: ctx.Controller()}); err != nil {
			return err
		}
		if SourceIsStillThisPermanent(g, item) {
			if err := (SacrificePermanent{Target: item.SourceCardID}).Apply(ctx); err != nil {
				return err
			}
		}
	}
	return RestIntoGraveyard(g, rest)
}

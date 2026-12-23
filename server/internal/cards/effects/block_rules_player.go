package effects

import (
	"strconv"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CantBeBlockedThisTurnByPlayer registers "<target creature> can't be
// blocked by creatures that player controls this turn" (The Black Gate,
// #2172, CR 509.1b). It is a cantBeBlockedByPlayer ScopedEffect record
// pinned to Target at resolution (CR 611.2c) and swept at the turn's
// end; the block validator and the enumerator read it through the same
// block-rule walk as the other kinds, so a barred blocker is refused and
// never offered.
type CantBeBlockedThisTurnByPlayer struct {
	// Target pins the rule to one permanent.
	Target uuid.UUID
	// Player is the seat whose creatures may not block it. A zero
	// Player registers nothing (the choice could not be made).
	Player uuid.UUID
	// Label names the effect in logs and the continuation census.
	Label string
}

// Apply registers the record. Caller is inside the resolution frame
// (holds g.mu write).
func (r CantBeBlockedThisTurnByPlayer) Apply(ctx *Context) error {
	if r.Player == uuid.Nil {
		return nil
	}
	name := "that player"
	if p := ctx.Game.PlayerByIDForEffect(r.Player); p != nil && p.Name != "" {
		name = p.Name
	}
	text := "creatures " + name + " controls"
	return ScopedEffectFor{
		Target:   r.Target,
		Mods:     []game.Mod{game.CantBeBlockedByPlayerMod(r.Player, text)},
		Duration: DurationUntilEndOfTurn(ctx),
		Label:    eotLabel(r.Label, "can't be blocked this turn by "+text),
	}.Apply(ctx)
}

// CantBeBlockedThisTurnByPower registers "<target creature> can't be
// blocked by creatures with power N or less this turn" (Rhonas's
// Stalwart, #2600, CR 509.1b). It is a cantBeBlockedByPower
// ScopedEffect record pinned to Target at resolution (CR 611.2c) and
// swept at the turn's end. The blocker's power is read live as blockers
// are declared, so the validator and the enumerator both see a pump or
// shrink made after the effect.
type CantBeBlockedThisTurnByPower struct {
	// Target pins the rule to one permanent.
	Target uuid.UUID
	// AtMost is N: a blocker whose power is N or less is barred.
	AtMost int
	// Label names the effect in logs and the continuation census.
	Label string
}

// Apply registers the record. Caller is inside the resolution frame
// (holds g.mu write).
func (r CantBeBlockedThisTurnByPower) Apply(ctx *Context) error {
	return ScopedEffectFor{
		Target:   r.Target,
		Mods:     []game.Mod{CantBeBlockedByPowerMod(r.AtMost)},
		Duration: DurationUntilEndOfTurn(ctx),
		Label:    eotLabel(r.Label, "can't be blocked this turn by creatures with power "+strconv.Itoa(r.AtMost)+" or less"),
	}.Apply(ctx)
}

// cantBeBlockedByPowerMod is the mod CantBeBlockedThisTurnByPower
// registers, shared with the cards that register it beside another mod
// in one record.
func CantBeBlockedByPowerMod(n int) game.Mod {
	return game.CantBeBlockedByPowerMod(n, "creatures with power "+strconv.Itoa(n)+" or less")
}

// CantBeBlockedThisTurnBySubtypes registers "<target creature> can't be
// blocked by Walls this turn" (Kick in the Door, #4100, CR 509.1b): a
// cantBeBlockedBySubtypes ScopedEffect record pinned to Target at
// resolution (CR 611.2c) and swept at the turn's end. Subtypes is an
// any-of of creature types and Text the barred set as printed
// ("Walls"). The blocker's creature types are read live as blockers are
// declared, so a changeling is a Wall.
type CantBeBlockedThisTurnBySubtypes struct {
	Target   uuid.UUID
	Subtypes []string
	Text     string
	Label    string
}

// Apply registers the record. Caller is inside the resolution frame
// (holds g.mu write).
func (r CantBeBlockedThisTurnBySubtypes) Apply(ctx *Context) error {
	if len(r.Subtypes) == 0 {
		return nil
	}
	return ScopedEffectFor{
		Target:   r.Target,
		Mods:     []game.Mod{game.CantBeBlockedBySubtypesMod(r.Subtypes, r.Text)},
		Duration: DurationUntilEndOfTurn(ctx),
		Label:    eotLabel(r.Label, "can't be blocked by "+r.Text+" this turn"),
	}.Apply(ctx)
}

// CantBlockThisCreatureThisTurn registers "<Blocker> can't block
// <Attacker> this turn" (a Wrinkly Monkey Shenanigans ability sticker,
// #4307, CR 509.1b): a cantBeBlockedByObject ScopedEffect record pinned to
// the attacker at resolution (CR 611.2c), naming the blocker as the object
// it is now (CR 400.7), swept at the turn's end. Nothing happens if either
// has left the battlefield.
type CantBlockThisCreatureThisTurn struct {
	Blocker  uuid.UUID
	Attacker uuid.UUID
	Label    string
}

// Apply registers the record. Caller is inside the resolution frame
// (holds g.mu write).
func (r CantBlockThisCreatureThisTurn) Apply(ctx *Context) error {
	blocker, ok := ctx.Game.LookupCardForEffect(r.Blocker)
	if !ok || !OnBattlefield(ctx.Game, r.Blocker) || !OnBattlefield(ctx.Game, r.Attacker) {
		return nil
	}
	return ScopedEffectFor{
		Target:   r.Attacker,
		Mods:     []game.Mod{game.CantBeBlockedByObjectMod(game.ObjectRef{ID: blocker.InstanceID, Epoch: blocker.ObjectEpoch}, blocker.Name)},
		Duration: DurationUntilEndOfTurn(ctx),
		Label:    eotLabel(r.Label, blocker.PublicName()+" can't block it this turn"),
	}.Apply(ctx)
}

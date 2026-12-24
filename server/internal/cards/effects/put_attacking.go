package effects

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// AttackPick is "what does it attack?" for `card`, asked of the resolving
// effect's controller over `targets` (CR 508.4): one option per defender,
// each naming it. The prompt declares its purpose and shows its chooser the
// card, so a bot prices the attack (#7552). The carry is the card and then
// the targets; a caller that carries more sets Carry itself, and
// AttackPicked reads the answer.
func AttackPick(ctx *Context, question string, card uuid.UUID, targets []uuid.UUID, then game.OptionPickThen) PickOption {
	return PickOption{
		Question: question,
		Options:  ctx.Game.EntryAttackOptionsForEffect(targets),
		Purpose:  game.ControlForAttack,
		Subject:  card,
		ThenKey:  then,
		Carry:    append([]uuid.UUID{card}, targets...),
	}
}

// AttackPicked is the defender an AttackPick's answer names. It reads the
// option itself, because a player who leaves while the question is open takes
// their option with them (#994) and shifts the index. A prompt restored from
// before its options named their defenders is read by index over `targets`,
// as is one nobody answered, which takes the first.
func AttackPicked(r game.OptionPicked, targets []uuid.UUID) uuid.UUID {
	if r.Option != nil {
		if id := game.EntryAttackOptionTarget(*r.Option); id != uuid.Nil {
			return id
		}
	}
	if len(targets) == 0 {
		return uuid.Nil
	}
	if r.Index < 0 || r.Index >= len(targets) {
		return targets[0]
	}
	return targets[r.Index]
}

// AttackTargetIDs is the defenders of refs, in order.
func AttackTargetIDs(refs []game.AttackTargetRef) []uuid.UUID {
	ids := make([]uuid.UUID, len(refs))
	for i, r := range refs {
		ids[i] = r.ID
	}
	return ids
}

// putAttackingYourChoice asks what `card` attacks — any player,
// planeswalker or battle the controller could attack — and puts it onto
// the battlefield under the controller's control tapped and attacking
// that (CR 506.3c, CR 508.4). With one choice there is no question.
//
// `from` is the zone the card must still be in when it moves, and it is
// checked twice: the controller's answer to "what does it attack?" is a
// pause in which the card can leave (CR 400.7 — a card that has changed
// zones is a new object, and the instruction names the old one). The
// helper began life in the Grim Captain's file hard-wired to exile
// (#2709); Interceptor, Shadow's Hound returns itself from the graveyard
// (#3771), and the question and the entry are the same. Raph & Mikey,
// Troublemakers puts the creature card its reveal stopped on from the
// library (#4457).
//
// The card was never declared as an attacker, so its own "whenever this
// attacks" does not trigger and neither does anyone else's "whenever a
// creature attacks".
func PutAttackingYourChoice(ctx *Context, card uuid.UUID, from game.ZoneKind, name string) error {
	return PutAttackingForm{From: from}.Choose(ctx, card, name)
}

// putAttackingWithFinality is putAttackingYourChoice for "... tapped and
// attacking with a finality counter on it" (Grim Reaper, Lethal Legionnaire):
// the card enters with the counter (CR 614.1c), and the engine's CR 122.1h
// replacement does the rest.
func PutAttackingWithFinality(ctx *Context, card uuid.UUID, from game.ZoneKind, name string) error {
	return PutAttackingForm{From: from, finality: true}.Choose(ctx, card, name)
}

// putAttackingForm is one way a card is put onto the battlefield tapped and
// attacking: the zone it must still be in, and whether it enters with a
// finality counter. Each form has its own keyed answer to "what does it
// attack?", because the answer carries the card and the targets as data and
// nothing else.
type PutAttackingForm struct {
	From     game.ZoneKind
	finality bool
}

// enters is the counters the card enters with.
func (f PutAttackingForm) enters() map[string]int {
	if f.finality {
		return map[string]int{game.CounterFinality: 1}
	}
	return nil
}

func (f PutAttackingForm) Choose(ctx *Context, card uuid.UUID, name string) error {
	then, ok := PutAttackingThens[f]
	if !ok {
		return fmt.Errorf("%w: putAttackingYourChoice from %q", game.ErrInvalidParam, f.From)
	}
	me := ctx.Controller()
	refs := ctx.Game.AttackTargetsForEffect(me)
	if len(refs) == 0 {
		return nil
	}
	if len(refs) == 1 {
		return PutAttacking(ctx.Game, me, card, f, refs[0].ID)
	}
	return AttackPick(ctx, name+" — what does it attack?", card, AttackTargetIDs(refs), then).Apply(ctx)
}

// putAttacking is the entry itself: the card, if it is still where the
// instruction found it, tapped and attacking `target`.
func PutAttacking(g *game.Game, me, card uuid.UUID, f PutAttackingForm, target uuid.UUID) error {
	if z := g.FindCardZoneForEffect(card); z == nil || z.Kind != f.From {
		return nil
	}
	return g.PutOntoBattlefieldTogetherKeyedForEffect(
		[]game.BatchEntry{{CardID: card, From: f.From}},
		game.ZoneEntryOptions{Controller: me, Tapped: true, Attacking: target, EntersWithCounters: f.enters()}, game.KeyedTail{})
}

// putAttackingThens are the keyed answers to "what does it attack?", one
// per form (#4253 slice 8). The prompt's Carry is the card and then the
// attack targets in the order the options list them, so the answer's index
// names one; the zone and the entry counters are the registration's.
var PutAttackingThens = map[PutAttackingForm]game.OptionPickThen{
	{From: game.ZoneExile}:                     PutAttackingFromExile,
	{From: game.ZoneLibrary}:                   putAttackingFromLibrary,
	{From: game.ZoneGraveyard}:                 PutAttackingFromGraveyard,
	{From: game.ZoneGraveyard, finality: true}: putAttackingFromGraveyardFinality,
}

var (
	PutAttackingFromExile             = OptionPickThen("option-pick/put-attacking-from-exile", PutAttackingAnswer(PutAttackingForm{From: game.ZoneExile}))
	putAttackingFromLibrary           = OptionPickThen("option-pick/put-attacking-from-library", PutAttackingAnswer(PutAttackingForm{From: game.ZoneLibrary}))
	PutAttackingFromGraveyard         = OptionPickThen("option-pick/put-attacking-from-graveyard", PutAttackingAnswer(PutAttackingForm{From: game.ZoneGraveyard}))
	putAttackingFromGraveyardFinality = OptionPickThen("option-pick/put-attacking-from-graveyard-finality", PutAttackingAnswer(PutAttackingForm{From: game.ZoneGraveyard, finality: true}))
)

func PutAttackingAnswer(form PutAttackingForm) func(ctx *Context, r game.OptionPicked) error {
	return func(ctx *Context, r game.OptionPicked) error {
		if len(r.Carry) < 2 {
			return nil
		}
		card, targets := r.Carry[0], r.Carry[1:]
		return PutAttacking(ctx.Game, ctx.Controller(), card, form, AttackPicked(r, targets))
	}
}

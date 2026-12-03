package effects

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f036_helpers.go — S82 gap7 batch f036 (#6479).
//
//	Stormforged Armor  "Whenever this creature attacks, conjure a card named
//	                   Ball Lightning onto the battlefield tapped and attacking."

// ConjureTappedAndAttacking is "conjure a card named <Name> onto the
// battlefield tapped and attacking": the controller chooses which player or
// planeswalker it attacks (CR 508.4), the one the triggering attacker attacks
// offered first; one choice is not asked. With nothing to attack it enters
// tapped and not attacking (CR 508.4a).
type ConjureTappedAndAttacking struct {
	Name string
}

func (c ConjureTappedAndAttacking) Apply(ctx *Context) error {
	var ids []uuid.UUID
	for _, ref := range ctx.Game.AttackTargetsForEffect(ctx.Controller()) {
		ids = append(ids, ref.ID)
	}
	if i := slices.Index(ids, TriggerAttackTarget(ctx.Item)); i > 0 {
		ids = append([]uuid.UUID{ids[i]}, slices.Delete(ids, i, i+1)...)
	}
	switch len(ids) {
	case 0:
		return c.conjure(ctx, uuid.Nil)
	case 1:
		return c.conjure(ctx, ids[0])
	}
	options := make([]game.ChoiceOption, len(ids))
	for i, id := range ids {
		options[i] = game.ChoiceOption{Label: AttackTargetName(ctx.Game, id)}
	}
	return PickOption{
		Question: c.Name + " — choose what it is attacking",
		Options:  options,
		ThenKey:  conjureAttackingChosen,
		Carry:    ids,
		Words:    []string{c.Name},
	}.Apply(ctx)
}

func (c ConjureTappedAndAttacking) conjure(ctx *Context, defender uuid.UUID) error {
	return conjureTappedAttacking(ctx, c.Name, defender)
}

func conjureTappedAttacking(ctx *Context, name string, defender uuid.UUID) error {
	_, err := ctx.Game.ConjureForEffect(game.ConjureSpec{
		Player:    ctx.Controller(),
		Source:    ctx.Source(),
		Names:     []string{name},
		Zone:      game.ZoneBattlefield,
		Tapped:    true,
		Attacking: defender,
	})
	return err
}

// conjureAttackingChosen conjures the card attacking the chosen defender.
// Nobody chose (the controller left): nothing happens. An on-disk key.
var conjureAttackingChosen = OptionPickThen("option-pick/gap7-f036-conjure-tapped-and-attacking", func(ctx *Context, r game.OptionPicked) error {
	if r.Option == nil || r.Index < 0 || r.Index >= len(r.Carry) || len(r.Words) == 0 {
		return nil
	}
	return conjureTappedAttacking(ctx, r.Words[0], r.Carry[r.Index])
})

// CheckConjureTappedAndAttacking is the boot guard for the effect above: the
// name must have a printed record.
func CheckConjureTappedAndAttacking(card string, c ConjureTappedAndAttacking) ConjureTappedAndAttacking {
	CheckConjure(card, Conjure{Names: []string{c.Name}, Zone: game.ZoneBattlefield})
	return c
}

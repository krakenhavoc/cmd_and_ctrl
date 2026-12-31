package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// myr_battlesphere_attack_10321.go — Myr Battlesphere's attack trigger as a
// declared step (#10321): "you may tap X untapped Myr you control. If you
// do, this creature gets +X/+0 until end of turn and deals X damage to the
// player or planeswalker it's attacking."
//
// "You may tap X untapped Myr" is a choice of any number of them
// (including none), made as the trigger resolves. Every pick is re-checked
// before it is tapped, because the board moves under an asynchronous
// prompt, and X is how many actually became tapped — which is also why
// summoning-sick Myr tokens are fair game: tapping them is an effect, not a
// {T} cost. The Battlesphere itself can be one of them only if it is
// untapped (vigilance).
//
// The damage goes to the player or planeswalker this attack is aimed at,
// read off the attack event; an attack on a battle deals no damage (only
// the +X/+0 applies), which is the printed text.
//
// Its footprint is game.FootprintTapSubtypePumpAndHitAttacked: the row was
// a closure, so the trigger-order check said "can't yet compare Myr
// Battlesphere's trigger" beside Pyreswipe Hawk's pump (199200 T6).

// MyrBattlesphereAttack is the attack trigger's body. The row is
// AboutEventTarget, so the attacked player or planeswalker is the event's.
type MyrBattlesphereAttack struct{}

func (MyrBattlesphereAttack) Apply(ctx *Context) error {
	g, item := ctx.Game, ctx.Item
	// "Myr" is a word of the source's text, read here and as the picks
	// are checked (CR 612.2, #3984).
	word := ctx.TextSubtype("Myr")
	var myr []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == item.Controller && c.IsCreature() && !c.Tapped && c.HasSubtype(word) {
			myr = append(myr, c.InstanceID)
		}
	}
	if len(myr) == 0 {
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  item.Controller,
		Source:   item.SourceCardID,
		Question: "Myr Battlesphere — tap X untapped Myr you control",
		Cards:    myr,
		Min:      0,
		Max:      0, // "any number"
		LiveZone: game.ZoneBattlefield,
		ThenKey:  myrBattlespherePick,
		Asked:    game.NewAskedItem(item),
		Carry:    ctx.CarryEventTarget(),
	})
	return nil
}

func (MyrBattlesphereAttack) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintTapSubtypePumpAndHitAttacked, Subtype: "Myr"}, true
}

// myrBattlespherePick is the Myr chosen to tap, keyed (#4253): the trigger
// item rides the prompt as data, so the Context reads the attacked player.
// The key is the one the card file registered before #10321.
var myrBattlespherePick = AskedPick("choose-cards/myr-battlesphere-tap", func(ctx *Context, r game.CardsChosen) error {
	return myrBattlesphereTapAndHit(ctx, r.Picked, ctx.CarriedEventTarget(r.Carry))
})

// myrBattlesphereTapAndHit taps the picks that are still untapped Myr
// and, if any were, pumps the Battlesphere and hits what it attacks.
func myrBattlesphereTapAndHit(ctx *Context, picked []uuid.UUID, attacked uuid.UUID) error {
	g, item := ctx.Game, ctx.Item
	word := ctx.TextSubtype("Myr")
	x := 0
	for _, id := range picked {
		c, ok := g.LookupCardForEffect(id)
		if !ok || c.Tapped || !c.IsCreature() || c.Controller != item.Controller || !c.HasSubtype(word) {
			continue
		}
		if err := (TapTarget{Target: id}).Apply(ctx.AsGroupMember()); err != nil {
			return err
		}
		x++
	}
	if x == 0 {
		return nil
	}
	if err := (BoostUntilEOT{Target: item.SourceCardID, Power: x, Label: "Myr Battlesphere — +X/+0"}).Apply(ctx); err != nil {
		return err
	}
	if g.PlayerByIDForEffect(attacked) == nil {
		if c, ok := g.LookupCardForEffect(attacked); !ok || !c.IsPlaneswalker() {
			return nil
		}
	}
	return DealDamage{Source: item.SourceCardID, Target: attacked, Amount: x}.Apply(ctx)
}

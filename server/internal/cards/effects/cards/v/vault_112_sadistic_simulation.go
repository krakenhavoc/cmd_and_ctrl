package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Vault 112: Sadistic Simulation — Enchantment — Saga {2}{U}{R} (Fallout,
// #5469):
//
//	"(As this Saga enters and after your draw step, add a lore counter.
//	 Sacrifice after III.)
//	 I, II — Tap up to one target creature and put a stun counter on it.
//	 You get {E}{E} (two energy counters).
//	 III — Pay any amount of {E}. If you paid one or more {E} this way,
//	 shuffle your library, then exile that many cards from the top. You
//	 may play one of those cards without paying its mana cost."
//
// Chapters I and II are Splash Lasher's tap-and-stun over up to one
// creature, then two energy. Chapter III is the pay_amount prompt (0 to
// the controller's energy); paying nothing does nothing, and paying one or
// more shuffles and exiles that many from the top, granting ONE free cast
// (CastsLeft 1) made during the resolution (CR 608.2g). A land among them
// cannot be played then (CR 305.1: only with priority and an empty stack)
// and stays in exile, as do the cards not cast.
func vault112TapStunGetEnergy(g *game.Game, item *game.StackItem) error {
	if err := effects.TapTargetAndStunIt(g, item); err != nil {
		return err
	}
	return effects.GetEnergy{N: 2}.Apply(effects.NewContext(g, item))
}

// vault112Chapter3Pay asks for the energy chapter III pays.
func vault112Chapter3Pay(g *game.Game, item *game.StackItem) error {
	return effects.PayEnergyAmount{
		Question: "Vault 112: Sadistic Simulation — pay any amount of {E}; shuffle, exile that many cards from the top, and you may play one of them free",
		Unit:     game.PayAmountOther,
		Then:     vault112Exile,
	}.Apply(effects.NewContext(g, item))
}

var vault112Exile = effects.NumberThen("number/vault-112-shuffle-exile-play-one-free",
	func(ctx *effects.Context, r game.NumberAnswer) error {
		if r.Number < 1 {
			return nil
		}
		if err := ctx.Game.ShuffleLibraryForEffect(ctx.Controller()); err != nil {
			return err
		}
		perm := effects.ExileUntilNonlandFreeCastPermission(ctx, "Vault 112: Sadistic Simulation")
		perm.CastsLeft = 1
		perm.Label = "Play one of the cards exiled by Vault 112: Sadistic Simulation without paying its mana cost"
		t := ctx.ItemTail(vault112Grant)
		t.Permission = &perm
		return ctx.Game.MillToZoneKeyedForEffect(ctx.Controller(), r.Number, game.ZoneExile, game.MillUntil{}, t)
	})

var vault112Grant = effects.CardTail("vault-112/grant-one-free-cast", func(ctx *effects.Context, o game.TailOutcome) error {
	if o.Tail.Permission == nil {
		return nil
	}
	return effects.ExileUntilNonlandGrant(ctx, *o.Tail.Permission, o.IDs)
})

func init() {
	spec := effects.UpToOneTargetCreature("up to one target creature")
	effects.Register(effects.Spec{
		OracleID:     "480967df-a967-4093-a999-b71f6ee70688",
		Name:         "Vault 112: Sadistic Simulation",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.ChapterTrigger(1, "Vault 112: Sadistic Simulation — I: tap up to one target creature, put a stun counter on it, and you get {E}{E}", vault112TapStunGetEnergy), spec),
			effects.Targeting(effects.ChapterTrigger(2, "Vault 112: Sadistic Simulation — II: tap up to one target creature, put a stun counter on it, and you get {E}{E}", vault112TapStunGetEnergy), spec),
			effects.ChapterTrigger(3, "Vault 112: Sadistic Simulation — III: pay any amount of {E}; shuffle, exile that many cards, and you may play one free", vault112Chapter3Pay),
		},
	})
}

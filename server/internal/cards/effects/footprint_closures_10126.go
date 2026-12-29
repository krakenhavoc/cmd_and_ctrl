package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// footprint_closures_10126.go — Timothar, Baron of Bats' death row as a Do
// step that declares its footprint (#10126, #10131, the trig161 and trig162
// audits). It does what the closure it replaces did.

// TimotharPayToExileForABat is "you may pay {1} and exile it. If you do,
// create a 1/1 black Bat creature token with flying. It gains 'When this
// token deals combat damage to a player, sacrifice it and return the exiled
// card to the battlefield tapped.'" (Cmdr2B09TimotharOffer): the controller
// is offered the payment only while the dead card is still in a graveyard.
//
// Its footprint is MayPay's shape (#8508): the {1}
// (game.FootprintMayPayMana), then what the item does if it is paid, as if
// it happened: the dead card leaves its graveyard for exile
// (game.FootprintExileDeadCard) and the Bat is made
// (game.FootprintCreateToken). The trigger the Bat gains watches combat
// damage only, which no item of a batch deals, and its link names a card
// the exile step already writes.
type TimotharPayToExileForABat struct{}

func (TimotharPayToExileForABat) Apply(ctx *Context) error {
	return Cmdr2B09TimotharOffer(ctx.Game, ctx.Item)
}

func (TimotharPayToExileForABat) footprints() ([]game.FootprintStep, bool) {
	return []game.FootprintStep{
		{Kind: game.FootprintMayPayMana, ManaCost: "{1}"},
		{Kind: game.FootprintExileDeadCard},
		game.FootprintTokenStep(game.FootprintCreateToken, 1, TokenCard(timotharBatToken)),
	}, true
}

// timotharBatToken is the Bat's template key in TokenTable.
const timotharBatToken = "1/1 black Bat with flying"

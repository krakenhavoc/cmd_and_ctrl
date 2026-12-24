package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// DiscountsCasts is the Purpose of a permanent whose printed text is
// "<these> spells you cast cost {n} less to cast" (#6659): the words the
// bot's turn plan matches a card against. types is type-line words the
// spell has one of ("" for every spell). It must agree with the card's own
// CostModifiers row.
func DiscountsCasts(n int, types string) game.Purpose {
	return game.Purpose{CastDiscount: &game.CastDiscount{Amount: n, Types: types}}
}

// DiscountsCastsOfColor is DiscountsCasts for "<color> <these> spells":
// Ruby Medallion's red spells, Bontu's Monument's black creature spells.
func DiscountsCastsOfColor(n int, color, types string) game.Purpose {
	return game.Purpose{CastDiscount: &game.CastDiscount{Amount: n, Types: types, Colors: color}}
}

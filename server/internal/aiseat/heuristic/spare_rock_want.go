package heuristic

// spare_rock_want.go is #3615 judged26's Config.SpareRockFullWant.
//
// spareManaSource (#5085, spare_mana.go) calls a mana rock spare when
// the bot's other sources cover manaWant, what its hand and commander
// want. manaWant is ramp's target and is capped at RampWantCap (7):
// past seven mana one more source is not what stands between a deck and
// its hand. That cap is right for pricing ramp and wrong for giving up
// a rock: a card in hand that costs nine still needs every source.
// judged-ee83a4e5-1404-s2: seven lands, a tapped Commander's Sphere,
// Zacama, Primal Calamity ({6}{R}{G}{W}) in hand, and the bot cashed
// the Sphere in for a card. With the Sphere and the next land drop
// Zacama is cast next turn; without it, a turn later.
//
// With the switch on, the spare test reads manaWantFull, the dearest
// card's whole cost (its commander tax included); ramp's own deficit
// keeps the cap. A rock with no card that wants it is still spare.

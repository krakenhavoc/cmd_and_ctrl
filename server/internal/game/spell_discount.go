package game

// spell_discount.go — #7614: a static that makes its controller's later
// spells cheaper says so as data. A CostModifier's AppliesTo and Amount
// are closures, so a seat planning its turn could not tell that Goreclaw
// makes the next big creature cost {2} less.

// SpellDiscount says that while its permanent is on the battlefield, the
// spells its controller casts that match cost Amount less generic mana
// (CR 601.2f, 118.7a). A spell matches when every part that is set does.
// The zero value declares nothing.
//
// It is printed metadata, set beside the modifier (effects.DeclaresDiscount)
// and read by the ability rows; the engine never prices anything by it. A
// clause it cannot say exactly ("the first creature spell each turn", a
// chosen type) is left undeclared.
type SpellDiscount struct {
	Amount int
	// TypeWords are words of the type line, space-separated; a spell
	// with any one of them matches: "Instant Sorcery", "Dinosaur",
	// "Artifact Legendary Saga" (historic, CR 700.6). Empty for any.
	TypeWords string
	// Color is the one colour letter a spell must have ("B"). Empty for
	// any.
	Color string
	// MinPower is the least printed power a spell must have: Goreclaw 4.
	MinPower int
	// Colorless says the spell must have no colour (CR 105.2c): Ugin,
	// the Ineffable, Herald of Kozilek (#8288). A devoid spell matches.
	Colorless bool
}

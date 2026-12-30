package effects

import (
	"reflect"
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// entry_watch_rows.go: game.EntryWatch.Creature for a row whose condition
// is one of the catalog's "a creature enters" predicates (#8340). About
// 130 card files watch creatures entering through these (Soul Warden,
// Impact Tremors, Purphoros, Prosperous Innkeeper, Cathars' Crusade),
// and none declared a filter, so the trigger-order check read each one
// as reacting to a Treasure, Food or Clue a batch makes. The registry
// reads the condition the way enters_rows.go reads Self (#8019), and
// never changes a filter a card file declared.

var (
	anotherCreatureEnteredPC                 = reflect.ValueOf(AnotherCreatureEntered).Pointer()
	creatureEnteredUnderYourControlPC        = reflect.ValueOf(CreatureEnteredUnderYourControl).Pointer()
	anotherCreatureEnteredUnderYourControlPC = reflect.ValueOf(AnotherCreatureEnteredUnderYourControl).Pointer()

	// The "nontoken creature" ones (#8714): Lonis, Pizza Parlor, The
	// Great Henge, Anafenza, Bramble Sovereign.
	aNontokenCreatureEnteredPC                       = reflect.ValueOf(ANontokenCreatureEntered).Pointer()
	anotherNontokenCreatureEnteredPC                 = reflect.ValueOf(BbdAnotherNontokenCreatureEntered).Pointer()
	nontokenCreatureEnteredUnderYourControlPC        = reflect.ValueOf(NontokenCreatureEnteredUnderYourControl).Pointer()
	anotherNontokenCreatureEnteredUnderYourControlPC = reflect.ValueOf(AnotherNontokenCreatureEnteredUnderYourControl).Pointer()

	// #8531: "whenever an artifact you control enters" (Quicksmith
	// Genius, Thopter Architect, Steelfin Whale).
	artifactEnteredUnderYourControlPC = reflect.ValueOf(ArtifactEnteredUnderYourControl).Pointer()
	neoB04ArtifactYouControlEnteredPC = reflect.ValueOf(NeoB04ArtifactYouControlEntered).Pointer()
	// #8601: "another artifact you control" (Reckless Fireweaver).
	anotherArtifactEnteredUnderYourControlPC = reflect.ValueOf(AnotherArtifactEnteredUnderYourControl).Pointer()
	// #9961: "whenever an enchantment you control enters" (constellation:
	// Nessian Wanderer, Eutropia, Sage of Mysteries).
	enchantmentEnteredUnderYourControlPC        = reflect.ValueOf(EnchantmentEnteredUnderYourControl).Pointer()
	gapB103EnchantmentEnteredUnderYourControlPC = reflect.ValueOf(GapB103EnchantmentEnteredUnderYourControl).Pointer()
	// trig176: "whenever a face-down creature you control enters" (Trail
	// of Mystery, Kadena, Slinking Sorcerer).
	faceDownCreatureEnteredPC = reflect.ValueOf(Cmdr2S37FaceDownCreatureEntered).Pointer()
)

// CreatureEntryWatchOf reports the entry filter a row's condition
// declares when the condition is one of the "a creature enters"
// predicates, or one of the "an artifact you control enters" ones
// (#8531), or "an enchantment you control enters" (#9961), or "a
// face-down creature you control enters" (trig176), and the row
// watches permanents entering: a creature, under the row's controller for
// the "you control" ones, and a nontoken one for the "nontoken" ones; or
// an artifact or an enchantment under the row's controller. ok is
// false for any other row.
func CreatureEntryWatchOf(t game.TriggeredAbility) (w game.EntryWatch, ok bool) {
	if t.AppliesTo == nil || !slices.Contains(t.Watches, game.EventETB) {
		return game.EntryWatch{}, false
	}
	switch reflect.ValueOf(t.AppliesTo).Pointer() {
	case anotherCreatureEnteredPC:
		return game.EntryWatch{Creature: true}, true
	case creatureEnteredUnderYourControlPC, anotherCreatureEnteredUnderYourControlPC:
		return game.EntryWatch{Creature: true, YourControl: true}, true
	case aNontokenCreatureEnteredPC, anotherNontokenCreatureEnteredPC:
		return game.EntryWatch{Creature: true, Nontoken: true}, true
	case nontokenCreatureEnteredUnderYourControlPC, anotherNontokenCreatureEnteredUnderYourControlPC:
		return game.EntryWatch{Creature: true, YourControl: true, Nontoken: true}, true
	case artifactEnteredUnderYourControlPC, neoB04ArtifactYouControlEnteredPC, anotherArtifactEnteredUnderYourControlPC:
		return game.EntryWatch{Artifact: true, YourControl: true}, true
	case enchantmentEnteredUnderYourControlPC, gapB103EnchantmentEnteredUnderYourControlPC:
		return game.EntryWatch{Enchantment: true, YourControl: true}, true
	case faceDownCreatureEnteredPC:
		return game.EntryWatch{FaceDown: true, Creature: true, YourControl: true}, true
	}
	return game.EntryWatch{}, false
}

// classifyEntryWatch declares the creature filter on every triggered row
// of a definition that CreatureEntryWatchOf finds and that declares no
// entry filter of its own.
func classifyEntryWatch(d *game.CardDef) {
	if d == nil {
		return
	}
	for i := range d.Triggered {
		if d.Triggered[i].EntryWatch.Declared() {
			continue
		}
		if w, ok := CreatureEntryWatchOf(d.Triggered[i]); ok {
			d.Triggered[i].EntryWatch = w
		}
	}
}

// WithEntryEnchantment declares that t sees only an enchantment entering
// under its controller's control (game.EntryWatch.Enchantment, #9961):
// constellation's "whenever an enchantment you control enters" written as
// its own closure (Setessan Champion, Archon of Sun's Grace). The probe
// in TestEntryWatchRowsMatchOnlyTheirFilter holds every declared row to it.
func WithEntryEnchantment(t game.TriggeredAbility) game.TriggeredAbility {
	t.EntryWatch.Enchantment = true
	t.EntryWatch.YourControl = true
	return t
}

// WithEntryLand declares that t sees only a land entering under its
// controller's control (game.EntryWatch{Land, YourControl}): "whenever a
// land you control enters" written as its own closure, as effects.Landfall
// declares it. An intervening "if" on the row (Nissa, Vastwood Seer's
// "if you control seven or more lands", #9992) is read only once a land
// has entered (CR 603.4), so it doesn't widen the filter. The probe in
// TestEntryWatchRowsMatchOnlyTheirFilter holds every declared row to it.
func WithEntryLand(t game.TriggeredAbility) game.TriggeredAbility {
	t.EntryWatch.Land = true
	t.EntryWatch.YourControl = true
	return t
}

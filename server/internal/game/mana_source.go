package game

import "github.com/google/uuid"

// mana_source.go — #1212: WHAT a mana came from, snapshotted at the
// moment it was made.
//
// `ManaToken.Source` is a uuid, and for the commonest reader of a
// source it is useless by the time anyone asks. A Treasure is
// sacrificed as part of its own mana ability's cost, so by the time
// "if mana from a Treasure was spent to cast it" resolves the
// permanent is in a graveyard — and a Treasure TOKEN has ceased to
// exist entirely (CR 111.7), which is the same failure #596 hit with
// sacrificed Food and #761 hit with the mana itself. A uuid that
// names nothing is not a record.
//
// So the token carries a SNAPSHOT of the kinds that matter to printed
// text, taken where the mana is minted and before the cost that
// removes the source can run. Six bits, closed, named after the words
// the cards use:
//
//	"if mana from a Treasure was spent"          Hired Hexblade
//	"three or more mana from creatures"          Inga and Esika
//	"mana from an artifact was spent"            Shadow the Hedgehog
//	"{S}" in a cost                              the snow half (#5986)
//
// NOT the full type line, and not the Card. A copy of the card would
// be a second object the snapshot, the clone and the undo stack all
// have to carry, and it would go stale in a different way — the
// question is never "what is that permanent now", it is "what was it
// when it made this mana". A bitset answers exactly that and costs
// two bytes.

// ManaSourceKinds is the closed set of facts about a mana's source
// that printed text asks about, snapshotted when the mana was made.
//
// A bitset rather than a list of type strings: the set is closed by
// construction (a new kind is a new constant here and a new reader on
// ManaSpent), it rides ManaToken by value into the clone and the
// snapshot, and an unknown bit cannot appear — which is what stops a
// reader guessing.
type ManaSourceKinds uint16

const (
	// ManaSourceSnow is the SNOW supertype (CR 205.4g) on the
	// permanent that produced the mana — what a `{S}` symbol in a
	// cost is paid with (CR 107.4h): one mana of any type from a snow
	// source.
	//
	// The payment reads it (#5986): the pool solver's coloured pass
	// (colourRun.snow), the auto-tapper's slots (tapSource.Snow) and
	// the pool top-up all pay an {S} with this mana and nothing else,
	// through ColorRequirement.PaidBy. No card asks afterwards whether
	// snow mana was spent; ManaSpent.Snow is there for the first one.
	ManaSourceSnow ManaSourceKinds = 1 << iota

	// ManaSourceTreasure is the TREASURE subtype — the kind eighteen
	// printed cards ask about, and the only one whose source is
	// reliably gone by the time it is asked.
	ManaSourceTreasure

	// ManaSourceCreature is "mana from creatures" (Inga and Esika).
	// The card type at mint time, so a Dryad Arbor's mana is from a
	// creature and a Birds of Paradise animated by nothing is too.
	ManaSourceCreature

	// ManaSourceLand is the land half of the same question. No card
	// in the catalog reads it yet; it is the cheapest bit in the set
	// and the one a "mana from a land" clause would want.
	ManaSourceLand

	// ManaSourceArtifact is "mana from an artifact" (Shadow the
	// Hedgehog). A Treasure sets this as well as ManaSourceTreasure —
	// a Treasure IS an artifact, and a reader that had to know the
	// subtype implies the type would be a reader that gets it wrong.
	ManaSourceArtifact

	// ManaSourceEnchantment completes the permanent types a mana
	// ability is printed on (Wild Growth's host is the land, but
	// Nykthos and Serra's Sanctum are enchantment-adjacent shapes and
	// a "mana from an enchantment" clause is one printing away).
	ManaSourceEnchantment

	// ManaSourceBasicLand is a land with the BASIC supertype, which a
	// land also sets ManaSourceLand for — "mana produced by basic
	// lands" (Imperiosaur, #2556) asks for exactly this and a plain
	// land bit cannot answer it. The supertype at mint time, so a
	// Forest that Blood Moon-style effects stripped of Basic is not
	// one.
	ManaSourceBasicLand

	// ManaSourceCave is the CAVE subtype (CR 205.3i), the kind Bat Colony asks
	// about ("for each mana from a Cave spent to cast it", #4452). The subtype
	// at mint time, read through manaSourceKindsOf like every other kind.
	ManaSourceCave

	// ManaSourceDesert is the DESERT subtype (CR 205.3i), the kind
	// Cataclysmic Prospecting asks about ("for each mana from a Desert
	// spent to cast this spell"). The subtype at mint time, like Cave.
	ManaSourceDesert

	// ManaSourceLegendary is the LEGENDARY supertype (CR 205.4d) on the
	// permanent that produced the mana: what pays an {L} (Keeper of the
	// Crown, Mystery Booster 2 playtest, S82 #6479: "{L} can be paid with
	// one mana from a legendary source"), read by ColorRequirement.PaidBy
	// exactly as snow pays {S}. The supertype at mint time.
	ManaSourceLegendary

	// ManaSourceRainbow is a source that "could add two or more colors of
	// mana" (S82 seam S8-19): what pays a {Z}, rainbow mana ("one mana from
	// any source that could add two or more colors of mana", the Unknown
	// Event playtest cards), and what "if rainbow mana was spent" asks
	// about (The Sayer of Don't). Read off the source at mint time
	// (CouldAddTwoOrMoreColors): the colours its mana abilities, own,
	// land-type and granted, could make. Colorless is not a colour (CR
	// 105.1), so a Sol Ring is not one and a Treasure is.
	ManaSourceRainbow

	// ManaSourceLifeLoss is mana "produced by an ability that caused you to
	// lose life" (Yawgmoth's Day Planner, S82 seam S11-08): the mana
	// ability that made it caused its controller to lose life, by a cost
	// paid in life (CR 119.4: paying life is losing it) or by its own
	// effect ("This land deals 1 damage to you", and damage causes loss of
	// life, CR 120.3a). Not a fact about the permanent, so manaSourceKindsOf
	// never sets it: the activation measures the controller's life lost
	// while it resolves and tags what it minted (tagLifeLossManaLocked).
	// Kept out of ManaToken.SourceKinds, as Rainbow is, in its own field
	// (ManaToken.LifeLoss, PendingChoice.ManaLifeLoss), and read with it
	// through Kinds. Additive.
	ManaSourceLifeLoss
)

// Has reports whether every bit in `want` is set. The zero `want` is
// "no wish", and answers true — a caller with nothing to ask for is
// satisfied by any source.
func (k ManaSourceKinds) Has(want ManaSourceKinds) bool {
	return k&want == want
}

// HasAny reports whether ANY bit in `want` is set. The reader a wish
// uses: "prefer a source that is a Treasure OR snow" is one call.
// False for the zero `want`, which is the opposite default from Has
// and the right one — an empty wish is satisfied by nothing in
// particular, so nothing is preferred.
func (k ManaSourceKinds) HasAny(want ManaSourceKinds) bool {
	return k&want != 0
}

// manaSourceKindsOf snapshots the kinds of one permanent. THE single
// decider: every mint site calls this and nothing else classifies a
// mana source, the way restrictionsFor is the single decider for a
// token's restrictions (mana_restriction.go:234).
//
// Effective characteristics, not printed: a land animated into a
// creature really is producing mana from a creature while it is one
// (CR 613 layer 4), and a Mycosynth Lattice makes every source an
// artifact source. That is the same read `ManaSpendForCast` makes of
// the object a restricted token is tested against.
func manaSourceKindsOf(c Card) ManaSourceKinds {
	var k ManaSourceKinds
	if c.HasSupertype("snow") {
		k |= ManaSourceSnow
	}
	if c.HasSubtype("Treasure") {
		k |= ManaSourceTreasure
	}
	if c.IsCreature() {
		k |= ManaSourceCreature
	}
	if c.IsLand() {
		k |= ManaSourceLand
		if c.HasSupertype("Basic") {
			k |= ManaSourceBasicLand
		}
	}
	if c.IsArtifact() {
		k |= ManaSourceArtifact
	}
	if c.IsEnchantment() {
		k |= ManaSourceEnchantment
	}
	if c.HasSubtype("Cave") {
		k |= ManaSourceCave
	}
	if c.HasSubtype("Desert") {
		k |= ManaSourceDesert
	}
	if c.HasSupertype("Legendary") {
		k |= ManaSourceLegendary
	}
	if CouldAddTwoOrMoreColors(c) {
		k |= ManaSourceRainbow
	}
	return k
}

// CouldAddTwoOrMoreColors reports whether c is a source that "could add
// two or more colors of mana" (S8-19, {Z}): the colours (W, U, B, R, G;
// CR 105.1) that its mana abilities could produce number two or more. The
// abilities are the ones the engine reads for it (ManaAbilitiesForCard:
// its own, its land types' intrinsic ones and any an effect granted it),
// plus, while it still has its own abilities, the colours its printed
// text says any of its abilities can produce (Scryfall's produced_mana,
// Card.ProducedMana), which covers a mana spell such as Manamorphose and a
// card whose mana ability the catalog does not hold.
func CouldAddTwoOrMoreColors(c Card) bool {
	colors := producibleColors(manaAbilitiesOf(&c))
	if c.effective == nil || !c.effective.AbilitiesRemoved {
		for _, p := range c.ProducedMana {
			colors[p] = true
		}
	}
	n := 0
	for _, col := range []string{"W", "U", "B", "R", "G"} {
		if colors[col] {
			n++
		}
	}
	return n >= 2
}

// manaSourceKindsLocked is manaSourceKindsOf for a caller that has an
// ID rather than a card — the mint sites that queue a colour pick and
// the effect-driven "add {B}{B}{B}" path, where the source may be a
// spell that is not on the battlefield at all.
//
// The battlefield and nowhere else. A source that is not a permanent
// has no kinds worth recording: "mana from a Treasure" is a question
// about a permanent's ability (CR 605.1a), and a resolving Dark
// Ritual is not one. Zero is the honest answer and the weaker one.
//
// Caller must hold g.mu.
func (g *Game) manaSourceKindsLocked(sourceID uuid.UUID) ManaSourceKinds {
	if sourceID == uuid.Nil || g.Battlefield == nil {
		return 0
	}
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].InstanceID == sourceID {
			return manaSourceKindsOf(g.Battlefield.Cards[i])
		}
	}
	// S8-19: rainbow mana is "one mana from ANY source that could add two
	// or more colors of mana", a spell as much as a permanent, so a
	// Manamorphose's mana is rainbow mana. No other kind is.
	if c := g.findCardByIDLocked(sourceID); c != nil && CouldAddTwoOrMoreColors(*c) {
		return ManaSourceRainbow
	}
	return 0
}

// CatalogWantsManaFrom is the catalog hook for #1212's auto-tapper
// ordering hint: the kinds a card would RATHER be paid with, because
// its printed text reads them back ("if mana from a Treasure was
// spent to cast it"). Nil (no catalog) means no card wishes for
// anything.
//
// A DECLARATION on the spec, for the reason WantsDistinctColors is
// one (ADR 0068 §5): the alternative is a scan of the oracle text
// that quietly stops matching when a card words the clause
// differently.
var CatalogWantsManaFrom func(oracleID string) ManaSourceKinds

// WantedManaSourcesFor is the kinds this card's own text reads back,
// or zero. The planner's only question, and the /autotap preview
// endpoint's — the preview has to plan the same payment the cast
// would, or the two routes to the same spell spend different mana.
func WantedManaSourcesFor(card Card) ManaSourceKinds {
	if CatalogWantsManaFrom == nil {
		return 0
	}
	return CatalogWantsManaFrom(CatalogKey(card))
}

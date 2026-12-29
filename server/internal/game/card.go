package game

import "github.com/google/uuid"

// Card is a single instance of a Magic card inside a running game. One
// physical card = one Card value; if a player plays two copies of the
// same printed card from their library, there are two Card instances,
// each with its own InstanceID.
//
// Card carries the printed data stamped at deck import (Scryfall
// fields, faces, keywords) alongside the per-instance runtime state
// the rules engine keeps (tap, combat, damage, knowledge, layers,
// attachments). Fields are grouped by the mechanic that added them,
// except the bools, which share one block at the end for alignment.
// TestCardHasNoInteriorPadding (card_layout_test.go) guards the
// layout; put a new bool in that block.
type Card struct {
	// InstanceID uniquely identifies this physical card within the game.
	// Generated when the card enters play or when a deck is imported.
	InstanceID uuid.UUID

	// Name is the printed card name. Placeholder in S02; replaced by a
	// lookup key into the Scryfall cache in S04.
	Name string

	// ScryfallID is the Scryfall UUID for the card's printing, stamped
	// by the deck importer at seat time (S05). Empty only for
	// placeholder cards (e.g. the demo game seeded via
	// CMDCTRL_SEED_DEMO). The client uses this to resolve image URIs
	// by hitting GET /cards/{id}/image.
	ScryfallID string
	// TokenArtOnly lives in the bool block at the end of this struct
	// (TestCardHasNoInteriorPadding) — see it there for what it means.

	// OracleID is the Scryfall oracle-level card identity, stable
	// across printings (every printing of Lightning Bolt shares one
	// oracle_id). Used by the S14+ card-effect catalog as the
	// lookup key so a deck importing a specific printing still
	// matches the catalog entry. Empty for placeholder / demo-seed
	// cards. Added in S14 sub-PR 4.
	OracleID string

	// TokenKey is a TOKEN template's synthetic catalog key
	// ("token:treasure", "token:food") — the identity a token has
	// instead of an oracle ID, so that its printed abilities can live
	// in the catalog like every other object's (#521).
	//
	// Empty for every card, and for a token whose template declares
	// no abilities at all (a vanilla 1/1 Soldier has nothing to look
	// up). Set by the token template constructors in
	// cards/effects/tokens.go, which register the matching catalog
	// entry at boot; see game/token_key.go for the namespace and why
	// it cannot collide with an oracle ID.
	//
	// It is part of the COPIABLE VALUES (PrintedValues.TokenKey): CR
	// 707.2 makes a copy of a Treasure token a Treasure, ability
	// included. A copy of a printed CARD carries that card's oracle
	// ID and an empty key, which is what keeps CR 707.2's ordinary
	// direction working — CatalogKey prefers the oracle ID and reads
	// this only when there is none.
	//
	// A name, never a closure, so the snapshot carries it and an undo
	// deep-copies it — which is the whole point: a Treasure on the
	// battlefield no longer blocks every restore point in the game.
	TokenKey string

	// TypeLine is Scryfall's type line ("Legendary Creature — Human
	// Wizard", "Land", "Sorcery", etc.). Stamped at deck-import time
	// (S08) so combat-rule gates can check whether a card is a
	// creature without a round-trip back to the cards index. Empty
	// for placeholder cards (the demo seed) and for any card the
	// importer was unable to resolve type info for.
	TypeLine string

	// Power and Toughness are the printed creature stats, parsed
	// from Scryfall's strings at deck-import time. Zero for non-
	// creatures and for any card whose printed stats are non-numeric
	// (e.g. "*" for cards like Mortivore — handled manually until
	// rules enforcement grows). Used by ResolveCombatDamage to
	// auto-apply unblocked attacker damage. Added in S08.
	//
	// A Toughness of 0 is therefore ambiguous on its own: it is a
	// printed 0/0 on a Hangarback Walker and "no number here" on a
	// Mortivore, a token template or a test fixture. VariableToughness
	// records which, and ToughnessIsKnown is the one place that
	// decides — do not re-derive the answer from this field.
	Power     int
	Toughness int

	// ManaCost is the printed casting cost, copied from Scryfall at
	// deck-import time — e.g. "{1}{R}", "{X}{B}{B}", "{W/U}". Empty
	// for lands and for placeholder / demo-seed cards. The S15
	// cost validator parses this at cast time into a ParsedCost.
	// Carried on every game.Card instance so the view layer can
	// surface it onto CardView.ManaCost without a round-trip back
	// to the cards index. Added in S15 sub-PR 1.
	ManaCost string

	// ProducedMana lists the mana colors this permanent can produce
	// via any of its mana abilities. Entries are uppercase single-
	// character letters from {"W","U","B","R","G","C"}. Empty for
	// non-producers. The S15 auto-tapper uses this to prune the
	// candidate set; basic lands get a synthetic mana ability
	// derived from their TypeLine regardless of what Scryfall says
	// here. Added in S15 sub-PR 1.
	ProducedMana []string

	// Colors is the card's printed color list — uppercase letters
	// from {"W","U","B","R","G"} — as Scryfall computes it (color
	// indicators and Devoid included). Empty means colorless OR
	// "not stamped" (tokens, test fixtures); HasColor / IsColorless
	// fall back to deriving colors from ManaCost in that case —
	// unless the card prints devoid, which makes an empty list
	// colourless (CR 702.114a, #2152, devoid.go). S20 targeting
	// predicates read this. Added in S20 sub-PR 1.
	Colors []string

	// ColorIdentity is the card's Commander colour identity (CR
	// 903.4) — uppercase letters from {"W","U","B","R","G"}, copied
	// verbatim from Scryfall's top-level `color_identity` at deck
	// import. Distinct from Colors: identity folds in mana symbols
	// in rules text, colour indicators, and — crucially — BOTH
	// faces of a double-faced card, which is why it is the only
	// colour data that survives Scryfall's null top-level
	// mana_cost / colors on a `transform` or `modal_dfc` record.
	//
	// Issue #276: commanderIdentityFor used to derive identity from
	// Effective().Colors, falling back to the printed mana cost.
	// Both are empty for a DFC commander, so the identity came back
	// empty and every "any colour in your commander's identity"
	// pipe (Command Tower, Arcane Signet, Fellwar Stone) skipped
	// narrowing and offered all five colours. deck/validate.go has
	// always read this field off cards.Card correctly — it simply
	// had no path onto game.Card. Empty for tokens and fixtures,
	// where the pre-#276 derivation still applies.
	ColorIdentity []string

	// StartingLoyalty is the printed loyalty a planeswalker enters
	// the battlefield with (CR 306.5b), parsed from Scryfall's
	// `loyalty` string at deck-import time. Zero for every other
	// card type, and for planeswalkers whose printed loyalty is
	// non-numeric (Chandra, Fire of Kaladesh's back face prints a
	// number, but X-loyalty walkers and tokens do not).
	//
	// This lives on the card — not in the effect catalog — because
	// it is printed data like Power / Toughness / ManaCost, not
	// card-effect data. Issue #274: while the only source was
	// effects.Spec.StartingLoyalty, every planeswalker outside the
	// opt-in catalog entered with zero loyalty counters and was
	// immediately moved to the graveyard by the CR 704.5i SBA.
	// The catalog value survives as a fallback for cards with no
	// printed data (tokens, fixtures) — see CatalogStartingLoyalty.
	StartingLoyalty int
	// StartingLoyaltyKnown, the bit that says a 0 here was set by a copy
	// exception, is in the bool block below (beside PrintedPTKnown).

	// Keywords are printed keyword abilities carried on the card
	// object itself rather than looked up in the catalog by oracle
	// ID. Tokens are the reason this exists: a token has no oracle
	// ID, so CatalogPrintedKeywords can never find it, and before
	// S21 every token's flying / deathtouch was cosmetic. The token
	// template declares them here and printedCharacteristic folds
	// them in, so the layer engine treats them like any other
	// printed keyword. Added in S21 sub-PR 1.
	//
	// Since #317 / #319 / #320 this is also the road ORDINARY cards
	// travel: the deck importer stamps Scryfall's `keywords` array
	// here (lowercased and filtered to the keywords the engine
	// enforces — see deck.printedKeywords and CanonicalKeyword).
	// Before that, a printed keyword only existed if someone had
	// hand-written a catalog Spec for the card, which left
	// vigilance, flash, flying and the rest inert on roughly 7,500
	// cards — the bird that tapped when it attacked, the flash
	// creature the server refused at instant speed. The catalog's
	// Spec.PrintedKeywords survives alongside it, merged and
	// deduped by printedCharacteristic, for cards that never go
	// through deck import.
	//
	// Empty for cards from neither source (test fixtures) and for
	// the ~78% of real cards that print no keyword at all.
	Keywords []string

	// AttractionLights are the numbers lit up on this printing of an
	// Attraction (CR 717.1), ascending, from Scryfall's
	// attraction_lights. Printing data like the image: two printings of
	// one Attraction can light different numbers, so the deck's chosen
	// printing decides them (ADR 0207 §3). Nil on every other card.
	AttractionLights []int

	// DeckChoices are the choices the card's owner made for this card
	// while building the deck (S82 seam S9-07, owner answer Q7 (a)): the
	// colours Cryptic Spires circles, the year The Generational
	// Historian names, the college and creature type The
	// Strixhaven-Lorwyn Rover picks. The deck list records them on the
	// card's row (deck/deck_choices.go) and the importer stamps them
	// here, in the order the card asks for them, normalised (a colour is
	// its WUBRG letter). They are the card's in every zone, like
	// CommanderColor (CR 903.4b), and never copiable values: a copy, a
	// token or a card no deck named has none. Immutable once stamped.
	DeckChoices []string

	// Printed is what the deck's chosen printing shows beyond its rules
	// text (S82 seam S7-10): its set, collector number, rarity, artist,
	// border, security stamp, watermark, frame and flavor text, from
	// the Scryfall record (ADR 0192: a deck names its printing). Read
	// by Un and playtest cards that ask about the physical card ("a
	// silver-bordered card", "a Secret Lair spell"). Never part of the
	// copiable values (CR 707.2 lists none of these), so a copy, a token
	// or a card the importer never saw has nil. Immutable once stamped:
	// share it, never write through it.
	Printed *PrintedFacts

	// PrintingOverride is what an effect has made this permanent's
	// printing show until end of turn: another artist's credit, another
	// set's expansion symbol (S82 seam S11-04, printing_override.go).
	// Laid over Printed by Facts. Battlefield state: cleared at the turn's
	// end and on any zone change (CR 400.7), never copiable (CR 707.2).
	PrintingOverride *PrintingOverride

	// HandModifier and LifeModifier are a vanguard card's printed hand
	// and life modifiers (CR 313.6, 313.7; S82 seam S7-20, ADR 0232),
	// stamped by the deck importer from Scryfall's hand_modifier and
	// life_modifier. They are characteristics (CR 109.3) that no effect
	// changes, read only off a vanguard in its owner's command zone
	// (vanguard.go). Zero on every other card.
	HandModifier int
	LifeModifier int

	// Stickers are the stickers on this object (CR 123, ADR 0208), in
	// the order they were put on. Plain data the layer pass reads
	// (sticker.go). Kept on a move between public zones and dropped on
	// a move to a hidden zone (CR 123.5, MoveCard); never part of the
	// copiable values (CR 123.1), so a copy or a token never has them.
	Stickers []PlacedSticker

	// GrantedAbilities are the catalog keys of ability bundles a
	// CR 707.9a copy effect granted to this object — Phantasmal
	// Image's "and it has 'when this creature becomes the target of a
	// spell or ability, sacrifice it'", Sakashima's "{2}{U}{U}:
	// return it".
	//
	// It sits here, in the flat printed fields, for the same reason
	// Keywords and TypeLine do: a granted ability is part of the
	// COPIABLE VALUES (CR 707.9a's second sentence), and
	// PrintedValues is the portable snapshot of exactly these
	// fields. CopiableValuesOf reads it, applyCopy writes it, and a
	// copy of a copy therefore inherits the grant with no code of its
	// own. CatalogKey folds it into the composite catalog key that
	// makes the abilities findable (copy_grants.go).
	//
	// Names, never closures, so the snapshot carries it and an undo
	// deep-copies it. Nil for every card that was never granted
	// anything, which is all of them but a handful.
	GrantedAbilities []string

	// LostKeywords are the printed keywords a copy exception took away:
	// "a copy of this creature, except it … loses soulbond" (Mirage
	// Phalanx, #5675). CR 707.9b makes the exception part of the
	// copiable values, so a copy of the copy lacks the keyword too. It
	// exists for ColorCDADropped's reason: the keyword also arrives
	// through the copied oracle ID's PrintedKeywords, where it cannot be
	// stripped from Keywords. Written by LoseCopiedKeyword and the copy
	// plumbing; read by printedInputsOf and PrintedKeywordsHonouringCopy.
	// Only the object's own printed keyword goes: a later effect can
	// still grant it. Carried by the snapshot; cleared when the object
	// becomes a new object.
	LostKeywords []string

	// CopyLostAbilities are rows of the object's own definition a copy
	// exception left out: "a token that's a copy of this, except it
	// doesn't have this ability" (Inchblade Companion, Mirrored Lotus's
	// reflect; S8-23, CR 707.9b). Copiable, so a copy of the copy lacks
	// them too; seeded into Characteristic.RemovedOwnAbilities as the
	// layer-0 baseline and honoured off the battlefield by the ability
	// key (catalogAbilityKeyOf). Carried by the snapshot; cleared when
	// the object becomes a new object.
	CopyLostAbilities []OwnAbilityRemoval

	// PerpetualKeywords are keyword abilities an effect gave this CARD
	// "perpetually" (ADR 0099 amendment 2026-11-24, #5948: Pearl
	// Collector's "another target creature perpetually gains
	// lifelink"). A perpetual change belongs to the card, not to the
	// object: it follows the card into every zone and through every zone
	// change, so CR 400.7's resets (MoveCard) leave it alone. It is read
	// into the card's printed baseline (printedInputsOf), so the layer
	// pass starts from it on the battlefield, the view shows it in a hand
	// or a graveyard, and a later effect can still remove it the way it
	// removes a printed keyword. Not a copiable value: a copy effect
	// copies what the copied card prints and what other copy effects
	// changed (CR 707.2), and a copy effect applied to THIS card leaves
	// its own perpetual change in place, because the change is the
	// card's. Carried by the snapshot.
	PerpetualKeywords []string

	// Perpetual are the CARD's other perpetual changes (S7-04, #6479):
	// "perpetually gets +X/+Y", "perpetually loses all abilities",
	// "perpetually gains '<text ability>'", types, colours and base
	// power and toughness, each a Mod from the scoped-effect vocabulary
	// with its timestamp (perpetual.go). Like PerpetualKeywords it
	// follows the card into every zone, is not a copiable value and is
	// carried by the snapshot. Replaced, never written through, so Clone
	// shares nothing it could change.
	Perpetual []PerpetualMod

	// TextBox is the text box this permanent has when it is not its own
	// (CR 612.5, ADR 0160): the result of the textBox records, written
	// by materialiseTextBoxesLocked and read by catalogKeyOf and the
	// layer-0 keyword merge. Derived, never persisted — a restore
	// rebuilds it from ScopedEffects — and cleared on every battlefield
	// exit (CR 400.7). IMMUTABLE once set: replaced, never written
	// through, so Clone shares the pointer.
	TextBox *TextBoxValues

	// TextWords is the word substitution this object's text is under
	// (CR 612.2; ADR 0160's 2026-10-15 amendment): the result of the
	// changeText records, written by materialiseTextWordsLocked for a
	// permanent and for a spell on the stack, and read through
	// TextColor / TextSubtype, the layer pass's baseline and the
	// targeting walk's lens. Derived, never persisted — a restore
	// rebuilds it from ScopedEffects — and cleared on every zone change
	// (CR 400.7). IMMUTABLE once set: replaced, never written through,
	// so Clone shares the pointer.
	TextWords *TextWords

	// wordLens is the text of the object JUDGING this card, lent to a
	// value copy by ThroughTextOf so a colour or subtype predicate reads
	// its word as that object's text says it (HasColorWord,
	// HasSubtypeWord). Set only on a copy handed to a predicate — never
	// on a card in a zone — and so never persisted or cloned.
	wordLens *TextWords

	// ptAnywhere is this card's power and toughness where it sits, one
	// reading per face, with its own characteristic-defining abilities
	// applied (CR 604.3), lent to a value copy by withPTAnywhereLocked so
	// a cast permission's "power or toughness N or less" clause
	// (PermissionFilter.PowerOrToughnessCapped, #4964) can judge a `*/*`
	// card in a graveyard without the game. Set only on a copy handed to
	// a permission lookup — never on a card in a zone (MoveCard clears it
	// all the same) — and so never persisted. Nil on every card without
	// such an ability, which reads its printed numbers.
	ptAnywhere []ptReading

	// ColorCDADropped lives in the bool block at the end of Card, for alignment.

	// NeedsEffect lives in the bool block at the end of Card, for alignment.

	// ManaAbilities are mana abilities carried on the card object,
	// for the same reason as Keywords: a Treasure token's "{T},
	// Sacrifice this artifact: Add one mana of any color" can't come
	// from a catalog lookup. ManaAbilitiesForCard prefers these over
	// the catalog and the synthetic basic-land shape. Added in S21
	// sub-PR 1.
	ManaAbilities []ManaAbilityShape

	// ActivatedAbilities are CR 602 activated abilities carried on
	// the card object — the third and last of the catalog hooks a
	// token can't reach, since all three key on oracle ID. Food,
	// Clue and Blood tokens are defined entirely by their activated
	// ability ("{2}, Sacrifice this artifact: Draw a card"), so
	// without this they'd be blank artifacts. ActivatedAbilitiesForCard
	// prefers these over the catalog. Added in S21 sub-PR 4.
	ActivatedAbilities []ActivatedAbilityShape

	// Owner is the player who brought this card to the game. Ownership
	// is fixed at deck-build time and changes only through an ante card
	// (CR 407.3: Timmerian Fiends' exchange, ownership_exchange.go).
	Owner uuid.UUID

	// Controller is the player who currently controls the card. May
	// differ from Owner for stolen permanents, Control Magic effects,
	// etc. Always equal to Owner for cards not on the battlefield.
	Controller uuid.UUID

	// Tapped lives in the bool block at the end of Card, for alignment.

	// BattleX, BattleY are the normalised position of a card on the
	// battlefield, as fractions of the battlefield area (each in the
	// range [0, 1]; the server clamps on write). Only meaningful on the
	// battlefield — cleared when the card leaves, alongside Tapped and
	// Counters. Normalised so a rendering resolution change doesn't
	// invalidate saved snapshots. Cards entering the battlefield
	// default to (0, 0) until the client stamps a drag-release.
	BattleX float64
	BattleY float64

	// Counters is a generic per-card counter map (+1/+1, -1/-1, loyalty,
	// charge, fade, etc.). nil means no counters. S02 does not interpret
	// counters; they're just storage until rules enforcement grows.
	Counters map[string]int

	// CounterStampedAt is the CR 613.7c timestamp of each KEYWORD
	// counter kind on this object (CR 122.1b, ADR 0101): the moment the
	// most recent counter of that kind was put on it. Removing counters
	// does not change it; the entry goes when the kind's last counter
	// does. Written only by applyCounterByLocked (stampKeywordCounter),
	// cleared wherever Counters is, and not a copiable value (CR 707.2).
	// nil means no keyword counter has been stamped — an unstamped one
	// is ordered at the permanent's own timestamp.
	//
	// #3862: it also holds, under a "<kind>>=<n>" key, the moment the
	// count of a kind reached a threshold a static declares
	// (StaticAbility.StartsAtCounters, counter_thresholds.go) — Idol of
	// False Gods' eighth +1/+1 counter. Written by
	// stampCounterThresholdsLocked beside the keyword stamp; the key
	// cannot be a keyword counter kind, so the two readers never meet.
	CounterStampedAt map[string]int64

	// IsCommander lives in the bool block at the end of Card, for alignment.

	// AttackingTarget is the player ID this card has been declared to
	// attack. uuid.Nil means "not declared as attacker". Set by
	// DeclareAttacker, cleared by ClearCombat or zone exit. Only
	// meaningful on the battlefield. Added in S08.
	AttackingTarget uuid.UUID

	// BlockingTarget is the attacker instance ID this card has been
	// declared to block. uuid.Nil means "not declared as blocker".
	// Set by DeclareBlocker, cleared by ClearCombat or zone exit.
	// Only meaningful on the battlefield. Added in S08.
	//
	// Since #1706 it is the FIRST attacker this card blocks: a creature
	// that can block more than one (BlockCapacity) keeps the rest, in
	// declaration order, in AlsoBlocking. Every "is it blocking" reader
	// keeps reading this field; a reader that asks WHICH attackers
	// reads BlockedAttackers.
	BlockingTarget uuid.UUID

	// AlsoBlocking is every attacker this card blocks after
	// BlockingTarget (CR 509.1a/b, #1706) — Palace Guard's second and
	// third. Nil for every ordinary blocker, and always nil when
	// BlockingTarget is uuid.Nil: the two are written and cleared
	// together (setBlockingSet, clearBlocking).
	AlsoBlocking []uuid.UUID

	// MarkedBySource is the per-SOURCE split of DamageMarked (#6209):
	// how much damage each source has marked on this creature right now,
	// in the order it was marked. Read by Ogre Enforcer's "can't be
	// destroyed by lethal damage unless lethal damage dealt by a single
	// source is marked on it"; see single_source_lethal.go for how it is
	// maintained and why the turn's damage tally is the wrong record for
	// that question. Cleared with DamageMarked, and never totalling more
	// than it. Only meaningful on the battlefield. Additive in the
	// snapshot: a file written before it restores an empty split, which
	// reads as "nobody has marked lethal damage on its own" — weaker,
	// never stronger.
	MarkedBySource []SourceMark

	// Goads is every player who has goaded this creature and whose goad
	// has not ended, one entry per goader, oldest goad first (#1598,
	// CR 701.15c). Nil means "not goaded". Each goaded creature attacks
	// each combat if able and attacks a player other than that goader
	// if able (CR 701.15b), and since #1571 those requirements are
	// enforced (attack_requirements.go) — two per entry, so a creature
	// goaded by two players must attack a player who goaded it neither
	// time if it can. Each entry ends as ITS goader's next turn begins
	// (CR 701.15a, sweepExpiredGoadsLocked); a second goad by the same
	// player refreshes that entry rather than adding one. Written only
	// through goadLocked / clearGoadsLocked (goad.go). Cleared on zone
	// exit alongside Tapped / AttackingTarget. Added in S10 as a single
	// GoadedBy ID.
	Goads []Goad

	// PhasedOutBy is the player who controlled this permanent AT THE
	// MOMENT IT PHASED OUT (CR 702.26a), and it is meaningful only
	// while the card sits in Game.PhasedOut. uuid.Nil on every
	// phased-in permanent.
	//
	// Not Controller, and not derivable from it: CR 502.1 phases in
	// "all phased-out permanents that the active player controlled
	// when they phased out", and CR 702.26f lets a control-changing
	// continuous effect expire while a permanent is phased out. An Act
	// of Treason creature phased out under YOUR control phases in
	// during YOUR untap step even though control has reverted by then.
	//
	// See phasing.go and ADR 0084. Added in S46 (#1199).
	PhasedOutBy uuid.UUID

	// PhaseInLockedBy names the object whose presence on the
	// battlefield is this phase-out's duration — Oubliette's "phases
	// out until this enchantment leaves the battlefield", Out of
	// Time's "phase out until this enchantment leaves the
	// battlefield".
	//
	// uuid.Nil is ordinary phasing: the permanent phases in during its
	// controller's next untap step (CR 502.1). Set, it phases in the
	// moment the named object stops being on the battlefield, which is
	// what the cards do — Out of Time's whole point is that the
	// creatures come back at once when the last time counter goes,
	// mid-turn.
	//
	// See phasing.go and ADR 0084. Added in S46 (#1199).
	PhaseInLockedBy uuid.UUID

	// PhaseInBarredBy, PhaseInBarredEpoch and PhaseInBarredFor are
	// "It can't phase in for as long as you control this Saga" (The
	// Phasing of Zhalfir, #5664): the object whose control is the
	// duration, the ObjectEpoch it had when the effect began (CR 400.7:
	// one that left and came back is a new object), and the player who
	// must still control it.
	//
	// Unlike PhaseInLockedBy this is a prohibition, not a clock. While
	// it holds, the permanent is skipped by the untap step's phase-in
	// (CR 502.1) and by everything else that would phase it in. When
	// it ends (the source leaves, phases out or changes controller)
	// nothing phases in on the spot: the permanent is back on the
	// ordinary clock and phases in during the next untap step of the
	// player it phased out under. A duration that has ended does not
	// start again (CR 611.2b), so sweepPhaseInBarsLocked clears the
	// three fields as soon as it sees the condition false.
	//
	// uuid.Nil in PhaseInBarredBy is "no such effect". Meaningful only
	// while the card sits in Game.PhasedOut. See phasing.go.
	PhaseInBarredBy    uuid.UUID
	PhaseInBarredEpoch int
	PhaseInBarredFor   uuid.UUID
	// PhaseInBarredThroughPlayer and PhaseInBarredThroughTurn are "Until the
	// end of your next turn, they can't phase in" (Teferi, Timeless Voyager's
	// -8): the player whose turn ends the bar and that player's TurnsBegun
	// count for the turn it ends with. The permanent stays out while the
	// player has begun fewer turns than that, and through that turn itself;
	// once it is over the bar is gone and the permanent is back on the
	// ordinary clock (CR 502.1). uuid.Nil is "no such effect". Additive.
	PhaseInBarredThroughPlayer uuid.UUID
	PhaseInBarredThroughTurn   int

	// PhaseInOnVisitRollBy and PhaseInOnVisitRollAtMost are "phases out
	// until you roll <n> or less while rolling to visit your Attractions"
	// (Ferris Wheel, S9-03, dice_visit_phase.go): off the untap step's
	// clock (CR 502.1), the permanent phases in when that player's roll to
	// visit has a result of at most n. uuid.Nil is no such effect.
	// Meaningful only while the card sits in Game.PhasedOut.
	PhaseInOnVisitRollBy     uuid.UUID
	PhaseInOnVisitRollAtMost int
	// PhaseInBarredWhileTapped lives in the bool block at the end of
	// Card, for alignment.

	// DamageMarked is the damage currently noted on the creature this
	// turn, used by the lethal-damage state-based action (CR 704.5g).
	// Combat damage and direct-damage spells (resolved manually) write
	// into this field; the cleanup-step turn-based action zeroes it.
	// Only meaningful for creatures on the battlefield. Added in S13.1.
	DamageMarked int

	// damageInstance and damageInstanceMarked are what the latest damage
	// instance (DamageInstance, damage_instance.go) marked on this
	// creature: the instance's ID and how much of DamageMarked it wrote.
	// Heal-on-damage (heal_damage.go, Wolverine, Fierce Fighter) reads
	// them so simultaneous damage is not "damage already dealt". Not in a
	// snapshot; cleared with DamageMarked. Added in #4614.
	damageInstance       DamageInstance
	damageInstanceMarked int

	// RegenerationShields is how many regeneration shields (CR
	// 701.19a) this permanent is carrying. Each one replaces the next
	// destruction of this permanent THIS TURN — tap it, remove all
	// damage from it, remove it from combat — and is used up doing so.
	// Cleared by the cleanup step alongside DamageMarked, and by the
	// battlefield exit, because a shield belongs to the permanent that
	// was given one and the card in the next zone is a new object
	// (CR 400.7).
	//
	// A COUNT rather than a flag because "regenerate it twice" is two
	// shields and survives two destructions (CR 701.19a's "the next
	// time"), and a count rather than a Duration-scoped entry
	// (ADR 0063) because a shield is not a continuous effect: it
	// changes no characteristic, it is consumed rather than expiring
	// when it applies, and it belongs to ONE object — which is exactly
	// what a per-object integer says. The engine reads it from one
	// place, the CR 701.19 built-in replacement in
	// builtin_replacements.go. See regeneration.go.
	//
	// It is NOT a counter (CR 122): nothing that reads, removes,
	// doubles or proliferates counters may see it, so it deliberately
	// does not live in Card.Counters. Added in #667.
	RegenerationShields int

	// RegenerationCounterShields is how many of RegenerationShields carry
	// Skeleton Scavengers' rider, "When it regenerates this way, put a
	// +1/+1 counter on it": the shield an activation of that ability
	// created. A shield that is used up while any are left is read as one
	// of them (the controller may choose which replacement to apply, and
	// takes the counter), and the regeneration's EventRegenerated then
	// carries Amount 1 for the card's trigger to read. Never above
	// RegenerationShields; cleared with them (the cleanup step and the
	// battlefield exit). Not a counter (CR 122). Added in S82 OLD b748.
	RegenerationCounterShields int

	// RegenerationDrawers are the players Soldevi Sentry's shields name:
	// "{1}: Choose target opponent. Regenerate this creature. When it
	// regenerates this way, that player may draw a card." One entry per such
	// shield, in the order the shields were made; a shield that is used up
	// while any are left is read as the first of them, and the regeneration's
	// EventRegenerated then carries that player as its Target. At most
	// RegenerationShields long; cleared with them (the cleanup step and the
	// battlefield exit). Added in S82 OLD b814.
	RegenerationDrawers []uuid.UUID

	// FaceDown lives in the bool block at the end of Card, for alignment.

	// KnownBy is the per-instance "who currently knows this card's
	// identity" set (S13.5). Sticky across zone moves: once a player
	// sees a card face-up, they stay in the set until a knowledge-
	// clearing event (shuffle, mulligan-into-library, library-bottom)
	// removes them. Initialised always-non-nil by NewCard so the
	// helpers don't have to allocate defensively. Drives the hub
	// filter's per-viewer redaction in S13.5.
	KnownBy map[uuid.UUID]bool

	// EnteredBattlefieldAt is the Unix-nano timestamp when the card
	// most recently entered the battlefield. Drives the S16 layer-
	// engine's CR 613 timestamp-ordering: when two static abilities
	// affect the same characteristic, the one whose source has the
	// earlier timestamp applies first. Stamped by the layer listener
	// on every EventZoneMove with NewZone == battlefield; cleared
	// (zeroed) on battlefield-leave so a re-entered permanent gets
	// a fresh timestamp. Zero ⇒ never on the battlefield in this
	// game's lifetime. Added in S16 sub-PR 3.
	EnteredBattlefieldAt int64

	// EntryOrdinal orders battlefield ENTRIES (ADR 0109 §8): taken
	// from Game.entryOrdinalSeq once per move that puts permanents onto
	// the battlefield, so every card one simultaneous entry puts there
	// shares it (a Replenish) and every later entry has a strictly
	// larger one. EnteredBattlefieldAt cannot answer that question — it
	// is a wall clock, neither unique nor shared by a simultaneous
	// move.
	//
	// Its reader is the world rule (CR 704.5k): the world permanent
	// that has had the supertype for the shortest time is the one that
	// entered most recently, since nothing grants the supertype, and a
	// tie for it puts them all into their owners' graveyards. Zeroed
	// when the permanent leaves, with EnteredBattlefieldAt. Zero on the
	// battlefield means "never stamped": a permanent restored from a
	// file written before the field existed, which the world rule then
	// orders by EnteredBattlefieldAt, or a test fixture pushed straight
	// onto the slice.
	EntryOrdinal int64

	// ObjectEpoch counts how many times this card has changed zones,
	// and so is the identity of the OBJECT rather than of the card
	// (CR 400.7: "an object that moves from one zone to another
	// becomes a new object with no memory of its previous
	// existence"). Bumped once per move in MoveCard — every zone
	// change, in both directions, because the rule has no exceptions
	// — and it never resets: an epoch is a serial number, not a
	// count of anything a player can see.
	//
	// The engine keeps several per-object registries keyed by
	// instance ID, which is the CARD's identity and survives a zone
	// change. Those that must forget are dropped at the one
	// battlefield exit (battlefield_exit.go). TurnTally's per-ability
	// counts could not be, because the CR 732 loop breaker shares
	// their key and a blink loop would reset its own run every
	// iteration (#936) — so they are keyed by (instance, epoch)
	// instead: the returning object reads a key nothing has written,
	// while the breaker keeps counting the card. See
	// ObjectTallyKey in turn_tally.go.
	//
	// Not a characteristic and not on the wire: nothing renders it
	// and no rule reads the number itself, only whether two readings
	// of it are equal.
	ObjectEpoch int

	// TurnOvers counts how many times this card has turned over in
	// place on the battlefield — transformed or converted (CR 701.27a,
	// 701.28a; ADR 0152 §3). turnOverInPlaceLocked is its one writer.
	//
	// It is CR 701.27f / 701.28e's memory: an ability of a permanent
	// that tries to transform or convert it does so only if the
	// permanent "hasn't transformed or converted since the ability was
	// put onto the stack" (for a delayed trigger, since it was
	// created). StackItem.SourceTurnOvers and
	// DelayedTrigger.SourceTurnOvers record this count at that moment,
	// and effects.TransformThis / ConvertThis do nothing once it has
	// moved. A face check cannot answer the question when the permanent
	// has turned over twice since.
	//
	// Never reset, like ObjectEpoch: a zone move is a new object
	// (CR 400.7), which the SourceObject check already answers, and only
	// whether two readings are equal matters. Zero in a restore point
	// written before the field existed, and so on every item stamped
	// then: the two still agree.
	TurnOvers int

	// Sprocket is the sprocket (1, 2 or 3) a Contraption was assembled
	// onto (contraptions.go); 0 for every other object and for a
	// Contraption that reached the battlefield some other way. A
	// Contraption on the sprocket its controller's crank counter moves
	// to may be cranked. Not a characteristic and not copiable.
	Sprocket int

	// HauntedID and HauntedEpoch are haunt's link (CR 702.55b, #6083): set
	// on a card a haunt ability exiled, they name the OBJECT it haunts —
	// the creature the ability targeted, at the epoch it had then (an
	// instance ID survives a zone change; CR 400.7). HauntingEpoch is this
	// card's own ObjectEpoch as it arrived in exile, so the link holds only
	// for that object: a card that leaves exile and comes back haunts
	// nothing. Written once by HauntForEffect, never in place; uuid.Nil is
	// no link. See haunt.go.
	HauntedID     uuid.UUID
	HauntedEpoch  int
	HauntingEpoch int

	// ControlledSinceUpkeep is the value of the controller's
	// Player.UpkeepsBegun when this permanent last came under that
	// player's control: as it entered the battlefield, and at each
	// control change the layer pass materialises (ADR 0108 §5, #1888).
	//
	// It is the whole of echo's "came under your control since the
	// beginning of your last upkeep" (CR 702.30a): that holds when
	// ControlledSinceUpkeep >= UpkeepsBegun - 1, read at the trigger
	// and again on resolution (CR 603.4) — see
	// CameUnderControlSinceLastUpkeepForEffect. It counts upkeeps, not
	// turns, so a skipped upkeep is not a "last upkeep".
	//
	// Meaningful on the battlefield only; every entry overwrites it.
	ControlledSinceUpkeep int

	// UntappedAsTurnBeganSeq is the Turn.Seq of the turn this permanent
	// was on the battlefield and untapped as it began, before that turn's
	// untap step (S82, Rasputin Dreamweaver's "if Rasputin started the
	// turn untapped"). stampUntappedAsTurnBeganLocked writes it with
	// Power Surge's land count. Zero, or any other turn's number, is
	// "did not start this turn untapped": a permanent that was tapped,
	// or was not on the battlefield, as the turn began. Cleared when the
	// permanent leaves (CR 400.7), so a permanent that returns this turn
	// is a new object that did not start the turn at all.
	UntappedAsTurnBeganSeq int

	// SummonedThisTurn and MarkedLethalByDeathtouch live in the bool
	// block at the end of Card, for alignment.

	// Layout is Scryfall's printing layout, copied verbatim at deck
	// import: "normal", "transform", "modal_dfc", "adventure",
	// "split", "prepare", … The cast path branches on it to decide
	// what a face CHOICE means — see CastableFaces and faceOnResolve
	// in face.go. Empty for tokens, fixtures and the demo seed,
	// which are all single-faced. Added by ADR 0034.
	Layout string

	// Faces is every printed face of a multi-face card, front first.
	// nil for the ~33,000 single-faced oracle IDs, which keep the
	// pre-ADR-0034 behaviour to the byte.
	//
	// The flat printed fields above (Name, TypeLine, ManaCost,
	// Colors, Power, Toughness, StartingLoyalty) are the
	// MATERIALISATION of Faces[ActiveFace], not an independent copy
	// of Scryfall's top-level record. That is deliberate: making
	// them methods would have rewritten 293 TypeLine: struct-literal
	// sites and 389 Card{} literals, whereas leaving them as fields
	// means all 74 Is*() call sites keep compiling and START being
	// right, since "the characteristics of the face that's currently
	// up" is exactly CR 712.8a.
	Faces []Face

	// ActiveFace indexes Faces.
	//
	// INVARIANT: the flat printed fields equal Faces[ActiveFace].
	// Maintained by SetFace and by nothing else — never assign this
	// field directly, or the card desynchronises and no test will
	// catch it. AssertFaceInvariant (face_test.go) walks a finished
	// game and checks exactly this.
	ActiveFace int

	// Meld is the printed meld data of a meld card (CR 712.4, ADR 0145):
	// the combined back face its meld pair forms. Stamped at deck import
	// from the Scryfall record's meld_result part and never written
	// after, so it is the CARD's, not the object's: a copy effect does
	// not copy it (PrintedValues has no slot for it) and a Clone copying
	// Urza, Lord Protector is not a meld card (CR 701.42b). nil on every
	// other card. See meld.go.
	Meld *MeldPrint

	// StickerSheet is set only on the pseudo-card the deck importer
	// hands the game for one sticker sheet (ADR 0208 §2): seatDeckCard
	// turns it into Player.StickerSheetPool and the card itself goes
	// nowhere. Nil on every card in any zone.
	StickerSheet *StickerSheet

	// MeldedFrom is the two cards a MELDED permanent is (CR 712.4a): the
	// object on the battlefield is one permanent with the combined back
	// face's characteristics, and these are the cards that represent
	// it, as they sat in exile when they were melded. Empty on every
	// other object. MoveCard splits it back into these two cards when
	// it leaves the battlefield (CR 712.21). See meld.go.
	MeldedFrom []Card

	// MergedFrom is every component of a MERGED (mutated) permanent,
	// topmost first (CR 730.2, 702.140c; ADR 0223). The entry whose
	// InstanceID is this permanent's own stands for the card the
	// permanent was before it first merged; every other entry is a card
	// or token that merged into it, as it sat on the stack. Empty on
	// every other object. The flat printed fields are the topmost
	// component's plus every other component's abilities (mutate.go),
	// and MoveCard splits the permanent back into these components when
	// it leaves the battlefield (CR 730.3).
	MergedFrom []Card

	// Underneath is the pile of cards underneath this object (S82 GAP10
	// seam S10-12, ADR 0235): Mountain Mover's "put a Mountain card from
	// outside the game underneath it", the artifact Weaponized Scrap's
	// upgrade covers. The cards are in no zone (CR 400.1 names none for
	// them): nothing reads them as cards in a zone, no rule sees them, and
	// nothing targets or counts them. The pile goes wherever this card goes
	// ("Anywhere this card goes, cards underneath it also go"): MoveCard
	// leaves it on the card. Only an effect that says so takes it off
	// (TakeUnderneathForEffect, PutUnderneathOntoBattlefieldForEffect).
	// Bottom of the pile first. Empty on every other object.
	Underneath []Card

	// MeldSplitFrom is, on the card that carried a melded permanent's
	// identity as it left the battlefield, the OTHER card that permanent
	// became (CR 712.21c): "if an effect can find the new object that a
	// melded permanent becomes as it leaves the battlefield, it finds
	// both cards". An effect that tracked the permanent by ID finds the
	// carrier; this is how it finds the second card. Written by MoveCard
	// as it splits the permanent and cleared by the carrier's next move,
	// so it names the partner only while both are where the split left
	// them. Zero on every other card. See meld.go.
	MeldSplitFrom ObjectRef

	// SplitSiblings are the other cards of the melded or merged permanent
	// this card was part of as it left the battlefield (CR 712.21c,
	// 730.3c), as the objects the split made. On every card of it, unlike
	// MeldSplitFrom, so the rest are found when one has moved on (#9409).
	// Written as MoveCard splits the permanent, cleared by this card's
	// next move. Empty on every other card. See split_siblings.go.
	SplitSiblings []ObjectRef

	// BaseController is the controller this permanent reverts to when
	// every control-changing continuous effect on it ends (CR 613.1b)
	// — the player who controlled it when it entered the
	// battlefield.
	//
	// Captured LAZILY by the layer recompute (which runs before
	// anything can read a control-changed value, because every
	// battlefield entry bumps the layer version) and cleared by
	// MoveCard on battlefield exit, so it is zero exactly when "the
	// current controller IS the base" holds. That is why no write
	// site had to learn about it: all ~15 places that assign
	// Card.Controller do so as a permanent ENTERS, before the
	// capture.
	//
	// Meaningless off the battlefield. Added in S24 with the layer-2
	// control change (Mind Control).
	BaseController uuid.UUID

	// AttachedTo is the CR 301.5c / CR 303.4 attachment relation,
	// stored on the ATTACHED object (the Equipment or the Aura) and
	// pointing at its host. Zero value (Kind == "") means
	// "unattached", which is every card in every zone but a handful
	// of battlefield permanents.
	//
	// TargetRef rather than a bare uuid.UUID because a Curse
	// enchants a PLAYER and an Aura or Equipment enchants a CARD,
	// and player IDs and card instance IDs are both UUIDs with
	// nothing to tell them apart. TargetRef already carries that
	// discrimination, it is already what the targeting pipeline
	// produces, and it is already on the wire as TargetRefView — so
	// the aura attach path assigns item.Targets[0] verbatim.
	//
	// A VALUE type, not a pointer, deliberately: cloneCard starts
	// `out := c` and deep-copies only the slice / map fields by
	// hand, so a pointer here would alias between the live game and
	// every undo snapshot. Same reason AttackingTarget /
	// BlockingTarget are uuid.Nil-sentinel values (and why cloneCard
	// copies Goads by hand).
	//
	// Cleared on battlefield exit by MoveCard alongside Tapped and
	// the combat relations. The REVERSE direction (a host that
	// left) is not swept eagerly — a dangling ref fails the CR
	// 704.5m/n state-based action on the next pass, which is
	// exactly why those rules are state-based actions. Added in
	// S24, per ADR 0036 decision 1.
	AttachedTo TargetRef

	// AttachedAt is the CR 613.7e timestamp: an Equipment's or
	// Aura's continuous effect gets a NEW timestamp when it becomes
	// attached, not the one it got when it entered the
	// battlefield. The layer engine prefers this over
	// EnteredBattlefieldAt when non-zero. Zero means "not attached"
	// (or attached before this field mattered), and the engine
	// falls back to the entry stamp.
	//
	// Unobservable for every card in S24's first cut — every
	// attachment static in the catalog is a layer 6 grant or a 7c
	// modify, and both are commutative. It exists so that the first
	// 7b "set" that meets a 7c "modify" is right by construction.
	// Added in S24, per ADR 0036 decision 2.
	AttachedAt int64

	// AttachedEpoch is the host's Card.ObjectEpoch at the moment of the
	// attach (ADR 0154 decision 3, CR 400.7): which OBJECT of the host the
	// link was made to, since an instance ID survives a zone change.
	// attachmentLegalLocked reads it for an off-battlefield host always
	// (the creature card in a graveyard an Animate Dead enchants), and for
	// a battlefield host when AttachedPinned is set (#3159, the 2026-10-14
	// amendment): a host that left and came back with the same instance ID
	// inside one resolution is a new object the attachment was never
	// attached to (CR 303.4c, CR 301.5c).
	//
	// Set by AttachForEffect and cleared wherever AttachedTo is.
	//
	// AttachedPinned (in the bool block at the end of Card) says the
	// epoch was recorded. It is a separate flag because epoch 0 is a real
	// epoch (a card that has never moved), so a zero AttachedEpoch cannot
	// mean "not recorded": a link set by hand (a fixture) or restored from
	// a file written before #3159 is unpinned and keeps the old behaviour.
	AttachedEpoch int

	// EnchantReturned is the creature the resolution of Animate Dead's
	// enters trigger put onto the battlefield (instance and epoch): the
	// "creature put onto the battlefield with this Aura" the swapped
	// clause names (EnchantSwapped, in the bool block below; ADR 0154
	// decision 4). Zero when nothing came back. Cleared with
	// EnchantSwapped at both CR 400.7 sites.
	EnchantReturned ObjectRef

	// FaceTurnedAt is the CR 613.7f timestamp: "a permanent receives
	// a new timestamp each time it turns face up or face down". The
	// layer engine orders this permanent's own static abilities by
	// the LATEST of EnteredBattlefieldAt, AttachedAt and this
	// (layerTimestamp), so a morph turned face up applies its statics
	// after everything already on the battlefield.
	//
	// A third field rather than a re-stamp of EnteredBattlefieldAt,
	// because that one is also the permanent's IDENTITY pin — every
	// "until end of turn" and control effect is keyed on
	// (InstanceID, EnteredBattlefieldAt), and CR 708.8 says turning
	// face up is not a new object — and it drives summoning
	// sickness's "entered this turn". Stamped by turnFaceUpLocked and
	// TurnFaceDownForEffect (both directions, #1271), zeroed on
	// battlefield exit, carried by clone and snapshot. Zero means
	// "never turned since it entered".
	FaceTurnedAt int64

	// SuspectedAt is the CR 613.7 timestamp the suspected designation's
	// menace and can't-block grants are ordered at in layer 6: the moment it BECAME
	// suspected, so a "loses all abilities" older than the designation
	// leaves the menace and one newer takes it away. Zero on a card
	// that is not suspected, and on one restored from a point written
	// before this field, in which case the grant falls back to the
	// permanent's own timestamp.
	SuspectedAt int64
	// PairedWith is the creature this one is paired with by a soulbond
	// ability (CR 702.95b, #5675): the partner's InstanceID, and
	// uuid.Nil for an unpaired creature. The link is written on BOTH
	// creatures by PairForEffect and by nothing else, and read through
	// PairedPartner, which answers nothing for a half-link. It is
	// cleared on this card at both CR 400.7 sites and on the pair by
	// the sweep at the end of the layer recompute, when either creature
	// has changed controller, stopped being a creature or left the
	// battlefield (CR 702.95e, soulbond.go). A status, not a
	// characteristic: CopiableValuesOf never reads it (CR 707.2).
	// Carried by clone and the snapshot.
	PairedWith uuid.UUID
	// EncodedAt is the CR 613.7 timestamp of EncodedOn's grant: the
	// moment the card was encoded, which is when its static ability
	// (CR 702.99a's second) began to function in exile. Zero beside a
	// zero EncodedOn.
	EncodedAt int64
	// NamedTribe is the creature type chosen for this permanent by an
	// "as this enters, choose a creature type" instruction (CR
	// 614.12) — Cavern of Souls, Door of Destinies, Vanquisher's
	// Banner, Adaptive Automaton. Empty means no type has been
	// chosen, which is both "this card has no such instruction" and
	// the transient state between the permanent entering and its
	// controller answering the prompt.
	//
	// Per-INSTANCE, not per-card: two Caverns name two different
	// tribes, and the static abilities that read it take the source
	// card, never the catalog Spec. It is the first piece of chosen
	// state the engine keeps on a permanent, which is why it is a
	// plain string rather than a map — a second one (a named colour,
	// for Iona or Painter's Servant) can be a second field, and a
	// map would only pay for itself at four or five.
	//
	// Cleared when the permanent leaves the battlefield, alongside
	// Tapped and Counters: a Cavern that is bounced and replayed
	// chooses again (CR 614.12 fires on each entry). Added in S26.
	NamedTribe string

	// ChosenColor is the colour chosen for this permanent by an "as
	// this enters, choose a color" instruction (CR 105.4) — Coldsteel
	// Heart, Heraldic Banner, the Thriving lands. One uppercase letter
	// (W/U/B/R/G), or empty when none has been chosen. Same lifecycle
	// as NamedTribe: per instance, carried by the snapshot, cleared
	// when the permanent leaves the battlefield. Added for #742; see
	// color_choice.go.
	ChosenColor string

	// CommanderColor is the colour its owner chose for this commander
	// before the game began, for a card that prints "If <this> is your
	// commander, choose a color before the game begins. <This> is the
	// chosen color." (CR 903.4b, commander_color.go). One uppercase
	// letter, or empty when no choice was made (not a commander, or no
	// such ability). Like IsCommander it is an attribute of the card and
	// survives every zone change; it is never copied (CR 707.2), so a
	// copy of the card is not that colour.
	CommanderColor string

	// RememberedChoice is a choice the card's own text remembers across
	// its faces and zones (S82 GAP11 seam S11-10, #6479): The Battle of
	// Dragon Brothers' "When this enters, choose Bolas or Ugin" read by
	// its back face's "I — (Bolas)" and "I — (Ugin)" chapters after the
	// battle was exiled and cast transformed (CR 310.11b). It is written
	// as the modal ability that makes the choice is put on the stack
	// (ModeSpec.RememberAs, CR 700.2b), so a later choice replaces it.
	// Like CommanderColor it is an attribute of the card: it survives
	// every zone change and is never copied (CR 707.2). Empty is no
	// choice made.
	RememberedChoice string

	// CommanderOf is the player whose commander this card is when that
	// player does not own it (S82 GAP10 seam S10-03, owner answer Q27:
	// Barce, Friend Finder's "you may put it into your command zone. It
	// replaces one of your commanders" makes a creature another player
	// owns that player's commander; ownership does not change). Nil is
	// its owner's, which is every commander but those. An attribute of
	// the card like IsCommander (CR 903.3): it survives every zone change
	// and is never copied. Read through CommanderPlayer.
	CommanderOf uuid.UUID

	// ChosenPlayer is the player chosen for this permanent by an "as
	// this enters, choose a player" instruction (CR 614.12) —
	// True-Name Nemesis. uuid.Nil when none has been chosen, which is
	// both "this card has no such instruction" and the window between
	// the permanent entering and its controller answering the prompt.
	//
	// Same lifecycle as NamedTribe and ChosenColor: per INSTANCE (two
	// Nemeses name two different players), carried by the snapshot and
	// by clone, and cleared when the permanent leaves the battlefield
	// (CR 400.7) — a Nemesis that is bounced and recast chooses again,
	// and one in a graveyard is protected from nobody.
	//
	// NOT a copiable value (CR 707.2), and that falls out of where it
	// lives rather than out of a rule anybody has to remember:
	// CopiableValuesOf projects printed characteristics and never looks
	// here, so a Clone of a Nemesis chooses its own player as IT enters.
	//
	// The one reader is protection.go: "protection from the chosen
	// player" (CR 702.16k) resolves against this field, comparing the
	// SOURCE'S CONTROLLER rather than any characteristic of it — the
	// one quality in the grammar that does. Read it with
	// ChosenPlayerOf; written by ResolveOptionPick through the
	// as-enters prompt in choose_player.go, and by an entry overwrite that
	// names a player as the permanent lands (EntersAs.ChosenPlayer,
	// Takklemaggot's "that player", #6235).
	// Added for #980; see ADR 0072 §7.
	ChosenPlayer uuid.UUID

	// ChosenSecondPlayer is the SECOND player of an "as this enters,
	// choose two players" instruction (CR 614.12) — Sower of Discord.
	// The first rides ChosenPlayer; the pair is read together with
	// ChosenPlayersOf. uuid.Nil when none has been chosen, which is
	// also what a one-player card, a table with one player left to
	// choose, and the window before the second answer all read as.
	//
	// Exactly ChosenPlayer's lifecycle: per INSTANCE, carried by the
	// snapshot and by clone, cleared when the permanent leaves the
	// battlefield (CR 400.7), and not a copiable value (CR 707.2), so a
	// copy of Sower chooses its own pair. Written by the as-enters
	// prompt in choose_player.go and by nothing else. Added for #3389.
	ChosenSecondPlayer uuid.UUID

	// ChosenName is the CARD NAME chosen for this permanent by an "as
	// this enters, choose a card name" instruction (CR 614.12) —
	// Pithing Needle, Phyrexian Revoker, Sorcerous Spyglass, Meddling
	// Mage, Nevermore. Empty means no name has been chosen, which is
	// both "this card has no such instruction" and the window between
	// the permanent entering and its controller answering the prompt.
	//
	// FREE TEXT, and that is the one way it differs from its three
	// siblings. NamedTribe is validated against CR 205.3m's 345-word
	// vocabulary and ChosenColor against five letters; CR 201.2 lets
	// a player name ANY card name, including one in no deck at the
	// table and one this server has never seen, so there is nothing
	// to validate against. ResolveCardNameChoice checks the SHAPE
	// (trimmed, non-empty, length-capped) and nothing else.
	//
	// Same lifecycle as NamedTribe, ChosenColor and ChosenPlayer: per
	// INSTANCE (two Needles name two different cards), carried by the
	// snapshot and by clone, and cleared when the permanent leaves
	// the battlefield (CR 400.7) — a Needle that is bounced and
	// recast names again.
	//
	// NOT a copiable value (CR 706.2), and that falls out of where it
	// lives rather than out of a rule anybody has to remember:
	// CopiableValuesOf projects printed characteristics and never
	// looks here, so a Clone of a Pithing Needle names its own card
	// as IT enters.
	//
	// Compare it with CardNameMatches, never with ==: the comparison
	// asks every FACE (CR 201.2b) and is case-insensitive on trimmed
	// strings. Read it with ChosenNameOf; written by
	// ResolveCardNameChoice and by nothing else. Added for #1210; see
	// choose_card_name.go.
	ChosenName string

	// ChosenSecondName is the SECOND card name chosen for this
	// permanent, by another player: Null Chamber's "you and an opponent
	// each choose a card name" (#1997, ADR 0109 amendment 2026-10-23),
	// whose opponent's answer lands here while its controller's lands in
	// ChosenName. Empty is "no second name": every other card, and the
	// window before the opponent answers.
	//
	// Exactly ChosenName's lifecycle, as ChosenSecondPlayer is
	// ChosenPlayer's: per INSTANCE, carried by the snapshot and by clone,
	// cleared when the permanent leaves the battlefield (CR 400.7), and
	// not a copiable value (CR 707.2). Free text, compared with
	// CardNameMatches or SpellOrLandHasName, never with ==. Read it with
	// ChosenNamesOf; written by ResolveCardNameChoice for a prompt whose
	// SecondName is set, and by nothing else.
	ChosenSecondName string

	// ChosenOption is the NAMED OPTION chosen for this permanent by an
	// "as this enters, choose <A> or <B>" instruction (CR 614.12) —
	// the anchor words of the Siege cycles: "choose Khans or Dragons"
	// (Citadel Siege, Palace Siege), "choose Jeskai or Temur"
	// (Frostcliff Siege). Empty means no option has been chosen, which
	// is both "this card has no such instruction" and the window
	// between the permanent entering and its controller answering.
	//
	// The fifth member of the family, and the one whose vocabulary is
	// the CARD's: the options are the words printed on it, offered as
	// an option_pick and stored verbatim. What reads it is the ADR 0071
	// designation gate (DesignationChosenOption) — the ability printed
	// after an anchor word exists only while that word is the chosen
	// one, so the other ability is not in the list the permanent hands
	// the layer pass, the harvester or the enumerator at all.
	//
	// Same lifecycle as its four siblings: per INSTANCE (two Sieges
	// can choose differently), carried by the snapshot and by clone,
	// and cleared when the permanent leaves the battlefield (CR 400.7)
	// — a Siege that is bounced and recast chooses again. NOT a
	// copiable value (CR 707.2): CopiableValuesOf never looks here, so
	// a copy of a Siege makes its own choice as IT enters.
	//
	// Written by the as-enters prompt in choose_option.go and by
	// nothing else; read with ChosenOptionOf or the gate. Added for
	// #1572; see ADR 0071's amendment of 2026-09-27.
	ChosenOption string

	// SecretChoice is the creature type (or other word) its controller
	// chose in SECRET for this permanent as an effect resolved —
	// A Killer Among Us's "secretly choose Human, Merfolk, or Goblin" —
	// and SecretChoiceBy the player who chose it, the only one who may
	// reveal it (secret_choice.go). Never projected into a view: an
	// opponent learns it only when it is revealed (EventCreatureTypeChosen
	// on the reveal). Same lifecycle as ChosenOption: per instance,
	// carried by the snapshot and by clone, cleared when the permanent
	// leaves the battlefield (CR 400.7). NOT a copiable value.
	SecretChoice   string
	SecretChoiceBy uuid.UUID

	// ChosenNumber is the NUMBER chosen for this permanent as it
	// entered (CR 614.12a, #1941): Phyrexian Processor's "As this
	// artifact enters, pay any amount of life", read back by its
	// "where X is the life paid as this artifact entered". Zero is both
	// "chose zero" and "chose nothing", which read the same for every
	// card that asks.
	//
	// The sixth member of the family, with its lifecycle: per INSTANCE,
	// carried by the snapshot and by clone, cleared when the permanent
	// leaves the battlefield (CR 400.7), and NOT a copiable value
	// (CR 707.2), so a copy of a Processor pays its own life as IT
	// enters. Written by Game.SetChosenNumberForEffect (choose_number.go)
	// and by nothing else; read with Game.ChosenNumberOf, or off
	// PermanentInfo.ChosenNumber once the permanent has gone.
	ChosenNumber int

	// ForetoldOnTurnsBegun is S9-15's stamp on a foretold card (#6479):
	// its owner's Player.TurnsBegun as the foretell exile landed, so
	// "the number of turns you've begun since it was foretold" (Lupine
	// Harbingers) can be counted when the card is cast. Foretelling is
	// done during its owner's turn (CR 702.143a), so a stamp is at least
	// 1 and zero is "never foretold". Written by the foretell exile's
	// tail and nothing else; read only through StackItem.Foretold, so a
	// stamp left on a card that later left exile some other way is
	// never read. Additive within a snapshot version.
	ForetoldOnTurnsBegun int

	// TimesAttacked is how many times this OBJECT has been declared as an
	// attacker this game (Rampaging Ursaguana's "+2/+2 for each time this
	// creature attacked this game", S82 GAP7 f098). Counted once per attack
	// declaration as the attack is recorded, per instance, carried by the
	// snapshot and by clone, and cleared when the permanent leaves the
	// battlefield (CR 400.7). NOT a copiable value. Additive within the
	// snapshot version; read through TimesAttackedThisGame.
	TimesAttacked int

	// ChosenPermanent is the PERMANENT chosen for this permanent as it
	// entered (CR 614.12): Scheming Fence's "As this creature enters, you
	// may choose a nonland permanent", read back by "activated abilities
	// of the chosen permanent can't be activated" and "this creature has
	// all activated abilities of the chosen permanent" (ADR 0155 §8,
	// #3202). The zero ref is "none chosen", both before the answer
	// arrives and when the controller chose nothing.
	//
	// An OBJECT, not a card: the ref carries the CR 400.7 epoch, so a
	// chosen permanent that leaves the battlefield and returns is a new
	// object nobody chose. The seventh member of the family, with its
	// lifecycle: per INSTANCE, carried by the snapshot and by clone,
	// cleared when this permanent leaves the battlefield, and NOT a
	// copiable value (CR 707.2). Written by Game.SetChosenPermanentForEffect
	// (choose_permanent.go) and by nothing else; read with
	// Game.ChosenPermanentOf.
	ChosenPermanent ObjectRef

	// LinkedPermanent is the permanent one of this object's abilities
	// affected, which a linked ability of the same object later names
	// (CR 607.1, CR 607.2e): The Best of Both Worlds' chapter I assimilates
	// a creature and chapter III exiles "the Borg assimilated with this
	// Saga". An OBJECT, not a card: a linked permanent that leaves the
	// battlefield and returns is a new object the ability never affected
	// (CR 400.7). ChosenPermanent's lifecycle: per INSTANCE, carried by the
	// snapshot and by clone, cleared when this permanent leaves the
	// battlefield, and NOT a copiable value (CR 707.2). Written by
	// Game.SetLinkedPermanentForEffect and read with
	// Game.LinkedPermanentForEffect (linked_permanent.go). The ref may name
	// a card in exile instead: each of Timothar, Baron of Bats' Bats names
	// "the exiled card" (#8895), which its own reader looks for in exile.
	LinkedPermanent ObjectRef

	// ChosenCard is the CARD one of this permanent's abilities chose last
	// while it was on the battlefield, as the object it was when chosen:
	// Koh, the Face Stealer's "Pay 1 life: Choose a creature card exiled
	// with Koh", read back by "Koh has all activated and triggered
	// abilities of the last chosen card" (ADR 0155's 2026-11-05
	// amendment). Each choice replaces the last; the zero ref is "none
	// chosen". The ref carries the CR 400.7 epoch, so a chosen card that
	// leaves its zone is a new object nobody chose, and the borrow lends
	// nothing until another choice is made. ChosenPermanent's lifecycle:
	// per INSTANCE, carried by the snapshot and by clone, cleared when
	// this permanent leaves the battlefield, and NOT a copiable value
	// (CR 707.2). Written by Game.SetChosenCardForEffect and read with
	// Game.ChosenExiledCardOf (chosen_card.go).
	ChosenCard ObjectRef

	// Notes are the words this object's abilities have noted or chosen
	// for it, in order, each once: Long List of the Ents' and Volo's
	// Journal's "a creature type that hasn't been noted for this <object>",
	// Day of the Moon's "a name chosen for this enchantment" (#6097). A
	// per-object list a later ability of the same object reads back, so
	// "hasn't been noted" spans chapters, turns and abilities. Nil is
	// "nothing noted".
	//
	// ChosenCard's lifecycle: per INSTANCE, carried by the snapshot and by
	// clone, cleared when this permanent leaves the battlefield (CR 400.7:
	// a Saga that returns is a new object nothing was noted for), and NOT a
	// copiable value (CR 707.2). Always replaced, never appended in place
	// (clone shares the backing array). Written by Game.AddNoteForEffect and
	// read with Game.NotesForEffect (notes.go).
	Notes []string

	// Hosted are the creatures this Realm hosts (S82 GAP6, Immersturm
	// Battlefield's "Host target creature at this Realm. A Realm can host
	// any number of creatures."), in the order hosted. OBJECTS, not cards:
	// a hosted creature that leaves the battlefield and returns is a new
	// object nobody hosted (CR 400.7). Notes' lifecycle: per INSTANCE,
	// carried by the snapshot and by clone, cleared when this permanent
	// leaves the battlefield, and NOT a copiable value (CR 707.2). Always
	// replaced, never appended in place. Written by HostForEffect and read
	// with Hosts (hosted.go).
	Hosted []ObjectRef

	// PlayerNotes are words this object's abilities have recorded for a
	// PLAYER (#6097): Archangel of Strife's "each player chooses war or
	// peace" (a choice per player, read by its statics), Diseased Vermin's
	// "target opponent previously dealt damage by it" (a mark per damaged
	// player). Notes' lifecycle: per INSTANCE, carried by the snapshot and
	// by clone, cleared when this permanent leaves the battlefield
	// (CR 400.7), NOT a copiable value (CR 707.2), always replaced and never
	// changed in place (clone shares the backing array). Written by
	// Game.AddPlayerNoteForEffect / SetPlayerNoteForEffect and read with
	// Card.PlayerNoted, Card.PlayersNoted or Game.PlayerNotesForEffect
	// (player_notes.go).
	PlayerNotes []PlayerNote

	// StoredDice are the dice results stored ("installed") on this
	// permanent, in order (S9-03, dice_stored.go): Centaur of Attention's
	// five d6, Socketed Sprocketer's installed result. Notes' lifecycle:
	// per INSTANCE, carried by the snapshot and by clone, cleared when this
	// permanent leaves the battlefield (CR 400.7), NOT a copiable value
	// (CR 707.2), always replaced and never changed in place. Written by
	// Game.SetStoredDiceForEffect and read with Game.StoredDiceForEffect.
	StoredDice []int

	// Devoured is how many creatures this permanent devoured as it
	// entered (CR 702.82a), the number CR 702.82b's "each creature it
	// devoured" counts. Stamped at entry from ReplacementEvent.
	// EntersDevoured; zero for everything else. Per instance, carried by
	// the snapshot, cleared when the permanent leaves the battlefield
	// (CR 400.7). Not a copiable value (CR 707.2). Read with DevouredBy.
	Devoured int

	// DevouredTally is how many of the creatures this permanent devoured as
	// it entered had the creature type its devour clause tallies
	// (EntryCardChoice.DevourTally). Per instance, carried by the snapshot,
	// cleared when the permanent leaves the battlefield (CR 400.7), not a
	// copiable value. Read with DevouredTallyBy.
	DevouredTally int

	// TributePaid (#6251) is in the bool block at the end of Card.

	// ModesChosen is "choose one that hasn't been chosen" with no
	// duration (ADR 0097, #1749 — Silent Hallcreeper, Demonic Pact):
	// the option indexes each modal ability of THIS OBJECT has chosen,
	// ascending, keyed by the ability's label (a triggered row's Key,
	// an activated row's Label). Written when the mode is chosen, not
	// at resolution; read through Game.modesChosenLocked.
	//
	// Per object: MoveCard clears it with the rest of CR 400.7's
	// forgetting, so a permanent that leaves and returns remembers
	// nothing (the Silent Hallcreeper ruling). Not per controller: a
	// change of control leaves it where it is (the Demonic Pact
	// ruling). NOT a copiable value (CR 707.2) — CopiableValuesOf never
	// reads it, so a Clone or a token copy starts empty. Carried by the
	// snapshot and deep-copied by clone. The "this turn" half lives on
	// TurnTally.ModesChosen instead, where the turn boundary flushes it.
	ModesChosen map[string][]int

	// PlanarChoices is what each player last chose for this face-up
	// planar card, keyed by the player's ID string: Two Streams
	// Facility's "each player chooses green anchor or red waterfall",
	// read by its statics ("each player who last chose green anchor",
	// S82 #5473). Per object: a planar card turned face down is a new
	// object (CR 901.7a) and planeswalkAwayFromLocked clears it, as
	// MoveCard clears it for any other zone change. Not a copiable
	// value. Carried by the snapshot and deep-copied by clone. Written
	// by SetPlanarChoiceForEffect; read with PlanarChoiceOf.
	PlanarChoices map[string]string

	// SaddledBy is the creatures tapped to pay for the saddle ability
	// that made this Mount saddled this turn (CR 702.171c, "creatures
	// that saddled it this turn"), each as the object it was. A Mount
	// saddled twice in a turn lists both groups. Empty when the
	// designation came from a spell or ability, as Guidelight Matrix's
	// does. Cleared with Saddled. Read through SaddlersOf, which drops
	// every creature that has since left the battlefield: a creature
	// that left is a new object and did not saddle anything (CR 400.7).
	//
	// Always replaced, never appended in place: clone shares the
	// backing array. ADR 0071 amendment 2026-10-08, #2695.
	SaddledBy []ObjectRef

	// Provenance is what this permanent remembers about the SPELL it
	// came from — CR 400.7d, "an ability of a permanent can reference
	// information about the spell that became that permanent as it
	// resolved, including what costs were paid". Zero value means
	// "this permanent did not come from a spell, or came from one cast
	// for its mana cost and nothing else".
	//
	// It exists because an entering permanent's own trigger cannot
	// reach the stack item. "When Gatekeeper of Malakir enters, IF IT
	// WAS KICKED" and "When Phlage enters, sacrifice it UNLESS IT
	// ESCAPED" are both TriggeredAbilities whose Build receives the
	// game, the source and the event — and by the time EventETB is
	// emitted the item is out of StackMeta. So the entry finisher
	// stamps the record here, in the one moment that holds both the
	// landed permanent and the item.
	//
	// ONE RECORD, not one per fact. #653 (the alternative cost) and
	// #664 / ADR 0073 §5 (the optional costs) arrived a week apart and
	// shipped as two fields with the same lifecycle, the same two
	// clears, the same snapshot handling and the same stamp three
	// lines apart. They are one question — "how was the spell that
	// became this permanent cast?" — and CR 400.7d asks it once.
	//
	// Same lifecycle as NamedTribe and ChosenColor and for the same
	// reason: it belongs to the ENTRY, not to the card. Stamped in
	// executeEntryToBattlefieldLocked, cleared by MoveCard on the way
	// off the battlefield (CR 400.7), carried by clone and the
	// snapshot. Read through Escaped / CastProvenanceForEffect and,
	// for the kicker half, CardKickedTimes / CardPaidOptionalCost.
	//
	// Added in S42 (#653, #664).
	Provenance CastProvenance

	// Unearthed (S9-14) is in the bool block at the end of Card.

	// CraftedWith is CR 702.167c's link (ADR 0137): the objects the
	// craft ability that put this permanent onto the battlefield exiled
	// as its materials, as they landed in exile, in the order named.
	// "The exiled card used to craft it" (Jadeheart Attendant) is one of
	// these.
	//
	// Delve's link one keyword over (CastProvenance.Delved, ADR 0100),
	// and the same shape for the same reason: refs, not cards, because
	// a material that has left exile is a new object the permanent no
	// longer refers to (CR 400.7), and a token material has ceased to
	// exist. Resolve it with Game.CraftMaterialsForEffect, never by
	// ranging it against a zone.
	//
	// Not on Provenance: crafting is not casting, and nothing about the
	// craft ability is a spell's cost. Stamped by the entry finisher
	// (entryTail.craftedWith), after the CR 400.7 reset and before
	// EventETB, so the new permanent's own enters trigger finds it;
	// cleared by MoveCard on the way off the battlefield and by that
	// reset; carried by clone, the snapshot and the CR 608.2h record
	// (PermanentInfo.CraftedWith). Not a copiable value (CR 707.2).
	CraftedWith []ObjectRef

	// DealtDamageThisGame is the players and permanents this OBJECT has
	// dealt damage to this game (S82, The Fallen's "each opponent and
	// planeswalker it has dealt damage to this game"): a player as
	// ObjectRef{ID: player}, a permanent as the object it was as the
	// damage was dealt (CR 400.7), each once. DealtDamageThisGameEpoch is
	// the ObjectEpoch of the object that dealt it: a write from a later
	// object starts the list afresh, and a read for another object finds
	// nothing, so the list is never cleared on a zone change and the
	// object's last-known record still answers after it has left (CR
	// 608.2h). recordDealtDamageThisGameLocked writes it beside the turn
	// tally; DealtDamageThisGameForEffect reads it.
	DealtDamageThisGame      []ObjectRef
	DealtDamageThisGameEpoch int

	// FaceDownKind is WHY this object is face down (ADR 0069). Empty
	// exactly when FaceDown is false; the two are written only by
	// SetFaceDown / ClearFaceDown, so "face down with no rule
	// attached" is unrepresentable.
	//
	// It sits here with the other strings rather than beside FaceDown
	// in the bool block: a 16-byte string dropped into that block
	// strands a bool and fails TestCardHasNoInteriorPadding (#620 /
	// #633).
	//
	// The kind, not the zone, is what every face-down question is
	// answered from — who may look (faceDownViewersLocked), whether
	// there is a CR 708.2 body (FaceDownIsPermanent), whether the
	// catalog is silent (CatalogKey). A Card knows nothing about
	// where it is, and keeping the answers on the kind is what lets
	// them live on Card methods with no *Game in reach.
	FaceDownKind FaceDownKind

	// PrintedSelf is this card's OWN printed values, stashed when a
	// CR 707 copy effect overwrote the flat printed fields above.
	// nil — which is every card that is not a Clone-class permanent
	// — means the printed fields are the card's own and nothing has
	// to be undone.
	//
	// It exists because CR 400.7 makes a permanent that changes
	// zones a new object: the copy effect applied to the PERMANENT,
	// so a Clone that dies is a card named Clone in its owner's
	// graveyard, not a second Llanowar Elves. The battlefield-leave
	// branch of the layer listener restores from here, in the same
	// place it clears the effective cache.
	//
	// Carried by the snapshot and deep-copied by clone.go: which
	// card a permanent is a copy of is not derivable from anything
	// else, and a restore that lost it would resurrect every clone
	// on the board as a 0/0. Added in S16.5 (#159 / #335).
	PrintedSelf *PrintedValues

	// DurationCopyBase is the layer-1 baseline UNDER this permanent's
	// duration copy effects (#1593, duration_copy.go): what its flat
	// printed fields go back to when the last "becomes a copy … until
	// end of turn" ends. For a Clone it is the Clone's entry copy — a
	// Cytoshape on a Clone of Llanowar Elves reverts to the Elves, not
	// to Clone — and for anything else it is the card's own values.
	// nil while no duration copy applies.
	//
	// Stashed by the first duration copy, restored and cleared by the
	// materialiser when none is left, and cleared with PrintedSelf on
	// the CR 400.7 battlefield-leave path. Carried by the snapshot and
	// deep-copied by clone.go for PrintedSelf's reason: once the copy
	// has overwritten the printed fields nothing else remembers what
	// the Clone had copied.
	DurationCopyBase *PrintedValues

	// FullTextBase is the permanent's printed values UNDER a full-text
	// overlay (CR 612.6, Volrath's Shapeshifter; #6233, full_text.go):
	// its own values, or its copies'. nil while no full-text effect
	// applies. Put back by the materialiser before every pass and by
	// the CR 400.7 battlefield-leave path; carried by the snapshot and
	// deep-copied by clone.go for DurationCopyBase's reason.
	FullTextBase *PrintedValues

	// SpecializedFrom is the CARD's own printed values from before it
	// specialized (S7-07, #6479, specialize.go): nil on every card that
	// has not. Specializing is perpetual, so this follows the card into
	// every zone and through every zone change (CR 400.7's resets leave
	// it alone) and is not a copiable value; "unspecializes" puts these
	// values back. Carried by the snapshot and deep-copied by clone.go
	// for PrintedSelf's reason: nothing else remembers what the card
	// was.
	SpecializedFrom *PrintedValues

	// CastAs is set while this card is cast as though it were another
	// card (S82 GAP8 seam S8-25, cast_as.go): its own printed values, put
	// back when the object ends (CR 400.7), the permission's source and
	// whether it is still only declared in hand. nil on every other card.
	// Carried by the snapshot and deep-copied by clone.go for
	// PrintedSelf's reason: nothing else remembers what the card was.
	CastAs *CastAsRecord

	// CastAsChosen and CastAsTurn are a cast-as permission's memory on
	// its SOURCE object (S8-25): the oracle IDs of the cards chosen so far
	// ("you can't choose the same card twice") and the turn (Turn.Seq) of
	// the last cast this way ("once per turn"). Both belong to the object
	// and end with it (CR 400.7, MoveCard). Zero on every other card.
	CastAsChosen []string
	CastAsTurn   int

	// FaceDownListed is the CR 708.2 body an effect LISTED for this
	// face-down object — Cyber Conversion's "It's a 2/2 Cyberman
	// artifact creature", Yedora's "It's a Forest land". nil is
	// CR 708.2a's default nameless 2/2 (FaceDownBody), which is every
	// morph, manifest, cloak and every Ixidron'd permanent.
	//
	// It REPLACES the default body rather than decorating it: a
	// face-down Forest is not a creature at all. So it is read in
	// exactly one place, faceDownCharacteristic, the layer-0
	// baseline, and every reader downstream sees it for free.
	//
	// Per-OBJECT data beside the per-kind FaceDownKind, set and
	// cleared with it by SetFaceDownListed / ClearFaceDown — so
	// MoveCard's CR 400.7 clear drops it on every zone change and
	// turning the permanent face up drops it too. Never mutated
	// through the pointer: a writer replaces it whole, and
	// clone.go and the snapshot copy it anyway, PrintedSelf's
	// posture. ADR 0082's second 2026-09-23 amendment (#1270).
	FaceDownListed *FaceDownListing
	// StartingDefense is the printed defense a battle enters the
	// battlefield with (CR 310.4), parsed from Scryfall's `defense`
	// string at deck-import time. Zero for every other card type.
	//
	// The exact sibling of StartingLoyalty, for the exact same
	// reason and after the exact same bug: defense is printed data
	// like Power / Toughness / ManaCost, not card-effect data, and
	// while the only source was the catalog every battle outside the
	// opt-in catalog entered with zero defense counters and was
	// swept into the graveyard by the CR 704.5v/w SBA before anyone
	// could attack it. That was live on `main` for every battle a
	// player could import. The catalog's BattleSpec.Defense survives
	// as a fallback for cards with no printed data — tokens,
	// fixtures — see CatalogBattleDefense.
	//
	// Added in S27.
	StartingDefense int

	// ProtectorPlayerID is the opponent chosen to protect a battle
	// as it enters (CR 310.9a). uuid.Nil for every other card type,
	// and for a battle whose protector prompt has not been answered
	// yet.
	//
	// The protector, NOT the controller, is the player who defends
	// the battle: they are the one whose creatures may block an
	// attack on it, and they are the one player who may not attack
	// it. That inversion is the whole mechanic — a battle is cast by
	// one player and guarded by another — and it is why this cannot
	// be derived from Controller.
	//
	// Cleared when the battle leaves the battlefield, alongside
	// Tapped and the combat declarations: a battle that returns is a
	// new object and chooses a new protector (CR 400.7).
	//
	// Added in S27.
	ProtectorPlayerID uuid.UUID

	// NextUntapSkips records the effects that keep this permanent from
	// untapping during an untap step: one-shot next-untap-step markers
	// (ADR 0058 Decision 2) and, since #1313, holds that last "for as
	// long as" a CR 611.2 duration (UntapSkip.While). It is
	// battlefield state, not a copiable value.
	NextUntapSkips []UntapSkip

	// ClassLevel is the CR 716.2 level designation on a Class
	// permanent — the marker that switches its printed "Level N"
	// abilities on (ADR 0071).
	//
	// ZERO READS AS LEVEL 1. CR 716.2b: a Class permanent with no
	// level designation is level 1, so the zero value is the correct
	// reading for a Class nobody has levelled and for every card that
	// is not a Class at all. Always go through ClassLevelOf, never
	// the field.
	//
	// A DESIGNATION, not a counter, and that is the whole reason it
	// is a field rather than an entry in Counters: nothing
	// proliferates it, nothing doubles it, and no counter-removal
	// cost can spend it (CR 716.4 keeps level counters — the CR
	// 702.87 leveler mechanic — a separate thing).
	//
	// Not copiable (CR 716.2c): a copy of a level-3 Class is level 1.
	// That falls out of where it lives — CopiableValuesOf projects
	// printed characteristics and never looks here.
	//
	// Cleared when the permanent leaves the battlefield (CR 400.7),
	// alongside NamedTribe and ChosenColor. Carried by the snapshot.
	// Written by SetClassLevelForEffect and by nothing else. Added in
	// S46 (#757).
	ClassLevel int

	// RingTemptations is how many times the Ring has tempted this
	// emblem's owner (CR 701.54c), set only on the Ring emblem
	// (RingEmblemKey) and read by DesignationRingTempted and
	// RingTemptCount. The emblem is created at the first temptation and
	// never leaves while its owner is in the game, so the count on it is
	// the player's count (ADR 0114 §2). Zero on every other object.
	RingTemptations int

	// PreparedBy is set on a CR 722.3c prepare copy only: the
	// permanent OBJECT — instance and CR 400.7 epoch — whose prepared
	// designation keeps this copy in exile and castable (ADR 0090).
	// Zero on every other card, and zero on a prepare copy that has
	// left exile: MoveCard clears it on every move, so a copy that is
	// cast, countered or put anywhere else no longer names anything
	// and can never become castable again.
	//
	// Read by prepareCopyPermissionLocked, which DERIVES the cast
	// permission from it on every query rather than storing one, and
	// by the CR 704.5e sweep that removes a copy whose permanent is
	// gone or unprepared. Carried by the snapshot.
	PreparedBy PermissionCardRef

	// Ransom is the cost (brace notation, "{3}") its owner may pay at any
	// time to return this card from exile to their hand (S9-12, Frogkin
	// Kidnapper's "Ransom that card. (Exile it. Its owner may pay {3} at
	// any time to return it to their hand.)"). Set as the card is exiled
	// by RansomExiledCardForEffect; MoveCard clears it on every move, so
	// it names the card only as it sits in that exile. Carried by the
	// snapshot. Empty on every other card. See ransom.go.
	Ransom string `json:"ransom,omitempty"`

	// HiddenBy is set on a card exiled face down by HIDEAWAY (CR
	// 702.75a, ADR 0091): the permanent OBJECT — instance and CR 400.7
	// epoch — whose hideaway exiled it. Two rules read it:
	//
	//   - who may look (FaceDownHidden's viewer is that permanent's
	//     controller, faceDownViewersLocked), and
	//   - which card is "the exiled card" of that permanent's linked
	//     ability (CR 607.2a, HiddenCardsForEffect).
	//
	// Card-carried rather than read back off the event log (the
	// effects package's exiled-with record), because the first reader
	// is the face-down viewer rule, which answers about a Card inside
	// the engine and has no log walk to hand; and because the link is
	// printed on the exiled card itself ("the permanent that exiled
	// this card"). It is exact the same way that record is since #1239:
	// the epoch pins the incarnation, so a hideaway land that is
	// bounced and replayed is a new object with no claim on the card
	// its earlier self hid.
	//
	// Cleared by MoveCard on every move, so a card that leaves exile
	// names nothing ever again. Carried by the snapshot.
	HiddenBy PermissionCardRef

	// ExiledWith is CR 607.2a's link from a card in exile to the
	// permanent OBJECT {instance, epoch} whose replacement effect put
	// it there: Valgavoth, Terror Eater's "if a card you didn't control
	// would be put into an opponent's graveyard from anywhere, exile it
	// instead ... you may play cards EXILED WITH Valgavoth" (#2530, ADR
	// 0066's 2026-10-07 amendment).
	//
	// Stamped by the exit finishers from ReplacementEvent.ExiledWith,
	// AFTER the move, because a replacement runs before the card has
	// moved and so cannot write to the card that lands (the #1117
	// triage). Read by PermissionFilter.ExiledWithSource, which a
	// STANDING cast permission carries; the epoch pins the incarnation,
	// so a Valgavoth that leaves and returns is a new object with no
	// claim on what the old one exiled (CR 400.7).
	//
	// Cleared by MoveCard on every move, so a card that leaves exile
	// and comes back by another route was not exiled with anything.
	// Carried by the snapshot. A RESOLVING ABILITY's exile writes it too
	// when it goes through Game.ExileLinkedForEffect (ADR 0155 §8,
	// #3201): Duplicant, Angel of Serenity, and every "has all activated
	// abilities of all cards exiled with it" borrower, whose lenders are
	// read on every layer pass. The cards that read the effects package's
	// event-log record (B27ExiledWith) stamp it too (#7670), for the view;
	// they keep reading the log, which an older saved table still has.
	//
	// #4687 (CR 607.2q): a card exiled to PAY for a permanent spell (an
	// exiling behold, payBeholdExileLocked) is linked to the SPELL object
	// {instance, stack epoch} until the spell resolves, and then to the
	// permanent it became (relinkCostExilesLocked). A countered spell's
	// card keeps naming the spell object, which no reader ever matches.
	ExiledWith PermissionCardRef

	// ExiledWithAbility is the other half of CR 607.2a's link: WHICH
	// ability of the ExiledWith object exiled the card, as the catalog
	// row its stack item named (StackItem.Params.Ability, ADR 0041 P9).
	// "The second ability refers only to cards in the exile zone that
	// were put there as a result of an instruction to exile them in the
	// first ability", so an object with two exiling abilities keeps two
	// sets apart: Prowl, Stoic Strategist's "whenever a player plays a
	// card exiled with Prowl" reads only what its attack trigger exiled
	// (#2651, ADR 0066's 2026-10-16 amendment).
	//
	// Stamped beside ExiledWith by a linked exile (zoneRoute.ExiledWith)
	// made while the item resolving is an ability of that same object;
	// the zero ref when the link came from a replacement (Valgavoth: no
	// ability resolved) or from an item with no catalog row (a legacy
	// closure trigger), so a reader by row never matches those. Cleared
	// by MoveCard with ExiledWith. Carried by the snapshot.
	ExiledWithAbility AbilityRef

	// ExiledWithTurn is the Turn.Seq on which ExiledWith was stamped:
	// "cards exiled with Maralen THIS TURN" (Maralen, Fae Ascendant,
	// #4458) reads it through PermissionFilter.ExiledWithSourceThisTurn.
	// Written beside ExiledWith by every linked exile and cleared with it
	// by MoveCard; zero when the card is linked to nothing. Carried by
	// the snapshot.
	ExiledWithTurn int

	// ExiledByAbilityOf is the player who controlled the resolving
	// ABILITY whose instruction put this card into exile: Evelyn, the
	// Covetous's "a card from exile with a collection counter on it if it
	// was exiled by an ability you controlled" (#5876). The controller is
	// the stack item's (CR 113.8), read off the move's cause
	// (move_cause.go) as the card lands, so a stolen permanent's ability
	// is its thief's and a later change of control does not rewrite it.
	// A spell's exile, a cost, a special action, a rule and a manual
	// move stamp nothing, and nor does a cause whose item cannot be told
	// apart from a spell (weaker than printed, never stronger).
	//
	// Cleared by MoveCard on every move, so a card that leaves exile was
	// exiled by nobody. Carried by the snapshot.
	ExiledByAbilityOf uuid.UUID

	// EncodedOn is CR 702.99b's "encoded": the permanent OBJECT
	// {instance, epoch} a card with cipher was exiled encoded on as its
	// spell resolved (#3867, cipher.go). A separate link from ExiledWith
	// on purpose: the creature did not exile the card (its spell did), so
	// "cards exiled with" it must not see it (CR 607.2a). The card stays
	// encoded for as long as it stays in exile and that object stays on
	// the battlefield (CR 702.99c); the epoch is what ends the second
	// half, so a creature that leaves and returns is a new object with
	// nothing encoded on it. Cleared by MoveCard on every move. Carried by
	// the snapshot.
	EncodedOn PermissionCardRef

	// CreatedWith is the link from a TOKEN to the permanent OBJECT
	// {instance, epoch} whose ability created it (#1997, CR 607.1d):
	// Tombstone Stairwell's "destroy all tokens created with this
	// enchantment". Stamped as the token is minted, from
	// TokenGroup.CreatedWith, so only a creation that asked for the link
	// carries it, and a token COPY of a linked token is not linked (the
	// group's zero value overwrites whatever the template carried). The
	// epoch pins the incarnation: a Stairwell that leaves and returns is
	// a new object with no claim on the old one's tokens (CR 400.7).
	// Carried by the snapshot.
	CreatedWith PermissionCardRef

	// PutInGraveyardFrom is the zone the card was put into THIS
	// graveyard from — the arrival record "put into your graveyard from
	// anywhere other than the battlefield this turn" reads (Banon, the
	// Returners' Leader; ADR 0066's 2026-10-15 amendment, #3769).
	// Empty when the card is not in a graveyard.
	//
	// Stamped by MoveCard, the one zone move, so a mill, a discard, a
	// counter, a destroy and a sandbox drag are all recorded without a
	// caller having to remember. Cleared by MoveCard on every move that
	// does not end in a graveyard, so a card that leaves and comes back
	// is a new object (CR 400.7) judged by its latest arrival only.
	// Carried by the snapshot.
	PutInGraveyardFrom ZoneKind

	// PutInGraveyardThisTurn (in the bool block at the end of Card)
	// says that arrival happened during the current turn.

	// Solved, Prepared and PrepareCopy live in the bool block at the
	// end of Card, for alignment.

	// effective is the cached post-layer-resolution characteristic
	// for this card on the battlefield. Populated by the layer
	// engine's recompute pass; nil ⇒ "no recompute has run since
	// this card last entered the battlefield" or "card is not on
	// the battlefield." Card.Effective() reads this when set, falls
	// back to printedCharacteristic() otherwise. Pointer (not value)
	// so the nil sentinel is cheap and the recompute can replace it
	// atomically without partial-update visibility. Added in S16
	// sub-PR 3.
	effective *Characteristic

	// printed is the memoised layer-0 baseline — what
	// printedCharacteristic builds from the printed fields — together
	// with the inputs it was built from (#1498). Off the battlefield
	// `effective` is nil, so this is what Effective() reads there.
	//
	// Self-validating rather than invalidated: every read compares the
	// recorded inputs with the card's live ones and rebuilds on any
	// difference, so a face change, a copy effect, a restore or an
	// in-place write can make it stale but never wrong. The entry is
	// immutable and replaced, never written through — cloneCard shares
	// it with the clone exactly as it shares `effective`. Stamped only
	// under the write lock (Zone.PushTop and friends, restoreZone);
	// readers never write it. A derived cache: never snapshotted.
	// See printed_cache.go.
	printed *printedEntry

	// basePower is this permanent's BASE power as the last layer pass
	// left it: its power once layers 1 to 7b have applied (the printed
	// value, a copy effect, a characteristic-defining ability and every
	// effect that SETS power), before any modification, counter or
	// switch (CR 208.4b). Kutzil, Malamet Exemplar's "power greater than
	// its base power" reads it through BasePower. Meaningful only while
	// `effective` is set; off the battlefield BasePower reads the
	// printed value. A derived cache like `effective`: never
	// snapshotted, rebuilt by the recompute a restore forces.
	basePower int

	// modified is what the last layer pass found about whether this
	// permanent is "modified" as Louvaq, the Aberrant's reminder text
	// defines it (modified.go): its printed power and toughness, and
	// whether its abilities differ from its printed ones. Written at the
	// end of a layer pass only while some permanent has protection from
	// modified creatures, and zero otherwise; IsModified reads it with the
	// live counters. A derived cache like basePower: never snapshotted.
	modified modifiedFacts

	// baseToughness is basePower's twin for toughness: the toughness after
	// layer 7b (CR 208.4b), read through BaseToughness. A derived cache like
	// basePower: never snapshotted.
	baseToughness int

	// stackGranted is the keyword abilities the stack step of the layer
	// pass gave this SPELL (CR 613.1f, ADR 0107 §3, #1854): "that spell
	// gains rebound", "instant and sorcery spells you control have
	// rebound". Written by stackKeywordPassLocked (spell_keywords.go)
	// for every spell on the stack, read by HasKeyword and Effective()
	// beside the printed keywords. Nil for every card that is not a
	// spell something has given a keyword to.
	//
	// A derived cache like `effective`: never snapshotted (a restore
	// forces a recompute, which rebuilds it from the ScopedEffect
	// records and the battlefield statics), always replaced with a
	// fresh slice and never written in place, and cleared by MoveCard
	// on every zone change, because a grant to a spell ends with the
	// object (CR 400.7).
	stackGranted []string

	// stackColors is the layer-5 answer the stack step gave this SPELL
	// (CR 613.1e, #6088): "target spell becomes the color of your choice
	// until end of turn" (Illusion, Eight-and-a-Half-Tails). Written by
	// stackKeywordPassLocked from the setColors records pinned to the
	// spell (spell_colors.go), read by EffectiveColors and Effective()
	// in place of the printed colours while stackColored is set. A derived
	// cache like stackGranted: never snapshotted, replaced and never
	// written in place, and cleared by MoveCard on every zone change (CR
	// 400.7); a permanent spell's pinned record is handed to the
	// permanent it becomes (CR 400.7a) and applies there in layer 5.
	stackColors []string
	// stackSubtypes is stackColors' layer-4 sibling (S8-32,
	// spell_creature_types.go): the subtypes a setCreatureTypes record
	// pinned to this SPELL gives it, read by HasSubtype and Effective()
	// while stackSubtyped is set. A derived cache: never snapshotted,
	// cleared with stackColors.
	stackSubtypes []string
	// stackColored lives in the bool block at the end of Card, for
	// alignment.

	// zoneGranted is the ability bundles the zone grant step of the
	// layer pass gave this CARD while it sits in a hand, a graveyard or
	// exile (CR 113.10, 613.1f, ADR 0093's amendment 2026-10-13, #3233):
	// Satoru Umezawa's "each creature card in your hand has ninjutsu".
	// Written by zoneGrantPassLocked (zone_grants.go), read by
	// activatedAbilityRows beside the layered grants a permanent has.
	// Plain data (bundle key, grantor, activator), never a closure.
	//
	// A derived cache like `effective` and `stackGranted`: never
	// snapshotted (a restore forces a recompute, which rebuilds it from
	// the battlefield statics), always replaced with a fresh slice and
	// never written in place, and cleared by MoveCard on every zone
	// change, because a grant to a card ends with the object (CR 400.7).
	zoneGranted []GrantedAbility

	// ExileGrants is the ability bundles a RESOLVED effect gave this card
	// while it is in exile (CR 113.10, ADR 0219, #4973): Q, Stacking the
	// Deck's "That nonland card gains '…Activate only … if this card is
	// exiled.'" Plain data (bundle key, grantor, activator), never a
	// closure, read by activatedAbilityRows beside zoneGranted
	// (abilityGrantsOf). Written only by GrantAbilityToExiledCardForEffect
	// (exile_effect_grants.go), always as a fresh slice.
	//
	// Per object (CR 400.7): cleared in MoveCard on every zone change, so
	// the grant ends the moment the card leaves exile. Not a copiable value
	// (CR 707.2), so a copy of the card never has it. Carried by the
	// snapshot, because no source on the battlefield rebuilds it.
	ExileGrants []GrantedAbility

	// ExileCountdown is a suspend-like countdown an effect gave this exiled
	// card (#5458, exile_countdown.go): Uvilda, Dean of Perfection's "It
	// gains 'At the beginning of your upkeep, if this card is exiled,
	// remove a refine counter from it' and 'When the last refine counter is
	// removed from this card, if it's exiled, you may cast it. It costs {4}
	// less to cast this way.'" triggersOf derives the two exile-zone
	// triggers from it, as it does suspend's from SuspendGranted. The zero
	// value is no countdown.
	//
	// Per object (CR 400.7): cleared in MoveCard beside SuspendGranted.
	// Carried by the snapshot.
	ExileCountdown ExileCountdown

	// zoneLayered is this object's characteristic after layers 4 and 5
	// while it is NOT on the battlefield (#3862, ADR 0039 amendment
	// 2026-10-15): Mycosynth Lattice's colourless card in a hand,
	// Maskwood Nexus' every-type creature spell. Written by
	// zoneLayerPassLocked (zone_layers.go), read by the type and colour
	// readers where they would otherwise fall through to the printed
	// card. Nil when no static reaches the object, which is nearly
	// always.
	//
	// A derived cache like `effective`: never snapshotted (a restore
	// forces a recompute, which rebuilds it from the battlefield
	// statics), always replaced with a fresh value and never written
	// after its pass, and cleared by MoveCard on every zone change,
	// because a characteristic an effect gave an object is that
	// object's (CR 400.7).
	zoneLayered *Characteristic

	// abilityKey is the composite ability key (own key plus layered
	// grants) the layer pass worked out for this permanent once its
	// grants were final (#10098, ability_key_stamp.go). A derived cache
	// like `effective`: never snapshotted, and checked on every read, so
	// catalogAbilityKeyOf answers from it only while the own key and the
	// grant list it was built from are still the ones asked about.
	abilityKey abilityKeyStamp

	// --- bools --------------------------------------------------------
	//
	// Every bool on Card lives here, together, rather than beside the
	// mechanic that added it: a lone bool between two 8-byte fields
	// strands 7 bytes of padding, and six of them cost Card 32 bytes
	// (#35). Each still has a one-line pointer in its original section.
	// TestCardHasNoInteriorPadding fails if a new bool strands padding
	// anywhere else.

	// NeedsEffect records that this card's printed text describes
	// rules only a hand-written catalog Spec can carry out — it is
	// NOT "has oracle text" and it is NOT "is missing from the
	// catalog". A vanilla creature is false; a creature whose whole
	// text is enforced keywords is false; a Forest is false. See
	// coverage.go for the reasoning and NeedsCatalogEffect for the
	// derivation.
	//
	// Stamped by the deck importer from the Scryfall record, the
	// same road Keywords and StartingLoyalty travel, and joined with
	// catalog membership by game.Unimplemented — the one definition
	// the deck-upload summary, the card view and the stack view all
	// read, so they cannot disagree.
	//
	// False for cards that never went through deck import (tokens,
	// fixtures, the demo seed), which means they are never flagged.
	// Deliberate: a missed signal costs a player nothing they
	// weren't already going to learn, and a false one costs the
	// signal its credibility.
	NeedsEffect bool

	// PrintsManaAbility records that a non-spell card's printed
	// oracle text has a mana ability (an "Add {X}" clause), per
	// PrintsManaText. Stamped by the deck importer beside NeedsEffect
	// because game.Card carries no oracle text. Joined with
	// Unimplemented by MayMakeManaUnautomated (ADR 0118 decision 8).
	PrintsManaAbility bool

	// PrintsTapAbility records that the card's printed oracle text has
	// an activated ability with {T} in its cost, per
	// PrintsTapAbilityText (#3860). Stamped by the deck importer beside
	// PrintsManaAbility, for the same reason: game.Card carries no
	// oracle text. Read through PrintedTapAbility, which prefers the
	// active face's own text on a multi-faced card. A copiable value
	// (PrintedValues), because a copy takes the copied card's text.
	PrintsTapAbility bool

	// ManaAbilityText records whether the card's printed oracle text has
	// a mana ability as CR 605.1a/b defines one, per ManaAbilityInText
	// (#3943). Stamped by the deck importer beside PrintsTapAbility, for
	// the same reason; PrintedUnknown (the zero value) on a card that was
	// never imported. Re-derived from the face that is up by SetFace, and
	// a copiable value (PrintedValues). Read through
	// HasPrintedManaAbility, for Moonsilver Key's "an artifact card with a
	// mana ability".
	ManaAbilityText PrintedFact

	// NoAbilitiesText records whether the card's printed oracle text is
	// empty, so the card has no abilities at all (a vanilla creature), per
	// NoAbilitiesInText. Stamped by the deck importer beside
	// ManaAbilityText, for the same reason: game.Card carries no oracle
	// text. PrintedUnknown (the zero value) on a card that was never
	// imported. Re-derived from the face that is up by SetFace, and a
	// copiable value (PrintedValues). Read through PrintsNoAbilities, for
	// Fang-Druid Summoner's and Rise from the Wreck's "creature card with
	// no abilities" (#4464).
	NoAbilitiesText PrintedFact

	// WarpText records whether the card's printed oracle text has the
	// warp keyword (CR 702.185a), per WarpInText (#5688). Stamped by the
	// deck importer beside NoAbilitiesText, for the same reason:
	// game.Card carries no oracle text, and warp is not a canonical
	// keyword token, so Keywords does not carry it. PrintedUnknown (the
	// zero value) on a card that was never imported. Re-derived from the
	// face that is up by SetFace. Read through HasWarp, for Blade of the
	// Swarm's "target exiled card with warp" on a card the catalog does
	// not run.
	//
	// Not a copiable value: the one reader asks about a card in exile,
	// which is never a copy, so a copy effect leaves the card's own
	// stamp alone and it is right again when the card leaves the
	// battlefield.
	WarpText PrintedFact

	// FlashbackText records whether the card's printed oracle text has the
	// flashback keyword (CR 702.34a), per FlashbackInText (S82, MID batch
	// 7). Stamped by the deck importer beside WarpText, for the same
	// reason: game.Card carries no oracle text, and flashback is not a
	// canonical keyword token, so Keywords does not carry it.
	// PrintedUnknown (the zero value) on a card that was never imported.
	// Re-derived from the face that is up by SetFace. Read through
	// HasFlashback, for Phantom Carriage's "a card with flashback or
	// disturb" on a card the catalog does not run. Not a copiable value,
	// for WarpText's reason.
	FlashbackText PrintedFact

	// ArtifactTextRef lives in the one-byte block at the end of Card, for alignment.
	// KeywordsOnlyText is with the bools at the end of Card, for
	// alignment (S82 GAP6).

	// ColorCDADropped records that a CR 707.9d copy exception gave
	// this object a colour, so the copy did not take the copied
	// object's colour-defining ability (devoid) at all. A copiable
	// value like Keywords: a copy of the copy inherits it. It exists
	// for the catalog road, where devoid arrives through the copied
	// oracle ID's PrintedKeywords and cannot be stripped from
	// Keywords. Written by SetCopyExceptionColors (and the copy
	// plumbing); read by printedInputsOf, printsDevoid and
	// PrintedKeywordsHonouringCopy. Carried by the snapshot; reset
	// when the object becomes a new object (#2322).
	ColorCDADropped bool

	// Tapped is the usual MTG tap state. Only meaningful for cards on
	// the battlefield; ignored in other zones.
	Tapped bool

	// Flipped is CR 110.5's flipped/unflipped status (ADR 0151). Only
	// a permanent has it (CR 110.5d); a card enters the battlefield
	// unflipped unless the effect putting it there says otherwise (CR
	// 110.5b, ReturnFromGraveyardFlippedForEffect), and it is cleared
	// by every move to a zone other than the battlefield (CR 710.4).
	// It is not a characteristic (CR 110.5a) and is never copied (CR
	// 707.2): the copy rules read the COPIER's status to pick the
	// half of a copied flip card (CR 707.3, setPrintedValues).
	//
	// For a flip card (IsFlipCard) ActiveFace is 1 exactly when this
	// is true; every other card's ActiveFace ignores it. A permanent
	// that is not a flip card keeps it once set, irrelevant (CR
	// 110.5c). Written only by flip.go and MoveCard.
	Flipped bool

	// SleevedTransformed lives in the bool block at the end of Card, for
	// alignment.

	// IsCommander marks a card as a commander for the Commander format.
	// Commanders live in the command zone at game start.
	IsCommander bool

	// CommanderColor (CR 903.4b) sits beside ChosenColor, with the
	// other strings, to keep Card free of padding.

	// IsCompanion marks the card a deck revealed as its companion (CR
	// 702.139a, ADR 0172 §3). It routes the card into Player.Companion
	// when the deck is seated, the way IsCommander routes a commander
	// into the command zone, and it stays on the card after the
	// companion special action puts it into a hand: the log, the game
	// statistics and the client's badge read it. It grants nothing.
	IsCompanion bool

	// IsSideboard marks a card a deck owns outside the game (ADR 0191
	// §3). It routes the card into Player.Sideboard when the deck is
	// seated, the way IsCompanion routes the companion, and stays on
	// the card after an effect brings it into a hand. It grants
	// nothing.
	IsSideboard bool

	// IsSignatureSpell lives in the bool block at the end of Card, for
	// alignment.

	// AstrotoriumBack marks a card with the Astrotorium card back (CR
	// 717.1): an Attraction card. It is a fact about the physical card,
	// stamped by the importer from the printed type line, so it holds
	// in every zone and whatever an effect does to the object's types,
	// and it is not copiable: a token copy of an Attraction is not a
	// card and has no back. It seats the card in its owner's Attraction
	// deck (ADR 0207 §2) and drives the CR 717.6 junkyard replacement
	// (attractions.go). Read through HasAstrotoriumBack, which also
	// refuses a token.
	AstrotoriumBack bool

	// ContraptionBack (in the bool block at the end of Card) and Sprocket
	// (beside TurnOvers) are the Contraption facts, kept apart for alignment.

	// CommanderReturnDue is CR 903.9a's "put into that zone since the
	// last time state-based actions were checked" for a commander in a
	// graveyard or in exile (ADR 0115 decision 1). MoveCard sets it as a
	// commander card lands in either zone and clears it on every other
	// move; the check (commanderReturnSBALocked) clears it once it has
	// asked the owner. Not a characteristic and not copiable.
	CommanderReturnDue bool

	// FaceDown is the visual face-down flag (CR 406.3a / CR 708) —
	// "is there a back showing". Distinct from the KnownBy knowledge
	// set: a face-down creature is face-down to everyone visually,
	// but the player the rules let look at it (its controller for a
	// CR 708.5 permanent, its owner for a foretold card) is still in
	// its KnownBy set, so the hover-reveal works on their client.
	//
	// WHY it is face down is FaceDownKind, up with the other strings.
	// Set only through SetFaceDown / ClearFaceDown, never directly;
	// cleared by MoveCard on every zone change (CR 400.7, ADR 0069
	// decision 5) and set again by the destination if the
	// destination is itself a face-down state. Added in S13.5;
	// given a kind by ADR 0069.
	FaceDown bool

	// SummonedThisTurn is the summoning-sickness flag (CR 302.6).
	// Set true whenever the card enters the battlefield; cleared at
	// the start of the controller's untap step. Haste (CR 702.10)
	// is a read-time bypass in HasSummoningSickness, NOT a
	// clear-on-ETB — so a creature that gains haste mid-turn
	// becomes attackable immediately, and one that loses haste
	// mid-turn remains sick until next untap. Only meaningful on
	// the battlefield; ignored in other zones. Added in S18 sub-PR 2.
	SummonedThisTurn bool

	// MarkedLethalByDeathtouch is the S18 deathtouch-mark flag (CR
	// 702.2c — "any nonzero damage from a source with deathtouch
	// causes that damage to be marked as lethal"). Set true when
	// damage from a deathtouch source lands on this creature;
	// read by the lethal-damage SBA. Cleared at StepCleanup
	// alongside DamageMarked. Only meaningful on the battlefield.
	// Added in S18 sub-PR 3.
	MarkedLethalByDeathtouch bool

	// MarkedBySource, the per-source split of DamageMarked (#6209), is a
	// slice and lives above with AlsoBlocking rather than here in the
	// bool block, where it would leave alignment padding
	// (TestCardHasNoInteriorPadding).

	// VariableToughness records that the printed toughness is not a
	// number the engine can use — "*", "1+*", "?", or missing from a
	// creature's record altogether — so Toughness is the importer's 0
	// stand-in rather than a printed 0. ToughnessIsKnown reads it: a
	// `*` creature whose characteristic-defining ability this engine
	// does not compute stays out of CR 704.5f even after it loses its
	// last counter, where a real printed 0/0 does not (#683). A `*`
	// the engine DOES compute is back in, because the layer pass
	// answers the question the stand-in was standing in for
	// (Characteristic.PTDefined, #690).
	//
	// Stamped by the deck importer (deck.variableToughness), per face
	// on Faces, and carried by copy effects with the rest of the
	// printed values: Clone-style copies (CopiableValuesOf) and token
	// copies (TokenCopyTemplate). A copy whose exception sets a
	// numeric toughness clears it. False for a card that prints no
	// toughness (lands, instants, artifacts), for the joined top-level
	// type line of a multi-face printing — SetFace(0) overwrites it
	// from the face — and for cards that never went through import
	// (tokens, fixtures, the demo seed).
	VariableToughness bool

	// LostLastCounter records that this object's counters went from
	// some to none: its last counter was removed (an effect, the
	// add_counter action) or cancelled (CR 704.5q). Removing a counter
	// from a card that has none does not set it. It is one of the ways
	// ToughnessIsKnown learns that a 0 is real — the engine WATCHED
	// the number arrive — and without it a Hangarback Walker whose one
	// +1/+1 counter cancels against a -1/-1 counter, or is removed by
	// an effect, would stay on the battlefield as a 0/0 no damage
	// could kill (#683).
	//
	// It is not the only way, and since #691 it is not the way that
	// covers a printed card: a printing behind the object answers the
	// same question for every object that has one, counter history or
	// none, so what this flag still earns its keep for is the objects
	// with NO printing — a token, a test fixture — whose counters have
	// come and gone.
	//
	// Per object, like Counters: cleared wherever Counters is reset
	// for a new object (leaving the battlefield, a token, a spell
	// copy).
	LostLastCounter bool

	// PrintedPTKnown records the opposite of VariableToughness for an
	// object with no printing behind it: the 0 in Toughness is the
	// number the card PRINTS, not the importer's stand-in. It exists
	// for the real printed 0/0 tokens — the living weapon Germ, which
	// is a 0/0 that stays alive only while an Equipment is attached to
	// it, and which without this would sit on the battlefield forever
	// after the Equipment left.
	//
	// A token template opts in by setting it (effects/tokens_table.go).
	// The default stays false, which keeps every body-less test
	// fixture and every template whose P/T the engine genuinely does
	// not know out of CR 704.5f — that skip is #683's and is not
	// weakened here.
	//
	// VariableToughness still wins: a `*` is a stand-in whatever a
	// template claims, and ToughnessIsKnown asks that question first.
	PrintedPTKnown bool

	// StartingLoyaltyKnown says the number in StartingLoyalty was set by
	// a copy effect's exception ("has starting loyalty X", Ob Nixilis,
	// the Adversary's casualty copy, #5668), so a 0 there is the real
	// starting loyalty and not "nothing stamped": the CR 306.5b stamp
	// does not fall back to the catalog's printed number. A copiable
	// value (PrintedValues.StartingLoyaltyKnown, CR 707.9b). False for
	// every card and every copy made without such an exception.
	StartingLoyaltyKnown bool

	// Combined (S8-18) is in the bool block at the end of Card, for
	// alignment.

	// Solved is the CR 719.3 designation on a Case permanent — the
	// marker that switches its printed "Solved — [ability]" clauses
	// on (ADR 0071).
	//
	// Set by SolveCaseForEffect, from the "To solve" trigger's
	// resolution, and by nothing else. Once set it STAYS set for as
	// long as the permanent is on the battlefield (CR 719.3b): no
	// card unsolves a Case, and the condition that solved it going
	// false again changes nothing.
	//
	// Not copiable, and cleared when the permanent leaves the
	// battlefield (CR 400.7) — the same two sentences as ClassLevel,
	// up with the other non-bool fields, and for the same reasons.
	// Carried by the snapshot. Added in S46 (#757).
	Solved bool

	// Harnessed is the CR 701.64 designation on a permanent — the
	// marker that switches its printed "∞ — [ability]" clauses on
	// (CR 702.186b, ADR 0071 amendment #1321).
	//
	// Set by HarnessForEffect, from the "Harness [this permanent]"
	// activated ability's resolution, and by nothing else. Once set it
	// STAYS set for as long as the permanent is on the battlefield
	// (CR 701.64b: "it stays harnessed until it leaves the
	// battlefield") — the same two sentences as Solved, for the same
	// reasons: not copiable, cleared when the permanent leaves the
	// battlefield (CR 400.7), carried by the snapshot.
	Harnessed bool

	// Monstrous is the CR 701.37b designation — the marker the
	// monstrosity keyword action sets (ADR 0071 amendment, #1700).
	//
	// Set by MonstrosityForEffect, from a "Monstrosity N" activated
	// ability's resolution, and by nothing else. Once set it STAYS set
	// for as long as the permanent is on the battlefield (CR 701.37b:
	// "Once a permanent has become monstrous, it stays monstrous until
	// it leaves the battlefield"), and CR 701.37b also says it is
	// "neither an ability nor part of the permanent's copiable values"
	// — so it is Harnessed's field in every respect: not copiable,
	// cleared when the permanent leaves the battlefield (CR 400.7),
	// carried by clone and the snapshot.
	Monstrous bool

	// Saddled is the CR 702.171 designation on a Mount: it became
	// saddled by a saddle ability or a spell or ability that says so,
	// and stays saddled only until the turn ends (swept in
	// sweepTurnEndLocked, CR 514.2) or until it leaves the battlefield.
	// ADR 0071 amendment 2026-10-08, #2695.
	//
	// Set by SaddleForEffect and by nothing else. Unlike Monstrous it
	// is turn-scoped, which is the whole reason it is a Card field and
	// not a scoped effect: a designation gate (Designation.Active)
	// reads a Card and nothing else, so "as long as it's saddled" can
	// only be answered off the object. A marker, not part of the
	// copiable values (CopiableValuesOf never reads it), cleared at both
	// CR 400.7 sites, carried by clone and the snapshot. Its companion
	// SaddledBy sits with the other slices, to keep the struct free of
	// alignment padding.
	Saddled bool
	// Suspected is the CR 701.60 suspected designation (ADR 0071
	// amendment 2026-10-08, #2698). Unlike the designations above it
	// switches nothing in the permanent's PRINTED abilities on: what it
	// does is a continuous effect of its own, "a suspected creature has
	// menace and can't block" (suspect.go), applied in the layer pass.
	//
	// Set by SuspectForEffect and cleared by UnsuspectForEffect and by
	// nothing else. A permanent that is already suspected cannot become
	// suspected again (CR 701.60d), which is also what keeps its
	// SuspectedAt timestamp from being rewritten. Stays on a permanent
	// through a control change — the new controller's creature is still
	// suspected — and is cleared when the permanent leaves the
	// battlefield (CR 400.7). Not copiable (CR 707.2: it is a status,
	// not a characteristic): CopiableValuesOf never reads it. Carried
	// by clone and the snapshot.
	// Suspected lives in the bool block at the end of Card, for alignment.

	// SuspectedAt lives with the other timestamps, after FaceTurnedAt,
	// for alignment.

	// RingBearer is the CR 701.54b Ring-bearer designation (ADR 0114
	// §3). Set by the Ring's temptation (RingTemptsKeyedForEffect) and by
	// nothing else; the one write site first clears every other
	// permanent the chooser controls, which keeps one Ring-bearer per
	// player. Cleared when the permanent leaves the battlefield (CR
	// 400.7) and when another player gains control of it (CR 701.54a,
	// materialiseControlLocked). Kept through phasing (CR 702.26d), a
	// face change and ceasing to be a creature. Not copiable (CR
	// 701.54b): CopiableValuesOf never reads it. Read only through
	// IsRingBearerOf / RingBearerOf, which apply CR 701.54e. Carried by
	// clone and the snapshot.
	RingBearer bool

	// Prepared is the CR 722.3a designation on a permanent with a
	// prepare spell (ADR 0090): while it is set, the permanent's
	// controller may cast the CR 722.3c copy of its prepare spell that
	// sits in exile, and casting that copy clears it (CR 601.2i).
	//
	// Set by becomePreparedLocked and by nothing else, which refuses a
	// permanent with no prepare spell and one that is already prepared
	// (both are CR 722.3a). A designation, not a counter and not a
	// characteristic: not copiable, cleared when the permanent leaves
	// the battlefield (CR 400.7) exactly as Solved is, and KEPT across
	// phasing (CR 702.26d) — a permanent "phases in prepared" and makes
	// a fresh copy as it does (CR 722.3c). Carried by the snapshot.
	Prepared bool

	// PrepareCopy marks the CR 722.3c copy of a prepare spell — the
	// object created in exile as a permanent becomes prepared. It is
	// NOT A CARD (CR 707.10, 722.3c), so the CR 704.5e sweep removes it
	// from every zone but the stack, and from exile too once the
	// permanent PreparedBy names is gone or unprepared; its spell, once
	// cast, is a StackItem with IsCopy set and ceases to exist as it
	// leaves the stack. It also keeps the copy wearing its prepare
	// spell in every zone: CR 722.3c makes those characteristics its
	// NORMAL ones, so MoveCard's CR 712.8a front-face reset skips it.
	// Carried by the snapshot.
	PrepareCopy bool

	// CardCopy marks a COPY OF A CARD made to be cast (CR 707.12; ADR 0066's
	// 2026-10-13 card-copy amendment, #3258): Mizzix's Mastery's "copy it, and
	// you may cast the copy", Arcane Bombardment, Kaervek, Spellweaver Volute.
	// It is NOT A CARD (CR 707.12, 704.5e), so cardCopySweepSBALocked removes
	// it from any zone it sits in unless a stored cast permission still names
	// it; once cast, its spell is a StackItem with IsCopy set and ceases to
	// exist as it leaves the stack (a permanent spell becomes a token as it
	// resolves, CR 707.10b). Unlike PrepareCopy it keeps ALL the copied
	// card's copiable values, so its oracle ID — and with it every catalog
	// hook — is the original's. Carried by the snapshot.
	CardCopy bool

	// NoExtraTurnsFor is "It can't cause you to take extra turns" (Niv-
	// Mizzet's Diary, S82 GAP10 seam S10-16, #6479), stamped on the copy the
	// Diary offers: while this object resolves as a spell, an extra turn its
	// effect would give this player is not taken (extraTurnBarredLocked).
	// Another player's extra turn is not barred. uuid.Nil bars nothing.
	// Carried by the snapshot; additive.
	NoExtraTurnsFor uuid.UUID

	// PutInGraveyardThisTurn says the arrival PutInGraveyardFrom records
	// happened during the current turn. MoveCard sets it with
	// PutInGraveyardFrom and onTurnBeganLocked clears it for every
	// graveyard, the same per-turn-flag shape SummonedThisTurn has; a flag
	// rather than a turn number because MoveCard is a zone function and
	// does not hold the game's clock. Carried by the snapshot.
	PutInGraveyardThisTurn bool

	// Surveilled says the arrival PutInGraveyardFrom records was a
	// surveil's graveyard leg (CR 701.25a, #5429, surveilled_cards.go): the
	// card's owner looked at it while surveilling and put it into their
	// graveyard. With PutInGraveyardThisTurn it is "cards in your graveyard
	// you've surveilled this turn" (Card.SurveilledThisTurn, Eye of
	// Duskmantle). Cleared by MoveCard on every move, so a card that leaves
	// and comes back is a new object (CR 400.7). Carried by the snapshot.
	Surveilled bool

	// Milled says the arrival PutInGraveyardFrom records was a mill's
	// graveyard leg (CR 701.17a, milled_cards.go): the card came off the top
	// of its owner's library as a mill and landed in a graveyard. With
	// PutInGraveyardThisTurn it is "cards in your graveyard that were milled
	// this turn" (Card.MilledThisTurn, Raul, Trouble Shooter). A search that
	// puts a card into a graveyard, or a surveil, is not a mill. Cleared by
	// MoveCard on every move, so a card that leaves and comes back is a new
	// object (CR 400.7). Carried by the snapshot.
	Milled bool

	// SuspendGranted says an effect gave this exiled card suspend (CR
	// 702.62a, #4455): Kang Prime's and Doom's Time Platform's "If it
	// doesn't have suspend, it gains suspend". triggersOf then derives the
	// two exile-zone suspend triggers for the object (suspend.go), so the
	// upkeep countdown and the free cast with haste are the printed
	// keyword's, not a second copy of them. It is only ever set on a card
	// with no printed suspend (GainSuspendForEffect), so no card has two
	// instances.
	//
	// Per object (CR 400.7): the gain is a continuous effect on the exiled
	// card, so it ends at the next zone change, cleared in MoveCard beside
	// Bestowed. Carried by the snapshot.
	SuspendGranted bool

	// PhasedOutIndirect records that this permanent phased out WITH
	// the permanent it is attached to rather than on its own
	// (CR 702.26g, "phasing out indirectly"), and so "won't phase in
	// by itself, but instead phases in along with the permanent it's
	// attached to".
	//
	// Also CR 702.26h: an object that would phase out directly and
	// indirectly at the same time "just phases out indirectly", which
	// is why the mark is decided once for a whole batch in
	// phaseOutSetLocked rather than per card by whoever asked.
	//
	// Meaningful only while the card sits in Game.PhasedOut. Not
	// copiable — CR 707.2 copies characteristics, not status. See
	// phasing.go and ADR 0084. Added in S46 (#1199).
	PhasedOutIndirect bool

	// TapOnPhaseIn is Oubliette's "Tap that creature as it phases in
	// this way" — a rider on ONE phase-in, consumed as it fires.
	//
	// A bool on the card rather than a delayed trigger because the
	// phase-in it rides on is a turn-based action or a duration
	// ending, and neither uses the stack (CR 702.26a), so there is
	// nothing for a trigger to sit on. See phasing.go and ADR 0084.
	// Added in S46 (#1199).
	TapOnPhaseIn bool

	// AbilitiesLostOnRestore marks a card that a restore brought back
	// with FEWER catalog abilities than the restore point recorded
	// (#522): the binary that wrote the file knew abilities for this
	// card that the binary that read it does not — an entry removed,
	// renamed or refactored between two deploys. The owner's decision
	// on #515 is to restore the table anyway, say so loudly, and stop
	// presenting the card as automated: Unimplemented answers true for
	// it, so the client shows the `manual` chip, because whatever the
	// engine still does for it is no longer what it did when the game
	// was captured. A card that comes back with MORE abilities is not
	// flagged — a new build adding abilities is normal.
	//
	// Set only by restoreCard (snapshot.go, abilityShortfallOf) and
	// cleared by NOTHING. It survives zone changes, undo, and every
	// later snapshot, and goes away only when the card itself leaves
	// the game. Carried by the snapshot. Added in S33 (#522).
	AbilitiesLostOnRestore bool

	// Fused marks a FUSED split spell on the stack (CR 702.102a, ADR
	// 0103 Decision 3): both halves were cast together from hand. The
	// card then carries both halves' combined characteristics
	// (CR 702.102b, 709.4d) and keys on FusedCatalogKey. Set only by
	// the cast path and cleared by MoveCard, so it never outlives the
	// stack. Carried by the snapshot, for a restore point taken with a
	// fused spell on the stack.
	Fused bool

	// Unlocked is a Room's two CR 709.5c designations, "left half
	// unlocked" and "right half unlocked" (ADR 0103). Battlefield state:
	// set as the permanent enters by the half that was cast (CR
	// 709.5d) and by UnlockDoorForEffect / LockDoorForEffect, cleared
	// when it leaves the battlefield (CR 400.7), not copiable (nothing
	// in the copy path reads it), and read by Designation.Active for
	// the door gate. One byte in the bool block. Carried by the
	// snapshot.
	Unlocked DoorMask

	// TokenArtOnly marks a ScryfallID (above) that ADR 0078's
	// token-art resolver chose for its PICTURE, as opposed to one
	// that names what the object IS. Set only by mintTokenLocked
	// (token_create.go), and only on the resolver's own stamp — a
	// token COPY (TokenCopyTemplate, tokenCopyOfSpell) carries the
	// COPIED card's real printing id and leaves this false, because
	// that ScryfallID genuinely is a printed identity (CR 707.2): a
	// token copy of a printed 0/0 still dies to CR 704.5f.
	//
	// ToughnessIsKnown and fromScryfallPrinting both read
	// `ScryfallID != ""` as "a printing stands behind this object".
	// That reading breaks the moment a vanilla token gets ART with no
	// identity behind it — a 0/0 Construct or Spirit Cleric token
	// would start dying to CR 704.5f the instant it had a picture, and
	// would start reporting a colour identity it doesn't print. This
	// bit is what lets both predicates keep meaning what their own
	// doc comments say while still telling a real copy from a bare
	// art stamp. See ADR 0078, "Two predicates that read
	// ScryfallID != ''".
	TokenArtOnly bool

	// ExertOnAttack is a staged choice to exert this creature as it
	// attacks (CR 701.43d, 508.1g; ADR 0130 §2): set by a declaration
	// verb beside AttackingTarget, paid and cleared by
	// commitAttackDeclarationLocked as the declaration locks in, and
	// cleared with AttackingTarget wherever the creature leaves combat
	// before that. True only between the verb and the lock-in.
	ExertOnAttack bool

	// EnlistOnAttack is a staged choice of the creature this attacker
	// enlists (CR 702.154a, 508.1g; enlist.go): set by a declaration
	// verb beside AttackingTarget, paid and cleared by
	// commitAttackDeclarationLocked as the declaration locks in, and
	// cleared with AttackingTarget wherever the creature leaves combat
	// before that. Non-nil only between the verb and the lock-in.
	EnlistOnAttack uuid.UUID

	// Suspected is the CR 701.60 designation described above
	// (SuspectedAt). Here for alignment, beside the other bools.
	Suspected bool

	// Renowned is the CR 702.112b renowned designation (ADR 0071
	// amendment 2026-10-09, #2049): the marker a renown trigger sets
	// as it resolves (renown.go), and what "if it's renowned" and "as
	// long as this creature is renowned" read.
	//
	// Set by becomeRenownedLocked and by nothing else. Once set it
	// STAYS set for as long as the permanent is on the battlefield (CR
	// 702.112b: "Once a permanent becomes renowned, it stays renowned
	// until it leaves the battlefield"), and it is "neither an ability
	// nor part of the permanent's copiable values" — so it is
	// Monstrous's field in every respect: not copiable
	// (CopiableValuesOf never reads it), kept through a control change,
	// cleared at both CR 400.7 sites, carried by clone and the
	// snapshot. Here for alignment, beside the other bools.
	Renowned bool

	// DealtCombatDamage is "has dealt combat damage" (#3172): the
	// object-history fact behind Ruric Thar's "has hexproof as long as
	// they haven't dealt combat damage yet". Set by emitDealDamageLocked
	// when combat damage this permanent was the source of actually
	// landed, and kept until the permanent leaves the battlefield (CR
	// 400.7: a new object has dealt nothing). Not a characteristic, so a
	// copy never takes it (CopiableValuesOf never reads it); carried by
	// clone and the snapshot like Renowned. Read through the
	// HasntDealtCombatDamage gate.
	DealtCombatDamage bool

	// DealtDamage is "has dealt damage" (Karakyk Guardian's "has
	// hexproof as long as it hasn't dealt damage yet"): DealtCombatDamage
	// for damage of any kind, noncombat damage and damage to a player or
	// a permanent alike. Set by emitDealDamageLocked when damage this
	// permanent was the source of actually landed (damage fully
	// prevented is not dealt) and kept until the permanent leaves the
	// battlefield (CR 400.7). Not a characteristic; carried by clone and
	// the snapshot. Read through the HasntDealtDamage gate.
	DealtDamage bool

	// Bestowed is CR 702.103b's "bestowed" status (ADR 0141, #2862): a
	// spell cast for its bestow cost, and the permanent that spell
	// becomes, is an Aura enchantment with enchant creature and not a
	// creature. Set by CastSpell when the bestow offer is claimed, and
	// by the battlefield entry of a bestowed spell (bestow.go).
	//
	// Cleared when the object ceases to be bestowed: its target is
	// illegal as it resolves (CR 702.103e), or it becomes unattached or
	// is attached to something illegal (CR 702.103f, 702.103g). Cleared
	// at both CR 400.7 sites too, on every zone change, because a new
	// object was never cast bestowed. Not a copiable value (CR 707.2);
	// a copy of a bestowed SPELL is bestowed by CR 702.103c, which the
	// spell copy gets by copying the card. Carried by clone and the
	// snapshot. Here for alignment, beside the other bools.
	Bestowed bool

	// EnchantSwapped is ADR 0154 decision 4: this Aura has lost its
	// printed enchant clause and gained "enchant creature put onto the
	// battlefield with this Aura" (Animate Dead's and Dance of the
	// Dead's enters trigger). attachmentLegalLocked reads it before the
	// catalog clause, as it reads Bestowed: the Aura is legal only on the
	// permanent EnchantReturned names, and AttachForEffect refuses to move
	// it anywhere else (CR 701.3b).
	//
	// A continuous effect from a resolved ability (CR 611.2c) whose
	// affected object is this Aura, so it ends when the Aura changes
	// zones: cleared at both CR 400.7 sites, beside Bestowed. Not a
	// copiable value. Carried by clone and the snapshot.
	// EnchantReturned (the creature it names) sits beside AttachedEpoch,
	// for alignment.
	EnchantSwapped bool

	// ReturnedAura is the Aura form of a card that "returns to the
	// battlefield. It's an Aura enchantment with enchant <clause> and
	// '<ability>'. It loses all other abilities" (Harold and Bob, First
	// Numens; Bronzehide Lion's wording; ADR 0154's 2026-10-23
	// amendment, returned_aura.go). Set as the entry lands, before the
	// CR 303.4f host is attached and before EventETB, by
	// ReturnFromGraveyardAsAuraForEffect. The card's own statics read it
	// (effects.ReturnedAuraForm): the layer-4 type set, the layer-6
	// removal and the grant to the enchanted permanent. The enchant
	// clause is CardDef.ReturnedAura, read first by attachmentLegalLocked
	// when this is set.
	//
	// Cleared at both CR 400.7 sites on every zone change, so a card that
	// dies as an Aura comes back as the creature card it prints. Not a
	// copiable value (CR 707.2). Carried by clone and the snapshot.
	//
	// Also set on a permanent that "becomes an Aura with enchant
	// creature" while it is on the battlefield (BecomeAuraForEffect,
	// Last Voyage of the _____): the same Aura form, the same clause
	// lookup, ended by the same zone change.
	ReturnedAura bool

	// AuraFormEndBy and AuraFormEndCost are a licid's "You may pay {X} to
	// end this effect" (#5781, licid.go, ADR 0154 amendment 2026-11-25):
	// the player who may end the effect that made this permanent an Aura
	// (the controller of the ability that created it, CR 109.5) and the
	// cost, in brace notation. Set with ReturnedAura by
	// BecomeLicidAuraForEffect; both cleared when the effect ends
	// (SpecialActionEndEffect) and at both CR 400.7 sites. Not copiable
	// (CR 707.2). Carried by clone and the snapshot.
	AuraFormEndBy   uuid.UUID
	AuraFormEndCost string

	// AttachedPinned says AttachedEpoch was recorded for this link, so a
	// battlefield host is judged by it (#3159; documented beside
	// AttachedEpoch, kept here for alignment). AttachForEffect sets it
	// for every card host. Cleared wherever AttachedTo is.
	AttachedPinned bool

	// Conjured marks a card that a conjure made (conjure.go, ADR 0099
	// amendment 2026-11-24): a real card with a printed card's
	// characteristics that was in nobody's deck. Nothing in the rules
	// reads it ("treat conjured cards like cards"); it is for the
	// readers that would otherwise assume every card came from a
	// decklist, and for the view. Kept through zone changes, because the
	// card is still the card that was conjured. Carried by the snapshot.
	Conjured bool

	// NotFromStartingDeck marks a card that did not begin the game in its
	// owner's starting deck (CR 103.2a; S7-06, starting_deck.go): set
	// aside outside the game as the deal began, conjured, or minted from
	// the card database. Kept through zone changes, cleared by a restart
	// (CR 727.2). Read through Game.FromStartingDeckOf. Carried by the
	// snapshot.
	NotFromStartingDeck bool

	// TokenCard marks a "token card" (S7-11, token_card.go): a card made
	// from nothing by a "create … token cards and put them into <zone>"
	// instruction. Off the battlefield it is a card; on the battlefield it
	// is a token, which MoveCard stamps on its type line as it arrives and
	// takes off as it leaves (Card.syncTokenCardStatus). Kept through zone
	// changes. Carried by the snapshot.
	TokenCard bool

	// PhaseInBarredWhileTapped changes the PhaseInBarredBy bar's condition
	// from "you control ~" to "~ remains tapped" (The Pandorica, #6095):
	// the source must be on the battlefield as the object
	// PhaseInBarredEpoch names and tapped, whoever controls it, and
	// PhaseInBarredFor is unused. The rest is the same bar: a prohibition,
	// cleared for good once it stops holding (CR 611.2b).
	PhaseInBarredWhileTapped bool

	// PhaseInBarredWhileFaceUp changes the PhaseInBarredBy bar's
	// condition to "~ remains face up" for a permanent source (S82 GAP12:
	// The Doctor's Childhood Barn's chaos ability lent to Polis the
	// Planeshifter): the source must be on the battlefield as the object
	// PhaseInBarredEpoch names and face up (CR 708.2), whoever controls
	// it, and PhaseInBarredFor is unused. A face-up planar card source
	// needs no flag: it is read in the planar zone.
	PhaseInBarredWhileFaceUp bool

	// PhaseInOnPlaneswalk is "phase out until a player planeswalks"
	// (Unyaro, S8-07, CR 901.11): the permanent is not on the untap
	// step's clock (CR 502.1); it phases in as the next player
	// planeswalks, whenever that is (endPlayerPlaneswalksDurationsLocked).
	// Meaningful only while the card sits in Game.PhasedOut.
	PhaseInOnPlaneswalk bool

	// PhaseInOnVisitRollBy and PhaseInOnVisitRollAtMost sit beside
	// PhaseInBarredThroughTurn, for alignment (S9-03).

	// PlanarTriggersTwice is Fractured Realities' "if a triggered ability
	// of that plane triggers, that ability triggers an additional time"
	// (S8-07), on a planar card it planeswalks to: each of the card's own
	// triggered abilities triggers once more (CR 603.2d), the "when you
	// planeswalk to" ones included. Set while the card is still in the
	// planar deck, so the planeswalk to it sees it; cleared as the card is
	// planeswalked away from (CR 901.7a: a new object), once its "when you
	// planeswalk away" abilities have looked back at it.
	PlanarTriggersTwice bool

	// TributePaid records that the opponent chosen for this permanent's
	// tribute put the +1/+1 counters on it as it entered (CR 702.104a);
	// "if tribute wasn't paid" (CR 702.104b) is its negation. Stamped at
	// entry from ReplacementEvent.EntersTributePaid. Per instance,
	// carried by the snapshot, cleared when the permanent leaves the
	// battlefield (CR 400.7). Not a copiable value (CR 707.2).
	TributePaid bool

	// Combined says this object's printed values are several cards'
	// combined into one (S8-18, combined.go): it has each of their names,
	// which Name joins with CombinedNameSeparator, and their total power
	// and toughness, combined mana costs, types and text boxes. A
	// copiable value (PrintedValues.Combined): a copy of a combined
	// creature has every one of its names too. False for every other
	// object.
	Combined bool

	// KeywordsOnlyText records whether every ability the card's printed
	// oracle text prints is a keyword ability (CR 702), per
	// KeywordsOnlyInText (S82 GAP6, TL;DR's "if it has any abilities other
	// than keywords"). Stamped by the deck importer beside NoAbilitiesText,
	// for the same reason: game.Card carries no oracle text, and the
	// catalog runs some keywords as triggers or replacements, so its rows
	// cannot tell a keyword from any other ability. PrintedUnknown (the
	// zero value) on a card that was never imported. Re-derived from the
	// face that is up by SetFace, and a copiable value (PrintedValues).
	// Read through HasNonKeywordAbility.
	KeywordsOnlyText PrintedFact
	// Unearthed is "it was unearthed" (S9-14, #6479, Malfegor Avatar): set
	// on the graveyard card by unearth just before it returns
	// (MarkUnearthedForEffect), kept by that return and by the unearthed
	// permanent's move to exile, and cleared by every other move (MoveCard,
	// unearthedMoveKeepsMark). Carried by the snapshot; not a copiable
	// value. Additive within the snapshot version (#522).
	Unearthed bool

	// stackColored says stackColors is the spell's colour (#6088,
	// spell_colors.go; documented beside stackColors, kept here for
	// alignment). A derived cache: never snapshotted.
	stackColored bool
	// stackSubtyped says stackSubtypes is the spell's subtype list.
	stackSubtyped bool

	// ContraptionBack marks a Contraption card (the Unstable Contraption
	// back; contraptions.go). Like AstrotoriumBack it is a fact about the
	// physical card, stamped by the importer from the printed type line,
	// so it holds in every zone, is not copiable, and a token never has
	// it (HasContraptionBack). It seats the card in its owner's
	// Contraption deck and drives the scrapheap replacement.
	ContraptionBack bool

	// SleevedTransformed marks a transform card its own front face put
	// into a library "transformed" (Plant a Sapling, a Mystery Booster 2
	// playtest card: "shuffle this spell into its owner's library
	// transformed. (For playtesting purposes, put it into its sleeve upside
	// down.)"). The card is back face up from then on in every zone, an
	// exception to CR 712.8a that the card itself prints, and it may be
	// cast as its back face only (CastableFaces): "You can't cast this face
	// unless it's been transformed by the front face." Written only by
	// SleeveTransformedInLibraryForEffect; never cleared, since the card
	// stays upside down in its sleeve. See sleeved_transformed.go.
	SleevedTransformed bool

	// IsSignatureSpell marks an Oathbreaker deck's signature spell
	// (#8522): the instant or sorcery that starts the game in the command
	// zone beside its Oathbreaker. It routes the card into the command
	// zone when the deck is seated, and stays on the card in every zone,
	// as a commander's designation does (CR 903.3). The deck importer
	// sets IsCommander on it too, so the command-zone cast and the
	// per-card tax (Player.CommanderCasts) reach it; this flag tells it
	// from the Oathbreaker. The rules that read it (casting only while
	// its Oathbreaker is on the battlefield, the return to the command
	// zone) belong to the Oathbreaker engine slice.
	IsSignatureSpell bool

	// ArtifactTextRef records whether the card's printed rules text
	// uses the word artifact or Contraption, per ArtifactTextRefInText
	// (S82 GAP7 f147, #6479). Stamped by the deck importer beside
	// FlashbackText, for the same reason: game.Card carries no oracle
	// text. PrintedUnknown (the zero value) on a card that was never
	// imported. Re-derived from the face that is up by SetFace. Read
	// through RefersToArtifactsOrContraptions, for Kindly Cognician's
	// "spells you cast that refer to artifacts or Contraptions in their
	// rules text". Not a copiable value, for WarpText's reason.
	ArtifactTextRef PrintedFact

	// PTCDADropped is ColorCDADropped for power and toughness: a copy
	// exception gave this object a specific size ("except it's 1/1"), so
	// it did not take the copied object's ability that defines them (CR
	// 707.9d, #9063). That ability is a catalog row found through the
	// copied oracle ID, so the object has to say it lacks it. A copiable
	// value; written by SetCopyExceptionPT and SetPowerToughness, read by
	// withoutPTCDA, reset with ColorCDADropped.
	PTCDADropped bool
}

// AddKnower marks `viewerID` as having seen this card. No-op for
// uuid.Nil (admin / spectator placeholder). Idempotent. Added in
// S13.5.
func (c *Card) AddKnower(viewerID uuid.UUID) {
	if viewerID == uuid.Nil {
		return
	}
	if c.KnownBy == nil {
		c.KnownBy = make(map[uuid.UUID]bool)
	}
	c.KnownBy[viewerID] = true
}

// AddKnowersAll marks every supplied viewer as a knower. Used by
// public-zone moves (battlefield, stack, exile, graveyard) and by
// reveal effects (Thoughtseize, Telepathy, scry).
func (c *Card) AddKnowersAll(viewerIDs []uuid.UUID) {
	for _, id := range viewerIDs {
		c.AddKnower(id)
	}
}

// ClearKnown drops every knower for this card. Used by shuffle and
// hidden-zone "lose track" cases.
func (c *Card) ClearKnown() {
	c.KnownBy = nil
}

// IsKnownTo reports whether `viewerID` is currently a knower of
// this card's identity. uuid.Nil (admin / spectator) always returns
// true so admin sessions see everything.
func (c *Card) IsKnownTo(viewerID uuid.UUID) bool {
	if viewerID == uuid.Nil {
		return true
	}
	if c.KnownBy == nil {
		return false
	}
	return c.KnownBy[viewerID]
}

// CurrentPower returns the card's combat-relevant power: the
// post-layer effective power (S16: anthems, CDAs, etc.) plus what
// every P/T counter on it adds (+1/+1, -1/-1, -2/-1, +1/+0 … —
// CR 122.1a, #1664). Reads via Effective()
// so layer-7c modifications (Glorious Anthem) and layer-7a CDAs
// (Tarmogoyf) flow through naturally without combat code needing
// to know about the layer engine.
//
// Effective().Power equals printed power for cards with no static
// abilities affecting them, so the pre-S16 behavior is preserved
// for the vast majority of cards. Negative results clamp to zero
// (a -3/-3 modifier on a 2/2 deals no damage, not negative damage).
//
// Caller responsibility: when invoked from a write mutation that
// followed a static-ability-relevant state change (cast a spell,
// move a permanent), call g.RecomputeLayersIfStaleLocked first so
// Effective() reflects the new state. Combat damage and the SBA
// loop both do this at their top, and a card read through
// LookupCardForEffect or BattlefieldCardsForEffect during a resolution
// already has it done (#4909).
func (c Card) CurrentPower() int { return clampPower(c.PowerForComparison()) }

// clampPower is CurrentPower's rule on a power already read: a
// negative power deals no damage, so it reads as zero.
func clampPower(p int) int {
	if p < 0 {
		return 0
	}
	return p
}

// BasePower is the permanent's base power (CR 208.4b): the power the
// layer pass had after layer 7b, so the printed value as changed by a
// copy effect, a characteristic-defining ability or an effect that
// sets power, and not by a pump, an anthem or a counter. Kutzil,
// Malamet Exemplar compares it with PowerForComparison ("power greater
// than its base power"). Off the battlefield no layer pass has run and
// it is the printed power.
func (c Card) BasePower() int {
	if c.effective != nil {
		return c.basePower
	}
	return printedShared(&c).Power
}

// BaseToughness is the toughness the layer pass had after layer 7b, the twin
// of BasePower (CR 208.4b): the printed value as changed by a copy effect or an
// effect that sets toughness, and not by a pump, an anthem or a counter. Off
// the battlefield no layer pass has run and it is the printed toughness.
func (c Card) BaseToughness() int {
	if c.effective != nil {
		return c.baseToughness
	}
	return printedShared(&c).Toughness
}

// PowerForComparison includes layers and counters without clamping negative
// values. Skulk compares actual power; CurrentPower clamps damage to zero.
func (c Card) PowerForComparison() int {
	p, _ := ptWithCounters(effectiveOf(&c), c.Counters)
	return p
}

// CountedPower is what this creature counts for when it is tapped to
// pay a crew or saddle cost (ADR 0186 Decision 4): the number the
// payment sums, which is NOT always its power. use names the cost
// (CostPowerCrew or CostPowerSaddle); zero means "plain power", which is
// what teamwork and every other total-power cost count.
//
//  1. Start from PowerForComparison (layers and P/T counters, not
//     clamped). If a rule for this use says UseToughness, start from the
//     toughness instead.
//  2. Multiply by the Multiplier of every rule for this use that has one
//     ("as though its power were tripled"), then add the Bonus of every
//     rule for this use. Two bonuses add up.
//  3. Clamp at zero, as CurrentPower does: a creature never takes power
//     away from a total, but the bonus is added BEFORE the clamp, so a
//     -1/1 with "+2" counts 1, not 2 (owner decision 2, 2026-10-14).
//
// The order of 1 and 2 is the ADR's reading; no ruling says how the two
// combine and no Commander-legal card gives a creature both. Same caller
// responsibility as CurrentPower: layers must be fresh.
func (c Card) CountedPower(use CostPowerUse) int {
	eff := effectiveOf(&c)
	p, t := ptWithCounters(eff, c.Counters)
	if use == 0 {
		return clampPower(p)
	}
	for _, r := range eff.CostPower {
		if r.Uses&use != 0 && r.UseToughness {
			p = t
			break
		}
	}
	for _, r := range eff.CostPower {
		if r.Uses&use != 0 && r.UseToughnessIfGreater && t > p {
			p = t
		}
	}
	for _, r := range eff.CostPower {
		if r.Uses&use != 0 && r.Multiplier > 1 {
			p = SaturatingMul(p, r.Multiplier)
		}
	}
	for _, r := range eff.CostPower {
		if r.Uses&use != 0 {
			p = SaturatingAdd(p, r.Bonus)
		}
	}
	return clampPower(ClampCount(p))
}

// ptWithCounters adds every P/T counter on the object to its
// effective power and toughness — #1664: every P/T counter kind
// (CR 122.1a), not just +1/+1 and -1/-1 — see pt_counters.go. The one
// definition PowerForComparison, CurrentToughness and PowerToughness
// share, so the three cannot drift.
func ptWithCounters(eff Characteristic, counters map[string]int) (power, toughness int) {
	if eff.PTLocked {
		// pt_lock.go: "can't be anything other than N/M" beats the
		// counters too (CR 101.2).
		return eff.PTLockPower, eff.PTLockToughness
	}
	power, toughness = eff.Power, eff.Toughness
	if counters != nil {
		dp, dt := PTCounterDelta(counters)
		if eff.PTSwitched {
			// CR 613.4d: the switch comes after the counters (7c), but
			// the counters are read here, after the pass switched the
			// rest. Crossing their deltas is the same answer.
			dp, dt = dt, dp
		}
		power = SaturatingAdd(power, dp)
		toughness = SaturatingAdd(toughness, dt)
	}
	// #3040: pinned even with no counters — a layer 7 effect that
	// scales on the board can overflow on its own.
	return ClampCount(power), ClampCount(toughness)
}

// PowerToughness is CurrentPower, PowerForComparison and
// CurrentToughness from ONE read of Effective(). The view needs all
// three for every card on every frame, and three reads were three
// rebuilds of an off-battlefield card's baseline before the printed
// cache, and are three cache validations and three kilobyte receiver
// copies after it (#1498).
func (c *Card) PowerToughness() (current, forComparison, toughness int) {
	return PowerToughnessFrom(c, effectiveOf(c))
}

// PowerToughnessFrom is PowerToughness for a caller that already holds
// the card's effective characteristic, EffectiveOf(c) (#3823).
func PowerToughnessFrom(c *Card, eff Characteristic) (current, forComparison, toughness int) {
	forComparison, toughness = ptWithCounters(eff, c.Counters)
	return clampPower(forComparison), forComparison, toughness
}

// CurrentToughness returns the card's combat-relevant toughness:
// the post-layer effective toughness (S16: anthems, CDAs) plus what
// every P/T counter on it adds (CR 122.1a, #1664). Used by the lethal-
// damage and 0-toughness SBAs (S13.1). May be zero or negative —
// callers compare against DamageMarked directly. NOT clamped (cf.
// CurrentPower) because the SBAs need to tell a real 0 from the
// importer's stand-in 0; ToughnessIsKnown below is where that
// distinction is made, and this number means nothing for an object
// it answers false for.
//
// Same caller responsibility as CurrentPower: ensure
// RecomputeLayersIfStaleLocked has been called for this game state.
func (c Card) CurrentToughness() int {
	_, t := ptWithCounters(effectiveOf(&c), c.Counters)
	return t
}

// ToughnessIsKnown reports whether the engine knows what this
// object's toughness IS. It is the only gate on the toughness
// state-based action, and the one precondition CR 704.5f has in this
// engine.
//
// CR 704.5f has no precondition in paper: a creature with toughness 0
// or less is put into its owner's graveyard, full stop. The gate
// exists because Card.Toughness is not always a toughness. The deck
// importer parses Scryfall's printed string with strconv.Atoi and
// writes 0 when that fails, so a `*` creature, a printing the
// importer could not resolve, a token template with no body and every
// test fixture that typed a creature line without a body all arrive
// carrying a 0 that means "no number here". Killing those on sight is
// the bug the skip has always existed to prevent; letting the skip
// cover a REAL 0 is #683, #690 and #691.
//
// The answer, in the order it is decided:
//
//  1. A nonzero Toughness, or any counter on the object, was never in
//     question. The fast path, and almost every permanent on almost
//     every board.
//
//  2. A layer 7a or 7b effect DEFINED the P/T in the current pass
//     (Characteristic.PTDefined). Consuming Aberration and Lord of
//     Extinction print `*`, but this engine computes them, so
//     Effective().Toughness is the answer and empty graveyards really
//     do make them 0/0 (#690). This is the branch that lets a CODED
//     characteristic-defining ability out of the skip while an
//     uncoded one stays in it, and the only one that reaches a token,
//     which has no printing behind it.
//
//  3. Otherwise a `*` toughness is the importer's stand-in and the
//     engine does NOT know the number (Card.VariableToughness). A
//     Mortivore nobody has coded keeps the skip, losing its last
//     counter included (#683).
//
//  4. A 0 the engine WATCHED arrive: the object's counters went from
//     some to none (Card.LostLastCounter, #683). Holds for tokens and
//     fixtures as well as for printings.
//
//  5. A token whose template declares its 0 is the printed one
//     (Card.PrintedPTKnown) — the living weapon Germ. Opt-in per
//     template, so the body-less fixtures below keep the skip.
//
//  6. A printing behind the object (ScryfallID). Its 0 came out of
//     Scryfall's printed toughness and parsed as a number, because
//     branch 3 already took every printing where it did not. That is
//     a real printed 0/0 — a Hangarback Walker cast for X=0, a
//     Wildwood Scourge that entered with no counters — and CR 704.5f
//     puts it into its owner's graveyard at once, as it does in paper
//     (#691).
//
// What stays skipped is the set with no printing, no computed P/T and
// no counter history: test fixtures that left the body at 0, and 0/0
// token templates. Both are objects the engine genuinely has no
// toughness for.
//
// Caller responsibility is CurrentToughness': the effective
// characteristic must be fresh, so call RecomputeLayersIfStaleLocked
// first. The state-based action loop does.
func (c Card) ToughnessIsKnown() bool {
	if c.Toughness != 0 || len(c.Counters) > 0 {
		return true
	}
	if c.effective != nil && c.effective.PTDefined {
		return true
	}
	if c.VariableToughness {
		return false
	}
	// ADR 0078: `ScryfallID != ""` used to mean "a printing stands
	// behind this object, so its 0 is a real printed 0" — true for
	// every card that had gone through deck import and false for a
	// conjured object (a token, a test fixture, the demo seed). ADR
	// 0078 stamps a token's ScryfallID with a resolved ART id, which
	// is not that signal at all: a 0/0 Construct or Spirit Cleric
	// token would otherwise read as "printed 0" the moment it got art
	// and fall into CR 704.5f the instant it lost its counters.
	// `!c.TokenArtOnly` keeps this reading `ScryfallID` the way its
	// own doc comment says to, while still trusting the id a token
	// COPY carries (TokenArtOnly is false there — see its doc).
	return c.PrintedPTKnown || c.LostLastCounter || (c.ScryfallID != "" && !c.TokenArtOnly)
}

// --- card-type predicates ------------------------------------
//
// These read the card's EFFECTIVE types — the post-CR-613 view the
// layer engine computes — not the printed type line. That is the
// whole of #255 / #258 / #344 / #348: before this, layer 4 was
// computed, projected onto the wire, and then invisible to combat,
// state-based actions, targeting and the catalog's own Creature()
// predicate, because every one of them landed here and here read
// Card.TypeLine.
//
// Three properties make the reroute safe:
//
//  1. Card.Effective() is a pure read of the cached resolution. It
//     never triggers a recompute, so a static ability's AppliesTo
//     predicate can call IsLand() from inside the layer pass
//     without re-entering it. A type predicate that DID kick off a
//     recompute would recurse through applyLayerLocked forever;
//     keeping Effective() passive is the invariant that forbids it.
//  2. Off the battlefield the cache is nil and these fall through
//     to the printed type line — unless a battlefield static over
//     objects off the battlefield has stamped the object
//     (Card.zoneLayered, #3862, ADR 0039's 2026-10-15 amendment):
//     Maskwood Nexus' creature card in a hand, Mycosynth Lattice's
//     colourless spell. With no such static every card in a hand,
//     library, graveyard, exile or on the stack reads printed, as
//     before.
//  3. Freshness is the caller's job, exactly as it already was for
//     CurrentPower / CurrentToughness: a write path that reads
//     types after a state change calls
//     g.RecomputeLayersIfStaleLocked first. Every read path goes
//     through ReadSnapshot, which does it for them.
//
// Callers that genuinely want the PRINTED type — CR 707.2 copiable
// values, a deck-construction check, anything that must not move
// when a Blood Moon lands — use the PrintedIs* accessors below.

// IsCreature reports whether the card is a creature right now,
// after continuous effects. Covers "Creature — Human Wizard" and
// "Legendary Artifact Creature — Golem" alike, plus a land a
// Layer-4 static has animated and a Theros god whose devotion gate
// is unmet. An empty type line with no layer effect on it returns
// false (placeholder cards from the demo seed are conservatively
// treated as non-creatures).
func (c Card) IsCreature() bool { return c.HasCardType("creature") }

// IsLand reports whether the card is a land after continuous
// effects.
func (c Card) IsLand() bool { return c.HasCardType("land") }

// IsInstant reports whether the card is an instant. Instants share
// the priority window with activated abilities — they're castable
// any time the caller holds priority.
func (c Card) IsInstant() bool { return c.HasCardType("instant") }

// IsSorcery reports whether the card is a sorcery. Sorceries are
// sorcery-speed only — main phase, stack empty, caller is the
// active player.
func (c Card) IsSorcery() bool { return c.HasCardType("sorcery") }

// IsArtifact reports whether the card is an artifact after
// continuous effects — Mycosynth Lattice's "all permanents are
// artifacts in addition to their other types" lands here.
func (c Card) IsArtifact() bool { return c.HasCardType("artifact") }

// IsEnchantment reports whether the card is an enchantment.
func (c Card) IsEnchantment() bool { return c.HasCardType("enchantment") }

// IsPlaneswalker reports whether the card is a planeswalker.
func (c Card) IsPlaneswalker() bool { return c.HasCardType("planeswalker") }

// IsBattle reports whether the card is a battle (post-MoM card type).
func (c Card) IsBattle() bool { return c.HasCardType("battle") }

// IsPermanent reports whether the card resolves to the battlefield.
// Per CR 110.4, the permanent types are artifact, creature,
// enchantment, land, planeswalker, and battle. Instants and sorceries
// are explicitly NOT permanents (they resolve to the graveyard).
func (c Card) IsPermanent() bool {
	return c.IsArtifact() ||
		c.IsCreature() ||
		c.IsEnchantment() ||
		c.IsLand() ||
		c.IsPlaneswalker() ||
		c.IsBattle()
}

// IsToken reports whether the object is a token (CR 111). Token type
// lines are stamped "Token Creature — Goblin" by the catalog's token
// templates and "Token" is not a card type, so the printed line is
// the test — the one effects.IsToken has always made, now here so the
// engine can make it too.
//
// A token is not a card (CR 108.2), and a token that has left the
// battlefield can't move to another zone or come back onto the
// battlefield (CR 111.8). Since #596 this is also what the CR 704.5d
// state-based action reads — a token in any zone but the battlefield
// ceases to exist at the next state check (token_existence.go). Until
// that check runs, a token tucked into a library (Chaos Warp) is
// still sitting there as an object, and a move that promises "a
// permanent card" out of a hidden zone refuses it with this.
func (c Card) IsToken() bool { return IsTokenPtr(&c) }

// HasCardType reports whether the card's effective card types
// include `lowerType`, which MUST be lowercase (every caller in
// this package passes a literal).
//
// The nil-cache branch is not only an optimisation that keeps a
// hot predicate allocation-free: it makes the off-battlefield
// answer bit-for-bit the pre-layer answer, so a card that never
// reaches the layer engine cannot change behaviour because of this
// file. The cached branch compares whole type tokens instead of
// searching for a substring, which is strictly more accurate —
// "Island" no longer contains a "land" type by accident of
// spelling.
// The face-down guard on the printed branch (and on the three
// accessors below) is ADR 0069 decision 3's stated cost: the VALUE of
// the CR 708.2 body has one definition, faceDownCharacteristic, but
// the READS are where they always were, because these accessors take
// a deliberate fast path off the printed fields when the layer cache
// is cold. Without it a manifested Forest still answers "land" to
// every predicate that runs before the first recompute.
func (c Card) HasCardType(lowerType string) bool { return hasCardType(&c, lowerType) }

// hasCardType is HasCardType without the copy, for the internal readers
// that hold a pointer (#1498).
func hasCardType(c *Card, lowerType string) bool {
	if c.effective == nil {
		// #3862: off the battlefield, a static's layer-4 answer for the
		// object (zone_layers.go) before the printed card's.
		if z := c.zoneLayered; z != nil {
			return typeListHas(z.Types, lowerType)
		}
		if c.faceDownPermanent() {
			return typeListHas(faceDownCharacteristic(*c).Types, lowerType)
		}
		// S7-04: a type a perpetual change added ("perpetually becomes a
		// creature") is part of the card in every zone (perpetual.go).
		if perpetualChangesTypes(c) {
			return typeListHas(effectiveOf(c).Types, lowerType)
		}
		// ADR 0141, CR 702.103b: a bestowed spell is an Aura
		// enchantment and not a creature (bestow.go).
		if c.Bestowed {
			return typeListHas(bestowBaseline(c).Types, lowerType)
		}
		if typeLineHas(c.TypeLine, lowerType) {
			return true
		}
		// #5427, CR 113.6c: a type the card's own text gives it while
		// it isn't on the battlefield (off_battlefield_self.go).
		self := offBattlefieldSelfOf(c)
		return self != nil && self.hasType(lowerType)
	}
	return typeListHas(c.effective.Types, lowerType)
}

// HasSubtype reports whether the card's effective subtypes include
// `subtype`, case-insensitively. This is the accessor a Layer-4
// land-type grant (Urborg, Tomb of Yawgmoth) becomes visible
// through: CR 305.6's intrinsic mana abilities key off the basic
// land TYPE, never off the Basic supertype.
//
// Changeling (CR 702.73a) is answered here rather than by writing
// ~345 subtypes into the Characteristic, for the reasons on
// HasAllCreatureTypes. It is checked AFTER the printed / effective
// list so an ordinary card pays only a slice scan, and it is checked
// on both branches because 702.73a works in every zone — a Woodland
// Changeling in a graveyard really is an Elf, which is what a tribal
// reanimator or a lord counting from exile has to see.
func (c Card) HasSubtype(subtype string) bool { return hasSubtype(&c, subtype) }

// hasSubtype is HasSubtype without the receiver copy (#2113).
func hasSubtype(c *Card, subtype string) bool {
	// #3862: off the battlefield, a static's layer-4 answer for the
	// object (zone_layers.go), built on the same baseline the branches
	// below read, face-down and bestowed included.
	if c.effective == nil && c.zoneLayered != nil {
		if typeListHas(c.zoneLayered.Subtypes, subtype) {
			return true
		}
		return IsCreatureType(subtype) && HasAllCreatureTypes(c)
	}
	// CR 708.2: a face-down permanent has no subtypes but the ones an
	// effect LISTED for it (#1270) — Cyber Conversion's Cyberman,
	// Yedora's Forest — so it is not a Human, not an Elf, and — the
	// reason this branch precedes the changeling check below — not
	// every creature type either: the card underneath's changeling is
	// text the object does not have.
	if c.faceDownPermanent() {
		if c.effective != nil {
			return typeListHas(c.effective.Subtypes, subtype)
		}
		return typeListHas(faceDownCharacteristic(*c).Subtypes, subtype)
	}
	if c.effective == nil && perpetualChangesTypes(c) {
		// S7-04: a subtype a perpetual change added is part of the card in
		// every zone (perpetual.go).
		if typeListHas(effectiveOf(c).Subtypes, subtype) {
			return true
		}
		// S8-02: "perpetually becomes a Spirit" REPLACES its creature
		// types, so a printed one it lost is not read below.
		if IsCreatureType(subtype) && perpetualSetsCreatureTypes(c) {
			return HasAllCreatureTypes(c)
		}
	}
	if c.effective == nil && c.stackSubtyped {
		// S8-32: creature types an effect set on a SPELL
		// (spell_creature_types.go).
		return typeListHas(c.stackSubtypes, subtype)
	}
	if c.effective == nil {
		// ADR 0141, CR 702.103b: a bestowed spell is an Aura and has no
		// creature types, changeling or not (bestow.go).
		if c.Bestowed {
			return typeListHas(bestowBaseline(c).Subtypes, subtype)
		}
		_, _, printed := printedTypeParts(c)
		if c.TextWords != nil {
			// A spell whose type line a text change reached (CR 612.2,
			// #3872): the baseline with the changed words.
			printed = effectiveOf(c).Subtypes
		}
		if typeListHas(printed, subtype) {
			return true
		}
		// #5427, CR 113.6c: and a subtype the card's own text gives it
		// while it isn't on the battlefield (off_battlefield_self.go).
		// A spell with a changed word has it in the baseline above,
		// already read through the change (CR 612.2).
		if c.TextWords == nil {
			if self := offBattlefieldSelfOf(c); self != nil && self.hasSubtype(subtype) {
				return true
			}
		}
	} else if typeListHas(c.effective.Subtypes, subtype) {
		return true
	}
	return IsCreatureType(subtype) && HasAllCreatureTypes(c)
}

// HasSupertype reports whether the card's effective supertypes
// include `supertype` ("basic", "legendary", "snow"),
// case-insensitively. Effective, not printed, so a supertype an effect
// adds or removes is visible here — the reader landwalk's "nonbasic"
// needs (CR 205.4c: a land without the basic supertype is nonbasic,
// whatever land types it has).
//
// Added for nonbasic landwalk (#705); IsLegendary is the same read for
// the one supertype the legend rule asks about.
func (c Card) HasSupertype(supertype string) bool {
	if c.effective == nil {
		if z := c.zoneLayered; z != nil {
			return typeListHas(z.Supertypes, supertype)
		}
		// CR 708.2: no supertypes either — a face-down legendary
		// permanent is not legendary, which is why two face-down
		// copies of the same legend can coexist.
		if c.FaceDownIsPermanent() {
			return false
		}
		// S7-22: a commander promoted to legendary is legendary in
		// every zone (perpetual.go).
		if perpetualChangesSupertypes(&c) {
			return typeListHas(effectiveOf(&c).Supertypes, supertype)
		}
		super, _, _ := printedTypeParts(&c)
		return typeListHas(super, supertype)
	}
	return typeListHas(c.effective.Supertypes, supertype)
}

// --- printed card-type predicates -----------------------------
//
// The deliberate other half of the split. These read the printed
// type line and are immune to every continuous effect, which is
// what CR 707.2's copiable values and any "what does this card
// actually say" question need. A separate, explicitly named
// surface rather than a bool argument, so a call site's choice
// between the two is visible in the diff that makes it.

// PrintedIsCreature reports whether the PRINTED type line says
// creature, ignoring every continuous effect.
func (c Card) PrintedIsCreature() bool { return typeLineHas(c.TypeLine, "creature") }

// PrintedIsLand reports whether the PRINTED type line says land,
// ignoring every continuous effect.
func (c Card) PrintedIsLand() bool { return typeLineHas(c.TypeLine, "land") }

// PrintedIsArtifact reports whether the PRINTED type line says artifact,
// ignoring every continuous effect.
func (c Card) PrintedIsArtifact() bool { return typeLineHas(c.TypeLine, "artifact") }

// typeListHas reports whether `types` holds `needle` as a whole
// token, case-insensitively.
func typeListHas(types []string, needle string) bool {
	for _, t := range types {
		if equalFoldASCII(t, needle) {
			return true
		}
	}
	return false
}

// equalFoldASCII is strings.EqualFold restricted to ASCII. Type and
// subtype names are ASCII in every Scryfall type line, and this
// runs once per candidate per predicate per snapshot, so the
// allocation-free byte loop earns its place.
func equalFoldASCII(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		x, y := a[i], b[i]
		if x >= 'A' && x <= 'Z' {
			x += 'a' - 'A'
		}
		if y >= 'A' && y <= 'Z' {
			y += 'a' - 'A'
		}
		if x != y {
			return false
		}
	}
	return true
}

// typeLineHas reports whether one WORD of the type line is `needle`,
// case-insensitively. The words are the supertypes and card types
// before the dash and the subtypes after it: the line splits on
// whitespace, the em dash and the "//" between faces. A whole-word
// match, not a substring one (#5213): "Token Artifact — Lander" has
// the subtype Lander and is not a land, and "Land" is not "Island".
// A hyphenated subtype (Assembly-Worker) is one word. The needle is
// one word; a needle with a space in it matches nothing. Returns
// false for an empty TypeLine (placeholder cards from the demo seed
// are conservatively treated as no-type).
func typeLineHas(typeLine, needle string) bool {
	if typeLine == "" || needle == "" {
		return false
	}
	// The obsolete "Summon [creature type]" line is a creature's (CR
	// Glossary, "Summon (Obsolete)"; parseTypeLine reads it the same way).
	if len(typeLine) > 7 && typeLine[:7] == "Summon " && equalFoldASCII(needle, "creature") {
		return true
	}
	start := 0
	for i := 0; i < len(typeLine); {
		sep := typeLineSeparatorLen(typeLine, i)
		if sep == 0 {
			i++
			continue
		}
		if equalFoldASCII(typeLine[start:i], needle) {
			return true
		}
		i += sep
		start = i
	}
	return equalFoldASCII(typeLine[start:], needle)
}

// typeLineSeparatorLen is the byte length of the word separator that
// starts at typeLine[i], or 0 when a word character is there. The em
// dash (U+2014) is three bytes in UTF-8.
func typeLineSeparatorLen(typeLine string, i int) int {
	switch typeLine[i] {
	case ' ', '\t', '\n', '/':
		return 1
	case 0xE2:
		if i+2 < len(typeLine) && typeLine[i+1] == 0x80 && typeLine[i+2] == 0x94 {
			return 3
		}
	}
	return 0
}

// NewCard constructs a fresh Card instance with a new InstanceID, owned
// and controlled by the given player.
func NewCard(name string, owner uuid.UUID) Card {
	return Card{
		InstanceID: uuid.New(),
		Name:       name,
		Owner:      owner,
		Controller: owner,
	}
}

// CommanderPlayer is the player whose commander this card is: CommanderOf
// when an effect made it a commander of a player who does not own it
// (Barce, Friend Finder, S10-03), and otherwise its owner (CR 903.3).
// Meaningful only while IsCommander. Every "your commander" read asks
// this rather than Owner.
func (c *Card) CommanderPlayer() uuid.UUID {
	if c.CommanderOf != uuid.Nil {
		return c.CommanderOf
	}
	return c.Owner
}

// NewCommander is like NewCard but flags the card as a commander.
func NewCommander(name string, owner uuid.UUID) Card {
	c := NewCard(name, owner)
	c.IsCommander = true
	return c
}

// EffectiveColors returns the card's colors after continuous effects: the
// layer-5 result on the battlefield, otherwise the stamped Colors list when
// present, then nothing for a card that prints devoid (CR 702.114a, #2152),
// then the colored symbols found in ManaCost (hybrid "{W/U}" contributes
// both). Added in S20 sub-PR 1.
func (c Card) EffectiveColors() []string {
	if c.effective != nil {
		return c.effective.Colors
	}
	// #6088, CR 613.1e: a colour an effect set on a SPELL (spell_colors.go).
	if c.stackColored {
		return c.stackColors
	}
	// #3862: off the battlefield, a static's layer-5 answer for the
	// object (zone_layers.go) — Mycosynth Lattice's colourless card.
	if z := c.zoneLayered; z != nil {
		return z.Colors
	}
	// CR 708.2: a face-down permanent is COLOURLESS, whatever the
	// card underneath costs or Scryfall stamped. Guarded on the
	// printed branch only; the layered branch above already reads the
	// projection through printedCharacteristic.
	if c.FaceDownIsPermanent() {
		return nil
	}
	// S7-04, S8-01: a card's perpetual colour or mana-cost change is
	// its colour in every zone; the baseline folds it (perpetual.go,
	// perpetual_mana_cost.go).
	if perpetualChangesColors(&c) {
		return effectiveOf(&c).Colors
	}
	// CR 903.4b: the chosen colour of a commander that prints it
	// (commander_color.go), the baseline printedInputsOf builds too.
	if cda := c.commanderColorCDA(); cda != "" {
		return []string{cda}
	}
	if len(c.Colors) > 0 {
		return c.Colors
	}
	// CR 702.114a (#2152): an unstamped devoid card is colourless, not
	// the colour of its cost — the rule printedColorsOf applies to the
	// baseline Effective() reads, so the two answers cannot disagree.
	if c.printsColorlessCDA() {
		return nil
	}
	seen := map[byte]bool{}
	var out []string
	for i := 0; i < len(c.ManaCost); i++ {
		switch ch := c.ManaCost[i]; ch {
		case 'W', 'U', 'B', 'R', 'G':
			if !seen[ch] {
				seen[ch] = true
				out = append(out, string(ch))
			}
		}
	}
	return out
}

// HasColor reports whether the card is the given color ("B" for
// black, etc.). Added in S20 sub-PR 1.
func (c Card) HasColor(color string) bool {
	for _, col := range c.EffectiveColors() {
		if col == color {
			return true
		}
	}
	return false
}

// IsColorless reports whether the card has no colors. Added in S20
// sub-PR 1.
func (c Card) IsColorless() bool {
	return len(c.EffectiveColors()) == 0
}

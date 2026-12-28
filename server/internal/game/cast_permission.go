package game

import (
	"slices"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

// cast_permission.go — S42, ADR 0066: an EFFECT lets you cast or play
// a card from a zone the card's own text does not open.
//
// cast_zones.go answers the card's half of the question: "you may
// cast this card from your graveyard" is printed on Gravecrawler, and
// flashback is the same permission with a price attached. Both are
// keyed by oracle ID, so they belong to every copy of the card.
//
// This file is the other half. Snapcaster Mage gives flashback to one
// card that never printed it; Past in Flames gives it to a SET of
// cards, locked when it resolves (CR 611.2c); Underworld Breach gives
// escape to every nonland card in a graveyard for as long as it is on
// the battlefield (CR 702.138); Bolas's Citadel lets you play the top
// card of your library for life (CR 401.5). Impulse exile, airbend,
// warp, cascade and a defeated Siege's back face are the same kind of
// thing pointed at exile.
//
// Before ADR 0066 the last group had its own type — ExilePlayPermission,
// a value on Card — and the first four had nothing. One model now
// covers all of it, because #652's checklist and Ian's standing rule
// both say the same thing: no second per-instance grant.
//
// THE SHAPE OF THE MODEL, in three decisions that carry the file:
//
//  1. TWO SCOPES, not three. "One card" and "a set locked at
//     resolution" are the same thing — CR 611.2c locks the set of
//     affected objects when the one-shot effect resolves, so the
//     resolution walks the graveyard once and writes down the
//     instances. A card that arrives later is simply not in the list.
//     That is ScopeCards. A rule over a zone ("every nonland card in
//     your graveyard", "the top card of your library") is
//     ScopeStanding, narrowed by a pure-data PermissionFilter.
//
//  2. STANDING PERMISSIONS ARE DERIVED, NEVER STORED. Every one of
//     them is granted by a permanent on the battlefield, so walking
//     the battlefield per query IS "for as long as the source
//     remains": two Underworld Breaches compose, one of them leaving
//     does not revoke the other's permission, and a Breach exiled in
//     response stops granting before the cast is validated. Exactly
//     the argument land_drops.go makes for deriving
//     CatalogAdditionalLandPlays rather than writing an allowance
//     onto the player.
//
//  3. CR 400.7 IS AN IDENTITY CHECK. A grant ends when its card
//     leaves the zone by ANY route, not only when it is cast. That
//     used to be six "zero the field on the way out" sites, one of
//     which (MoveCard) carried the other five. Card.ObjectEpoch
//     counts how many times a card has become a new object, and a
//     PermissionCardRef names {instance, epoch}. A Snapcaster target
//     exiled and returned to the graveyard has a new epoch and no
//     flashback; a cascade hit that reaches the stack has had its
//     epoch bumped by the move, so the grant is spent without anyone
//     writing a clear. One integer, and it is the rule rather than a
//     proxy for it.
//
// The type holds no closures. That is what lets CardSnapshot mirror
// it and TestEmbeddedDomainTypesStayPureData prove it, and it is why
// the filter is a struct of flags rather than a predicate: a
// permission that needs a real predicate is a ScopeStanding grant
// declared on a CardDef, which can compute one.

// PermissionScope says what a permission covers.
type PermissionScope string

const (
	// ScopeCards names specific card objects — one (Snapcaster, a
	// Siege, an impulse-exiled card) or a set locked at resolution
	// (Past in Flames, The Grim Captain's Locker). The zero value,
	// because every pre-ADR-0066 grant was this shape.
	ScopeCards PermissionScope = ""

	// ScopeStanding is a rule over the whole zone, narrowed by
	// Filter: "each nonland card in your graveyard has escape",
	// "you may play the top card of your library".
	ScopeStanding PermissionScope = "standing"
)

// GrantTiming is the timing rule a permission applies to the cast it
// opens (CR 601.2, 307.1).
type GrantTiming string

const (
	// TimingNormal leaves the card's own timing alone: a sorcery is
	// still sorcery-speed, an instant is still an instant. Every card
	// in ADR 0066 is this, and it is the zero value on purpose —
	// a grant that forgets to say must not silently open the stack.
	TimingNormal GrantTiming = ""

	// TimingFlash is "as though it had flash" (CR 702.8), the shape
	// madness (#657) and the Descendants' Path family want. Nothing
	// declares it yet; it exists so the gate in CastSpell reads a
	// permission rather than growing a second branch later.
	TimingFlash GrantTiming = "flash"

	// TimingSorcery forces sorcery speed even on an instant — the
	// "only any time you could cast a sorcery" clause several
	// graveyard permissions print, and the one Teferi, Time Raveler
	// imposes on each opponent (#1195).
	TimingSorcery GrantTiming = "sorcery"

	// TimingYourTurnOnly is "you can cast spells only during your
	// turn" (Dosan the Falling Leaf), and it is NOT TimingSorcery:
	// Dosan leaves you every instant-speed window on your own turn
	// and takes away the rest, so the two cannot share a value.
	//
	// It is the per-PLAYER restriction's spelling (cast_timing.go),
	// carried on this enum rather than on a second one so the engine
	// has ONE timing vocabulary. A CastPermission may also declare it
	// (#2179, Tinybones, Bauble Burglar's "during your turn, you may
	// play…"): CastTimingOpenLocked refuses the cast off the holder's
	// own turn and leaves the card's own timing in force on it.
	TimingYourTurnOnly GrantTiming = "your_turn"

	// TimingPlot is a plotted card's window (CR 702.170d, #1318): its
	// owner's main phase while the stack is empty — and NOTHING widens
	// it. That is the difference from TimingSorcery, which a per-player
	// flash grant (Vedalken Orrery, Leyline of Anticipation) overrides:
	// the plot rule is the permission's own timing, not the card's, so
	// a plotted instant or a plotted card with flash is still cast only
	// in that window. Only a CastPermission carries it; no per-player
	// statement may (CastTimingOpenLocked reads it first and stops).
	TimingPlot GrantTiming = "plot"
)

// PermissionCardRef is one card OBJECT a ScopeCards permission names:
// the instance, plus the CR 400.7 epoch it carried when the grant
// landed. A card that has changed zones since is a new object and is
// not the one the grant named.
type PermissionCardRef struct {
	ID    uuid.UUID `json:"id"`
	Epoch int       `json:"epoch"`
}

// PermissionFilter narrows which cards in the zone a ScopeStanding
// permission opens. The zero value opens every card, which is Bolas's
// Citadel.
//
// A closed set of flags rather than a predicate, because a stored
// permission must stay pure data (see the file header). It grows a
// field when a card needs one.
//
// WHAT A CAST PERMISSION'S FILTER IS READ OFF (#4509). Two phrasings,
// and the rules read them differently:
//
//   - "Cast an artifact, instant, or sorcery SPELL from your graveyard"
//     (Bilbo, Thief in the Night), "you may cast creature SPELLS from
//     the top of your library", "play LANDS from your graveyard". The
//     filter is about the spell the cast makes, or the land played, so
//     it judges the face being cast: only the chosen half of a split
//     card (CR 709.3a), only the face that will be up on the stack of a
//     modal double-faced card (CR 712.11c), only an Adventure's or an
//     Omen's alternative characteristics when it is cast as one
//     (CR 715.3a, 720.3a), the alternative set replacing the card's own
//     for the check (CR 601.3e). An Adventure's instant half is offered
//     under Bilbo though the card in the graveyard is a creature card,
//     and only the creature half of it under "creature spells". This is
//     the zero value.
//   - "Each instant and sorcery CARD in your graveyard has flashback"
//     (Lier), "NONLAND PERMANENT CARDS in your graveyard have retrace"
//     (Six). The filter picks the cards an ability is granted to, so it
//     judges the card as it is in that zone: an adventurer card has only
//     its normal characteristics there (CR 715.4), a double-faced card
//     only its front face's (CR 712.8a), a split card both halves'
//     (CR 709.4). That is CardInZone. The granted ability then says
//     which casts it opens; retrace and escape name no type, so any
//     face of a card that has one may be cast with it.
//
// Every other use of a PermissionFilter (a cast ban, a timing grant, a
// next-spell promise, a granted alternative cost) is handed the spell
// already faced, so it judges the spell whatever CardInZone says.
type PermissionFilter struct {
	// CardInZone makes a cast permission's filter judge the CARD in the
	// permission's zone rather than the spell a cast of it would make
	// (#4509, see the type's comment): set by a permission phrased about
	// cards, "each nonland card in your graveyard has escape". False is
	// "spells", the phrasing almost every permission prints, and every
	// permission stored before the field existed reads as that.
	CardInZone bool `json:"cardInZone,omitempty"`

	// LandsOnly is Oracle of Mul Daya and Courser of Kruphix: "you
	// may play LANDS from the top of your library". Playing a land is
	// not casting (CR 305.1), so this is a play permission that opens
	// no spell.
	LandsOnly bool `json:"landsOnly,omitempty"`

	// BasicOnly is Sovereign's Realm's "you may play BASIC lands from
	// outside the game" (ADR 0227's 2026-11-30 amendment): the card has
	// the basic supertype (CR 205.4c). Beside LandsOnly it is "basic land
	// cards".
	BasicOnly bool `json:"basicOnly,omitempty"`

	// NonLandOnly is Underworld Breach's "each NONLAND card in your
	// graveyard has escape".
	NonLandOnly bool `json:"nonLandOnly,omitempty"`
	// SideboardCardsOnly narrows a permission over the outside-the-game
	// container to the cards of the deck's own sideboard (Card.IsSideboard),
	// not a card an earlier effect named from the card database into it:
	// "You can cast nonland cards from your sideboard" (Seek Bolas's
	// Counsel's emblem, S82 seam S10-05). Such a right never opens the
	// database naming pick (OutsidePlayRightLocked), so a deck with no
	// sideboard has nothing to cast through it.
	SideboardCardsOnly bool `json:"sideboardCardsOnly,omitempty"`

	// NonLandPermanentOnly is Six's "NONLAND PERMANENT cards in your
	// graveyard have retrace" (#2528): an artifact, creature,
	// enchantment, planeswalker or battle card, and not a land (which
	// retrace is paid with) and not an instant or sorcery (which is not
	// a permanent card at all, CR 110.4). Read off the card's effective
	// types, so a changeling-style type grant is honoured.
	NonLandPermanentOnly bool `json:"nonLandPermanentOnly,omitempty"`

	// CreatureOnly is Realmwalker's "creature spells", and the half
	// of The Grim Captain's Locker that says "each CREATURE card".
	CreatureOnly bool `json:"creatureOnly,omitempty"`

	// InstantOrSorceryOnly is Past in Flames' "each instant and
	// sorcery card in your graveyard".
	InstantOrSorceryOnly bool `json:"instantOrSorceryOnly,omitempty"`

	// ArtifactInstantOrSorceryOnly is Urza's "artifact, instant, and
	// sorcery spells" (ADR 0145).
	ArtifactInstantOrSorceryOnly bool `json:"artifactInstantOrSorceryOnly,omitempty"`

	// NoncreatureOnly is the half of "noncreature spells" nothing in
	// ADR 0066 needed and a timing statement does (#1195) — Borne
	// Upon a Wind's sibling clause, and the shape a "you may cast
	// noncreature spells as though they had flash" card wants.
	NoncreatureOnly bool `json:"noncreatureOnly,omitempty"`

	// NonAuraOnly is "non-Aura": a card with the Aura subtype does not
	// qualify (Mischievous Lookout's "a noncreature, non-Aura permanent
	// spell from your graveyard", S82 GAP7 f121). Additive within a
	// snapshot version: false is every permission written before it.
	NonAuraOnly bool `json:"nonAuraOnly,omitempty"`

	// CardType is a card type a qualifying card must have, lowercase
	// ("artifact", "instant") — Apex Observatory's "the next spell you
	// cast this turn of the chosen type" (#2709). Empty constrains
	// nothing.
	CardType string `json:"cardType,omitempty"`

	// CardTypesAny is Baral and Kari Zev's "a spell ... that shares a card
	// type with it": lowercase card types joined by spaces ("instant
	// artifact"), a card qualifies when it has AT LEAST ONE of them
	// (CR 205.2a). A string rather than a slice because PermissionFilter is
	// compared with ==. Empty constrains nothing. Additive.
	CardTypesAny string `json:"cardTypesAny,omitempty"`

	// SorceryOnly is Teferi, Time Raveler's +1: "you may cast SORCERY
	// spells as though they had flash" (#1195). Narrower than
	// InstantOrSorceryOnly, which would also open an instant that
	// needs no opening.
	SorceryOnly bool `json:"sorceryOnly,omitempty"`

	// HistoricOnly is Crystal Skull, Isu Spyglass's "historic lands and
	// historic spells": artifacts, legendaries and Sagas (CR 700.6),
	// read from the card's effective characteristics. A land that is
	// historic (an artifact or legendary land) qualifies as a play.
	HistoricOnly bool `json:"historicOnly,omitempty"`

	// HasCyclingOnly is "spells that have a cycling ability" (Abandoned
	// Sarcophagus, CR 702.29): the card's own activated rows, as the engine
	// reads them, include a cycling one (typecycling counts, CR 702.29e).
	// Additive within the snapshot version (#522).
	HasCyclingOnly bool `json:"hasCyclingOnly,omitempty"`

	// LegendaryOnly is Peter Parker // Amazing Spider-Man's "each
	// LEGENDARY spell you cast that's one or more colors": the card must
	// have the legendary supertype (CR 205.4), read from its effective
	// characteristics. Pair it with ColorsAny "WUBRG" for "one or more
	// colors".
	LegendaryOnly bool `json:"legendaryOnly,omitempty"`

	// SnowOnly is Isu the Abominable's "snow lands and snow spells": the
	// card must have the snow supertype (CR 205.4), read from its effective
	// characteristics. It judges a land to be played and a spell to be cast
	// alike.
	SnowOnly bool `json:"snowOnly,omitempty"`

	// ArtifactOrColorlessOnly is Mystic Forge's "artifact spells and
	// colorless spells": an OR of two properties read from the card's
	// effective characteristics, so a colored artifact and a colorless
	// non-artifact (an Eldrazi) both qualify. Pair it with NonLandOnly,
	// because a land is never cast and a colorless land is not a spell.
	ArtifactOrColorlessOnly bool `json:"artifactOrColorlessOnly,omitempty"`

	// ColorlessOnly is Darksteel Monolith's "a colorless spell": the card
	// has no colour (CR 105.2c), read from its effective characteristics,
	// so a coloured artifact fails it and an Eldrazi passes. Pair it with
	// NonLandOnly where lands could reach the filter. Additive.
	ColorlessOnly bool `json:"colorlessOnly,omitempty"`

	// AuraOrEquipmentOnly is Sigarda's Aid's "Aura and Equipment
	// spells" (#3918): an OR of two subtypes, read from the card's
	// effective subtypes, so an Aura and an Equipment each qualify and
	// a plain artifact or enchantment does not.
	AuraOrEquipmentOnly bool `json:"auraOrEquipmentOnly,omitempty"`

	// SecretLairOnly is Keeper of the Secret Lair's "Secret Lair spells"
	// (S82 seam S7-10): the card's printing is from a Secret Lair product
	// (Card.PrintedSecretLair). A card with no printing never qualifies.
	SecretLairOnly bool `json:"secretLairOnly,omitempty"`

	// PlaytestOnly is Playtest Wish's "a PLAYTEST card you own from outside
	// the game" (S82 seam S8-11): the card's printing is a playtest card
	// (Card.PrintedPlaytest). A card with no printing never qualifies.
	// Additive within the snapshot version (#522).
	PlaytestOnly bool `json:"playtestOnly,omitempty"`
	// MysteryBoosterOrPlaytestOnly is The Mystery Booster's "a Mystery
	// Booster or playtest spell" (S82 seam S9-07): the card's printing is
	// from a Mystery Booster set or is a playtest card. A card with no
	// printing never qualifies. Additive.
	MysteryBoosterOrPlaytestOnly bool `json:"mysteryBoosterOrPlaytestOnly,omitempty"`

	// DecoratedOnly is Topdeck the Halls' "DECORATED cards in your hand"
	// (S82 gap9, owner answer Q26 a): the card is a premium, a promo, or a
	// printing with an alternate frame or art (Card.PrintedDecorated). A
	// card with no printing never qualifies. Additive within the snapshot
	// version (#522).
	DecoratedOnly bool `json:"decoratedOnly,omitempty"`

	// PrintedRarity is Lila, Hospitality Hostess's "common spells" (S82
	// seam S7-10): the rarity its printing shows, in Scryfall's spelling
	// ("common"). A card with no printing never qualifies. Additive.
	PrintedRarity string `json:"printedRarity,omitempty"`

	// ColorsAny is World War Hulk's "the next RED OR GREEN creature spell
	// you cast": a card qualifies when it has AT LEAST ONE of the named
	// colours (CR 105.1, CR 105.2). Colour letters in the card's own
	// vocabulary, upper case ("RG"), so one comparable string covers any
	// union and a filter without the clause still writes nothing. Read
	// off the card's effective colours (Card.HasColor), so the spell is
	// judged as it was cast: a layered or copied colour counts, a
	// colourless spell never does, a multicoloured one needs only one
	// match (CR 105.2b). Empty constrains nothing. It composes with every
	// other clause as a further AND (CreatureOnly narrows "red or green"
	// to a creature spell).
	ColorsAny string `json:"colorsAny,omitempty"`

	// ColorCountExactly is Niv-Mizzet, Supreme's "each instant and sorcery
	// card in your graveyard that's EXACTLY TWO COLORS" (#5645): a card
	// qualifies when it has exactly this many colours (CR 105.2), counted
	// off its effective colours as ColorsAny reads them. A hybrid card is
	// every colour of its symbols (CR 202.2), a split card in a graveyard
	// is the colours of both halves (CR 709.4b), a colourless or
	// monocoloured card is never "exactly two". Zero constrains nothing,
	// so the clause cannot say "colorless" (ArtifactOrColorlessOnly reads
	// that). It composes with every other clause as a further AND.
	// Additive.
	ColorCountExactly int `json:"colorCountExactly,omitempty"`

	// ColorsExactly is The King of Grixis's "a Grixis spell" ("exactly
	// blue, black, and red"): a card qualifies when its effective colours
	// (as ColorsAny reads them) are exactly the named ones, no more and no
	// fewer (CR 105.1, 105.2). Colour letters upper case ("UBR"), in any
	// order. Empty constrains nothing. It composes with every other clause
	// as a further AND. Additive (S82 GAP9 batch h002, #6479).
	ColorsExactly string `json:"colorsExactly,omitempty"`

	// KeywordsAny is Errant and Giada's "spells with flash or flying": the
	// card has AT LEAST ONE of these keywords, lowercase and joined by
	// spaces ("flash flying"), read through the layered keyword view of the
	// card where it sits (a printed keyword on a library card). A string
	// rather than a slice because PermissionFilter is compared with ==.
	// Empty constrains nothing. Additive (S82).
	KeywordsAny string `json:"keywordsAny,omitempty"`

	// FromChosenType marks a filter whose creature type is the one
	// named as the SOURCE permanent entered (CR 614.12, S26's
	// Card.NamedTribe) — Realmwalker. The catalog declares the flag;
	// the derivation reads the source's NamedTribe into CreatureType,
	// because a Realmwalker with no type named yet grants nothing.
	FromChosenType bool `json:"fromChosenType,omitempty"`

	// CreatureType is the subtype a qualifying card must have. Filled
	// by the derivation for FromChosenType; a catalog card may also
	// set it directly.
	CreatureType string `json:"creatureType,omitempty"`

	// ArtifactOrSubtype is "an artifact or <subtype> spell" (Arcade Gannon's
	// "artifact or Human spell"): a qualifying card is an artifact, or has
	// this subtype read through Card.HasSubtype. Empty constrains nothing.
	// Additive within a snapshot version.
	ArtifactOrSubtype string `json:"artifactOrSubtype,omitempty"`

	// SpellSubtype is "<subtype> spells" for a subtype that is not a creature
	// type (Runeforge Champion's "Rune spells"): a qualifying card has this
	// subtype read through Card.HasSubtype. Empty constrains nothing.
	// Additive within a snapshot version (S82 old batch 061).
	SpellSubtype string `json:"spellSubtype,omitempty"`

	// CreatureTypesAny is Deeproot Historian's "MERFOLK AND DRUID cards
	// in your graveyard have retrace" (#2550): a card qualifies when it
	// has AT LEAST ONE of the named creature types — "X and Y cards" is
	// a union, not a card that is both (a Merfolk Wizard qualifies). It
	// composes with CreatureType as a further AND, and an all-empty
	// array constrains nothing. Read through the same CreatureTypesOf
	// vocabulary as CreatureType, so a changeling in the graveyard
	// qualifies, which is correct.
	//
	// A two-slot ARRAY rather than a slice because PermissionFilter is
	// compared with == (a slice field makes the struct incomparable and
	// breaks every `a.Filter != b.Filter` in the engine and its tests).
	//
	// DO NOT WIDEN IT IN PLACE. The key has no omitempty, so every stored
	// permission writes the whole array, and a third slot changes how
	// every fixture holding one re-encodes (TestSnapshotCorpusRestores
	// fails on it, #4679). A wider union is a standing card's second
	// permission: Mikey & Don, Party Planners' "Mutant, Ninja, or Turtle
	// spells" is {Mutant, Ninja} and a CreatureType "Turtle" permission
	// side by side.
	CreatureTypesAny [2]string `json:"creatureTypesAny"`

	// NoncreatureOrCreatureType is Scarlet Witch, Chaotic Avenger's "a Hero
	// or noncreature spell": a card qualifies when it is not a creature, or
	// when it has this creature type (the Hero creature). An OR of two
	// properties, read from the card's effective characteristics like
	// ArtifactOrColorlessOnly, so a non-Hero creature fails it and an
	// instant or an Aura passes. It composes with every other clause as a
	// further AND, and the empty string constrains nothing. A string rather
	// than a nested filter list because PermissionFilter is compared with
	// ==.
	NoncreatureOrCreatureType string `json:"noncreatureOrCreatureType,omitempty"`

	// NotOwnedByHolder is Tinybones, Bauble Burglar's "cards YOU DON'T
	// OWN": a card whose owner is the permission's holder does not
	// qualify. The holder is not known to the pure-data Matches, so the
	// clause is read in permissionReachesPileLocked beside the other
	// ownership rule. On a granted alternative cost's Spells filter the
	// caster is the holder: "a spell you cast that you don't own"
	// (Grenzo, Crooked Jailer), read in GrantedAlternativeCost.covers.
	NotOwnedByHolder bool `json:"notOwnedByHolder,omitempty"`

	// OwnedByHolder is Kayla's Music Box's "cards YOU OWN exiled with
	// ...": a card whose owner is anyone but the permission's holder does
	// not qualify (#3787). NotOwnedByHolder's mirror, read in the same
	// place for the same reason.
	OwnedByHolder bool `json:"ownedByHolder,omitempty"`

	// ForetoldOnly is Singing Towers of Darillium's "a FORETOLD card you
	// own" (S82 #5473): the card is a foretold card, face down in exile
	// under the foretell kind (CardIsForetold, CR 702.143b). It is a fact
	// about the card in its zone, so no face changes the answer.
	// Additive within the snapshot version (#522).
	ForetoldOnly bool `json:"foretoldOnly,omitempty"`

	// ExiledByHolderAbility is Evelyn, the Covetous's "if it was exiled
	// by an ability you controlled" (#5876): the card must carry
	// Card.ExiledByAbilityOf naming the permission's holder. Like the
	// ownership clauses, the holder is not known to the pure-data Matches,
	// so it is read in permissionReachesPileLocked beside them. A card a
	// spell exiled, or one an opponent's ability exiled, does not qualify.
	ExiledByHolderAbility bool `json:"exiledByHolderAbility,omitempty"`

	// WithCounter is the name of a counter the card must carry — the
	// "stash" counter on Tinybones' exiled cards. Counters on a card in
	// exile are per object (CR 122.2, 400.7) and MoveCard clears them
	// when the card leaves exile, so the marker survives exactly as long
	// as the card stays there.
	WithCounter string `json:"withCounter,omitempty"`

	// ExiledWithSource is Valgavoth, Terror Eater's "cards exiled with
	// Valgavoth" (#2530, CR 607.2a): the card must carry
	// Card.ExiledWith naming the permanent that grants the permission,
	// as the very object it is now. The catalog declares the flag; the
	// derivation (stampStandingPermissionLocked) fills ExiledWith with
	// the granting permanent's {instance, epoch}, because a catalog
	// entry is static and cannot name an object. A flag with no
	// derived object matches nothing — "exiled with nothing" is not a
	// qualification.
	//
	// The epoch is what ends the permission with the permanent: a
	// Valgavoth that leaves and returns is a new object (CR 400.7),
	// so the cards its earlier self exiled are no longer "exiled with"
	// it. And because the permission is a standing one, derived off
	// the battlefield on every query, a Valgavoth that has left grants
	// nothing at all.
	ExiledWithSource bool `json:"exiledWithSource,omitempty"`

	// PutInGraveyardThisTurn is Banon, the Returners' Leader's "cards in
	// your graveyard that were put there from anywhere other than the
	// battlefield this turn" (#3769): the card must have ARRIVED in the
	// graveyard during the current turn, from a zone that is not the
	// battlefield. A discarded, milled or countered card qualifies; a
	// creature that died does not; a card that left the graveyard and
	// came back is a new object (CR 400.7) judged by its latest arrival
	// only. Read off Card.PutInGraveyardFrom / PutInGraveyardThisTurn,
	// which MoveCard stamps, so the clause is pure card data.
	PutInGraveyardThisTurn bool `json:"putInGraveyardThisTurn,omitempty"`

	// SurveilledThisTurn is Eye of Duskmantle's "cards in your graveyard
	// you've surveilled this turn" (#5429): the card arrived in the
	// graveyard during the current turn as a surveil's graveyard leg
	// (CR 701.25a). A card milled, discarded or put there any other way
	// does not qualify, and neither does one that left the graveyard and
	// came back. Read off Card.SurveilledThisTurn, pure card data.
	SurveilledThisTurn bool `json:"surveilledThisTurn,omitempty"`

	// FromLibraryToGraveyardThisTurn is Kagha, Shadow Archdruid's "cards in
	// your graveyard that were put there from your library this turn": the
	// card arrived in the graveyard during the current turn from a library,
	// by a mill, a surveil, a discard-from-the-top effect or any other move
	// out of the library (Card.PutInGraveyardFrom). A card that came from a
	// hand, the battlefield or the stack does not qualify, and neither does
	// one that left the graveyard and came back (CR 400.7). Read off
	// Card.PutInGraveyardFromLibraryThisTurn, pure card data. Additive.
	FromLibraryToGraveyardThisTurn bool `json:"fromLibraryToGraveyardThisTurn,omitempty"`

	// MilledThisTurn is Raul, Trouble Shooter's "cards in your graveyard that
	// were milled this turn": the card arrived in the graveyard during the
	// current turn as a mill's graveyard leg (CR 701.17a). A card discarded,
	// surveilled, searched for or put there any other way does not qualify,
	// and neither does one that left the graveyard and came back. Read off
	// Card.MilledThisTurn, pure card data. Additive.
	MilledThisTurn bool `json:"milledThisTurn,omitempty"`

	// Named is "spells with the same name as that creature" (Reflector
	// Mage, ADR 0066's 2026-10-19 amendment): a qualifying card's name
	// is exactly this. Empty constrains nothing. Read by a granted cast
	// ban (CastBanRule.Filter); the catalog never sets it on a
	// permission, because a name is a fact about a resolution, not about
	// a card.
	Named string `json:"named,omitempty"`

	// ExiledWith is ExiledWithSource's derived payload: the source
	// object the card must be linked to. Zero on every catalog entry.
	ExiledWith PermissionCardRef `json:"exiledWith"`

	// ExiledWithSourceThisTurn narrows ExiledWithSource to the cards
	// linked during the current turn: Maralen, Fae Ascendant's "from
	// among cards exiled with Maralen this turn" (#4458). The card's
	// Card.ExiledWithTurn must equal ExiledOnTurn, which the standing
	// derivation fills with the current Turn.Seq (fillDerivedLiveLocked)
	// for the reason ExiledWith is derived: a catalog entry cannot name
	// a turn. A flag with no derived turn matches nothing. Set it with
	// ExiledWithSource. Additive.
	ExiledWithSourceThisTurn bool `json:"exiledWithSourceThisTurn,omitempty"`
	ExiledOnTurn             int  `json:"exiledOnTurn,omitempty"`

	// Subtype is a subtype a qualifying card must have, read from its
	// effective subtypes (any case): Herald of Amity's "an Aura spell"
	// (#4834). Empty constrains nothing. Additive.
	Subtype string `json:"subtype,omitempty"`

	// EnchantsCreatureOnly is Rootwater Shaman's "Aura spells with enchant
	// creature": the card is an Aura whose own enchant clause is the plain
	// "enchant creature" (its catalog target clause is a creature clause
	// labelled so, CatalogTargetSpec). An Aura that enchants anything else,
	// and a card the catalog does not know, do not qualify. Additive.
	EnchantsCreatureOnly bool `json:"enchantsCreatureOnly,omitempty"`

	// NotSubtype is a subtype a qualifying card must NOT have, read the
	// same way: Iroh, Grand Lotus's "each non-Lesson instant and sorcery
	// card" (#4459). Empty constrains nothing. Additive.
	NotSubtype string `json:"notSubtype,omitempty"`

	// PermanentOnly is "a land or a permanent spell" (Serra Paragon's
	// "play a land ... or cast a permanent spell", #4834): a land card
	// qualifies, and so does a card that is a permanent card, whatever
	// its type; an instant or a sorcery does not. NonLandPermanentOnly
	// is the same without the lands. Additive.
	PermanentOnly bool `json:"permanentOnly,omitempty"`

	// PowerOrToughnessCapped and PowerOrToughnessAtMost are "creature
	// spells with power or toughness N or less" (Leonardo, Sewer Samurai,
	// #4964): a card qualifies when it is a creature and its power is N
	// or less, or its toughness is (a 2/1 and a 1/2 both qualify under
	// "1 or less", a 2/2 does not). The flag says the clause is there,
	// because 0 is a legal N. Additive, and both write nothing when unset.
	//
	// The numbers are the card's where it is. A characteristic-defining
	// ability functions in all zones (CR 604.3, 113.6a), so a `*/*` card
	// in a graveyard has the power and toughness its own ability gives it
	// there, which only the game can work out: the lookups that hold the
	// game stamp it on the copy they judge (Game.withPTAnywhereLocked),
	// and a card with such an ability that reaches Matches unstamped, or
	// a `*` the engine cannot compute at all, does not qualify. Unknown
	// is never "1 or less". A card that is not a creature has no power
	// or toughness for this clause (CR 208.3).
	PowerOrToughnessCapped bool `json:"powerOrToughnessCapped,omitempty"`
	PowerOrToughnessAtMost int  `json:"powerOrToughnessAtMost,omitempty"`

	// PowerAtLeastCapped and PowerAtLeast are "creature spells with power N
	// or greater" (Thundermane Dragon: "cast creature spells with power 4 or
	// greater from the top of your library"): a card qualifies when it is a
	// creature and its power is N or more, judged on the face being cast and
	// read as PowerOrToughnessAtMost reads it (a characteristic-defining `*`
	// is worked out by the game; unknown is never "N or more"). The flag says
	// the clause is there because 0 is a legal N. Additive, and both write
	// nothing when unset.
	PowerAtLeastCapped bool `json:"powerAtLeastCapped,omitempty"`
	PowerAtLeast       int  `json:"powerAtLeast,omitempty"`
	// PowerCapped and PowerAtMost are "creature spells with power N or
	// less" (Assemble the Players, #4452): a card qualifies when it is a
	// creature and its power is N or less. The flag says the clause is
	// there, because 0 is a legal N. Judged like PowerOrToughnessCapped
	// (same lent reading, same unknown-is-never-N-or-less rule), on the
	// face the card shows. Additive, and both write nothing when unset.
	PowerCapped bool `json:"powerCapped,omitempty"`
	PowerAtMost int  `json:"powerAtMost,omitempty"`

	// FamiliarOnly narrows the filter to familiars (IsFamiliar): Chea,
	// Friend to Maybe Too Many's "Familiar spells you cast have flash"
	// (S82 #5465).
	FamiliarOnly bool `json:"familiarOnly,omitempty"`

	// ReminderTextOnly narrows the filter to cards that have reminder text
	// (Card.PrintedHasReminderText): The Gaming Explainer's "Cast any
	// number of spells from among them with reminder text" (S82 seam
	// S11-08). Additive.
	ReminderTextOnly bool `json:"reminderTextOnly,omitempty"`
}

// Matches reports whether a card in the zone qualifies under this
// filter. The zero filter matches everything.
func (f PermissionFilter) Matches(c Card) bool {
	if f.SideboardCardsOnly && !c.IsSideboard {
		return false
	}
	if f.ReminderTextOnly && !c.PrintedHasReminderText() {
		return false
	}
	if f.LandsOnly && !c.IsLand() {
		return false
	}
	if f.NonLandOnly && c.IsLand() {
		return false
	}
	if f.BasicOnly && !c.HasSupertype("Basic") {
		return false
	}
	if f.NonLandPermanentOnly && (c.IsLand() || !c.IsPermanent()) {
		return false
	}
	if f.PermanentOnly && !c.IsLand() && !c.IsPermanent() {
		return false
	}
	if f.CreatureOnly && !c.IsCreature() {
		return false
	}
	if f.InstantOrSorceryOnly && !c.IsInstant() && !c.IsSorcery() {
		return false
	}
	if f.ArtifactInstantOrSorceryOnly && !c.IsArtifact() && !c.IsInstant() && !c.IsSorcery() {
		return false
	}
	if f.NoncreatureOnly && c.IsCreature() {
		return false
	}
	if f.NonAuraOnly && c.HasSubtype("Aura") {
		return false
	}
	if f.CardType != "" && !c.HasCardType(strings.ToLower(f.CardType)) {
		return false
	}
	if f.CardTypesAny != "" && !cardHasAnyTypeOf(c, f.CardTypesAny) {
		return false
	}
	if f.SorceryOnly && !c.IsSorcery() {
		return false
	}
	if f.HistoricOnly && !c.IsArtifact() && !c.IsLegendary() && !c.HasSubtype("Saga") {
		return false
	}
	if f.HasCyclingOnly && !cardHasCyclingAbility(c) {
		return false
	}
	if f.LegendaryOnly && !c.IsLegendary() {
		return false
	}
	if f.SnowOnly && !c.HasSupertype("Snow") {
		return false
	}
	if f.ArtifactOrColorlessOnly && !c.IsArtifact() && !c.IsColorless() {
		return false
	}
	if f.ColorlessOnly && !c.IsColorless() {
		return false
	}
	if f.AuraOrEquipmentOnly && !c.HasSubtype("Aura") && !c.HasSubtype("Equipment") {
		return false
	}
	if f.MysteryBoosterOrPlaytestOnly && !c.PrintedMysteryBooster() && !c.PrintedPlaytest() {
		return false
	}
	if f.SecretLairOnly && !c.PrintedSecretLair() {
		return false
	}
	if f.PlaytestOnly && !c.PrintedPlaytest() {
		return false
	}
	if f.DecoratedOnly && !c.PrintedDecorated() {
		return false
	}
	if f.PrintedRarity != "" && !strings.EqualFold(c.PrintedRarity(), f.PrintedRarity) {
		return false
	}
	if f.Subtype != "" && !c.HasSubtype(f.Subtype) {
		return false
	}
	if f.EnchantsCreatureOnly && !c.auraEnchantsCreature() {
		return false
	}
	if f.ArtifactOrSubtype != "" && !c.IsArtifact() && !c.HasSubtype(f.ArtifactOrSubtype) {
		return false
	}
	if f.SpellSubtype != "" && !c.HasSubtype(f.SpellSubtype) {
		return false
	}
	if f.NotSubtype != "" && c.HasSubtype(f.NotSubtype) {
		return false
	}
	if f.ColorsAny != "" && !cardHasAnyColor(c, f.ColorsAny) {
		return false
	}
	if f.ColorCountExactly != 0 && len(c.EffectiveColors()) != f.ColorCountExactly {
		return false
	}
	if f.ColorsExactly != "" && !sameColorLetters(c.EffectiveColors(), strings.Split(f.ColorsExactly, "")) {
		return false
	}
	if f.KeywordsAny != "" && !cardHasAnyKeyword(c, f.KeywordsAny) {
		return false
	}
	if f.CreatureType != "" && !cardHasCreatureType(c, f.CreatureType) {
		return false
	}
	if f.NoncreatureOrCreatureType != "" && c.IsCreature() && !cardHasCreatureType(c, f.NoncreatureOrCreatureType) {
		return false
	}
	if (f.CreatureTypesAny != [2]string{}) && !cardHasAnyCreatureType(c, f.CreatureTypesAny) {
		return false
	}
	if f.Named != "" && c.Name != f.Named {
		return false
	}
	if f.WithCounter != "" && c.Counters[f.WithCounter] <= 0 {
		return false
	}
	if f.ForetoldOnly && !CardIsForetold(c) {
		return false
	}
	if f.PutInGraveyardThisTurn && !c.PutInGraveyardNotFromBattlefieldThisTurn() {
		return false
	}
	if f.SurveilledThisTurn && !c.SurveilledThisTurn() {
		return false
	}
	if f.MilledThisTurn && !c.MilledThisTurn() {
		return false
	}
	if f.FromLibraryToGraveyardThisTurn && !c.PutInGraveyardFromLibraryThisTurn() {
		return false
	}
	if f.ExiledWithSource && (f.ExiledWith.ID == uuid.Nil || c.ExiledWith != f.ExiledWith) {
		return false
	}
	if f.ExiledWithSourceThisTurn && (f.ExiledOnTurn == 0 || c.ExiledWithTurn != f.ExiledOnTurn) {
		return false
	}
	if f.PowerOrToughnessCapped && !powerOrToughnessAtMost(&c, f.PowerOrToughnessAtMost) {
		return false
	}
	if f.PowerAtLeastCapped && !powerAtLeast(&c, f.PowerAtLeast) {
		return false
	}
	if f.FamiliarOnly && !IsFamiliar(&c) {
		return false
	}
	if f.PowerCapped && !powerAtMost(&c, f.PowerAtMost) {
		return false
	}
	return true
}

// faceBlind reports whether no clause of the filter reads a
// characteristic a card's face decides: every clause it has is about
// the object where it sits (who owns it, a counter on it, what exiled
// it, when it arrived), and none is about its types, subtypes,
// supertypes, colours or name. The zero filter is face-blind.
func (f PermissionFilter) faceBlind() bool {
	f.CardInZone = false
	f.NotOwnedByHolder, f.OwnedByHolder = false, false
	f.ExiledByHolderAbility = false
	f.WithCounter = ""
	f.ForetoldOnly = false
	f.ExiledWithSource, f.ExiledWith = false, PermissionCardRef{}
	f.ExiledWithSourceThisTurn, f.ExiledOnTurn = false, 0
	f.PutInGraveyardThisTurn = false
	f.SurveilledThisTurn = false
	f.MilledThisTurn = false
	f.FromLibraryToGraveyardThisTurn = false
	f.FromChosenType = false
	return f == PermissionFilter{}
}

// judgesSpell reports whether a cast permission's filter is read off the
// face being cast (#4509): it has a clause a face decides, and it is not
// phrased about the card in its zone (CardInZone).
func (f PermissionFilter) judgesSpell() bool {
	return !f.CardInZone && !f.faceBlind()
}

// cardHasAnyColor reports whether the card is at least one of the colours
// named in letters ("RG": red or green). A colourless card has none, and a
// letter that is not a colour matches nothing.
func cardHasAnyColor(c Card, letters string) bool {
	for _, l := range letters {
		if c.HasColor(string(l)) {
			return true
		}
	}
	return false
}

// cardHasAnyKeyword reports whether the card has at least one of the
// keywords named in the space-separated list.
func cardHasAnyKeyword(c Card, list string) bool {
	for _, kw := range strings.Fields(list) {
		if HasKeyword(&c, kw) {
			return true
		}
	}
	return false
}

// CastPermission is one granted permission to cast or play cards from
// a zone. The zero value grants nothing: Player is uuid.Nil.
type CastPermission struct {
	// Player is who may cast or play — for impulse exile, usually NOT
	// the card's owner.
	Player uuid.UUID `json:"player"`

	// Zone is where the cast comes FROM: exile, a graveyard, or a
	// library. Never the command zone (CR 903.4 is the format's, not
	// an effect's). A HAND permission exists for one keyword only —
	// miracle (#1665), a ScopeCards grant over the one revealed card
	// that opens its printed miracle offer at instant speed; CR 601.2
	// already lets the card be cast from there, so the permission is
	// read only for the claim it names (ForClaim).
	Zone ZoneKind `json:"zone"`

	// ZoneOwner names the SEAT whose pile a ScopeStanding permission
	// is over, when that is not the holder's own: Xanathar, Guild
	// Kingpin's "you may play the top card of THEIR library"
	// (CR 401.5). uuid.Nil — every permission written before #1035 —
	// means the holder's own graveyard or library.
	//
	// Read by permissionReachesPileLocked, which is the ownership
	// half of a standing permission's scope, and by the CR 401.5 look
	// below. A ScopeCards permission ignores it: naming an INSTANCE
	// is naming an object wherever it sits, which is the whole
	// distinction between the two scopes (#1022).
	//
	// A DERIVED standing permission never carries one. The catalog is
	// static and cannot name a seat, so standingCastPermissionsLocked
	// zeroes the field on the way out; a card that wants "each
	// opponent's library" grants one stored permission per opponent
	// out of a resolution, the way Xanathar's upkeep trigger does.
	// The view leans on that: a foreign holder can only ever come
	// from a STORED permission, so the per-holder stamp needs no walk
	// of the battlefield to rule one out.
	ZoneOwner uuid.UUID `json:"zoneOwner,omitempty"`

	// Scope and its two payloads. Cards is read for ScopeCards,
	// Filter for ScopeStanding; the other is ignored rather than
	// asserted, because a permission is data and a half-filled one
	// should grant less, never panic.
	//
	// Filter carries no `omitzero`: it is part of GameSnapshot's graph
	// (GameSnapshot.CastPermissions[].Filter), which writes it at its
	// zero value too; omitzero_tag_guard_test.go holds that (#1492).
	Scope  PermissionScope     `json:"scope,omitempty"`
	Cards  []PermissionCardRef `json:"cards,omitempty"`
	Filter PermissionFilter    `json:"filter"`

	// TopOfLibraryOnly restricts a ZoneLibrary permission to the card
	// currently on top (CR 401.5). Every library permission sets it;
	// the field exists rather than being implied by the zone so that
	// a future "play any card from your library" reads as the
	// exception it would be.
	TopOfLibraryOnly bool `json:"topOfLibraryOnly,omitempty"`

	// TopOfGraveyardOnly restricts a ZoneGraveyard permission to the card
	// currently on top of its owner's graveyard (#6194, CR 404.2: the pile
	// keeps its order): Bösium Strip's "you may cast instant and sorcery
	// spells from the top of your graveyard". A card below the top, even
	// one the filter accepts, is not opened. Graveyards are public, so
	// there is no visibility half as there is for a library. Additive.
	TopOfGraveyardOnly bool `json:"topOfGraveyardOnly,omitempty"`

	// SeesLibraryTop is CR 401.5's other half, carried by the grant
	// rather than by a permanent: "you may LOOK at the top card of
	// their library any time" (Xanathar, Guild Kingpin), which is
	// what makes the card in the clause beside it playable at all.
	//
	// ADR 0066 decision 5 keeps the visibility rule on the POSITION
	// and derives it from the battlefield — CardDef.LibraryTopVisible,
	// read by LibraryTopVisibilityLocked. That derivation answers for
	// the permanent's controller's OWN library and cannot answer for
	// anybody else's, because the clause that opens another seat's
	// library is granted by a resolution to one chosen player and is
	// not a static ability of any permanent. So a cross-seat grant
	// says it here, and LibraryTopVisibleToLocked is the one place
	// both spellings are read — the engine's position check and the
	// view's knower stamp agree by construction (#1035).
	//
	// Meaningless without ZoneLibrary, and a permission that opens
	// another seat's library top without it opens NOTHING: a card you
	// cannot see is a card you cannot play, and the failure is a card
	// file that does nothing rather than one that cheats.
	SeesLibraryTop bool `json:"seesLibraryTop,omitempty"`

	// EndsOffLibraryTop is Temporal Aperture's "for as long as that card
	// remains on top of your library" (S82, ADR 0066's 2026-11-30
	// amendment): a ScopeCards library permission that ENDS, for good,
	// the first time its named card is not the top card of its owner's
	// library. CR 611.2b: a "for as long as" duration that ends does not
	// begin again, so a card that has something put on top of it and
	// drawn off again is on top once more but is no longer opened.
	//
	// It is enforced twice. CastPermissionActiveForEffect refuses the
	// permission whenever its card is not on top right now, so no surface
	// can open it a moment too long; lapseOffTopLibraryPermissionsLocked
	// drops it at every event, every state-check pass and every shuffle
	// of that library, so a card that comes back to the top is not opened
	// again. A shuffle ends it even if the card lands on top: shuffling
	// randomizes the library (CR 701.24a), and the card has not remained
	// there. Additive within the snapshot version (#522).
	EndsOffLibraryTop bool `json:"endsOffLibraryTop,omitempty"`

	// RevealsLibraryTop is "play with the top card of your library
	// revealed" carried by a stored permission rather than by a permanent
	// (Temporal Aperture): while the permission is live, its holder's top
	// library card is revealed to every player (CR 401.5), read by
	// LibraryTopVisibilityLocked beside the derived clause. With
	// EndsOffLibraryTop it is exactly "until end of turn, for as long as
	// that card remains on top of your library, play with the top card of
	// your library revealed". Additive.
	RevealsLibraryTop bool `json:"revealsLibraryTop,omitempty"`

	// --- the price -------------------------------------------------

	// AltCostKey is the alternative-cost key this permission
	// synthesises — "flashback", "escape", "bolas_citadel". Shared
	// with the printed keywords on purpose (#652): CR 702.34a's
	// "if the flashback cost was paid" and CR 702.138b's "escaped"
	// read StackItem.AltCost, and they must work however the
	// permission arrived. Empty means the cast pays the printed cost
	// (impulse exile) or Cost below (airbend, cascade).
	AltCostKey string `json:"altCostKey,omitempty"`

	// Cost is a mana cost in Scryfall brace notation paid INSTEAD of
	// the card's printed mana cost — airbend's "{2}", cascade's
	// "{0}". Empty means "its mana cost", which is what flashback
	// granted by Snapcaster and escape granted by Breach both cost.
	//
	// SIMPLIFICATION, inherited verbatim from ExilePlayPermission:
	// the override is CHARGED rather than offered, so a card whose
	// printed cost is below airbend's {2} cannot be cast for the
	// cheaper printed price. Strictly weaker than printed, never
	// stronger.
	Cost string `json:"cost,omitempty"`

	// CostLess is "spells you cast this way cost {N} less to cast"
	// (Urianger Augurelt's Play Arcanum, ADR 0066's 2026-10-15
	// amendment, #3787): generic mana taken off the price of a spell
	// cast through this permission. A cost REDUCTION, not a flat price,
	// so it composes with whatever the cast would otherwise pay (the
	// printed cost, an alternative cost the cast claims) rather than
	// replacing it, and with the board's increases, which are all added
	// before it comes off (CR 601.2f). It never goes below {0}, and a
	// land has no cost to reduce. Read by the one pricer
	// (costAfterModifiersLocked) and, from the permission it already
	// holds, by the enumerator, so the payment, the preview and the bot
	// all agree. Zero is no reduction, which is every permission written
	// before this.
	CostLess int `json:"costLess,omitempty"`

	// AffinityFor is "it has affinity for <type>" (CR 702.41a; Chiss-Goria,
	// Forge Tyrant): the spell cast through this permission costs {1}
	// less for each permanent of that card type its caster controls as it
	// is cast. It is CostLess counted off the board, taken off with it by
	// the one pricer (grantReductionLocked) so the payment, the preview
	// and the enumerator agree, and never below {0}. Empty is no
	// affinity, which is every permission written before this.
	AffinityFor string `json:"affinityFor,omitempty"`

	// Undaunted is "that spell has undaunted" (CR 702.125a; Durnan of the
	// Yawning Portal): a spell cast through this permission costs {1} less
	// for each opponent its caster has as it is cast (CR 702.125b: every
	// other seat still in the game). It is CostLess counted off the table,
	// taken off with it by the one pricer (grantReductionLocked) so the
	// payment, the preview and the enumerator agree, and never below {0}.
	// False is no undaunted, which is every permission written before this.
	Undaunted bool `json:"undaunted,omitempty"`

	// CostMore is "a spell cast this way costs {N} more to cast" (Zero,
	// Incorporeal Sensate, #4973): generic mana added to the price of a
	// spell cast through this permission. CostLess's twin, an INCREASE
	// (CR 601.2f): it composes with whatever the cast would otherwise pay
	// and is added with the board's increases, before any reduction comes
	// off. A land has no cost to raise. Read by the one pricer
	// (costAfterModifiersLocked) and by the enumerator from the permission
	// it holds, as CostLess is. Zero is no increase, which is every
	// permission written before this.
	CostMore int `json:"costMore,omitempty"`

	// CostMoreMana is "by paying {R}{R} in addition to its other costs"
	// (Ogre Battlecaster, #6091): mana, coloured or not, in Scryfall brace
	// notation, added to the price of a spell cast through this permission
	// as an additional cost (CR 601.2f). CostMore's coloured sibling: it is
	// added with the increases, before any reduction comes off, by the one
	// pricer (costAfterModifiersLocked) and by the enumerator from the
	// permission it holds. A land has no cost to raise. Empty adds nothing,
	// which is every permission written before it. Additive within a
	// snapshot version.
	CostMoreMana string `json:"costMoreMana,omitempty"`

	// CostMoreUnlessTargetsYourCreature is "If that spell doesn't target a
	// creature you control, it costs {N} more to cast this way" (Mavinda,
	// Students' Advocate, #6157): CostMore read with the announced targets
	// (CR 601.2c before 601.2f), N added unless one of them is a creature
	// the caster controls (TargetSurchargeFor). Zero is no surcharge, which
	// is every permission written before it. Additive within a snapshot
	// version.
	CostMoreUnlessTargetsYourCreature int `json:"costMoreUnlessTargetsYourCreature,omitempty"`

	// WaterbendManaValue is Hama, the Bloodbender's "you may cast the
	// exiled card ... by waterbending {X} rather than paying its mana
	// cost, where X is its mana value" (CR 701.67a, ADR 0066's
	// 2026-10-16 amendment, #3989). The waterbend is the alternative
	// cost (CR 118.9): CastCostFor charges "{N}", N the mana value of
	// the face being cast with any {X} at 0 (CR 107.3b), so the
	// commander tax and the board's cost modifiers apply to it
	// (CR 118.9d), and TapPermanentsCostForGrantLocked hands the cast a
	// waterbend {N} tap cost marked InCost, so tapped artifacts and
	// creatures pay that {N} and nothing else (CR 701.67b). The
	// validator, the pricer, the tap picker in the view and the
	// enumerator all read those two. Cost stays empty: this is the
	// price. Not applied to a land, which is not cast.
	WaterbendManaValue bool `json:"waterbendManaValue,omitempty"`

	// LifeEqualToManaValue is Bolas's Citadel: "pay life equal to its
	// mana value rather than pay its mana cost". A COST (CR 119.4),
	// so a player without the life cannot claim it at all —
	// which is why it becomes an AlternativeCost.Life rather than a
	// drawback on resolution.
	//
	// Not applied to a LAND: a land has no mana cost to replace, and
	// Citadel's clause says "if you cast a spell this way".
	LifeEqualToManaValue bool `json:"lifeEqualToManaValue,omitempty"`

	// EnergyEqualToManaValue is Amped Raptor's "You may cast that card
	// by paying an amount of {E} equal to its mana value rather than
	// paying its mana cost" (ADR 0129 §5): Bolas's Citadel's shape with
	// energy for life. A COST (CR 107.14, CR 118.3), so it becomes an
	// AlternativeCost.Energy and a player short of it cannot claim the
	// offer. Not applied to a land, for LifeEqualToManaValue's reason.
	EnergyEqualToManaValue bool `json:"energyEqualToManaValue,omitempty"`

	// ExileOtherFromGraveyard is escape's "exile N other cards from
	// your graveyard" (CR 702.138a) — Underworld Breach's three, The
	// Grim Captain's Locker's four.
	ExileOtherFromGraveyard int `json:"exileOtherFromGraveyard,omitempty"`

	// GraveyardsAreYours is the last sentence of Shaman's Trance, "You may
	// play lands and cast spells from other players' graveyards this turn
	// as though those cards were in your graveyard" (#4177). While this
	// STORED permission is live, every permission its holder has over
	// "your graveyard" (Underworld Breach's escape, Yawgmoth's Will,
	// Lurrus, Muldrotha, a flashback grant) reaches every graveyard, as
	// permissionReachesPileLocked reads it. Set on the Trance's own
	// grants, one per other seat, so a resolved Trance stores no new
	// record; an older binary drops the key.
	GraveyardsAreYours bool `json:"graveyardsAreYours,omitempty"`
	// AllGraveyards is a STANDING permission over every graveyard, not
	// only its holder's: Coram, the Undertaker's "you may play a land and
	// cast a spell from among cards in graveyards that were put there from
	// libraries this turn" (#6092). permissionReachesPileLocked lets it
	// reach a card in any player's graveyard; the filter still narrows
	// which cards. Meaningless on any other zone. A derived permission
	// stores nothing, so the key is never written for it; additive.
	AllGraveyards bool `json:"allGraveyards,omitempty"`
	// AllLibraries is AllGraveyards' library twin: a STANDING permission
	// over the top of every library, not only its holder's: Windriddle
	// Palaces' "You may play lands and cast spells from the top of any
	// player's library" (S82 seam S8-09, #6479). permissionReachesPileLocked
	// lets it reach a card in any player's library; TopOfLibraryOnly and
	// the visibility rule (permissionPositionOKLocked, CR 401.5) still hold
	// it to a top card its holder can see. Meaningless on any other zone.
	// Additive.
	AllLibraries bool `json:"allLibraries,omitempty"`

	// DiscardLandCard is retrace's "discarding a land card in addition
	// to paying its other costs" (CR 702.81a), Six's grant. It makes
	// the synthesised offer pay the card's PRINTED mana cost (this
	// permission names no Cost) and a land card from the holder's hand,
	// discarded — see AlternativeCost.DiscardFromHand for why a
	// priced offer is the home of an additional cost here.
	DiscardLandCard bool `json:"discardLandCard,omitempty"`

	// SacrificeLandInAddition is "by sacrificing a land in addition to
	// paying its other costs" (Exploration Broodship's last line): the
	// synthesised offer charges the card's printed mana cost and the
	// sacrifice of a land the caster controls (AlternativeCost.Sacrifice,
	// named in CastSpellParams.AltCostIDs), so the sacrifice is a cost
	// and a payoff sees it. Read only with an AltCostKey, as LifeInAddition
	// is. Additive within a snapshot version.
	SacrificeLandInAddition bool `json:"sacrificeLandInAddition,omitempty"`

	// SacrificeNonlandPermanentInAddition is "by sacrificing a nonland
	// permanent in addition to paying its other costs" (Into the Pit): the
	// synthesised offer charges the card's printed mana cost and the
	// sacrifice of a nonland permanent the caster controls
	// (AlternativeCost.Sacrifice, named in CastSpellParams.AltCostIDs),
	// SacrificeLandInAddition's shape. Read only with an AltCostKey.
	// Additive within a snapshot version.
	SacrificeNonlandPermanentInAddition bool `json:"sacrificeNonlandPermanentInAddition,omitempty"`

	// SacrificeCreatureInAddition is "by sacrificing a creature in addition
	// to paying its other costs" (Maestros Ascendancy, #5670): the
	// synthesised offer charges the card's printed mana cost and the
	// sacrifice of a creature the caster controls, judged by its types as
	// they are on the battlefield (AlternativeCost.Sacrifice, named in
	// CastSpellParams.AltCostIDs), SacrificeLandInAddition's shape. A cost
	// (CR 118.8), so a caster with no creature cannot claim it (CR 118.3).
	// Read only with an AltCostKey. Additive within a snapshot version.
	SacrificeCreatureInAddition bool `json:"sacrificeCreatureInAddition,omitempty"`

	// SneakCost is the price of a granted sneak (#4680, Ninja Teen's
	// "Creature cards in your graveyard have sneak {3}{B}"), read only
	// under AltCostKeyGrantedSneak: the synthesised offer charges it and
	// returns an unblocked creature you control (CR 702.190a). Not Cost,
	// which is a flat price charged over any claim (CastCostFor) and would
	// reprice a card's own sneak claimed under the same permission. Only a
	// derived standing permission carries it; none is ever stored.
	SneakCost string `json:"sneakCost,omitempty"`

	// DiscardCard is The Infamous Cruelclaw's "You may cast that card by
	// discarding a card rather than paying its mana cost" (CR 118.9,
	// ADR 0135 §2): the synthesised offer charges no mana and one card
	// from the holder's hand, discarded as a cost (CR 701.9a), so a
	// discard payoff sees it. Any card but the one being cast.
	DiscardCard bool `json:"discardCard,omitempty"`

	// DiscardCardInAddition is jump-start's "by discarding a card in
	// addition to paying its other costs" (CR 702.133a), Niv-Mizzet,
	// Supreme's grant (#5645): the synthesised offer charges the card's
	// PRINTED mana cost (the permission names no Cost) and one card from
	// the holder's hand, any card but the one being cast, discarded as a
	// cost (CR 701.9a) and named in CastSpellParams.AltCostIDs.
	// DiscardLandCard's shape with no land clause; DiscardCard is the
	// other reading, "rather than paying its mana cost", and wins when
	// both are set. Read only with an AltCostKey. Additive within a
	// snapshot version.
	DiscardCardInAddition bool `json:"discardCardInAddition,omitempty"`

	// LifeInAddition is "You may cast ... by paying N life in addition to
	// paying its other costs" (Noctis, Prince of Lucis, #4462): N life the
	// synthesised offer charges on top of the card's printed mana cost.
	// Read only with an AltCostKey, as CostLess is; the offer carries the
	// life as AlternativeCost.Life, so a player short of it cannot claim
	// it (CR 119.4). Zero charges none, which is every permission written
	// before this. Additive within a snapshot version.
	LifeInAddition int `json:"lifeInAddition,omitempty"`

	// RemoveCountersInAddition is "by removing N counters from among
	// creatures you control in addition to paying their other costs"
	// (Dawnhand Dissident, #5406): the synthesised offer charges the
	// card's printed mana cost and the counter removal Quilled
	// Greatwurm's offer charges (AlternativeCost.RemoveCounters, #5390):
	// exactly N counters of any kinds, split among the caster's creatures
	// however they choose (CR 601.2b, 601.2h). Read only with an
	// AltCostKey, as LifeInAddition is; a caster whose creatures hold
	// fewer than N counters in all cannot claim it (CR 118.3). Zero
	// charges none. Additive within a snapshot version.
	RemoveCountersInAddition int `json:"removeCountersInAddition,omitempty"`
	// SacrificeFood is "by sacrificing a Food in addition to paying its
	// other costs" (forage's second way, Osteomancer Adept): the offer
	// charges the card's printed mana cost and one Food the holder
	// controls, sacrificed as a cost. Forage marks it (or an
	// ExileOtherFromGraveyard of three) as a forage, so paying it emits
	// EventForage. Additive within a snapshot version.
	SacrificeFood bool `json:"sacrificeFood,omitempty"`
	Forage        bool `json:"forage,omitempty"`
	// ExileOnResolution is flashback's "exile this card instead of
	// putting it anywhere else any time it would leave the stack"
	// (CR 702.34a). A REPLACEMENT, so it also catches a granted
	// flashback that fizzles or is answered by Hinder — the clause
	// that keeps Snapcaster's gift from being infinite.
	ExileOnResolution bool `json:"exileOnResolution,omitempty"`

	// KeyIsOnlyAClaim marks a permission whose AltCostKey tells it from
	// another one and is no alternative cost: "you may cast an instant or
	// sorcery spell from your graveyard" (Kess, Dissident Mage). The card's
	// own alternative costs may be paid under it. AltCostKeyGrantedCost with
	// no price means the same without the mark. Additive (#9064).
	KeyIsOnlyAClaim bool `json:"keyIsOnlyAClaim,omitempty"`

	// ExileInsteadOfGraveyard is the narrower clause "If that spell
	// would be put into your graveyard, exile it instead" (Torrential
	// Gearhulk, Emet-Selch of the Third Seat; #3863). Unlike
	// ExileOnResolution it replaces only a move to its owner's
	// graveyard, however the spell gets there (it resolves, is
	// countered, or fizzles); a spell bounced to a hand or shuffled into
	// a library goes there. Carried onto the stack item as
	// StackItem.ExileInsteadOfGraveyard.
	ExileInsteadOfGraveyard bool `json:"exileInsteadOfGraveyard,omitempty"`

	// BottomInsteadOfGraveyard is the same clause with a different
	// destination: "If that spell would be put into a graveyard, put it
	// on the bottom of its owner's library instead" (Quintorius,
	// Loremaster). Carried onto the stack item as
	// StackItem.BottomInsteadOfGraveyard. Exclusive with
	// ExileInsteadOfGraveyard on one permission.
	BottomInsteadOfGraveyard bool `json:"bottomInsteadOfGraveyard,omitempty"`

	// ExileInsteadOnlyInstantOrSorcery narrows ExileInsteadOfGraveyard
	// to the spells that are instants or sorceries: "If an instant or
	// sorcery spell cast this way would be put into your graveyard,
	// exile it instead" (Bilbo, Thief in the Night, #4505), whose one
	// permission also opens artifact cards. An artifact spell cast
	// through it that is countered goes to the graveyard, as printed.
	// Read off the card as it is cast. Meaningless without
	// ExileInsteadOfGraveyard.
	ExileInsteadOnlyInstantOrSorcery bool `json:"exileInsteadOnlyInstantOrSorcery,omitempty"`

	// AnyColor lets the holder spend mana as though it were mana of
	// any color for this card (Breeches, Brazen Plunderer).
	AnyColor bool `json:"anyColor,omitempty"`

	// LoyaltyAsAnyColor lets the holder spend loyalty from planeswalkers
	// they control as though it were mana of any color to cast this card
	// (Ashiok, Genderfear; S82 GAP12, #6479). The cast names the loyalty
	// in CastSpellParams.LoyaltyPayments; see loyalty_as_mana.go.
	// Additive.
	LoyaltyAsAnyColor bool `json:"loyaltyAsAnyColor,omitempty"`

	// AnyType is the wider clause: "mana of any TYPE can be spent to
	// cast that spell" (Hostage Taker, Gonti, Night Minister,
	// Outrageous Robbery). Colorless is a type of mana but not a color
	// (CR 106.1b), so AnyColor leaves a {C} requirement standing and
	// this does not — a stolen Thought-Knot Seer is castable off
	// Swamps. It implies AnyColor; a permission setting both is read
	// as this one. ADR 0066's 2026-09-24 amendment (#1573).
	AnyType bool `json:"anyType,omitempty"`

	// AnyColorFrom narrows the "spend mana as though it were mana of any
	// color" clause to one kind of mana: "you may spend colorless mana as
	// though it were mana of any color to cast that spell" (Abstruse
	// Appropriation, #5948) sets "C". Each colored symbol then also
	// admits that mana (widenFromColors), and other mana pays as printed.
	// Ignored when AnyColor or AnyType is set.
	AnyColorFrom string `json:"anyColorFrom,omitempty"`

	// AnyColorFromSnow narrows the clause by the mana's SOURCE: "you may
	// spend mana from snow sources as though it were mana of any color to
	// cast those spells" (Draugr Necromancer, #6161, CR 609.4b). Each
	// coloured symbol then also takes any mana a snow source produced
	// (ColorRequirement.SnowAny); other mana pays as printed, and a {C} or
	// an {S} is left alone. Ignored when AnyColor or AnyType is set.
	// Additive.
	AnyColorFromSnow bool `json:"anyColorFromSnow,omitempty"`

	// SpendOnlySources is "Only mana produced by <sources> may be spent to
	// cast spells this way" (Yawgmoth's Day Planner's abilities that
	// caused you to lose life, ManaSourceLifeLoss; S82 seam S11-08): a
	// cast through this permission may be paid only with mana whose source
	// kinds include one of these. The pricer stamps it on the cost
	// (ParsedCost.SourceOnly, cost_source_only.go), so the pool, the
	// auto-tapper, the probe and the preview hold the payment to it.
	// Additive.
	SpendOnlySources ManaSourceKinds `json:"spendOnlySources,omitempty"`

	// --- the window ------------------------------------------------

	// Duration is when the permission ENDS (CR 611.2), in the one
	// vocabulary ADR 0063 gives every continuous effect in the engine
	// — duration.go, swept through the same durationExpiredLocked.
	// #945 replaced the {UntilTurn, WhileInZone} pair ADR 0066
	// inherited from ExilePlayPermission with this field; the ADR
	// recorded the debt at the time and this is it paid.
	//
	// Four of the five kinds are used here:
	//
	//	UntilEndOfTurn          Snapcaster, Past in Flames, the
	//	                        Locker, impulse exile, cascade, a
	//	                        Siege's face grant — and, stamped one
	//	                        seat-turn out by
	//	                        UntilEndOfYourNextTurnDuration,
	//	                        Reckless Impulse's "until the end of
	//	                        your next turn"
	//	WhileInZone             airbend, warp, and every permission
	//	                        derived from a permanent
	//	UntilYourNextTurn       nothing prints it on a cast permission
	//	                        yet; it costs nothing to accept
	//	Indefinite              likewise
	//	UntilSourceExilesAnother Unstable Amulet, Furious Rise,
	//	                        Superior Foes of Spider-Man (#2539),
	//	                        granted only by
	//	                        ExileTopUntilAnotherForEffect
	//
	// ForAsLongAs is the one a permission must not carry: its
	// condition watches a battlefield object, and a permission's
	// "for as long as the source remains" is already free, because
	// standing permissions are derived from the battlefield on every
	// query rather than stored (see standingCastPermissionsLocked).
	//
	// THE ZERO VALUE IS "UNTIL END OF TURN", UNSTAMPED, and
	// GrantCastPermissionForEffect stamps it against the current turn
	// on the way in. That is the safe default in both directions: a
	// caller who forgets gets the shortest window rather than an
	// unbounded grant, which is the trap the old `UntilTurn int`
	// sprang (0 was both the zero value and a turn number).
	//
	// No `omitzero`, for Filter's reason above (#1492).
	Duration Duration `json:"duration"`

	// NotBeforeSeq is the earliest turn sequence the permission is
	// live on — warp's "you may cast it from exile ON A LATER TURN"
	// (CR 702.185a), and the same clause foretell prints
	// (CR 702.143a). Zero means "from now".
	//
	// IT SURVIVED THE #945 SWAP DELIBERATELY, and this is the whole
	// reason the window is a Duration PLUS one int rather than a
	// Duration alone. Duration models when an effect ENDS; CR 611.2
	// has no vocabulary for when one STARTS, because a continuous
	// effect starts as it is created. A cast permission is the one
	// thing in the engine that can be granted now and open later, so
	// the floor is a field of the permission rather than a kind, and
	// it applies whatever the Duration says: "for as long as it
	// remains exiled" does not weaken "on a later turn".
	//
	NotBeforeSeq int `json:"notBeforeSeq,omitempty"`

	// Warped marks the permission warp leaves over the card its delayed
	// trigger exiled (CR 702.185b): the card is a "warped card in exile" for
	// as long as this permission covers it (Close Encounter).
	Warped bool `json:"warped,omitempty"`

	// LegacyNotBeforeTurn is populated only while decoding a snapshot
	// written before ADR 0059. restoreGame converts the old round unit
	// to NotBeforeSeq and clears it before the game can be captured again.
	LegacyNotBeforeTurn int `json:"notBeforeTurn,omitempty"`

	// --- what, and when --------------------------------------------

	// Timing is the timing rule the cast obeys. See GrantTiming: the
	// zero value changes nothing, and a grant never opens the
	// sorcery-speed gate unless it says so.
	Timing GrantTiming `json:"timing,omitempty"`

	// GrantsHaste gives the permanent this cast produces haste —
	// suspend's CR 702.62a. A property of the PERMISSION rather than
	// of the card, because it is the effect that granted the cast
	// that grants the haste: the same Rift Bolt hard-cast from hand
	// has none.
	//
	// Read once, in CastSpell, where the permission is consumed. See
	// Game.grantHasteForCastLocked for the layer-6 grant it becomes
	// and for the declared duration simplification.
	GrantsHaste bool `json:"grantsHaste,omitempty"`

	// EntersTapped is "If you cast a spell this way, that <permanent>
	// enters tapped" (Edgar, Master Machinist; #3768, ADR 0066's
	// 2026-10-15 amendment). Like GrantsHaste it belongs to the
	// PERMISSION: the same artifact hard-cast from hand enters untapped.
	//
	// Read once, in CastSpell, where the permission is consumed, and
	// carried on the spell as StackItem.EntersTapped, because by the time
	// the spell resolves the permission may be spent or gone. The
	// resolution seeds it onto the entry event before the CR 614
	// pipeline runs (CR 614.1c), so the permanent ENTERS tapped: no
	// EventTapCard, and nothing that watches an untapped permanent
	// entering sees one. A spell that does not become a permanent
	// ignores it. A LAND played through the permission enters tapped the
	// same way (Lightstall Inquisitor: "Each land played this way enters
	// tapped"), seeded on its entry event in CastSpell's land branch.
	EntersTapped bool `json:"entersTapped,omitempty"`

	// GainsKeywords and GainsAbilities are "If you cast a creature spell
	// this way, it gains haste and 'At the beginning of the end step,
	// sacrifice this creature.'" (Strago and Relm; #3768): keywords, and
	// ADR 0093 ability bundles by grant key, that the permanent this cast
	// produces gains. The printed text states no duration, so neither
	// has one (CR 611.2a): they last for as long as that permanent is on
	// the battlefield as the same object, whoever controls it, and end
	// for good when it leaves (CR 400.7). See
	// Game.grantGainsForCastLocked.
	//
	// Read once, in CastSpell, like GrantsHaste. Only a permanent spell
	// becomes something that can gain anything; an instant or sorcery
	// cast this way gains nothing. Empty gains nothing.
	GainsKeywords  []string `json:"gainsKeywords,omitempty"`
	GainsAbilities []string `json:"gainsAbilities,omitempty"`
	// GainsSubtypes are creature types the permanent is IN ADDITION to its
	// own: The Tomb of Aclazotz's "If you do, it enters with a finality
	// counter on it and is a Vampire in addition to its other types". The
	// same one scoped effect as the keywords, a layer-4 AddSubtypesMod
	// that lasts as long as the permanent is that object. Additive within a
	// snapshot version.
	GainsSubtypes []string `json:"gainsSubtypes,omitempty"`

	// GainsUntilEndOfTurn is the printed "until end of turn" on those gains
	// (Thundermane Dragon: "it gains haste until end of turn"): they last to
	// the end of the turn the cast is made in, rather than for as long as the
	// permanent is on the battlefield. Additive; false writes nothing.
	GainsUntilEndOfTurn bool `json:"gainsUntilEndOfTurn,omitempty"`

	// GainsExileInsteadOfLeaving is "If you do, it gains 'If this permanent
	// would leave the battlefield, exile it instead of putting it anywhere
	// else.'" (The Eighth Doctor, #6091): the permanent a spell cast, or a
	// land played, through this permission becomes has that replacement
	// (CR 614.1a) for as long as it is on the battlefield as that object
	// (CR 400.7), registered with the gains above before it can leave
	// (Game.grantGainsForCastLocked). Additive within a snapshot version.
	GainsExileInsteadOfLeaving bool `json:"gainsExileInsteadOfLeaving,omitempty"`

	// EntersWithCounterKind and EntersWithCounters are "If you cast a
	// creature spell this way, that creature enters with an additional
	// +1/+1 counter on it" (Mikey & Don, Party Planners; #4679): a
	// replacement effect from another source that modifies how the
	// permanent enters (CR 614.1c, CR 614.12). Like EntersTapped it
	// belongs to the PERMISSION: the same creature cast from hand, or
	// through another permission, gets nothing.
	//
	// Read once, in CastSpell, where the permission is consumed, and
	// written onto the spell's item as a StackItem.PromisedCounters mark
	// (markPermissionEntryCountersLocked), which applyCastEntryCountersLocked
	// seeds onto the entry event before the CR 614 pipeline runs, so
	// Doubling Season sees it. Only a CREATURE spell is marked, because
	// every printed rider says "that creature": a noncreature spell,
	// a creature card's noncreature face or a bestowed Aura spell cast
	// this way gets nothing. Zero, or no kind, adds nothing.
	EntersWithCounterKind string `json:"entersWithCounterKind,omitempty"`
	EntersWithCounters    int    `json:"entersWithCounters,omitempty"`
	// EntersWithCountersPermanent widens that rider from creature spells to
	// any permanent spell the permission opens: Noctis, Prince of Lucis's
	// "that artifact enters with a finality counter on it" (#4462).
	// Additive within a snapshot version; false is the creature-only
	// rider every earlier permission has.
	EntersWithCountersPermanent bool `json:"entersWithCountersPermanent,omitempty"`

	// OnAdventure marks the permission that makes a card in exile "on an
	// adventure" (S82 GAP9 seam S9-22, #6479): CR 715.3d's grant to the
	// Adventure spell's controller (grantAdventureCastFromExileLocked),
	// and a card an effect sends on an adventure (I'm Going On An
	// Adventure!). The status is the permission: a card is on an
	// adventure for the holder of a live one (OnAnAdventureLocked), and
	// Adventurer Beguiler's "That card is now on an adventure for you"
	// hands the permission to another player (MoveAdventureToPlayerForEffect).
	// Additive within a snapshot version (omitted when false).
	OnAdventure bool `json:"onAdventure,omitempty"`

	// MaxSpellManaValue caps the mana value of the SPELL this
	// permission lets a player cast (ADR 0099 §3). Discover's "if the
	// resulting spell's mana value is less than or equal to N"
	// (CR 701.57a) and cascade's "less than this spell's mana value"
	// (CR 702.85a) are both this field. It is judged against the face
	// actually being cast, after ADR 0034 has materialised it, so a
	// modal double-faced card's expensive back face or an adventure
	// half that costs more is refused even though the card itself was
	// a legal hit.
	//
	// A pointer because a cap of 0 is a real instruction ("discover 0"
	// can still find a mana value 0 card). Nil means no cap. Checked in
	// validateCastPathLocked, the one gate CastSpell, the view's offer
	// list and the bot enumerator share, so all three refuse the same
	// casts.
	MaxSpellManaValue *int `json:"maxSpellManaValue,omitempty"`
	// MaxSpellManaValueCountOf is a MaxSpellManaValue that is a count,
	// not a constant: "a spell with mana value less than or equal to the
	// number of Elves and Faeries you control" (Maralen, Fae Ascendant,
	// #4458) is []string{"Elf", "Faerie"}, the permanents the holder
	// controls that have any of these subtypes, each counted once. Only a
	// STANDING permission reads it: the derivation (fillDerivedLiveLocked)
	// counts the battlefield on every query and writes the result into
	// MaxSpellManaValue, so the cap is the count as the spell is cast.
	// Empty is no such cap. Additive.
	MaxSpellManaValueCountOf []string `json:"maxSpellManaValueCountOf,omitempty"`
	// MaxSpellManaValueCountersOnSource is a MaxSpellManaValue that is the
	// number of counters of this kind on the permission's source: "a spell
	// with mana value less than or equal to the number of quest counters on
	// Arcade Gannon". Only a STANDING permission reads it, derived like
	// MaxSpellManaValueCountOf, so the cap is the count as the spell is
	// cast. Empty is no such cap. Additive.
	MaxSpellManaValueCountersOnSource string `json:"maxSpellManaValueCountersOnSource,omitempty"`

	// MinSpellManaValue is the floor of the same test: the SPELL this
	// permission lets a player cast must have at least this mana value
	// (Glarb, Calamity's Augur's "cast spells with mana value 4 or greater
	// from the top of your library"). Judged exactly as MaxSpellManaValue is
	// (the face being cast, X as zero, in validateCastPathLocked, the one gate
	// CastSpell, the view's offers and the bot enumerator share). A pointer so
	// that nil is no floor. Additive within a snapshot version.
	MinSpellManaValue *int `json:"minSpellManaValue,omitempty"`

	// ManaValueBudget is the total mana value this permission may still
	// open across ALL the spells cast through it (#2017, ADR 0066's
	// 2026-10-14 amendment): "you may cast any number of spells with
	// total mana value 6 or less from among the copies without paying
	// their mana costs" (Uldaros Theorix, CR 608.2g). MaxSpellManaValue
	// is a ceiling on ONE spell and never changes; this is a running
	// total that each cast spends, so it rides ONE permission naming
	// every card of the set (an offer per card would give each its own
	// total, which is the stronger-than-printed reading).
	//
	// It is the REMAINING budget, not the printed one: the cast that
	// spends it replaces the stored permission with one holding a fresh
	// pointer and the cast spell's card removed from Cards
	// (spendManaValueBudgetLocked), because the backing array is shared
	// with the undo snapshots. A spell is judged against the face being
	// cast with X at zero, by the same gate as MaxSpellManaValue
	// (spellManaValueWithinCap), so the cast path, the view's offers and
	// the bot enumerator refuse the same casts.
	//
	// A pointer because 0 is a real remaining budget (only mana value 0
	// spells fit). Nil means no budget, which is every permission written
	// before the field existed. Meaningful on a ScopeCards permission
	// with LapseOnPass, the only shape that spends it.
	ManaValueBudget *int `json:"manaValueBudget,omitempty"`

	// AnyNumber is "you may cast any number of spells with mana value N or
	// less from among them without paying their mana costs" (#4021,
	// Hazoret's Undying Fury, CR 608.2g): one pass-closed permission over
	// every card it names that a cast does NOT use up. Each cast strikes
	// only its own card from Cards (spendManaValueBudget), so the rest stay
	// castable until the holder passes. The per-spell ceiling is
	// MaxSpellManaValue, not a running total. Meaningful on a ScopeCards
	// permission with LapseOnPass; without it the first cast spends the
	// whole permission, "a spell from among them". An older binary reads the
	// field as absent and offers one cast, which is weaker, never stronger.
	AnyNumber bool `json:"anyNumber,omitempty"`

	// LapseOnPass closes the permission the next time its holder
	// passes priority, and says where the card goes then (ADR 0099
	// §4). It is the grant model's stand-in for CR 608.2g's "cast it
	// during the resolution": the free cast is the holder's to take
	// now, and passing without taking it is the decline. Miracle's
	// window closes the same way (#1665, closeMiracleWindowLocked).
	//
	// Empty is "no pass window", which every other permission is.
	LapseOnPass PermissionLapse `json:"lapseOnPass,omitempty"`

	// Discover marks a discover grant (ADR 0099). It carries the N and
	// the discovering source, because a discover whose card is cast is
	// not complete until the cast (CR 701.57b), and the EventDiscover
	// fired then needs both. Nil on every other permission.
	Discover *DiscoverGrant `json:"discover,omitempty"`

	// CastOnly restricts the permission to CASTING. Ragavan says "you
	// may CAST that card", and a land exiled by Ragavan is stranded
	// because playing a land is not casting (CR 305.1, 116.2a).
	// Breeches says "you may PLAY those cards" and leaves it false.
	CastOnly bool `json:"castOnly,omitempty"`

	// Faces are the printed faces this permission opens (ADR 0034) — a
	// defeated Siege's "exile it, then cast it transformed"
	// (CR 310.12b) is []int{1}, and an adventure card's "you may cast
	// the creature from exile" (CR 715.4) is []int{0}. It NARROWS
	// rather than widens: a permission that names faces opens those
	// and no other.
	//
	// EMPTY means "this permission does not speak about faces", and
	// every permission that names none leaves the card's own
	// CastableFaces to decide.
	//
	// A SLICE rather than the `Face int` this started life as (S32),
	// because zero had to carry both meanings and could not: an
	// adventure's creature half IS face 0, so "face 0 and no other"
	// was unsayable and CR 715.4 could not be expressed at all. It is
	// the same defect #945 took out of the window one field up — 0 was
	// both the zero value and a turn number — fixed the same way, by
	// giving the field a value that means "nothing to say". Pure data,
	// and the same shape Card.CastableFaces already returns, so the
	// two compose in faceForCastLocked rather than arguing.
	Faces []int `json:"faces,omitempty"`

	// CastsLeft is how many spells this permission may still open
	// (#1729). "You may cast A SPELL from among cards exiled with this
	// enchantment" (Court of Locthwain) and "you may cast a spell from
	// among those cards" (Locke, Treasure Hunter) are one cast, however
	// many cards the permission names: CR 611.2c locks the set, and the
	// first cast that uses the permission spends it.
	//
	// ZERO IS NO LIMIT, which is every permission written before the
	// field existed. A positive count is spent by a cast this
	// permission was the reason for (consumeLimitedGrantLocked) and the
	// permission ends when it reaches zero. A cast the card's own text
	// allowed — a printed flashback out of a graveyard Locke also opened
	// — does not use it: "If you cast a spell from among the milled
	// cards using another permission, Locke's effect doesn't apply"
	// (ruling 2025-06-06). Read on ScopeCards permissions, the only ones
	// that print it. A PLAY permission with a count spends it on a land play
	// too (#3955; #3988, Kotose, the Silent Spider's "play one of the
	// exiled cards"), and the play still uses one of the turn's land drops
	// (CR 305.2).
	CastsLeft int `json:"castsLeft,omitempty"`

	// BudgetGroup ties several permissions into ONE budget: a cast that
	// spends any member spends the use of every member (#3846).
	// Locke, Treasure Hunter's "you may cast a spell from among those
	// cards" names cards in two zones when Rest in Peace exiled one of
	// them, and a permission has one Zone, so the grant is one
	// permission per zone. Without the tie each zone's permission would
	// carry its own CastsLeft and the player would cast one spell from
	// each. uuid.Nil -- every permission written before the field -- is
	// a budget of its own. Set by GrantCastPermissionAcrossZonesForEffect.
	BudgetGroup uuid.UUID `json:"budgetGroup,omitempty"`

	// PerType is a budget of ONE use per card type (#2167, ADR 0066's
	// 2026-10-09 amendment): the card types, in CR 205.2a's lowercase
	// spelling, this permission opens one cast or play of each.
	// Muldrotha, the Gravetide's "a land and a permanent spell of each
	// permanent type" is the six permanent types; Aminatou's Augury's
	// "for each nonland card type, … a spell of that type" is the eight
	// nonland ones. A card the permission opens spends ONE type: the one
	// its holder chooses among the types the card (as it is played or
	// cast) has and the budget has left (CastSpellParams.PermissionType,
	// PermissionTypeChoices). A land is PLAYED, so it can only spend
	// "land"; a spell can never spend "land".
	//
	// Empty is no budget, which is every permission written before the
	// field existed. A budget composes with everything else the
	// permission says, CastsLeft included.
	PerType []string `json:"perType,omitempty"`

	// PerTypeUsed are the types of PerType already spent. A STORED
	// permission writes them here as they are spent
	// (spendPermissionTypeLocked). A DERIVED one is rebuilt on every
	// query, so its spent types live in TurnTally.PermissionTypes and
	// the derivation copies them in here — which is what lets CoversCard,
	// the one test every surface asks, read both kinds the same way.
	PerTypeUsed []string `json:"perTypeUsed,omitempty"`

	// FollowUp names a registered body (RegisterCastFollowUp) that runs
	// when a cast is made BECAUSE of this permission — "if you do, you
	// can't cast additional spells this turn" (Conduit of Worlds, CR
	// 608.2g), "when you cast a spell this way, ..." (#2173). It runs
	// once the spell is on the stack and its EventCast has gone out, so
	// a cast that never happens (the permission lapsed, expired or was
	// declined) runs nothing. A cast the card's own text allowed does
	// not run it, for the reason CastsLeft gives (castUsesGrantLocked).
	//
	// A key, not a func: the type stays pure data, the snapshot carries
	// the key, and the closure ratchet does not move. Empty is "nothing
	// follows", which is every permission written before #2173.
	FollowUp CastFollowUpKey `json:"followUp,omitempty"`

	// IfNotCast names a registered body (RegisterCastFollowUp) that runs
	// when a PASS-CLOSED permission (LapseOnPass) ends without the cast
	// having been made: its holder passed, or the backstop sweep lapsed
	// it. It is FollowUp's other branch, "you may cast that card. If you
	// don't, ..." (Chandra, Torch of Defiance, #3510, CR 608.2g). The
	// body is told the holder, the permission's Source and, as Spell,
	// the card that was not cast. A permission without LapseOnPass never
	// runs it: only a pass-closed window has a moment at which "you
	// didn't" becomes true.
	//
	// A key for FollowUp's reason. Empty is "nothing happens", which is
	// every permission written before #3510.
	IfNotCast CastFollowUpKey `json:"ifNotCast,omitempty"`

	// FollowUpObject is handed to FollowUp as CastFollowUp.Object: an
	// object the "if you do" acts on that the cast spell does not name.
	// Spellweaver Volute's "if you do, exile the enchanted card" is about
	// the card the copy was made from, decided as its trigger resolved
	// (#3157). Nil names nothing, which is every permission before it.
	FollowUpObject *ObjectRef `json:"followUpObject,omitempty"`

	// FollowUpOnLandPlay makes FollowUp run for a LAND played through
	// this permission too, not only for a spell cast through it (#5904,
	// Share the Spoils: "you may play a land or cast a spell from among
	// cards exiled with this enchantment ... When they do, exile the top
	// card of their library"). Playing a land is not casting (CR 305.1,
	// 116.2a), so a follow-up written for a cast never runs for one; a
	// permission whose "when they do" covers both says so here. The body
	// is handed the land as Spell. False is every permission before it.
	// Additive within a snapshot version.
	FollowUpOnLandPlay bool `json:"followUpOnLandPlay,omitempty"`

	// EachPlayer makes a CATALOG standing permission a grant to every
	// player in the game rather than only to the granting permanent's
	// controller (#5904, Share the Spoils: "During each player's turn,
	// that player may play a land or cast a spell from among cards exiled
	// with this enchantment"). standingCastPermissionsLocked derives it
	// for each seat from the permanent wherever it sits, so it still ends
	// the moment the permanent leaves, and each holder's gate Condition
	// is asked with that holder (a per-player once-each-turn budget).
	// "During that player's turn" is the permission's Timing
	// (TimingYourTurnOnly), read against the holder. Meaningless on a
	// stored permission, which names its one Player. Additive.
	EachPlayer bool `json:"eachPlayer,omitempty"`

	// RequiresNoSpellsCast ends the permission the moment its holder
	// has cast any spell this turn. It is the "if you haven't cast a
	// spell this turn, you may cast that card" half of Conduit of
	// Worlds: the card checks the tally as the ability resolves, and
	// because the cast is a stored permission rather than part of the
	// resolution, the permission has to notice a spell cast in between
	// (CR 608.2g puts the whole cast inside the resolution, so nothing
	// can come between).
	RequiresNoSpellsCast bool `json:"requiresNoSpellsCast,omitempty"`

	// Condition makes the permission live only while a registered
	// condition holds (#3192, ADR 0066's second 2026-10-13 amendment):
	// "during any turn you attacked with a token, you may play that card"
	// (Neyali), "you may play it if you control a Kavu". Unlike a
	// Duration it does not END the permission when false; the card stays
	// exiled with its grant and the permission is simply dormant, then
	// live again on a turn the condition holds. Evaluated in
	// CastPermissionActiveForEffect, the one liveness test, so the cast
	// path, the view, the enumerator and the bot cannot disagree. A key
	// is data (cast_permission_condition.go); nil is unconditional, which
	// is every permission written before the field existed.
	Condition *PermissionCondition `json:"condition,omitempty"`

	// XIs is "If that spell has X in its mana cost, X is N" (Twenty
	// Lessons, S9-15, #6479): the effect, not the caster, defines X
	// (CR 107.3c), so a cast this permission is the reason for has X
	// set to N whatever was announced, and CR 107.3b's lock at 0 does
	// not apply to it. Zero leaves X to the caster (or to 107.3b's lock).
	// Additive within a snapshot version.
	XIs int `json:"xIs,omitempty"`

	// ExtraModes is "If you cast a modal spell this way, you may choose an
	// additional mode" (Your Wish Is My Command, a Mystery Booster 2
	// playtest card; S82 #5465): a spell cast through this permission may
	// choose up to this many more modes than its count allows, never more
	// than it has bullets unless they may repeat (CR 700.2d). Read through
	// ModeCountQuery.ExtraModes by the cast path and the view alike. Zero
	// for every other permission.
	ExtraModes int `json:"extraModes,omitempty"`

	// FixedTargets is "cast it ... targeting that Sol Ring" (Ring Out, S82
	// GAP10 seam S10-16, #6479): the effect, not the caster, chooses the
	// spell's targets (CR 601.2c is followed with the choice already made),
	// one object per target clause in clause order. A cast this permission
	// is the reason for announces exactly these targets: an empty
	// announcement is given them, any other is refused, and while the
	// permission names the card its legal targets as a spell being cast are
	// these objects only (pinnedCastTargetsLocked), so the view, the
	// enumerator and the cast cannot disagree. A target that is no longer
	// legal leaves the cast with none, so it cannot be made. Nil leaves the
	// targets to the caster. Additive within a snapshot version.
	FixedTargets []uuid.UUID `json:"fixedTargets,omitempty"`

	// --- provenance ------------------------------------------------

	// Source is the card instance whose effect granted this, and
	// SourceName / Label are what the client and the log print. A
	// derived standing permission fills all three at derivation.
	Source     uuid.UUID `json:"source,omitempty"`
	SourceName string    `json:"sourceName,omitempty"`
	Label      string    `json:"label,omitempty"`
}

// Granted reports whether the permission names anyone at all.
func (p *CastPermission) Granted() bool {
	return p != nil && p.Player != uuid.Nil
}

// CastPermissionActiveForEffect reports whether playerID may use this
// permission right now: it names them, its CR 702.185a floor has been
// reached, and its CR 611.2 duration has not run out.
//
// THE one liveness test, and a method on *Game because ADR 0063's
// durationExpiredLocked needs the game — the seat-turn counts, the
// battlefield and the pin. Before #945 this was a value method
// reading the permission's own three fields, which is exactly the
// second duration vocabulary ADR 0066 recorded as debt.
//
// Nil-safe, so the cast path can ask without a guard.
//
// Caller must hold g.mu (read or write).
func (g *Game) CastPermissionActiveForEffect(p *CastPermission, playerID uuid.UUID) bool {
	if p == nil || p.Player == uuid.Nil || p.Player != playerID {
		return false
	}
	// The floor is checked first because it applies to an unbounded
	// window too (see NotBeforeSeq).
	if p.NotBeforeSeq > 0 && g.Turn.Seq < p.NotBeforeSeq {
		return false
	}
	if p.RequiresNoSpellsCast && g.CastTallyFor(playerID).Total > 0 {
		return false
	}
	// #3192: a conditional permission is dormant, not over, while its
	// condition is false.
	if !g.permissionConditionHoldsLocked(p, playerID) {
		return false
	}
	// Temporal Aperture: off the top is over (CR 611.2b), even before
	// the sweep has dropped it.
	if p.EndsOffLibraryTop && !g.namedCardOnLibraryTopLocked(p) {
		return false
	}
	// `false`: this is a query, not the cleanup sweep. An
	// UntilEndOfTurn permission is live for the whole of the turn it
	// names and is dropped by sweepCastPermissionsLocked at that
	// turn's cleanup step — the same split ScopedEffect lives under.
	return !g.durationExpiredLocked(p.Duration, false)
}

// NamesCard reports whether a ScopeCards permission names this exact
// card OBJECT — the instance AND the CR 400.7 epoch it carried when
// the permission was granted.
func (p *CastPermission) NamesCard(c Card) bool {
	if p == nil {
		return false
	}
	for _, ref := range p.Cards {
		if ref.ID == c.InstanceID && ref.Epoch == c.ObjectEpoch {
			return true
		}
	}
	return false
}

// CoversCard reports whether this permission opens a cast of `c` out
// of `zone`, ignoring the turn window (Active is the other half).
func (p *CastPermission) CoversCard(c Card, zone ZoneKind) bool {
	if p == nil || p.Zone != zone {
		return false
	}
	// #3192: a ScopeCards permission may carry a Filter too, as a
	// spell-type gate on the NAMED cards — "you may cast it if it's a
	// creature spell" (Vivien), "if it's an instant or sorcery spell"
	// (Nivix). The zero filter matches everything, which is every
	// permission written before this.
	if p.Scope != ScopeStanding && !p.NamesCard(c) {
		return false
	}
	return p.filterOpens(c) && p.perTypeOpens(c)
}

// filterOpens is CoversCard's filter half. A filter about the card in
// its zone (CardInZone), or one no face changes the answer to, is asked
// of the card as it is. A filter about the spell (#4509) covers the card
// when at least one face a cast through this permission may choose is a
// spell, or a land played, that it admits: Bilbo's "artifact, instant,
// or sorcery spell" covers a creature card whose Adventure is an
// instant (CR 715.3a), and "play lands" covers a modal double-faced
// card whose back face is a land (CR 712.11c). Which of the faces the
// cast may then choose is CastableFacesUnder's, and the face announced
// is held to it by ForSpell.
func (p *CastPermission) filterOpens(c Card) bool {
	if p.Filter.CardInZone {
		return p.Filter.Matches(asCardInZone(c))
	}
	if !p.Filter.judgesSpell() {
		return p.Filter.Matches(c)
	}
	return len(p.spellFaces(c, p.facesBeforeFilter(c))) > 0
}

// asCardInZone is c as it is in a graveyard, exile or a library, the
// zones a permission opens: its front face's characteristics for a
// double-faced card (CR 712.8a), an adventurer card's normal ones
// (CR 715.4), a split card's two halves combined (CR 709.4), and not
// bestowed. The callers that price a cast re-derive its permission from
// the copy the cast has already turned to the face being cast
// (printedCostLocked and its kin), so a filter about the card reads the
// zone's characteristics back off that copy rather than judging the
// spell: Six's "nonland permanent cards" still covers Bonecrusher Giant
// while it is priced as Stomp.
func asCardInZone(c Card) Card {
	c.Bestowed = false
	if len(c.Faces) < 2 {
		return c
	}
	c.SetFace(c.restingFace())
	if isSplitCard(&c) {
		c.materialiseSplitWhole()
	}
	return c
}

// facesBeforeFilter is the faces a cast of c through this permission may
// choose before its filter is read: the faces it names, or, when it
// names none, the card's own (CastableFaces).
func (p *CastPermission) facesBeforeFilter(c Card) []int {
	if p != nil && len(p.Faces) > 0 {
		return p.Faces
	}
	return c.CastableFaces()
}

// spellFaces narrows `faces` to the ones whose spell this permission's
// filter admits, each judged with its face materialised on a copy of c,
// as CastSpell materialises it (CR 601.3e, 709.3a, 712.11c, 715.3a,
// 720.3a). A filter about the card in its zone, or one with no clause a
// face decides, narrows nothing and hands `faces` back as it is. A face
// the card does not have is dropped: SetFace would clamp it to the
// front, which is not the face the permission named.
func (p *CastPermission) spellFaces(c Card, faces []int) []int {
	if p == nil || !p.Filter.judgesSpell() {
		return faces
	}
	out := make([]int, 0, len(faces))
	for _, i := range faces {
		if i < 0 || i >= c.FaceCount() {
			continue
		}
		spell := c
		spell.SetFace(i)
		if p.Filter.Matches(spell) || p.opensBestowed(spell) {
			out = append(out, i)
		}
	}
	return out
}

// opensBestowed reports whether this permission's filter admits `spell`
// cast for its bestow cost, which makes it an Aura enchantment spell and
// not a creature (CR 702.103b, 702.103d): "cast an Aura spell from your
// graveyard" opens a card with bestow for that cast alone. Only a
// permission at the printed cost lets another cost be claimed (CR 118.9a).
// Which of the two casts is legal is ForSpell's, asked of the spell as
// each would be, at announce and in validateCastPathLocked.
func (p *CastPermission) opensBestowed(spell Card) bool {
	if !p.atPrintedCost() || !hasBestowOffer(spell) {
		return false
	}
	spell.Bestowed = true
	return p.Filter.Matches(spell)
}

// ForSpell narrows a permission to one cast: `spell` is the card with
// the face being cast or played already materialised (ADR 0034), and the
// answer is the permission when its filter admits that spell and nil
// when it does not (#4509). CastableFacesUnder only offers the faces it
// admits; this is the same rule at announce, so a cast of a face the
// permission does not open is judged as a cast with no permission at
// all: refused out of exile and out of a graveyard or library the card
// does not open itself, and an ordinary cast out of a hand, where the
// permission only ever priced its own claim (ForClaim).
//
// A filter about the card in its zone (CardInZone) admits every face of
// a card it covers. Nil-safe.
func (p *CastPermission) ForSpell(spell Card) *CastPermission {
	if p == nil || !p.Filter.judgesSpell() || p.Filter.Matches(spell) {
		return p
	}
	return nil
}

// OffersASpell reports whether a cast through this permission could make
// a spell of c (#4509): some face it lets the cast choose — the faces it
// names, or the card's own — is not a land (a land is played, never cast,
// CR 305.9), is admitted by the filter (judged on that face, see
// spellFaces) and is within MaxSpellManaValue. Nothing about the holder,
// the zone, the window or the cards the permission names is asked: a
// card building an offer asks it of the permission it is about to stamp,
// to pick the cards the offer is over ("you may cast an artifact,
// instant, or sorcery spell from your graveyard"), and
// OfferResolutionCastForEffect asks it of the stored one.
func (p *CastPermission) OffersASpell(c Card) bool {
	if p == nil {
		return false
	}
	for _, i := range p.spellFaces(c, p.facesBeforeFilter(c)) {
		if i < 0 || i >= c.FaceCount() {
			continue
		}
		spell := c
		spell.SetFace(i)
		if !spell.IsLand() && spellManaValueWithinCap(spell, p) {
			return true
		}
	}
	return false
}

// GrantsFaces returns the faces this permission opens, when it names
// any and it is playerID's permission.
//
// NO WINDOW CHECK, since #945, and that is a tightening rather than a
// loosening: every caller reaches a permission through
// CastPermissionForLocked, which has already asked
// CastPermissionActiveForEffect. Folding a second liveness test in
// here would be a second copy of the rule — and the copy would need
// the game, which is the one thing this pure-data type does not have.
// A permission that is not live never reaches this function, so a
// Siege back face left uncast still cannot narrow anything after its
// window shuts.
func (p *CastPermission) GrantsFaces(playerID uuid.UUID) ([]int, bool) {
	if p == nil || len(p.Faces) == 0 || p.Player == uuid.Nil || p.Player != playerID {
		return nil, false
	}
	return p.Faces, true
}

// GrantsFace is GrantsFaces for the callers that want THE face — the
// enumerator materialising the half it is about to offer, and the
// view pricing it. Every permission anything declares today names
// exactly one, so a permission naming several answers false rather
// than picking a half on the caller's behalf; faceForCastLocked is
// the one place that knows what to do with a choice.
func (p *CastPermission) GrantsFace(playerID uuid.UUID) (int, bool) {
	faces, ok := p.GrantsFaces(playerID)
	if !ok || len(faces) != 1 {
		return 0, false
	}
	return faces[0], true
}

// NamedFace is GrantsFace without the PLAYER — the read the VIEW
// wants, which asks what a grant opens before it knows whose it is
// (CastPermissionOnCardForEffect answers for any seat, because the
// grant is public information). A warp grant whose turn has not come
// yet still has to label its greyed-out button with the half it will
// open (CR 702.185a), and a client that showed the front face of a
// defeated Siege there would name the wrong card.
func (p *CastPermission) NamedFace() (int, bool) {
	if p == nil || len(p.Faces) != 1 {
		return 0, false
	}
	return p.Faces[0], true
}

// NamesPrice reports whether the permission prices the cast itself
// rather than letting it pay the card's printed mana cost: a flat Cost
// (airbend, cascade) or a waterbend of the card's mana value (#3989).
// Nil-safe.
func (p *CastPermission) NamesPrice() bool {
	return p != nil && (p.Cost != "" || p.WaterbendManaValue)
}

// chargesManaCost reports whether a cast through the permission pays the
// card's own mana cost, whatever else it pays with it: no price of its own,
// and nothing paid "rather than" the mana cost. Nil-safe: nil is false.
func (p *CastPermission) chargesManaCost() bool {
	return p != nil && !p.NamesPrice() && !p.LifeEqualToManaValue && !p.EnergyEqualToManaValue && !p.DiscardCard
}

// atPrintedCost reports whether the permission opens its zone at the
// card's printed cost (Yawgmoth's Will, Muldrotha, an impulse exile): no
// claimable offer of its own and no price. Such a permission lets the
// card be cast for any alternative cost it prints (permissionClaimOK).
// Nil-safe: nil is false.
//
// #9064: "you may cast it" under AltCostKeyGrantedCost with no price
// (Mission Briefing, Emet-Selch), or under a key marked KeyIsOnlyAClaim, is
// one too. The key names a claim, not an alternative cost (CR 118.9): its
// offer is the card's own mana cost.
func (p *CastPermission) atPrintedCost() bool {
	if p == nil || p.NamesPrice() {
		return false
	}
	return p.AltCostKey == "" || ((p.AltCostKey == AltCostKeyGrantedCost || p.KeyIsOnlyAClaim) && !p.offerAddsCosts())
}

// offerAddsCosts reports whether the offer the permission synthesises
// charges something besides the card's mana cost. Only a cast claiming that
// offer pays it, so such a permission admits no other claim.
func (p *CastPermission) offerAddsCosts() bool {
	return p.LifeInAddition > 0 || p.RemoveCountersInAddition > 0 || p.LifeEqualToManaValue || p.EnergyEqualToManaValue ||
		p.ExileOtherFromGraveyard > 0 || p.SacrificeFood || p.Forage || p.DiscardLandCard || p.SacrificeLandInAddition ||
		p.SacrificeNonlandPermanentInAddition || p.SacrificeCreatureInAddition || p.DiscardCardInAddition || p.DiscardCard
}

// exilesInsteadOfGraveyard is the ExileInsteadOfGraveyard clause for one
// spell, `card` as the face being cast. Nil-safe.
func (p *CastPermission) exilesInsteadOfGraveyard(card Card) bool {
	return p != nil && p.ExileInsteadOfGraveyard &&
		(!p.ExileInsteadOnlyInstantOrSorcery || card.IsInstant() || card.IsSorcery())
}

// AlternativeCostFor synthesises the CR 118.9 offer this permission
// prices the cast under, or nil when the permission charges the
// printed cost (impulse exile) or its own flat Cost (airbend,
// cascade — those ride CastCostFor instead, because they are not
// claimable offers the caster names).
//
// Built on demand and never stored, which is what keeps the stored
// type free of the TargetSpec closures an AlternativeCost carries.
//
// A LAND gets nil whatever the permission says: a land has no mana
// cost to replace, and Bolas's Citadel's life clause is written about
// casting a spell.
func (p *CastPermission) AlternativeCostFor(card Card) *AlternativeCost {
	if p == nil || p.AltCostKey == "" || card.IsLand() {
		return nil
	}
	// A granted miracle's permission (#4685) carries the price its trigger
	// was made with, so the cast is offered at that price whether or not
	// the permanent that granted the keyword is still there (CR 113.7a).
	// One stored before the price rode the permission names none: it is
	// only the RIGHT to claim the price the static derives (RequiresGrant),
	// and the full mana cost this would synthesize under the key is not it.
	if p.AltCostKey == AltCostKeyGrantedMiracle {
		if p.Cost == "" {
			return nil
		}
		return &AlternativeCost{
			Key:            p.AltCostKey,
			Label:          "Miracle " + p.Cost,
			ManaCost:       p.Cost,
			FromZone:       p.Zone,
			FromPermission: true,
		}
	}
	if p.AltCostKey == AltCostKeyGrantedFaceDownFree {
		// #6219: Illusionary Mask's free face-down cast (illusionary_mask.go).
		return grantedFaceDownFreeOffer(p)
	}
	if p.AltCostKey == AltCostKeyGrantedSneak {
		// #4680: the granted sneak's price and riders (sneak.go).
		return grantedSneakOffer(p, card)
	}
	if p.AltCostKey == AltCostKeyGrantedBeamMeUp {
		// Scotty, Miracle Worker: the granted beam me up's price, return
		// and exile (beam_me_up.go).
		return grantedBeamMeUpOffer(p, card)
	}
	out := AlternativeCost{
		Key:            p.AltCostKey,
		Label:          p.Label,
		ManaCost:       card.ManaCost,
		FromZone:       p.Zone,
		FromPermission: true,
	}
	if p.Cost != "" {
		out.ManaCost = p.Cost
	}
	// CR 118.6: a price that is the card's mana cost is unpayable for a card
	// that has none, so Snapcaster Mage's flashback, Underworld Breach's
	// escape and a granted retrace offer nothing on Ancestral Vision.
	if p.chargesManaCost() && HasNoManaCost(card) {
		return nil
	}
	if p.AltCostKey == AltCostKeyStickerGraveyard {
		// An ability sticker's "by paying N life in addition to paying its
		// other costs" (#4307): the printed cost and the life, the life
		// read off the sticker rather than stored on the permission.
		out.Life = stickerGraveyardLifeOf(card)
	}
	if p.AltCostKey == AltCostKeyGrantedMayhem {
		// Green Goblin's Goblin Formula (#4460): "has mayhem" is the
		// keyword's own condition (CR 702.187b), so the granted price is
		// claimable only for a card discarded this turn, as a printed
		// mayhem's is. Read off the key, like madness's life below.
		out.RequiresDiscardedThisTurn = true
	}
	if p.AltCostKey == AltCostKeyMadness {
		// "Madness—{2}{B}, Pay 8 life": the life is printed on the card,
		// not on the grant, so it is read from the catalog here rather
		// than stored on the permission (no snapshot field, and a
		// restored table prices the cast the same way).
		out.Life = MadnessLifeFor(CatalogKey(card))
	}
	if p.LifeInAddition > 0 {
		out.Life += p.LifeInAddition
	}
	if p.RemoveCountersInAddition > 0 {
		out.RemoveCounters = CreatureCounterRemovalCost(p.RemoveCountersInAddition)
	}
	if p.LifeEqualToManaValue {
		// CR 202.3: the life is the card's mana value, read off the
		// face being cast. The mana cost is REPLACED, not added to —
		// "rather than pay its mana cost".
		out.ManaCost = ""
		out.Life = card.ManaValue()
	}
	if p.EnergyEqualToManaValue {
		// The same read for energy (ADR 0129 §5): "rather than paying
		// its mana cost", so no mana is owed.
		out.ManaCost = ""
		out.Energy = card.ManaValue()
	}
	if p.ExileOtherFromGraveyard > 0 {
		out.ExileFromGraveyard = escapeExileSpec(p.ExileOtherFromGraveyard)
	}
	if p.SacrificeFood {
		out.Sacrifice = foodSacrificeSpec()
		out.PayLabel = "a Food"
	}
	out.Forage = p.Forage
	if p.DiscardLandCard {
		out.DiscardFromHand = RetraceDiscardSpec()
		out.PayLabel = "a land card"
	}
	if p.SacrificeLandInAddition {
		out.Sacrifice = sacrificeALandSpec()
		out.PayLabel = "a land"
	}
	if p.SacrificeNonlandPermanentInAddition {
		out.Sacrifice = sacrificeANonlandPermanentSpec()
		out.PayLabel = "a nonland permanent"
	}
	if p.SacrificeCreatureInAddition {
		out.Sacrifice = sacrificeACreatureSpec()
		out.PayLabel = "a creature"
	}
	if p.DiscardCardInAddition {
		// CR 702.133a: the printed mana cost stays owed.
		out.DiscardFromHand = discardAnyCardSpec()
		out.PayLabel = "a card"
	}
	if p.DiscardCard {
		// ADR 0135 §2: "by discarding a card rather than paying its
		// mana cost" replaces the mana cost.
		out.ManaCost = ""
		out.DiscardFromHand = discardAnyCardSpec()
		out.PayLabel = "a card"
	}
	if p.AltCostKey == AltCostKeyHarmonize {
		// #3931: "gains harmonize" (Songcrafter Mage) is the keyword,
		// so the granted offer taps up to one creature and is reduced
		// by its power (CR 702.180a) exactly as a printed one is. Read
		// off the key, like madness's life, so the permission stores
		// nothing new.
		out.TapOthers = HarmonizeTapCost()
		out.ReducedByTappedPower = true
		out.PayLabel = HarmonizeTapLabel
	}
	out.ExileOnLeavingStack = p.ExileOnResolution
	out.ExileInsteadOfGraveyard = p.exilesInsteadOfGraveyard(card)
	out.BottomInsteadOfGraveyard = p.BottomInsteadOfGraveyard && !out.ExileInsteadOfGraveyard
	if out.Label == "" {
		out.Label = p.AltCostKey
	}
	return &out
}

// CatalogCastPermissions returns the STANDING permissions a
// battlefield permanent with the given catalog key grants its
// controller. Populated at init from CardDef.CastPermissions.
//
// A derived hook rather than a CR 613 layer, for the reason
// CatalogAdditionalLandPlays gives: the layer engine models
// characteristics of objects, and "each nonland card in your
// graveyard has escape" is not one — it is a permission about a
// player and a zone.
var CatalogCastPermissions func(oracleID string) []CastPermission

// GrantCastPermissionForEffect stores a permission for its player. The
// one write path, so "who may cast what" has one home and one shape.
//
// A permission naming no player, no zone, or (for ScopeCards) no
// cards is dropped rather than stored: it would grant nothing and
// would still have to be swept.
//
// Caller must hold g.mu (write).
func (g *Game) GrantCastPermissionForEffect(perm CastPermission) {
	if perm.Player == uuid.Nil || perm.Zone == "" {
		return
	}
	if perm.Scope != ScopeStanding && len(perm.Cards) == 0 {
		return
	}
	// A negative count is a card file's bug: it could never be spent
	// down to zero, so it would read as a limit and act as none.
	if perm.CastsLeft < 0 {
		return
	}
	if perm.Duration.IsZero() {
		// The zero Duration is "until end of turn", unstamped. Stamp
		// it against the turn the grant is being made in, so the
		// window is a fact about this turn rather than about whichever
		// cleanup step happens to run next (ADR 0063 Decision 2).
		perm.Duration = g.UntilEndOfTurnDuration()
	}
	p := g.playerByIDLocked(perm.Player)
	if p == nil {
		return
	}
	p.CastPermissions = append(p.CastPermissions, perm)
	g.stampPermittedViewersLocked(perm)
}

// stampPermittedViewersLocked is FaceDownPermitted's look (#1573):
// the holder of a permission over a card exiled face down under that
// kind may look at it. "You may look at and play those cards" is one
// clause, and a card you may play but cannot see is unplayable in
// practice, so the grant is what stamps the knower — whichever
// primitive made it. A card exiled face down under any other kind is
// left alone: Necropotence's `exiled` card stays unreadable to a
// permission that happens to name it.
//
// Only ScopeCards permissions over exile can name such a card, and the
// epoch has to match: a card that left exile and came back is a new
// object, and was not what the grant named (CR 400.7).
//
// Caller must hold g.mu (write).
func (g *Game) stampPermittedViewersLocked(perm CastPermission) {
	if perm.Scope == ScopeStanding || perm.Zone != ZoneExile || g.Exile == nil {
		return
	}
	for i := range g.Exile.Cards {
		c := &g.Exile.Cards[i]
		if c.FaceDownKind == FaceDownPermitted && perm.NamesCard(*c) {
			c.AddKnower(perm.Player)
		}
	}
}

// castPermissionHoldersLocked is every seat holding a stored
// permission that names this card object — FaceDownPermitted's viewer
// set, derived. Liveness is not asked: CR 406.3 lets a player who may
// look keep looking until the card leaves exile, and every permission
// that stamps this kind lasts that long anyway.
//
// Caller must hold g.mu.
func (g *Game) castPermissionHoldersLocked(c Card) []uuid.UUID {
	var out []uuid.UUID
	for _, p := range g.Seats {
		if p == nil {
			continue
		}
		for i := range p.CastPermissions {
			if p.CastPermissions[i].NamesCard(c) {
				out = append(out, p.ID)
				break
			}
		}
	}
	return out
}

// AltCostKeyGrantedMayhem is the key of a standing permission that gives
// the cards in a graveyard mayhem whose cost is each card's own mana cost
// (Green Goblin's "Each nonland card in your graveyard has mayhem. The
// mayhem cost is equal to its mana cost.", #4460). Its own key, not the
// printed "mayhem": resolveAlternativeCostLocked prices a key the card
// prints from the catalog first, and a card that prints mayhem has both
// (CR 113.2c), so the granted one must stay a separate offer the caster
// can pick. A card reads "cast using mayhem" as either key
// (effects.PaidMayhem). An on-disk identity: never renamed.
const AltCostKeyGrantedMayhem = "granted-mayhem"

// AltCostKeyGrantedCost is the alternative-cost key a hand grant with a
// Cost but no AltCostKey of its own is given ("cast it without paying
// its mana cost" over a hand card). An on-disk identity, never renamed.
const AltCostKeyGrantedCost = "granted-cost"

// grantedInstanceSuffix marks the claim of a GRANTED instance of a
// keyword the card also prints (#3938, ADR 0066 decision 3 as amended
// 2026-10-16): "flashback/granted" is Lier's or Past in Flames'
// flashback on a card that prints its own.
const grantedInstanceSuffix = "/granted"

// GrantedInstanceKey is the claim key of a permission's offer under
// `key` on a card that prints an offer under the same key. CR 113.2c:
// an object with two instances of an ability has both, each functioning
// independently, so a card that prints flashback and is granted
// flashback has two flashback abilities and its owner casts it with
// either (CR 702.34a, CR 601.2b). The two offers need two claims. The
// printed one keeps the bare key, so every claim made before this
// existed means what it meant.
//
// A wire spelling only. The spell records the keyword (AltCostKeyword),
// so "if the flashback cost was paid" reads the same whichever instance
// paid it, and nothing new reaches a snapshot.
func GrantedInstanceKey(key string) string { return key + grantedInstanceSuffix }

// AltCostKeyword is the keyword a claim names: the claim itself, or for
// a GrantedInstanceKey the key it is an instance of. What a cast records
// on StackItem.AltCost and what a permission's AltCostKey is matched
// against.
func AltCostKeyword(claim string) string { return strings.TrimSuffix(claim, grantedInstanceSuffix) }

// grantedInstanceClaim reports whether claim names a granted instance,
// and the keyword it is an instance of.
func grantedInstanceClaim(claim string) (string, bool) {
	base, ok := strings.CutSuffix(claim, grantedInstanceSuffix)
	return base, ok && base != ""
}

// GrantCastPermissionOverCardForEffect grants `perm` over one card
// wherever it currently sits, filling in the zone from where the card
// actually is. Reports whether the card was found.
//
// The single-card door onto the model, and the one card code should
// reach for: Snapcaster's "target instant or sorcery card in your
// graveyard gains flashback" is this call and nothing else. A
// permission whose Zone is already set is left alone, so a caller who
// means "grant this over the graveyard" can say so and get nothing
// when the card has moved.
//
// Caller must hold g.mu (write).
func (g *Game) GrantCastPermissionOverCardForEffect(cardID uuid.UUID, perm CastPermission) bool {
	z := g.findCardZoneLocked(cardID)
	if z == nil {
		return false
	}
	if perm.Zone == "" {
		perm.Zone = z.Kind
	}
	if perm.Zone != z.Kind {
		return false
	}
	if (perm.Zone == ZoneHand || perm.Zone == ZoneCommand) && perm.AltCostKey == "" && perm.Cost != "" {
		// A hand permission applies only to a cast that claims the
		// offer under its key (ForClaim), so a keyless one prices
		// nothing and the cast pays the printed cost (#3234: Kari
		// Zev's, Rishkar's). A hand grant that names a price is a CR
		// 118.9 alternative cost; give it the shared key.
		perm.AltCostKey = AltCostKeyGrantedCost
	}
	for _, c := range z.Cards {
		if c.InstanceID != cardID {
			continue
		}
		if perm.Player == uuid.Nil {
			perm.Player = c.Owner
		}
		g.GrantCastPermissionToCardsForEffect(perm, []Card{c})
		return true
	}
	return false
}

// CastPermissionOnCardByIDForEffect is CastPermissionOnCardForEffect
// for a caller that has an ID rather than a card and does not know
// which zone it is in — the zone browser, the log line, and every
// test that wants to ask "is this card playable by anyone".
//
// Caller must hold g.mu (read or write).
func (g *Game) CastPermissionOnCardByIDForEffect(cardID uuid.UUID) *CastPermission {
	z := g.findCardZoneLocked(cardID)
	if z == nil {
		return nil
	}
	for _, c := range z.Cards {
		if c.InstanceID == cardID {
			return g.CastPermissionOnCardForEffect(c, z.Kind)
		}
	}
	return nil
}

// GrantCastPermissionToCardsForEffect is the CR 611.2c constructor:
// it locks the set of card objects NOW, stamping each one's current
// epoch, and stores one permission naming all of them.
//
// Past in Flames and The Grim Captain's Locker call it with a whole
// graveyard's worth of cards; Snapcaster calls it with one. That they
// are the same call is the point of ScopeCards.
//
// Caller must hold g.mu (write).
func (g *Game) GrantCastPermissionToCardsForEffect(perm CastPermission, cards []Card) {
	if len(cards) == 0 {
		return
	}
	perm.Scope = ScopeCards
	perm.Cards = make([]PermissionCardRef, 0, len(cards))
	for _, c := range cards {
		perm.Cards = append(perm.Cards, PermissionCardRef{ID: c.InstanceID, Epoch: c.ObjectEpoch})
	}
	g.GrantCastPermissionForEffect(perm)
}

// GrantCastPermissionAcrossZonesForEffect is GrantCastPermissionToCardsForEffect
// for a set of cards that are not all in one zone: "you may cast a spell
// from among those cards" over a mill Rest in Peace partly exiled
// (CR 701.17c, #3846). A permission opens a cast out of ONE zone, so the
// cards are grouped by where each is now -- a graveyard or exile, the
// only zones a stored permission can open -- and one permission is
// stored per zone. They share one BudgetGroup, so the limited count in
// `perm` (CastsLeft) is spent once across all of them, not once per zone.
// A card in any other zone (the command zone, say) is not granted.
//
// `perm.Zone` is ignored; every other field is copied to each permission.
//
// Caller must hold g.mu (write).
func (g *Game) GrantCastPermissionAcrossZonesForEffect(perm CastPermission, cards []Card) {
	byZone := map[ZoneKind][]Card{}
	var order []ZoneKind
	for _, c := range cards {
		z := g.findCardZoneLocked(c.InstanceID)
		if z == nil || (z.Kind != ZoneGraveyard && z.Kind != ZoneExile) {
			continue
		}
		if _, ok := byZone[z.Kind]; !ok {
			order = append(order, z.Kind)
		}
		byZone[z.Kind] = append(byZone[z.Kind], c)
	}
	if len(order) > 1 && perm.CastsLeft > 0 {
		perm.BudgetGroup = uuid.New()
	}
	for _, kind := range order {
		perm.Zone = kind
		g.GrantCastPermissionToCardsForEffect(perm, byZone[kind])
	}
}

// CastPermissionForLocked is THE query: does an effect let playerID
// cast or play this card out of this zone right now?
//
// It returns nil for the command zone (CR 903.4 needs no effect) and,
// for a hand, nil unless a STORED per-object permission names the card
// — miracle's (#1665, miracle.go), which is not the right to cast out
// of a hand (CR 601.2 already gives that) but the right to claim one
// printed offer at instant speed. Otherwise it is the stored or derived
// permission that opens the cast. The cast path, the view and the bot enumerator all
// read this one function, so none of them can disagree about what is
// legal.
//
// It does NOT answer nil for a card whose own text already opens the
// zone, and deliberately: Gravecrawler under an Underworld Breach is
// castable both ways and the caster picks. Which PRICE wins is a
// separate question, answered in one other place —
// resolveAlternativeCostLocked consults the catalog first, so a
// printed flashback cost is never repriced by a permission that
// happens to name the same key.
//
// #760 hook: a permission that carries a "cast only if" condition
// (legendary sorcery, Rakdos) is checked by the one announce-time
// cast gate that issue designs, not here. Nothing in ADR 0066
// carries one.
//
// Caller must hold g.mu (read or write).
func (g *Game) CastPermissionForLocked(playerID uuid.UUID, card Card, zone ZoneKind) *CastPermission {
	return g.CastPermissionForClaimLocked(playerID, card, zone, "")
}

// CastPermissionForClaimLocked is CastPermissionForLocked for a cast
// that has named the alternative cost it claims (#1729). Two stored
// permissions can open the same card, and the caster chooses which one
// a cast uses: a card exiled by Court of Locthwain may be PLAYED for
// its cost for as long as it stays exiled, and — on a turn Court's
// controller was the monarch — cast for free, once, by a second
// permission over the same cards. CastPermissionForLocked names the
// first live permission, which is the play permission, so the free one
// could never be reached by asking it.
//
// So a claim picks: a live stored permission whose AltCostKey is
// `claim` is the one the cast uses. Any other claim out of a zone a
// stored or standing permission opens is cast under the first such
// permission at the printed cost, if there is one (#4971), and
// otherwise gets the first permission. No claim out of such a zone is
// cast under the first permission that admits a cast claiming nothing
// (#5081), skipping one whose price is a claimable offer of its own
// (Green Goblin's mayhem ahead of Muldrotha), and otherwise under the
// first permission. The
// cast path, its price and its preview all ask this with the claim
// they were handed, so all three judge the cast under the same
// permission; CastOffersForLocked
// lists the other permission's offer so a caster can make the claim.
//
// Caller must hold g.mu (read or write).
//
// A granted instance's claim (GrantedInstanceKey, #3938) picks by the
// keyword it is an instance of.
func (g *Game) CastPermissionForClaimLocked(playerID uuid.UUID, card Card, zone ZoneKind, claim string) *CastPermission {
	return g.castPermissionForClaimMatchingLocked(playerID, card, zone, claim, nil)
}

// CastPermissionForFaceLocked is CastPermissionForClaimLocked for a cast
// that has named the face it casts or plays (#4696). Two live permissions
// can cover one multi-face card and open different faces of it: "creature
// spells from the top of your library" opens Bonecrusher Giant and "instant
// and sorcery spells from the top of your library" opens Stomp. A cast is
// legal when any rule or effect allows it (CR 601.3), and each face is
// judged as the spell it would be (CR 712.11c, 715.3a), so the permission a
// cast of `face` uses is the first, in CastPermissionForClaimLocked's
// order, that opens THAT face (CastPermission.opensFace): one that names
// faces names it, and one whose filter is about the spell admits it.
//
// When none does, the answer is CastPermissionForClaimLocked's, unchanged:
// a grant that names one face still settles the face for a caller that
// sent none (faceForCastLocked), and a permission that does not admit the
// face is still narrowed to nothing by ForSpell where it always was. So
// the answer differs from CastPermissionForClaimLocked's only where a
// second permission opens a face the first one does not.
//
// `card` is the card as it sits in its zone or a copy already turned to
// `face`; the face is materialised on a copy here either way. CastSpell,
// the pricer (priceCastLocked, printedCostLocked, grantReductionLocked,
// tapCostForCastParamsLocked, claimedAltCostLocked) and the X ceiling all
// ask this with the face they were handed, so all of them judge a cast
// under the same permission; the enumerator and the view walk
// CastableFaceGrantsLocked, which pairs each face with the same answer.
//
// Caller must hold g.mu (read or write).
func (g *Game) CastPermissionForFaceLocked(playerID uuid.UUID, card Card, zone ZoneKind, claim string, face int) *CastPermission {
	if !card.IsMultiFace() || face < 0 || face >= card.FaceCount() {
		return g.CastPermissionForClaimLocked(playerID, card, zone, claim)
	}
	spell := card
	spell.SetFace(face)
	if perm := g.castPermissionForClaimMatchingLocked(playerID, card, zone, claim, func(perm *CastPermission) bool {
		return perm.opensFace(g.lendPTLocked(perm, spell), playerID)
	}); perm != nil {
		return perm
	}
	return g.CastPermissionForClaimLocked(playerID, card, zone, claim)
}

// CastableFaceGrantsLocked pairs every face a cast of `card` by playerID
// out of `zone` may choose with the permission that opens it (#4696), in
// face order. `first` is CastPermissionForLocked's answer for the card,
// which the caller already holds: its faces are CastableFacesUnder's,
// exactly as before, and each face it does not open is added under the
// first other live permission that does (CR 601.3). So Bonecrusher Giant
// on top of a library under Vizier of the Menagerie and an "instant and
// sorcery spells" permission is two faces, each under its own permission,
// and the face's pairing is the permission CastPermissionForFaceLocked
// hands a cast of that face. A single-faced card, and a card no
// permission opens (`first` nil), is CastableFacesUnder's answer under
// `first`.
//
// The bot enumerator (legal/cast.go) and the view's per-face stamps
// (protocol.stampCastableFaces) both walk this, so neither offers a face
// the other does not, nor prices one under a different permission.
//
// Caller must hold g.mu (read or write).
func (g *Game) CastableFaceGrantsLocked(playerID uuid.UUID, card Card, zone ZoneKind, first *CastPermission) []FaceGrant {
	faces := CastableFacesUnder(g.lendPTLocked(first, card), first, playerID)
	out := make([]FaceGrant, 0, len(faces))
	for _, f := range faces {
		out = append(out, FaceGrant{Face: f, Permission: first})
	}
	if first == nil || !card.IsMultiFace() || zone == ZoneHand || zone == ZoneCommand {
		return out
	}
	opened := func(f int) bool {
		for _, fg := range out {
			if fg.Face == f {
				return true
			}
		}
		return false
	}
	for _, f := range card.CastableFaces() {
		if opened(f) {
			continue
		}
		perm := g.CastPermissionForFaceLocked(playerID, card, zone, "", f)
		if perm == nil || !slices.Contains(CastableFacesUnder(g.lendPTLocked(perm, card), perm, playerID), f) {
			continue
		}
		out = append(out, FaceGrant{Face: f, Permission: perm})
	}
	slices.SortStableFunc(out, func(a, b FaceGrant) int { return a.Face - b.Face })
	return out
}

// FaceGrant is one face a cast may choose and the permission that opens
// it (CastableFaceGrantsLocked). Permission is nil for a face the card's
// own rules open with no permission at all.
type FaceGrant struct {
	Face       int
	Permission *CastPermission
}

// opensFace reports whether a cast of `spell`, the card with the face
// being cast already materialised, is one this permission opens: a
// permission that names faces names that one, and one whose filter is
// about the spell admits it (ForSpell). Nothing about the window or the
// zone is asked; the lookup that found the permission asked those.
func (p *CastPermission) opensFace(spell Card, player uuid.UUID) bool {
	if faces, ok := p.GrantsFaces(player); ok && !slices.Contains(faces, spell.ActiveFace) {
		return false
	}
	return p.ForSpell(spell) != nil
}

// castPermissionForClaimMatchingLocked is CastPermissionForClaimLocked's
// walk with a test every candidate must also pass: the first permission,
// in that order, that `accept` takes. A nil `accept` takes the first.
//
// Caller must hold g.mu.
func (g *Game) castPermissionForClaimMatchingLocked(playerID uuid.UUID, card Card, zone ZoneKind, claim string, accept func(*CastPermission) bool) *CastPermission {
	claim = AltCostKeyword(claim)
	card = faceDownSpellStandIn(card, claim)
	if zone == ZoneHand && isMiracleKey(claim) {
		// A card can hold a printed miracle's grant and a granted one's
		// (Molecule Man beside a Terminus): the claim names which.
		if p := g.playerByIDLocked(playerID); p != nil {
			if perm := g.storedHandPermissionForLocked(p, card, claim); perm != nil && acceptsPermission(accept, perm) {
				return perm
			}
		}
	}
	if claim != "" && zone != ZoneCommand && zone != ZoneHand && !card.PrepareCopy {
		if p := g.playerByIDLocked(playerID); p != nil {
			for i := range p.CastPermissions {
				perm := &p.CastPermissions[i]
				if perm.AltCostKey != claim || !g.storedPermissionOpensLocked(playerID, perm, card, zone) {
					continue
				}
				out := *perm
				if !acceptsPermission(accept, &out) {
					continue
				}
				return &out
			}
			// #4177: and a permission a permanent of the caster's gives
			// (Underworld Breach's escape) beside a stored one that opens
			// the same card with no offer of its own (Shaman's Trance's
			// plain play of another player's graveyard).
			for _, perm := range g.standingCastPermissionsLocked(p) {
				// #4680: a claim of the card's own sneak is cast under a
				// granted-sneak permission too ("using their sneak
				// abilities"), which is the door it opens.
				answers := perm.AltCostKey == claim || (perm.AltCostKey == AltCostKeyGrantedSneak && printedSneakClaim(card, claim))
				if answers && g.standingPermissionOpensLocked(p.ID, &perm, card, zone) {
					out := perm
					if !acceptsPermission(accept, &out) {
						continue
					}
					return &out
				}
			}
			// #4971: a claim no permission's key answers (the card's own
			// evoke, overload, bestow) is cast under a permission at the
			// printed cost if one opens the card. One that names a price
			// (Green Goblin's mayhem, Underworld Breach's escape, a {0}
			// exile) accepts no claim but its own (permissionClaimOK), so
			// handing it this one refused a cast Muldrotha or Yawgmoth's
			// Will beside it allows, whenever it happened to come first.
			if perm := g.usablePermissionLocked(playerID, card, zone, func(perm *CastPermission) bool {
				return perm.atPrintedCost() && acceptsPermission(accept, perm)
			}); perm != nil {
				return perm
			}
		}
	}
	if claim == "" && zone != ZoneCommand && zone != ZoneHand && !card.PrepareCopy && !card.IsLand() {
		// #5081: a cast that claims nothing is made under the first
		// permission that lets one be made (permissionClaimOK): one at the
		// printed cost (Muldrotha) or one with a flat price that charges
		// itself (a {0} exile, airbend's {2}). One whose price is a
		// claimable offer (Green Goblin's mayhem, Underworld Breach's
		// escape) is claimed under its key and refuses a cast that claims
		// nothing, so handing it this one refused the printed cast
		// Muldrotha beside it allows, whenever it happened to come first.
		// Only those are skipped: a flat-priced permission keeps its place,
		// so its free cast is never traded for the printed cost. A land is
		// played, not cast, and is answered below.
		if perm := g.usablePermissionLocked(playerID, card, zone, func(perm *CastPermission) bool {
			return permissionClaimOK(card, nil, perm) && acceptsPermission(accept, perm)
		}); perm != nil {
			return perm
		}
	}
	if card.IsLand() {
		// A land is played, never cast (CR 305.1), so a permission that
		// only lets spells be cast (Elsha of the Infinite's "noncreature
		// spells", Falco Spara's "spells") is no reason to refuse the land
		// Future Sight or Oracle of Mul Daya beside it lets be played. The
		// first one that opens a land play is the one it uses; with none,
		// the answer is the first permission as before.
		if perm := g.usablePermissionLocked(playerID, card, zone, func(perm *CastPermission) bool {
			return !perm.CastOnly && acceptsPermission(accept, perm)
		}); perm != nil {
			return perm
		}
	}
	return g.castPermissionLocked(playerID, card, zone, accept)
}

// usablePermissionLocked is castPermissionLocked for a card two permissions
// open. A player who holds both names the one they use as they begin to play
// the card (Muldrotha, the Gravetide's ruling), and the engine has no question
// for it, so it takes the one a player would. It is the first `accept` takes,
// unless that one is at the printed cost and another at the printed cost does
// better:
//
//   - the first's window is shut and the other's is open: Mystic Forge
//     beside Elsha of the Infinite, whose permission is the one that says "as
//     though it had flash" (CR 601.3);
//   - the first is one of a limited number of uses (Serra Paragon's "once
//     during each of your turns") and the other is not and asks nothing more
//     (Crucible of Worlds), so the limited use stays for a card only it opens.
//
// A permission that names a price keeps its place on both sides, so a free
// cast is never traded for the printed cost.
//
// Caller must hold g.mu.
func (g *Game) usablePermissionLocked(playerID uuid.UUID, card Card, zone ZoneKind, accept func(*CastPermission) bool) *CastPermission {
	first := g.castPermissionLocked(playerID, card, zone, accept)
	if first == nil || !first.atPrintedCost() {
		return first
	}
	if !card.IsLand() && !g.CastTimingOpenLocked(playerID, card, zone, first) {
		if open := g.castPermissionLocked(playerID, card, zone, func(perm *CastPermission) bool {
			return perm.atPrintedCost() && acceptsPermission(accept, perm) && g.CastTimingOpenLocked(playerID, card, zone, perm)
		}); open != nil {
			first = open
		}
	}
	if !first.limitedUses() || first.easesPayment() {
		return first
	}
	if free := g.castPermissionLocked(playerID, card, zone, func(perm *CastPermission) bool {
		return perm.atPrintedCost() && !perm.limitedUses() && !perm.costsTheCard() && acceptsPermission(accept, perm) &&
			(card.IsLand() || g.CastTimingOpenLocked(playerID, card, zone, perm))
	}); free != nil {
		return free
	}
	return first
}

// limitedUses reports whether playing a card under the permission uses up
// one of a set number of uses.
func (p *CastPermission) limitedUses() bool { return len(p.PerType) > 0 || p.CastsLeft > 0 }

// easesPayment reports whether the permission makes the printed cost easier
// to pay, which another permission would not.
func (p *CastPermission) easesPayment() bool {
	return p.CostLess > 0 || p.AffinityFor != "" || p.Undaunted || p.AnyColor || p.AnyType || p.AnyColorFrom != "" ||
		p.AnyColorFromSnow || p.LoyaltyAsAnyColor
}

// costsTheCard reports whether the permission leaves its holder worse off
// than an ordinary play: a higher cost, or a card exiled, put on the bottom
// of a library, tapped or marked with a counter for it.
func (p *CastPermission) costsTheCard() bool {
	return p.CostMore > 0 || p.CostMoreMana != "" || p.CostMoreUnlessTargetsYourCreature > 0 ||
		p.ExileOnResolution || p.ExileInsteadOfGraveyard || p.BottomInsteadOfGraveyard || p.EntersTapped ||
		p.EntersWithCounterKind != "" || p.GainsExileInsteadOfLeaving || p.FollowUp != "" || p.SpendOnlySources != 0
}

// printedCostPermissionForOffersLocked is the first live permission at
// the printed cost (atPrintedCost) that opens `card` out of `zone` for
// playerID, or nil: the one castPermissionForClaimMatchingLocked hands a
// cast claiming an offer no permission names (#4971), so
// CastOffersForLocked can list those offers under it. `card` is the card
// with the face being cast already materialised, and a multi-face card's
// permission must open that face, as CastPermissionForFaceLocked's must.
//
// Caller must hold g.mu.
func (g *Game) printedCostPermissionForOffersLocked(playerID uuid.UUID, card Card, zone ZoneKind) *CastPermission {
	return g.castPermissionLocked(playerID, card, zone, func(perm *CastPermission) bool {
		return perm.atPrintedCost() && (!card.IsMultiFace() || perm.opensFace(g.lendPTLocked(perm, card), playerID))
	})
}

// acceptsPermission is castPermissionForClaimMatchingLocked's test: nil
// takes everything.
func acceptsPermission(accept func(*CastPermission) bool, perm *CastPermission) bool {
	return perm != nil && (accept == nil || accept(perm))
}

// standingPermissionOpensLocked is storedPermissionOpensLocked's test
// for a permission derived from the battlefield: covering the card, over
// a pile it reaches, at a position it allows. Caller must hold g.mu.
func (g *Game) standingPermissionOpensLocked(holder uuid.UUID, perm *CastPermission, card Card, zone ZoneKind) bool {
	return perm.CoversCard(g.lendPTLocked(perm, card), zone) && g.permissionReachesPileLocked(holder, perm, card, zone) &&
		g.permissionPositionOKLocked(holder, perm, card)
}

// storedPermissionOpensLocked is the test a STORED permission passes to
// open `card` out of `zone` for playerID: live, covering the card, over
// a pile it reaches, at a position it allows. CastPermissionForLocked's
// stored walk and the claim and offer lookups ask the same four
// questions in the same order.
//
// Caller must hold g.mu.
func (g *Game) storedPermissionOpensLocked(playerID uuid.UUID, perm *CastPermission, card Card, zone ZoneKind) bool {
	return g.CastPermissionActiveForEffect(perm, playerID) && perm.CoversCard(g.lendPTLocked(perm, card), zone) &&
		g.permissionReachesPileLocked(playerID, perm, card, zone) &&
		g.permissionPositionOKLocked(playerID, perm, card)
}

// otherGrantedOffersLocked lists the stored (and, #4177, the standing) permissions BESIDES `grant`
// that open this card and price it under a claimable offer of their own
// — the second permission CastPermissionForClaimLocked describes. One
// per key, and never the key `grant` itself offers. Copies.
//
// Caller must hold g.mu.
func (g *Game) otherGrantedOffersLocked(playerID uuid.UUID, card Card, zone ZoneKind, grant *CastPermission) []*CastPermission {
	if grant == nil || zone == ZoneCommand || zone == ZoneHand || card.PrepareCopy {
		return nil
	}
	p := g.playerByIDLocked(playerID)
	if p == nil {
		return nil
	}
	var out []*CastPermission
	seen := map[string]bool{grant.AltCostKey: true}
	for i := range p.CastPermissions {
		perm := &p.CastPermissions[i]
		if perm.AltCostKey == "" || seen[perm.AltCostKey] || !g.storedPermissionOpensLocked(playerID, perm, card, zone) {
			continue
		}
		seen[perm.AltCostKey] = true
		cp := *perm
		out = append(out, &cp)
	}
	// #4177: the offers the caster's permanents give (Underworld Breach's
	// escape), beside a stored permission that opens the card plainly.
	for _, perm := range g.standingCastPermissionsLocked(p) {
		if perm.AltCostKey == "" || seen[perm.AltCostKey] || !g.standingPermissionOpensLocked(playerID, &perm, card, zone) {
			continue
		}
		seen[perm.AltCostKey] = true
		cp := perm
		out = append(out, &cp)
	}
	return out
}

// consumeLimitedGrantLocked spends one use of the limited permission a
// cast just used (CastsLeft, #1729), and removes it when that was the
// last. `card` is the card as it was in its source zone, epoch and all
// — the permission names that object, not the spell it became.
//
// The stored permission is found by what the cast was handed: the same
// source, label and claim, and a count. Allocates a fresh slice for the
// reason sweepCastPermissionsLocked gives: the backing array is shared
// with the undo snapshots.
//
// Caller must hold g.mu (write).
func (g *Game) consumeLimitedGrantLocked(holder uuid.UUID, card Card, grant *CastPermission) {
	if grant == nil || grant.CastsLeft <= 0 {
		return
	}
	p := g.playerByIDLocked(holder)
	if p == nil || len(p.CastPermissions) == 0 {
		return
	}
	if grant.BudgetGroup != uuid.Nil {
		g.consumeBudgetGroupLocked(p, grant.BudgetGroup)
		return
	}
	kept := make([]CastPermission, 0, len(p.CastPermissions))
	spent := false
	for _, perm := range p.CastPermissions {
		if !spent && perm.CastsLeft > 0 && perm.Source == grant.Source && perm.Label == grant.Label &&
			perm.AltCostKey == grant.AltCostKey && perm.CoversCard(g.lendPTLocked(&perm, card), perm.Zone) {
			spent = true
			perm.CastsLeft--
			if perm.CastsLeft == 0 {
				continue
			}
		}
		kept = append(kept, perm)
	}
	if !spent {
		return
	}
	if len(kept) == 0 {
		kept = nil
	}
	p.CastPermissions = kept
}

// consumeBudgetGroupLocked spends one use of every permission in the
// group -- they are one budget (CastPermission.BudgetGroup) -- and drops
// the ones that reach zero. A fresh slice, for consumeLimitedGrantLocked's
// reason.
//
// Caller must hold g.mu (write).
func (g *Game) consumeBudgetGroupLocked(p *Player, group uuid.UUID) {
	kept := make([]CastPermission, 0, len(p.CastPermissions))
	for _, perm := range p.CastPermissions {
		if perm.BudgetGroup == group && perm.CastsLeft > 0 {
			perm.CastsLeft--
			if perm.CastsLeft == 0 {
				continue
			}
		}
		kept = append(kept, perm)
	}
	if len(kept) == 0 {
		kept = nil
	}
	p.CastPermissions = kept
}

// castPermissionLocked is CastPermissionForLocked's body.
//
// Caller must hold g.mu (read or write).
//
// `accept`, when not nil, is a further test a candidate must pass to be
// the answer (castPermissionForClaimMatchingLocked): the walk goes on to
// the next one when it fails.
func (g *Game) castPermissionLocked(playerID uuid.UUID, card Card, zone ZoneKind, accept func(*CastPermission) bool) *CastPermission {
	if zone == ZoneCommand {
		// #6242: only a stored grant over the caster's own commander
		// opens a command-zone cast through a permission ("you may cast
		// your commander from the command zone without paying its mana
		// cost", free_cast_command.go). The ordinary command-zone cast
		// needs none (CR 903.8).
		return g.storedCommandPermissionLocked(playerID, card, accept)
	}
	p := g.playerByIDLocked(playerID)
	if p == nil {
		return nil
	}
	if zone == ZoneHand {
		if perm := g.storedHandPermissionLocked(p, card); acceptsPermission(accept, perm) {
			return perm
		}
		return nil
	}
	// ADR 0090: a CR 722.3c prepare copy answers for itself, and ONLY
	// for itself. Its permission is derived from the prepared
	// permanent (prepare.go), and nothing else may open it — an
	// impulse grant or a standing rule over exile reaching a copy
	// would cast an object CR 722.3c keeps castable only by the
	// prepared permanent's controller, and only while it is prepared.
	if card.PrepareCopy {
		if perm := g.prepareCopyPermissionLocked(card, zone); perm != nil && perm.Player == playerID && acceptsPermission(accept, perm) {
			return perm
		}
		return nil
	}
	// Stored permissions first: a named object beats a standing rule,
	// because the named one is the narrower statement and is the only
	// one that can carry a face or a per-instance price.
	//
	// #1035: the pile rule is asked of a STORED standing permission
	// too, not only a derived one (storedPermissionOpensLocked). Both
	// are "a rule over a zone" and the zone is the holder's own unless
	// the grant names a seat; Xanathar's until-end-of-turn grant over
	// one chosen opponent's library is a stored ScopeStanding
	// permission, and it is the only kind that can name one.
	for i := range p.CastPermissions {
		perm := &p.CastPermissions[i]
		if !g.storedPermissionOpensLocked(playerID, perm, card, zone) {
			continue
		}
		out := *perm
		if !acceptsPermission(accept, &out) {
			continue
		}
		return &out
	}
	for _, perm := range g.standingCastPermissionsLocked(p) {
		if !perm.CoversCard(g.lendPTLocked(&perm, card), zone) {
			continue
		}
		if !g.permissionReachesPileLocked(p.ID, &perm, card, zone) {
			continue
		}
		if !g.permissionPositionOKLocked(p.ID, &perm, card) {
			continue
		}
		out := perm
		if !acceptsPermission(accept, &out) {
			continue
		}
		return &out
	}
	// ADR 0066, 2026-11-05: the card's own "You may cast this card from
	// exile", for its owner while it is face up.
	if zone == ZoneExile {
		if perm := g.ownTextExilePermissionLocked(playerID, card); acceptsPermission(accept, perm) {
			return perm
		}
	}
	// A permission an ability sticker on the card gives it (#4307).
	if zone == ZoneGraveyard {
		if perm := g.stickerGraveyardPermissionLocked(playerID, card); acceptsPermission(accept, perm) {
			return perm
		}
	}
	// S10-03: Old Companion's cast from the companion container.
	if zone == ZoneOutside {
		if perm := g.oldCompanionPermissionLocked(playerID, card); acceptsPermission(accept, perm) {
			return perm
		}
	}
	return nil
}

// storedHandPermissionLocked is CastPermissionForLocked's hand branch:
// the live STORED ScopeCards permission naming this card object in a
// hand, or nil. Standing permissions are never consulted — nothing
// derives a rule over a hand, and a hand is not a pile a grant could
// name by position.
//
// Caller must hold g.mu.
func (g *Game) storedHandPermissionLocked(p *Player, card Card) *CastPermission {
	return g.storedHandPermissionForLocked(p, card, "")
}

// storedHandPermissionForLocked is storedHandPermissionLocked narrowed to
// the permission whose AltCostKey is `key`; an empty key takes the first.
//
// Caller must hold g.mu.
func (g *Game) storedHandPermissionForLocked(p *Player, card Card, key string) *CastPermission {
	for i := range p.CastPermissions {
		perm := &p.CastPermissions[i]
		if !perm.CoversCard(card, ZoneHand) {
			continue
		}
		// #5922: the one standing rule over a hand is a stored one over
		// ANOTHER player's (Sen Triplets), and it reaches the cards in
		// that hand and no other.
		if perm.Scope == ScopeStanding && !perm.OwnHandPriceRule() &&
			(!perm.ForeignHandRule() || !g.permissionReachesPileLocked(p.ID, perm, card, ZoneHand)) {
			continue
		}
		if key != "" && perm.AltCostKey != key {
			continue
		}
		if !g.CastPermissionActiveForEffect(perm, p.ID) {
			continue
		}
		out := *perm
		return &out
	}
	return nil
}

// ForClaim narrows a permission to the cast it is being read for. A
// permission over any zone but a hand is returned as it is: it is the
// reason the cast is legal at all, whatever it claims.
//
// A HAND permission (miracle, #1665) is different in kind. The cast is
// legal without it (CR 601.2), and it exists to open ONE printed offer
// — the one under its AltCostKey — at its Timing. So it applies to a
// cast that claims that offer and to no other: a Terminus hard-cast
// for {4}{W}{W} while its miracle grant is live is a sorcery, exactly
// as it would be without the grant. Nil-safe.
//
// CastSpell narrows once the claim is resolved and before the timing
// gate; the enumerator narrows per offer, so the two agree.
func (p *CastPermission) ForClaim(alt *AlternativeCost) *CastPermission {
	if p == nil || p.Zone != ZoneHand || p.ForeignHandRule() || p.HandSpendRule() {
		return p
	}
	if alt == nil || AltCostKeyword(alt.Key) != p.AltCostKey {
		return nil
	}
	return p
}

// HandSpendRule reports a stored permission over one card in its HOLDER's
// own hand that only changes how mana may be spent on it: "You may spend
// mana as though it were mana of any color the next time you cast that
// card" (Five-Finger Discount, S82 seam S8-09, #6479). It names no price
// and no claim, so it applies to every claim the card offers, at the
// card's own timing and price (CR 609.4b: it changes how a cost may be
// paid, not the cost). The cast is legal without it (CR 601.2); it opens
// nothing. It names the object, so it ends as the card leaves the hand
// (CR 400.7), which is the next time it is cast. Nil-safe.
func (p *CastPermission) HandSpendRule() bool {
	return p != nil && p.Zone == ZoneHand && p.Scope == ScopeCards && p.AltCostKey == "" && p.Cost == "" &&
		(p.ZoneOwner == uuid.Nil || p.ZoneOwner == p.Player) && (p.AnyColor || p.AnyType)
}

// ForeignHandRule reports a stored standing permission over ANOTHER
// player's hand: "you may play lands and cast spells from that player's
// hand this turn" (Sen Triplets, #5922). Unlike a hand grant that prices
// one claim (miracle, ForClaim), it is the whole reason a cast of a card
// in that hand exists, so it applies to every claim the card offers, at
// the card's own timing and price, and to a land play (CR 305.1) that
// spends the holder's land drop. Nil-safe.
func (p *CastPermission) ForeignHandRule() bool {
	return p != nil && p.Zone == ZoneHand && p.Scope == ScopeStanding &&
		p.ZoneOwner != uuid.Nil && p.ZoneOwner != p.Player
}

// OwnHandPriceRule reports a stored standing permission over its HOLDER's
// own hand that names a price: "until end of turn, you may cast spells
// from your hand without paying their mana costs" (Yusri, Fortune's
// Flame, #5501). Like a hand grant that prices one claim it is an
// alternative cost under its AltCostKey (ForClaim), but it covers every
// card in the hand, so a card drawn after the grant is covered too. A
// standing rule with no price over the holder's own hand opens nothing
// (the cast is legal without it). Nil-safe.
func (p *CastPermission) OwnHandPriceRule() bool {
	return p != nil && p.Zone == ZoneHand && p.Scope == ScopeStanding && p.Cost != "" &&
		p.AltCostKey != "" && (p.ZoneOwner == uuid.Nil || p.ZoneOwner == p.Player)
}

// PileOwnerFor resolves WHOSE graveyard or library this permission
// speaks about: the seat it names, or the holder's own when it names
// none. The one place the uuid.Nil default is spelled out, so a
// caller cannot get the "your own pile" reading wrong.
func (p *CastPermission) PileOwnerFor(holder uuid.UUID) uuid.UUID {
	if p == nil || p.ZoneOwner == uuid.Nil {
		return holder
	}
	return p.ZoneOwner
}

// permissionReachesPileLocked is the ownership half of a STANDING
// permission's scope: Underworld Breach gives escape to the cards in
// YOUR graveyard, Bolas's Citadel opens the top of YOUR library, and
// nothing in PermissionFilter can say so.
//
// It went unwritten until #1022 because every caller asked the
// question about a pile it had already scoped — CastSpell resolved
// "graveyard" to the caster's own, the enumerator walked the caster's
// own, and the view walked each seat asking about that seat. The
// moment any of the three learned to ask about ANOTHER seat's pile (a
// ScopeCards permission can legitimately name a card there —
// Wrexial's "cast target instant or sorcery card from that player's
// graveyard"), a standing permission with no ownership clause would
// have followed it in and handed a Breach controller every graveyard
// at the table.
//
// #1035 gave the LIBRARY the same rule for the same reason. It used to
// be true by a different accident — permissionPositionOKLocked read
// CR 401.5's "the top card of your library" off the HOLDER's own pile,
// which both scoped the permission and made a cross-seat one
// impossible. Now that the position check follows the CARD, two
// Coursers on one table would otherwise have each controller playing
// lands off the other's revealed library.
//
// ZoneOwner is the way OUT of the scoping, and the only way: a grant
// that names a seat (Xanathar's chosen opponent) reaches that seat's
// pile and no other. A ScopeCards permission is deliberately not
// checked at all — naming an INSTANCE is naming an object wherever it
// sits, which is the whole distinction between the two scopes.
//
// Exile needs none of it: it is a shared zone by construction, so
// "whose exile" is not a question a permission has to answer.
func (g *Game) permissionReachesPileLocked(holder uuid.UUID, perm *CastPermission, card Card, zone ZoneKind) bool {
	if perm.Scope != ScopeStanding {
		return true
	}
	// "Cards you don't own" (Tinybones, Bauble Burglar): the owner is the
	// card's, the holder is the permission's, and exile is shared, so
	// this is the one place both are known.
	if perm.Filter.NotOwnedByHolder && card.Owner == holder {
		return false
	}
	if perm.Filter.OwnedByHolder && card.Owner != holder {
		return false
	}
	if perm.Filter.ExiledByHolderAbility && (holder == uuid.Nil || card.ExiledByAbilityOf != holder) {
		return false
	}
	// #5922: a hand holds only its owner's cards (CR 400.3), and a standing rule over
	// one names whose (ForeignHandRule). Asked of the hand itself rather
	// than of the card's owner, since nothing else derives a hand rule.
	if zone == ZoneHand {
		owner := g.playerByIDLocked(perm.PileOwnerFor(holder))
		return owner != nil && owner.Hand != nil && owner.Hand.Contains(card.InstanceID)
	}
	// S11-09: a standing right over the outside container (Wish, The
	// Holodeck) is over the holder's OWN cards outside the game (CR
	// 400.11a puts each card there with its owner); another player's
	// sideboard is reached only by a stored permission naming a card in it
	// (Command the Chaff, cast_outside_foreign.go).
	if zone == ZoneOutside {
		return card.Owner == holder
	}
	if zone != ZoneGraveyard && zone != ZoneLibrary {
		return true
	}
	// A card in a graveyard is in its OWNER's graveyard (CR 404.3) and
	// a library holds its owner's cards, so the card's owner IS the
	// pile's owner and no zone scan is needed on a path the view walks
	// per card per seat. An ownerless card — a token that never had
	// one — reaches nobody's standing grant.
	if card.Owner == uuid.Nil {
		return false
	}
	if card.Owner == perm.PileOwnerFor(holder) {
		return true
	}
	// #6092: "cards in graveyards" (Coram, the Undertaker).
	if zone == ZoneGraveyard && perm.AllGraveyards {
		return true
	}
	// S8-09: "the top of any player's library" (Windriddle Palaces).
	if zone == ZoneLibrary && perm.AllLibraries {
		return true
	}
	// Shaman's Trance (#4177): "as though those cards were in your
	// graveyard". A permission over the holder's OWN graveyard (it names
	// no other seat's) opens every graveyard this turn.
	return zone == ZoneGraveyard && perm.ZoneOwner == uuid.Nil && g.graveyardPermissionsReachAllLocked(holder)
}

// permissionPositionOKLocked enforces the restrictions that are about
// WHERE in the zone the card sits rather than about the card: CR
// 401.5's "the top card of your library", and the visibility that
// makes it playable at all.
//
// BOTH halves are asked about the library the CARD IS IN, not the one
// the holder owns (#1035). Reading the holder's own pile was the same
// class of accident #1022 took out of the graveyard: it happened to
// scope every permission written so far, because every printed
// library clause before Xanathar says "your library" — and it meant a
// permission over another seat's library top could never match the
// card, so it opened nothing, silently, before any surface could ask.
// The position rule is about a POSITION IN A PILE, and the pile is the
// card owner's (CR 401.1).
//
// A player may only play the top card of a library if they can SEE it
// — a permission that opens the top card without the matching "you may
// look" or "revealed" clause opens nothing. Every printed card carries
// both halves, so this is a guard against a card file that declares
// one and forgets the other. LibraryTopVisibleToLocked is the one
// place that knows the spellings.
//
// Caller must hold g.mu.
func (g *Game) permissionPositionOKLocked(holder uuid.UUID, perm *CastPermission, card Card) bool {
	if perm.TopOfGraveyardOnly {
		// #6194: the top of the graveyard the card is in (CR 404.2).
		owner := g.playerByIDLocked(card.Owner)
		if owner == nil || owner.Graveyard == nil || len(owner.Graveyard.Cards) == 0 ||
			owner.Graveyard.Cards[len(owner.Graveyard.Cards)-1].InstanceID != card.InstanceID {
			return false
		}
	}
	if !perm.TopOfLibraryOnly {
		return true
	}
	owner := g.playerByIDLocked(card.Owner)
	if owner == nil || owner.Library == nil || len(owner.Library.Cards) == 0 {
		return false
	}
	if owner.Library.Cards[len(owner.Library.Cards)-1].InstanceID != card.InstanceID {
		return false
	}
	return g.LibraryTopVisibleToLocked(owner.ID, holder)
}

// CastPermissionGate pairs a standing permission with an ADR 0071
// designation and/or a card-specific Condition (#1314) — Fortune
// Teller's Talent's level-2 line: "as long as this Class is level 2 or
// greater" (ActiveWhen) AND "as long as you've cast a spell this turn"
// (Condition), together.
//
// CATALOG-ONLY, deliberately a SEPARATE type from CastPermission
// rather than two more fields on it: CastPermission is dual-purpose —
// a catalog declaration on one path and a value STORED on
// Player.CastPermissions, mirrored verbatim into GameSnapshot, on the
// other — and a func field on the shared type would make every
// snapshotted permission carry one, whether any instance actually set
// it or not. snapshot_drift_test.go's TestSnapshotMirrorsHaveNoFuncs
// enforces exactly this: GameSnapshot must be serialisable all the way
// down, and Condition is a closure. CastPermissionGate is reachable
// only from CardDef and CatalogGatedCastPermissions, neither of which
// the snapshot ever touches — the same posture ActivatedAbility.Condition
// and TriggeredAbility.AppliesTo already have, one struct over.
type CastPermissionGate struct {
	// Permission is the standing permission itself, exactly as an
	// entry in CatalogCastPermissions's slice would be.
	Permission CastPermission

	// ActiveWhen is the ADR 0071 designation gate, read by the same
	// activeOnly filter StaticAbilitiesForCard and CostModifiersForCard
	// already use.
	ActiveWhen Designation

	// Condition is a further "as long as …" clause that is not one of
	// ADR 0071's four designations. Nil means no further condition.
	// The mirror of ActivatedAbility.Condition (activated.go) one slot
	// over, and the same signature: *ForEffect reads only, under the
	// lock standingCastPermissionsLocked already holds. `source` is
	// the permanent contributing the permission — the "you" of "you've
	// cast a spell" is `controller`, not necessarily this card's
	// controller (a stolen Talent still asks about ITS new
	// controller).
	Condition func(g *Game, controller, source uuid.UUID) bool
}

// CatalogGatedCastPermissions returns the GATED standing permissions a
// battlefield permanent with this catalog key grants its controller —
// separate from CatalogCastPermissions so that hook's existing
// signature, and every test already stubbing it, is untouched. Nil,
// or a nil return, means every permission this card grants is
// ungated, which is every card but Fortune Teller's Talent today.
var CatalogGatedCastPermissions func(oracleID string) []CastPermissionGate

// standingCastPermissionsLocked derives every ScopeStanding
// permission the player currently holds, from the permanents they
// control, and from any permanent's permissions that name EACH player
// (CastPermission.EachPlayer, #5904). Nothing is stored, which IS the duration: a source that
// leaves stops granting on the next query, and two sources compose.
//
// CatalogAbilityKey rather than CatalogKey, for the reason
// EffectiveLandDropsLocked gives: "each nonland card in your
// graveyard has escape" is a static ability, and an Underworld Breach
// that has lost its abilities grants nothing.
//
// Two catalog hooks, walked in the same loop: the ordinary
// (ungated) permissions first, then the gated ones (#1314) — activeOnly
// applies the ADR 0071 gate and Condition runs right after, BEFORE
// either kind reaches the ZoneOwner/Source/Duration stamping
// stampStandingPermissionLocked shares between them. A level-1
// Fortune Teller's Talent never reaches that stamping for its level-2
// line, exactly as it never reaches the layer pass for an anthem it
// does not have yet.
//
// Caller must hold g.mu.
func (g *Game) standingCastPermissionsLocked(p *Player) []CastPermission {
	if p == nil || g.Battlefield == nil {
		return nil
	}
	if CatalogCastPermissions == nil && CatalogGatedCastPermissions == nil {
		return nil
	}
	var out []CastPermission
	// The sources are the battlefield, then the face-up planar cards
	// (CR 901.7: a face-up plane's abilities function from the command
	// zone, and its controller is the planar controller, CR 901.6; The
	// Matrix of Time, and Stormcage Containment Facility's "each creature
	// card in your graveyard has escape", which an opponent is not given).
	sources := make([]*Card, 0, len(g.Battlefield.Cards))
	for i := range g.Battlefield.Cards {
		sources = append(sources, &g.Battlefield.Cards[i])
	}
	if g.PlanarFaceUp != nil {
		for i := range g.PlanarFaceUp.Cards {
			sources = append(sources, &g.PlanarFaceUp.Cards[i])
		}
	}
	for _, c := range sources {
		// #5904: a permanent another player controls grants this one
		// only the permissions it gives EACH player (Share the Spoils).
		foreign := c.Controller != p.ID
		if foreign && p.Eliminated {
			continue
		}
		// The empty KEY is the skip, not an empty oracle ID — a token
		// has one of its own since #521 (ADR 0083 decision 3).
		key := catalogAbilityKeyOf(c)
		if key == "" {
			continue
		}
		if CatalogCastPermissions != nil {
			for _, perm := range CatalogCastPermissions(key) {
				if foreign && !perm.EachPlayer {
					continue
				}
				if stamped, ok := stampStandingPermissionLocked(perm, p, c); ok {
					g.fillDerivedPerTypeUsedLocked(&stamped, p.ID, c)
					g.fillDerivedLiveLocked(&stamped, p.ID)
					g.fillDerivedSourceLiveLocked(&stamped, c)
					out = append(out, stamped)
				}
			}
		}
		if CatalogGatedCastPermissions == nil {
			continue
		}
		gated := activeOnly(c, CatalogGatedCastPermissions(key), func(gp CastPermissionGate) Designation {
			return gp.ActiveWhen
		})
		for _, gp := range gated {
			if foreign && !gp.Permission.EachPlayer {
				continue
			}
			if gp.Condition != nil && !gp.Condition(g, p.ID, c.InstanceID) {
				continue
			}
			if stamped, ok := stampStandingPermissionLocked(gp.Permission, p, c); ok {
				g.fillDerivedPerTypeUsedLocked(&stamped, p.ID, c)
				g.fillDerivedLiveLocked(&stamped, p.ID)
				g.fillDerivedSourceLiveLocked(&stamped, c)
				out = append(out, stamped)
			}
		}
	}
	// S8-09: the top card of the holder's own library may say it of
	// itself (library_top_self.go).
	if perm, ok := g.libraryTopSelfPermissionLocked(p); ok {
		out = append(out, perm)
	}
	// #2528, CR 114.3: an emblem's abilities function in the command
	// zone, so the derived home has a second address — this seat's own
	// `Player.Emblems` — exactly as the activation-timing read has one
	// (activation_timing.go). Wrenn and Six's "instant and sorcery
	// cards in your graveyard have retrace". An emblem leaves only with
	// its owner (CR 800.4a), so its presence IS the duration and nothing
	// is stored here either. Ungated only: no emblem prints a designation
	// condition.
	if CatalogCastPermissions != nil && p.Emblems != nil {
		for i := range p.Emblems.Cards {
			c := &p.Emblems.Cards[i]
			key := catalogAbilityKeyOf(c)
			if key == "" {
				continue
			}
			for _, perm := range CatalogCastPermissions(key) {
				if stamped, ok := stampStandingPermissionLocked(perm, p, c); ok {
					g.fillDerivedPerTypeUsedLocked(&stamped, p.ID, c)
					g.fillDerivedLiveLocked(&stamped, p.ID)
					g.fillDerivedSourceLiveLocked(&stamped, c)
					out = append(out, stamped)
				}
			}
		}
	}
	return out
}

// stampStandingPermissionLocked turns a catalog-declared permission
// into the derived, player-scoped value standingCastPermissionsLocked
// hands out — the stamping both of its callers share, so a gated and
// an ungated permission from the same card can never disagree about
// what a "standing" permission means.
//
// Caller must hold g.mu.
func stampStandingPermissionLocked(perm CastPermission, p *Player, c *Card) (CastPermission, bool) {
	perm.Player = p.ID
	perm.Scope = ScopeStanding
	// #1035: a catalog entry is static and cannot name a SEAT, so a
	// derived permission is always about its holder's own pile. Zeroed
	// rather than trusted, because the view's per-holder stamp relies
	// on it: a foreign holder can only come from a stored permission,
	// which is what lets the per-card walk rule one out without
	// deriving every seat's standing set.
	perm.ZoneOwner = uuid.Nil
	perm.Source = c.InstanceID
	if perm.SourceName == "" {
		perm.SourceName = c.Name
	}
	// A permission unbounded in turns, because its duration is the
	// source's presence and this slice is rebuilt from the battlefield
	// on every query. CR 611.2b's "for as long as", spelled the way a
	// derived permission can afford to spell it: nothing stored, so
	// nothing to expire.
	perm.Duration = WhileInZoneDuration()
	// "A Zombie creature spell" (Gisa and Geralf), "Goblin spells"
	// (Conspicuous Snoop) and "Merfolk and Druid cards" (Deeproot
	// Historian) are words of the granting permanent's text (CR 612.2,
	// #4005). The permission is derived from the battlefield on every
	// query, so it reads the text as it is now, and the label the client
	// shows says the same word.
	if filter := perm.Filter.ThroughTextOf(c); filter != perm.Filter {
		perm.Label = relabelChangedWords(perm.Label, perm.Filter, filter)
		perm.Filter = filter
	}
	if perm.Filter.FromChosenType {
		// Realmwalker: "the chosen type". A permanent whose entry
		// choice has not been answered yet names no type and grants
		// nothing (CR 614.12).
		if c.NamedTribe == "" {
			return CastPermission{}, false
		}
		perm.Filter.CreatureType = c.NamedTribe
	}
	if perm.Filter.ExiledWithSource {
		// Valgavoth, Terror Eater (#2530): "cards exiled with this
		// permanent" is this OBJECT's cards, so the filter names it.
		perm.Filter.ExiledWith = PermissionCardRef{ID: c.InstanceID, Epoch: c.ObjectEpoch}
	}
	return perm, true
}

// relabelChangedWords respells a derived permission's label for the
// creature types a text change replaced in its filter, word for word:
// the label is the clause as printed ("cast a Zombie creature spell"),
// and a player reading it should see the word the text now says.
func relabelChangedWords(label string, was, now PermissionFilter) string {
	pairs := [][2]string{{was.CreatureType, now.CreatureType},
		{was.NoncreatureOrCreatureType, now.NoncreatureOrCreatureType}}
	for i := range was.CreatureTypesAny {
		pairs = append(pairs, [2]string{was.CreatureTypesAny[i], now.CreatureTypesAny[i]})
	}
	for _, p := range pairs {
		if p[0] != "" && p[0] != p[1] {
			label = replaceWholeWord(label, p[0], p[1])
		}
	}
	return label
}

// replaceWholeWord replaces each occurrence of `word` in `s` that is not
// part of a longer word, and mends the indefinite article in front of it
// ("a Zombie" → "an Elf").
func replaceWholeWord(s, word, with string) string {
	isLetter := func(b byte) bool {
		return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
	}
	var out strings.Builder
	prev := byte(' ')
	for {
		i := strings.Index(s, word)
		if i < 0 {
			out.WriteString(s)
			return out.String()
		}
		end := i + len(word)
		before := prev
		if i > 0 {
			before = s[i-1]
		}
		if !isLetter(before) && (end == len(s) || !isLetter(s[end])) {
			out.WriteString(mendArticle(s[:i], with))
			out.WriteString(with)
		} else {
			out.WriteString(s[:end])
		}
		prev = s[end-1]
		s = s[end:]
	}
}

// mendArticle rewrites a trailing "a " or "an " in `lead` for `next`.
func mendArticle(lead, next string) string {
	for _, art := range []string{"a ", "an ", "A ", "An "} {
		if !strings.HasSuffix(lead, art) {
			continue
		}
		head := lead[:len(lead)-len(art)]
		if head != "" && head[len(head)-1] != ' ' && head[len(head)-1] != '(' {
			continue
		}
		mended := withArticle(next)
		mended = mended[:len(mended)-len(next)]
		if art[0] == 'A' {
			mended = strings.ToUpper(mended[:1]) + mended[1:]
		}
		return head + mended
	}
	return lead
}

// sweepCastPermissionsLocked drops permissions whose CR 611.2
// duration has run out, and ScopeCards permissions whose every named
// object has moved on. `endOfTurn` is true only in the CR 514.2
// cleanup sweep and is handed straight to durationExpiredLocked,
// exactly as sweepScopedStaticsLocked hands it — one function decides
// what a duration means, for statics and permissions alike (#945).
//
// TWO MOMENTS, the same two a "until your next turn" static needs:
// the cleanup step (sweepTurnEndLocked) and the beginning of a turn
// (onTurnBeganLocked). The statics' third moment — the top of every
// layer recompute — buys a permission nothing, because the only kind
// that can go false between turns is ForAsLongAs and a permission
// never carries one (see CastPermission.Duration).
//
// This is HYGIENE, not correctness: CastPermissionActiveForEffect and
// NamesCard already refuse an expired or stale permission on every
// query, and standing permissions are never stored at all. Without it
// the slice would grow for the length of the game.
//
// Allocates a fresh slice rather than filtering in place with
// `s[:0]`: the backing array is shared with every undo snapshot Clone
// has taken, so an in-place compaction would rewrite history. That is
// the trap cloneCard exists to avoid on the card side, and the one
// sweepScopedStaticsLocked calls out on the static side.
//
// Caller must hold g.mu (write).
func (g *Game) sweepCastPermissionsLocked(endOfTurn bool) {
	type lapse struct {
		holder uuid.UUID
		perm   CastPermission
	}
	var lapsed []lapse
	for _, p := range g.Seats {
		if p == nil || len(p.CastPermissions) == 0 {
			continue
		}
		kept := make([]CastPermission, 0, len(p.CastPermissions))
		for _, perm := range p.CastPermissions {
			drop := g.durationExpiredLocked(perm.Duration, endOfTurn) ||
				(perm.Scope != ScopeStanding && !g.anyNamedObjectStillThereLocked(perm))
			if !drop {
				kept = append(kept, perm)
				continue
			}
			// ADR 0099 §4's backstop. A pass-closed grant normally ends
			// on its holder's next pass, but the sandbox can move the
			// turn without one (pass_turn). Dropping it silently would
			// strand a discovered card in exile and leave its discover
			// unfinished, so it lapses exactly as a pass would have.
			if perm.LapseOnPass != "" && perm.Scope == ScopeCards {
				lapsed = append(lapsed, lapse{holder: p.ID, perm: perm})
			}
		}
		if len(kept) == 0 {
			kept = nil
		}
		p.CastPermissions = kept
	}
	for _, l := range lapsed {
		g.lapseCastPermissionLocked(l.holder, l.perm)
	}
}

// anyNamedObjectStillThereLocked reports whether at least one card
// object a ScopeCards permission names is still in the permission's
// zone wearing the epoch it was granted at.
//
// It looks for the card WHERE IT IS rather than in the pile the holder
// owns (#1035): a permission names an object, and Wrexial's names one
// in somebody else's graveyard, so resolving the holder's own pile
// here swept a live grant away at the next cleanup step. CR 400.7 is
// still the whole test — findCardZoneLocked answers with the zone the
// card is in now, and a card that has moved on either fails the epoch
// check or is in the wrong kind of zone.
//
// Caller must hold g.mu.
func (g *Game) anyNamedObjectStillThereLocked(perm CastPermission) bool {
	for _, ref := range perm.Cards {
		zone := g.findCardZoneLocked(ref.ID)
		if zone == nil && perm.Zone == ZoneOutside {
			// #3955: a card outside the game is in no zone the index
			// reaches (CR 400.11c), so a permission over one finds it in
			// the containers.
			zone = g.outsideCardZoneLocked(ref.ID)
		}
		if zone == nil || zone.Kind != perm.Zone {
			continue
		}
		for i := range zone.Cards {
			if perm.NamesCard(zone.Cards[i]) {
				return true
			}
		}
	}
	return false
}

// permissionZoneLocked resolves a permission's zone kind to ONE
// seat's pile: that player's graveyard or library, or the shared
// exile, which has no owner to ask about.
//
// It answers "which pile of this player's", never "whose pile" — see
// permissionReachesPileLocked and PileOwnerFor for the second
// question, which a permission can now answer about another seat
// (#1035).
//
// Caller must hold g.mu.
func (g *Game) permissionZoneLocked(playerID uuid.UUID, kind ZoneKind) *Zone {
	switch kind {
	case ZoneExile:
		return g.Exile
	case ZoneGraveyard, ZoneLibrary:
		p := g.playerByIDLocked(playerID)
		if p == nil {
			return nil
		}
		if kind == ZoneLibrary {
			return p.Library
		}
		return p.Graveyard
	}
	return nil
}

// AnyCastPermissionsForEffect reports whether ANY permission could be
// in play right now — a stored one on any seat, or a standing one
// (gated or not, #1314) from a permanent on the battlefield.
//
// A fast negative for the view and the bot enumerator, and it is not a
// micro-optimisation: without it every frame walked every graveyard,
// every library and the whole of exile asking a question whose answer
// is "no" in the overwhelming majority of games, and the cost of that
// walk is what a bot's decision loop pays. The check is one pass over
// the seats plus, only if that finds nothing, one over the
// battlefield.
//
// Deliberately does NOT evaluate a gated permission's ActiveWhen or
// Condition — this is "could anything open one of the expensive
// zones", not "does one actually apply right now", and a card whose
// gate is not yet satisfied still has to make the enumerator walk the
// zone once to find that out. Answering "no" for an unsatisfied gate
// would be the wrong direction: it would make the fast path decide the
// question the walk exists to ask.
//
// Caller must hold g.mu (read or write).
func (g *Game) AnyCastPermissionsForEffect() bool {
	for _, p := range g.Seats {
		if p != nil && len(p.CastPermissions) > 0 {
			return true
		}
	}
	// ADR 0090: a prepared permanent grants a cast of its CR 722.3c
	// copy out of exile, derived rather than stored.
	if g.anyPreparedPermanentLocked() {
		return true
	}
	// #4307: and a graveyard card whose ability sticker lets it be cast.
	if g.anyStickerGraveyardCastLocked() {
		return true
	}
	// ADR 0066, 2026-11-05: and a face-up exiled card whose own text
	// lets its owner cast it from there.
	if g.anyOwnTextExileCastLocked() {
		return true
	}
	// S10-03: and a companion waiting outside the game with Old
	// Companion.
	if g.anyOldCompanionLocked() {
		return true
	}
	// S10-05: and an emblem's or a face-up plane's standing permission
	// (standingCastPermissionsLocked derives them from the command zone
	// too): Seek Bolas's Counsel's "You can cast nonland cards from your
	// sideboard".
	if CatalogCastPermissions != nil {
		found := false
		g.forEachCommandSourceLocked(func(src *Card) bool {
			if key := CatalogKey(*src); key != "" && len(CatalogCastPermissions(key)) > 0 {
				found = true
			}
			return !found
		})
		if found {
			return true
		}
	}
	if g.Battlefield == nil {
		return false
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		key := catalogAbilityKeyOf(c)
		if key == "" {
			continue
		}
		if CatalogCastPermissions != nil && len(CatalogCastPermissions(key)) > 0 {
			return true
		}
		if CatalogGatedCastPermissions != nil && len(CatalogGatedCastPermissions(key)) > 0 {
			return true
		}
	}
	return false
}

// CastPermissionOnCardForEffect is the view and client half: the
// permission (if any) that lets ANY player cast this card from the
// zone it is sitting in. Used to project the `exile_play` wire field,
// which is public information — the trigger that created it resolved
// in the open.
//
// Caller must hold g.mu (read or write).
func (g *Game) CastPermissionOnCardForEffect(card Card, zone ZoneKind) *CastPermission {
	// ADR 0090: the CR 722.3c copy's permission is derived, and it is
	// the only one that may name the copy (see CastPermissionForLocked).
	if card.PrepareCopy {
		return g.prepareCopyPermissionLocked(card, zone)
	}
	var fallback *CastPermission
	for _, p := range g.Seats {
		if p == nil {
			continue
		}
		for i := range p.CastPermissions {
			perm := &p.CastPermissions[i]
			// #1987: a STORED standing permission over a graveyard is
			// over ONE seat's pile (its ZoneOwner, or its holder's own),
			// and covering the card is not enough. Shaman's Trance
			// grants one per other seat; without the pile rule the
			// holder's grant over one opponent's graveyard would be
			// stamped as the public `exile_play` on every card in every
			// graveyard, the holder's own included.
			if !perm.CoversCard(g.lendPTLocked(perm, card), zone) || !g.permissionReachesPileLocked(p.ID, perm, card, zone) {
				continue
			}
			if g.CastPermissionActiveForEffect(perm, p.ID) {
				out := *perm
				return &out
			}
			// A permission whose window has not OPENED yet is still
			// worth showing: warp's "you may cast it from exile on a
			// later turn" (CR 702.185a) is stamped during the end step
			// of the turn the creature was warped in, and a client
			// that could not see it until the next turn would show a
			// blank card in exile with no explanation. The client
			// reads NotBeforeSeq and greys the button.
			if fallback == nil {
				out := *perm
				fallback = &out
			}
		}
	}
	if fallback == nil || zone == ZoneExile {
		// #2179: exile is the one SHARED pile, so a derived standing
		// permission can reach a card in it for a holder who does not
		// own it (Tinybones, Bauble Burglar). Every other pile is its
		// owner's, which is why only a stored permission could name a
		// foreign holder and the walk above was exact.
		if derived := g.standingExilePermissionOnLocked(card, zone); derived != nil {
			return derived
		}
	}
	if fallback == nil && zone == ZoneExile {
		// ADR 0066, 2026-11-05: the card's own text, for its owner.
		if own := g.ownTextExilePermissionLocked(card.Owner, card); own != nil {
			return own
		}
	}
	return fallback
}

// standingExilePermissionOnLocked is the derived half of
// CastPermissionOnCardForEffect: the first seat's standing permission
// that opens this EXILED card for that seat, or nil. The same three
// questions castPermissionLocked asks of a derived permission.
//
// Caller must hold g.mu.
func (g *Game) standingExilePermissionOnLocked(card Card, zone ZoneKind) *CastPermission {
	if zone != ZoneExile {
		return nil
	}
	for _, p := range g.Seats {
		if p == nil {
			continue
		}
		for _, perm := range g.standingCastPermissionsLocked(p) {
			if perm.CoversCard(g.lendPTLocked(&perm, card), zone) && g.permissionReachesPileLocked(p.ID, &perm, card, zone) &&
				g.permissionPositionOKLocked(p.ID, &perm, card) {
				out := perm
				return &out
			}
		}
	}
	return nil
}

// cardHasCreatureType reports whether a card in a non-battlefield
// zone has the given creature type. Realmwalker's "creature spells of
// the chosen type" is checked against a card in a LIBRARY, where the
// layer engine has nothing to say, so this reads the subtypes through
// the same CreatureTypesOf vocabulary the battlefield uses — a
// changeling in the library is every type, which is correct.
func cardHasCreatureType(c Card, want string) bool {
	for _, t := range CreatureTypesOf(&c) {
		if t == want {
			return true
		}
	}
	return false
}

// cardHasAnyCreatureType is cardHasCreatureType for a union of types.
func cardHasAnyCreatureType(c Card, want [2]string) bool {
	for _, t := range want {
		if t != "" && cardHasCreatureType(c, t) {
			return true
		}
	}
	return false
}

// escapeExileSpec builds the "exile N other cards from your
// graveyard" component of a GRANTED escape cost (CR 702.138a).
//
// The game package's own copy of what effects.CardsInYourGraveyard
// builds for a printed escape cost, and it has to be: the catalog
// imports game, so a cost synthesised inside the engine cannot reach
// the catalog's constructors. What the two must agree about is small
// — owner, zone, count.
//
// "Other" needs no clause here: CR 601.2a has already moved the spell
// to the stack, and validateAlternativeCostPaymentLocked refuses the
// cast ID outright.
func foodSacrificeSpec() *TargetSpec {
	food := FoodQuery()
	return &TargetSpec{
		Mode:  "permanent",
		Label: "a Food",
		Zones: []ZoneKind{ZoneBattlefield},
		CardOK: func(g *Game, payer uuid.UUID, c Card, _ ZoneKind) bool {
			return food.matchesForLocked(g, payer, &c)
		},
		Min: 1, Max: 1,
	}
}

func escapeExileSpec(n int) *TargetSpec {
	label := "Exile " + countWord(n) + " other cards from your graveyard"
	return &TargetSpec{
		Mode:  "card_in_graveyard",
		Label: label,
		Zones: []ZoneKind{ZoneGraveyard},
		CardOK: func(_ *Game, caster uuid.UUID, c Card, _ ZoneKind) bool {
			return c.Owner == caster
		},
		Min: n, Max: n,
	}
}

// RetraceDiscardSpec builds the "discard a land card" component of a
// retrace cost (CR 702.81a, #2528): one land card from the caster's own
// hand. Shared by the catalog's Retrace constructor and by a granted
// retrace's synthesised offer (CastPermission.DiscardLandCard), so a
// printed and a granted retrace pay the same price by construction.
//
// A cost, not a target (CR 601.2h): matched directly against the card, so
// no hexproof gate narrows it. Ownership is "your hand" via the caster's
// own zone, and the Owner check is belt and braces for the picker's
// SpecCandidatesForEffect, which walks every seat.
func RetraceDiscardSpec() *TargetSpec {
	return &TargetSpec{
		Label: "Discard a land card",
		Zones: []ZoneKind{ZoneHand},
		CardOK: func(_ *Game, caster uuid.UUID, c Card, _ ZoneKind) bool {
			return c.Owner == caster && c.IsLand()
		},
		Min: 1, Max: 1,
	}
}

// sacrificeALandSpec builds the "sacrifice a land" component of a granted
// offer (CastPermission.SacrificeLandInAddition): one land the caster
// controls, matched by its effective types. A cost, not a target
// (CR 601.2h).
func sacrificeALandSpec() *TargetSpec {
	return &TargetSpec{
		Mode:  "permanent",
		Label: "a land",
		Zones: []ZoneKind{ZoneBattlefield},
		CardOK: func(_ *Game, _ uuid.UUID, c Card, _ ZoneKind) bool {
			return c.IsLand()
		},
		Min: 1, Max: 1,
	}
}

// sacrificeANonlandPermanentSpec builds the "sacrifice a nonland permanent"
// component of a granted offer (CastPermission.SacrificeNonlandPermanentInAddition):
// one nonland permanent the caster controls. A cost, not a target (CR 601.2h);
// the spell is already on the stack (CR 601.2a), so it is never its own payment.
func sacrificeANonlandPermanentSpec() *TargetSpec {
	return &TargetSpec{
		Mode:  "permanent",
		Label: "a nonland permanent",
		Zones: []ZoneKind{ZoneBattlefield},
		CardOK: func(_ *Game, _ uuid.UUID, c Card, _ ZoneKind) bool {
			return !c.IsLand()
		},
		Min: 1, Max: 1,
	}
}

// sacrificeACreatureSpec builds the "sacrifice a creature" component of a
// granted offer (CastPermission.SacrificeCreatureInAddition): one creature
// the caster controls. A cost, not a target (CR 601.2h).
func sacrificeACreatureSpec() *TargetSpec {
	return &TargetSpec{
		Mode:  "permanent",
		Label: "a creature",
		Zones: []ZoneKind{ZoneBattlefield},
		CardOK: func(_ *Game, _ uuid.UUID, c Card, _ ZoneKind) bool {
			return c.IsCreature()
		},
		Min: 1, Max: 1,
	}
}

// discardAnyCardSpec builds the "discarding a card" component of a
// granted offer (CastPermission.DiscardCard, ADR 0135 §2): any one card
// from the caster's own hand. A cost, not a target (CR 601.2h); the
// Owner check is RetraceDiscardSpec's belt and braces for the picker's
// SpecCandidatesForEffect, which walks every seat.
func discardAnyCardSpec() *TargetSpec {
	return &TargetSpec{
		Label: "Discard a card",
		Zones: []ZoneKind{ZoneHand},
		CardOK: func(_ *Game, caster uuid.UUID, c Card, _ ZoneKind) bool {
			return c.Owner == caster
		},
		Min: 1, Max: 1,
	}
}

// countWord spells a small count the way an oracle line does —
// "three other cards", not "3 other cards".
func countWord(n int) string {
	words := []string{"zero", "one", "two", "three", "four", "five",
		"six", "seven", "eight", "nine", "ten"}
	if n >= 0 && n < len(words) {
		return words[n]
	}
	return strconv.Itoa(n)
}

// asAnyColorCost rewrites a cost so every colored requirement is
// payable by any MANA — "you may spend mana as though it were mana
// of any color" (Breeches). It WIDENS the slot (ColorRequirement.AnyMana)
// rather than folding it into the generic demand, because the grant
// changes how mana may pay (CR 609.4b), not the cost (#1928): a
// creature tapped for convoke is not mana (CR 702.51a) and still needs
// the symbol's colour, and delve still pays generic only (CR 702.66a).
// The price shown stays the printed one.
//
// Colorless {C} requirements are left alone. "Mana of any color"
// does not include colorless (CR 106.1b), so a {C} slot still needs
// real colorless mana.
//
// A Phyrexian slot is widened the same way and keeps its "or 2 life"
// half (CR 107.4f, #1589).
//
// The widened slots go AFTER every slot kept as printed. The pool
// solver pays requirements greedily in order, and a slot that admits
// anything must not take the only colorless mana a {C} behind it
// needed.
func asAnyColorCost(cost ParsedCost) ParsedCost {
	return widenSlots(cost, requiresColorless)
}

// asAnyTypeCost is asAnyColorCost without the {C} exception — "mana
// of any TYPE can be spent" (Hostage Taker). Every requirement,
// colorless included, is widened to any mana. A hybrid or
// two-for-one hybrid slot is one slot, paid by one mana of any type.
//
// A snow {S} is kept in both folds (#5986): snow is neither a colour
// nor a type of mana (CR 107.4h), so spending mana as though it were
// any type does not make it snow mana.
func asAnyTypeCost(cost ParsedCost) ParsedCost {
	return widenSlots(cost, func(r ColorRequirement) bool { return r.SourceOnly() })
}

// widenSlots marks every requirement `keep` does not name AnyMana and
// orders those after the ones it keeps.
func widenSlots(cost ParsedCost, keep func(ColorRequirement) bool) ParsedCost {
	out := cost
	out.Required = make([]ColorRequirement, 0, len(cost.Required))
	var widened []ColorRequirement
	for _, req := range cost.Required {
		if keep(req) {
			out.Required = append(out.Required, req)
			continue
		}
		req.AnyMana = true
		widened = append(widened, req)
	}
	out.Required = append(out.Required, widened...)
	return out
}

// spendAsThoughAny applies a permission's "spend mana as though"
// clause to the cost a cast owes: the any-type fold when the grant
// says any TYPE, the any-color fold when it says any colour, and
// nothing otherwise (nil grant included). The one reading, so the
// payment, the auto-tapper, the preview and the view cannot disagree
// about which clause a grant carries.
func spendAsThoughAny(grant *CastPermission, cost ParsedCost) ParsedCost {
	switch {
	case grant == nil:
		return cost
	case grant.AnyType:
		return asAnyTypeCost(cost)
	case grant.AnyColor:
		return asAnyColorCost(cost)
	case grant.AnyColorFrom != "":
		return widenFromColors(cost, []string{grant.AnyColorFrom})
	case grant.AnyColorFromSnow:
		return widenSnowAny(cost)
	}
	return cost
}

// requiresColorless reports whether a requirement can only be paid
// with colorless mana — i.e. every option it admits is {C}.
func requiresColorless(req ColorRequirement) bool {
	if len(req.Options) == 0 {
		return false
	}
	for _, c := range req.Options {
		if c != "C" {
			return false
		}
	}
	return true
}

// grantReductionLocked is CostQuery.GrantReduction for one announcement:
// the CostLess of the permission the cast claims, or 0 for a cast that
// uses none (a hand cast, an unclaimed zone, a permission that prints no
// reduction). It asks CastPermissionForClaimLocked with the same claim
// the price and the announce path ask it with, so all three judge the
// cast under the same permission. Caller must hold g.mu.
func (g *Game) grantReductionLocked(playerID uuid.UUID, card Card, from ZoneKind, params CastSpellParams) int {
	// #6231: a copy of a card in a hand exists only because an offer made
	// it there (CR 707.12, CardCopyOffer.InHand), and is cast through that
	// offer's permission, so its reduction is read; a real hand card's
	// ordinary cast claims no permission.
	if (from == ZoneHand && !card.CardCopy) || from == ZoneCommand {
		return 0
	}
	// #4509: `card` is the face being cast; a permission that does not
	// admit it takes nothing off (ForSpell).
	// #4696: the permission that opens that face, as CastSpell finds it.
	grant := g.permissionForSpellLocked(g.CastPermissionForFaceLocked(playerID, card, from, params.AlternativeCost, params.Face), card)
	if grant == nil {
		return 0
	}
	// The affinity is counted as the spell is cast (CR 702.41a).
	reduction := grant.CostLess + g.affinityCountLocked(playerID, grant.AffinityFor)
	if grant.Undaunted {
		reduction += g.undauntedCountLocked(playerID)
	}
	if reduction <= 0 {
		return 0
	}
	return reduction
}

// grantIncreaseLocked is CostQuery.GrantIncrease for one announcement: the
// CostMore of the permission the cast claims, or 0 for a cast that uses
// none. grantReductionLocked's twin, asking the same claim. Caller must
// hold g.mu.
func (g *Game) grantIncreaseLocked(playerID uuid.UUID, card Card, from ZoneKind, params CastSpellParams) int {
	if from == ZoneHand || from == ZoneCommand {
		return 0
	}
	grant := g.permissionForSpellLocked(g.CastPermissionForFaceLocked(playerID, card, from, params.AlternativeCost, params.Face), card)
	if grant == nil {
		return 0
	}
	// #6157: and the surcharge that reads this announcement's targets.
	return max(grant.CostMore, 0) + g.TargetSurchargeFor(grant, playerID, params.Targets)
}

// CreatureCountersLabel is the clause of a "removing N counters from among
// creatures you control" cast cost (#5390, #5406).
const CreatureCountersLabel = "creatures you control"

// CreatureCounterRemovalCost is "remove N counters from among creatures
// you control" as a cast cost (#5406): any kinds, split among the
// caster's creatures (Among). The engine enforces "you control"; the
// clause matches creatures. Built afresh on every offer, never stored.
func CreatureCounterRemovalCost(n int) *CounterRemovalCost {
	return &CounterRemovalCost{
		N: n,
		From: &TargetSpec{
			Mode:  "permanent",
			Label: CreatureCountersLabel,
			Zones: []ZoneKind{ZoneBattlefield},
			CardOK: func(_ *Game, _ uuid.UUID, c Card, _ ZoneKind) bool {
				return c.IsCreature()
			},
			Min: 1, Max: 1,
		},
		Among: true,
	}
}

// cardHasAnyTypeOf reports whether c has at least one of the card types
// in the space-joined lowercase list (PermissionFilter.CardTypesAny).
func cardHasAnyTypeOf(c Card, types string) bool {
	for _, t := range strings.Fields(types) {
		if c.HasCardType(t) {
			return true
		}
	}
	return false
}

// cardHasCyclingAbility reports whether any activated row the card offers is a
// cycling one (CR 702.29a, typecycling CR 702.29e).
func cardHasCyclingAbility(c Card) bool {
	for _, ab := range ActivatedAbilitiesForCard(c) {
		if ab.Cycling {
			return true
		}
	}
	return false
}

// auraEnchantsCreature is "an Aura spell with enchant creature": an Aura whose
// catalog enchant clause is the plain creature clause (PermissionFilter.
// EnchantsCreatureOnly).
func (c Card) auraEnchantsCreature() bool {
	if !c.HasSubtype("Aura") || CatalogTargetSpec == nil {
		return false
	}
	key := catalogAbilityKeyOf(&c)
	if key == "" {
		return false
	}
	spec := CatalogTargetSpec(key)
	return spec != nil && spec.Mode == "creature" && spec.Label == "enchant creature"
}

// ExtraModesOrZero is p.ExtraModes, nil-safe: the cast path's grant is
// nil for a card cast with no permission.
func (p *CastPermission) ExtraModesOrZero() int {
	if p == nil {
		return 0
	}
	return p.ExtraModes
}

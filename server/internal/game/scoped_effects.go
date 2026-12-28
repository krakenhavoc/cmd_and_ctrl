package game

import (
	"fmt"
	"sort"
	"strings"

	"github.com/google/uuid"
)

// scoped_effects.go is ADR 0041 phase 3's data record for a continuous
// effect created by a resolving spell or ability (CR 611.2) — see the
// 2026-09-24 amendment to ADR 0041, Decision P1, and #1497.
//
// WHY DATA. The registry this replaced, `ScopedStatic`, held a
// `StaticAbility`, which is two closures, so a game holding one was not
// a restore point (`ContinuationCensus.ScopedStatics`). An earthbent
// land or an Agent of Treachery's theft kept one alive for the rest
// of the game, and a Giant Growth or a crewed Vehicle until cleanup. A
// `ScopedEffect` says the same thing as DATA: the objects it affects, a
// list of operations from a closed vocabulary, one timestamp and an
// ADR 0063 `Duration`. The snapshot carries it verbatim, and the
// running binary interprets it.
//
// The measurement behind the vocabulary is in the ADR: every scoped
// static in the tree — 115 card files and every engine site — is one
// of twelve operations over a pinned object set. Nothing needs a
// bespoke closure, so there is no per-card registry here; the
// `ModKind` string is the key, and the engine owns its namespace.
//
// Tier 3a (ADR 0041 P5) moved the last writer and deleted the closure
// registry, so this is the only place a duration-scoped continuous
// effect lives. It is swept by `durationExpiredLocked`, like every
// other duration in the game.

// ModKind names one operation a ScopedEffect performs. It is a STRING
// on disk, never an int, so renumbering constants can never change
// what an old restore point means — and it is an on-disk identity like
// a token slug or a grant key: never renamed, never reused. A mod
// whose meaning has to change gets a new kind.
//
// A restore point naming a kind this binary does not know is refused
// with ErrUnknownEffectKey rather than guessed at (ADR 0041 P4), which
// is what lets the vocabulary grow within a schema version.
type ModKind string

// The kinds. The layer each belongs to is fixed by modKinds below, so
// a record cannot put an operation in the wrong layer.
//
// `grantAbilities` (ADR 0093's ScopedGrant) is the last block below:
// ADR 0093 PR 4, #1584.
const (
	ModSetController    ModKind = "setController"    // layer 2
	ModAddTypes         ModKind = "addTypes"         // layer 4
	ModRemoveTypes      ModKind = "removeTypes"      // layer 4
	ModAddSubtypes      ModKind = "addSubtypes"      // layer 4
	ModAllCreatureTypes ModKind = "allCreatureTypes" // layer 4
	ModSetColors        ModKind = "setColors"        // layer 5
	// ModAddColors is "is <colour> in addition to its other colours"
	// (Liliana, Death's Majesty's reanimated "black Zombie"). Layer 5;
	// it unions the colours rather than replacing them, so a later
	// setColors still wins by timestamp and an earlier one is kept.
	ModAddColors        ModKind = "addColors"        // layer 5
	ModAddKeywords      ModKind = "addKeywords"      // layer 6
	ModRemoveKeywords   ModKind = "removeKeywords"   // layer 6
	ModLoseAllAbilities ModKind = "loseAllAbilities" // layer 6
	// ModLoseOwnAbility is "loses '<one of its own printed abilities>'"
	// (#1859, own_ability_removal.go): one replacement, triggered or
	// activated row of the object's definition, named by Slot and Row.
	// Layer 6, in the record's timestamp slot; a later grant of the
	// same text is a different row and survives.
	ModLoseOwnAbility ModKind = "loseOwnAbility" // layer 6
	// S8-32: "loses all abilities except mana abilities" as a one-shot
	// effect (Town-Razer Tyrant): ModLoseAllAbilities narrowed as Blood
	// Sun's static is (lose_abilities_except_mana.go).
	ModLoseAllAbilitiesExceptMana ModKind = "loseAllAbilitiesExceptMana" // layer 6
	ModAddRestrictions            ModKind = "addRestrictions"            // layer 6
	ModSetBasePower               ModKind = "setBasePower"               // layer 7b
	ModSetBaseToughness           ModKind = "setBaseToughness"           // layer 7b
	ModModifyPT                   ModKind = "modifyPT"                   // layer 7c
	// ModSwitchPT is "switch <affected>'s power and toughness" (CR
	// 613.4d, #3996): layer 7d, after every set, modify and counter.
	// Reads nothing. See SwitchPowerAndToughness for how the counters
	// read after the pass are switched too.
	ModSwitchPT ModKind = "switchPT" // layer 7d (SubLayer7E_Switch)
	// ModAddAttackRequirement is a CR 508.1d attack requirement
	// (#1571): "attacks … if able", or — with Player set — "attacks a
	// player other than Player if able". Layer 6 for the reason
	// ModAddRestrictions is: not a characteristic, written where the
	// text sits, only ever appended to (attack_requirements.go).
	ModAddAttackRequirement ModKind = "addAttackRequirement" // layer 6
	// ModAttackPlayerIfAble is "attacks <that player> this turn if able"
	// (#3172, encore's token copies: "For each opponent, create a token
	// copy that attacks that opponent this turn if able"). Player is the
	// player it must attack. AfterTurn, when above zero, holds it back
	// until a later turn, as ModAttackPermanentIfAble's does (#5630,
	// Taunt's "during target player's next turn"). Layer 6 and appended, like the plain
	// requirement; its own kind, because an older binary that read it as
	// the plain requirement would let the token attack anyone.
	ModAttackPlayerIfAble ModKind = "attackPlayerIfAble" // layer 6
	// ModAttackPermanentIfAble is "attacks <that permanent> if able"
	// (#2567): Gideon Jura's "creatures that player controls attack
	// Gideon Jura if able", Gideon, Battle-Forged's "attacks Gideon
	// during its controller's next turn if able". Objects[0] is the
	// permanent, as the OBJECT it was when the effect began (CR 400.7),
	// and AfterTurn the Turn.Seq the effect began in: the requirement
	// binds only in a later turn, which is the "during <a player's>
	// NEXT turn" half. Layer 6 and appended, like the plain requirement;
	// its own kind, because an older binary that read it as the plain
	// requirement would let the creature attack anything.
	ModAttackPermanentIfAble ModKind = "attackPermanentIfAble" // layer 6
	// ModGoad is goad as a continuous effect from a resolved ability
	// (#2733): "as long as this enchantment remains on the battlefield,
	// that creature is also goaded" (Hot Pursuit). Player is the
	// goading player. It writes goad's two CR 701.15b requirements with
	// GoadedBy set, as GoadAttached's static does, so the creature
	// attacks as a goaded one must and reads as goaded (Card.Goaded).
	// Its own kind rather than ModAddAttackRequirement with a flag, so
	// an older binary refuses a file that names it.
	ModGoad ModKind = "goad" // layer 6
	// ModAddBlockRequirement is a CR 509.1c block requirement (#1597):
	// Text names which one (BlockRequirementKind — "blocks", "lure",
	// "mustBeBlocked", "exactlyOne", "blocksAttacker"). Layer 6 for
	// ModAddAttackRequirement's reason (block_requirements.go).
	// Irresistible Prey's "target creature must be blocked this turn if
	// able", Taunting Challenge's "all creatures able to block target
	// creature this turn do so", and — with Objects naming the attacker
	// (#1684) — Provoke's "block it if able".
	ModAddBlockRequirement ModKind = "addBlockRequirement" // layer 6
	// ModAddBlockCapacity is "can block an additional creature this
	// turn" from a resolving spell or ability (#1715): Coastline
	// Chimera's and Mounted Archers' activations, Act of Heroism,
	// Yare's "up to two additional creatures". Reads Amount, the number
	// of ADDITIONAL attackers (at least 1), added to
	// Characteristic.AdditionalBlocks exactly as CanBlockAdditional's
	// static adds it, so several add up. Layer 6 for the reason the
	// static is: "can block" is an ability the effect grants.
	ModAddBlockCapacity ModKind = "addBlockCapacity" // layer 6
	// ModBlockAnyNumber is "can block any number of creatures this
	// turn" (#1715): Give No Ground, Valor Made Real, Blaze of Glory.
	// Reads nothing; sets Characteristic.BlocksAnyNumber, which beats
	// any count. Layer 6, like ModAddBlockCapacity.
	ModBlockAnyNumber ModKind = "blockAnyNumber" // layer 6
)

// ModGrantAbilities gives each affected object the named catalog
// ability BUNDLES (effects.AbilityGrant) for the record's duration —
// ADR 0093 Decision 7's ScopedGrant, as a mod (#1584; ADR 0041 phase 3
// owner decision 1). "Until end of turn, target creature gains 'When
// this creature dies, return it to the battlefield tapped …'" (Feign
// Death), "gains '{T}: Return target nonland permanent …'" (Retraction
// Helix), Urza's Saga's chapters with no duration at all.
//
// Layer 6, in the record's timestamp slot: the adapter builds the very
// StaticAbility.GrantAbilities declaration a granting permanent's
// static makes, so the recipient's Characteristic.GrantedAbilities,
// the `grant:` refs, the auto-tapper's tiering, CR 613.6's "a later
// removal takes it, an earlier one does not", and CR 707.2's "a copy
// does not copy it" are all the SAME code a static grant runs. The
// grantor recorded on the recipient is the record's source.
//
// Reads Grants. Each entry is a bundle key (either spelling of
// GrantKey); a restore point naming a bundle this binary's catalog does
// not register is refused (ErrUnknownEffectKey), exactly as an unknown
// kind is — the bundle is as much a part of the effect's meaning as the
// kind is.
const ModGrantAbilities ModKind = "grantAbilities" // layer 6

// ModCantAttackUnlessDefenderControls is "<affected> can't attack unless
// defending player controls <a permanent>" given by a resolved effect
// (#1879, ADR 0107 §2): Veiled Serpent's trigger makes it "a 4/4 Serpent
// creature with 'This creature can't attack unless defending player
// controls an Island.'" Reads Queries, any of them, at least one.
//
// Layer 6, in the record's timestamp slot: the quoted text is an ability
// the permanent gains (CR 613.1f). It appends the same
// AttackTargetRestriction the printed static writes
// (effects.CantAttackUnlessDefendingPlayerControls), attributed to the
// record's source, so every reader — both declaration verbs, the CR
// 508.1d search, the enumerator, the chip — is the printed card's. When
// the source is the affected permanent itself, the restriction is that
// permanent's own ability, so a later "loses all abilities" takes it
// (dropSelfAttackTargetRestrictions) and an earlier one does not.
const ModCantAttackUnlessDefenderControls ModKind = "cantAttackUnlessDefenderControls" // layer 6

// ModCantAttackPlayer is "<affected> can't attack you or planeswalkers
// you control" given by a resolved effect (#3400, CR 508.1c): Promise of
// Loyalty's creatures can't attack its caster for as long as they keep a
// vow counter. Reads Player, the protected player, which the card fixes
// when the spell resolves (CR 611.2c) and must name a seat.
//
// Layer 6, in the record's timestamp slot, like ModCantAttackUnlessDefenderControls:
// it appends an AttackTargetRestriction{NotPlayer} attributed to the
// record's source, read by canAttackTargetWithLocked with every other
// restriction, so both declaration verbs, the CR 508.1d search, the
// enumerator and the chip follow. The restriction is on the creature, so
// it is lost with the creature (a new object, CR 400.7) and, when the
// source is the creature itself, with "loses all abilities" — unless the
// Amount marks it as a resolved ability's effect (CantAttackPlayerByEffectMod,
// #5897), which no ability removal takes.
const ModCantAttackPlayer ModKind = "cantAttackPlayer" // layer 6

// ModCantAttackOwner is "<affected> gains 'This creature can't attack
// its owner'" from a resolved effect (Elrond of the White Council, ADR
// 0180 decision 6): ADR 0106 §2's AttackTargetRestriction{NotOwner},
// with the owner read live when an attack is declared. Reads Amount:
// the cantAttackPlayerByEffect bit (CantAttackOwnerByEffectMod) makes it a
// resolved effect rather than an ability the creature gains.
//
// Layer 6, in the record's timestamp slot. The restriction is
// attributed to the affected creature itself, because what it gains is
// an ability of its own: a later "loses all abilities" takes it (CR
// 613.1f, dropSelfAttackTargetRestrictions) and an earlier one does not.
const ModCantAttackOwner ModKind = "cantAttackOwner" // layer 6

// ModWaiveDefender is "<affected> can attack this turn as though it
// didn't have defender" from a resolved effect (Hightide Hermit, #1936,
// CR 702.3b, CR 609.4): it appends an unconditional DefenderWaiver
// attributed to the record's source. Reads nothing.
//
// Layer 6, in the record's timestamp slot. Unlike RemoveKeywordsMod it
// leaves the keyword where it is, so the creature still counts as a
// creature with defender; it only stops defender refusing its attacks
// (defender_waivers.go). It is an effect, not an ability the creature
// gains, so a "loses all abilities" does not take it.
const ModWaiveDefender ModKind = "waiveDefender" // layer 6

// ModDamageByToughness is "<affected> assigns combat damage equal to its
// toughness rather than its power" from a resolved effect (Walking Bulwark,
// #5368, CR 510.1c): it sets Characteristic.DamageByToughnessAlways, the
// unconditional form (whether or not the toughness is the greater). It
// changes only how damage is assigned, not the creature's power. Reads
// nothing. Layer 6, in the record's timestamp slot. An on-disk identity:
// never renamed, never reused.
const ModDamageByToughness ModKind = "damageByToughness" // layer 6

// ModSetBasicLandTypes is CR 305.7 from a resolved effect (ADR 0109 §1,
// #1881): "target land becomes an Island until end of turn" (Tidal
// Warrior), "becomes the basic land type of your choice" (Reef Shaman),
// "all lands become Swamps" (Nightcreep). Reads Subtypes, one or more
// basic land types.
//
// Layer 4 (CR 613.1d) and a removal (CR 613.1f, ADR 0046), exactly as
// the static form effects.SetsBasicLandType is: the affected land's land
// types are replaced and every other subtype stays (CR 205.1a,
// Characteristic.SetLandSubtypes), it loses the abilities its rules text
// gives it, and an ability another effect granted it survives, because
// every grant lands in layer 6 (CR 305.7's "this doesn't remove any
// abilities that were granted to the land by other effects"). Its card
// types and supertypes are untouched. The new type's mana ability is
// the intrinsic one, derived from the effective subtypes
// (intrinsicLandManaAbilities, CR 305.6), so nothing writes it.
//
// "In addition to its other types" is not this kind. It takes nothing
// away (CR 205.1b), and is ModAddSubtypes.
const ModSetBasicLandTypes ModKind = "setBasicLandTypes" // layer 4

// ModLoseLandTypes is "loses all land types" from a resolved effect
// (ADR 0109 §2, #1604): Ultima, Origin of Oblivion's "For as long as
// that land has a blight counter on it, it loses all land types and
// abilities and has '{T}: Add {C}.'" Reads nothing.
//
// Layer 4 (CR 613.1d): every subtype that is one of CR 205.3i's land
// types goes, and every other subtype stays (a Dryad Arbor keeps its
// Dryad, CR 205.1a). It is NOT a CR 613.1f removal: losing land types
// is not CR 305.7, which is about SETTING a basic land type, so the
// land keeps its abilities unless the same effect also says it loses
// them, and that half is ModLoseAllAbilities in layer 6. What it does
// take is the intrinsic mana ability each basic land type gives (CR
// 305.6), because that is derived from the effective subtypes
// (intrinsicLandManaAbilities). Card types and supertypes are untouched:
// a basic land stays basic.
//
// The static form, for Lithoform Blight and Alpine Moon, is
// effects.LosesAllLandTypes; both call Characteristic.LoseLandTypes.
const ModLoseLandTypes ModKind = "loseLandTypes" // layer 4

// The replacement kinds (ADR 0041 P8, tier 3b, #1497). These are not
// layer operations: each one is a CR 614 replacement effect a
// resolving spell or ability created (CR 611.2), read by the
// replacement gather rather than by the layer pass. See
// scoped_replacements.go for what each one does and the registration
// function that writes it.
const (
	// ModPreventCombatDamage is "prevent all combat damage that would
	// be dealt this turn" (Fog, CR 615.1) — or, with Player set, "…
	// that would be dealt to <Player>" (Druid's Deliverance). Reads
	// Player. Scope ScopeGame.
	ModPreventCombatDamage ModKind = "preventCombatDamage"
	// ModPreventDamage is "prevent the next N damage that would be
	// dealt to <target> this turn" (Mending Hands, CR 615.7). Reads
	// Amount, the charge LEFT (at least 1), and CombatOnly. A pinned
	// object, or ScopeGame plus Player for a player.
	ModPreventDamage ModKind = "preventDamage"
	// ModExileInsteadOfLeaving is "if it would leave the battlefield,
	// exile it instead of putting it anywhere else" (Whip of Erebos,
	// unearth). Reads nothing. A pinned object.
	ModExileInsteadOfLeaving ModKind = "exileInsteadOfLeaving"
	// ModExileInsteadOfGraveyard is "if a permanent you control would
	// be put into a graveyard from the battlefield this turn, exile it
	// instead" plus a delayed trigger per redirected card (Cosmic
	// Intervention). Reads Then, a registered delayed-trigger body key.
	// Scope ScopeYourPermanents.
	ModExileInsteadOfGraveyard ModKind = "exileInsteadOfGraveyard"
	// ModGainNoLife is "if <Player> would gain life this turn, that
	// player gains no life instead" (Flames of the Blood Hand, ADR 0107
	// §5): a CR 614 replacement on the life window, NOT CR 119.7's
	// "can't gain life" (ModCantGainLife). The difference is CR 616:
	// another "if you would gain life" replacement may be ordered
	// before this one, where "can't" stops the gain before any
	// replacement sees it. Reads Player. Scope ScopeGame.
	ModGainNoLife ModKind = "gainNoLife"
	// ModExileIfWouldDie is "if <it> would die this turn, exile it
	// instead" (ADR 0108 §1, #1886): a CR 614.1a replacement on a move
	// from the battlefield to a graveyard (CR 700.4), and on nothing
	// else. Reads nothing. Pinned to one object (ScopeNone, with
	// PinnedTo the duration: Lava Coil, Disintegrate, Demonfire), or a
	// live set (CR 611.2c): ScopeCreatures ("If a creature would die
	// this turn", Flaying Tendrils) or ScopeOpponentsCreatures
	// (Malicious Eclipse).
	ModExileIfWouldDie ModKind = "exileIfWouldDie"
	// ModExileInsteadOfYourGraveyard is "if a card would be put into
	// your graveyard from anywhere this turn, exile that card instead"
	// (Yawgmoth's Will, ADR 0108 §4, CR 614.1a): a CR 614 replacement on
	// every zone move and discard into Player's graveyard, a token
	// excepted (a token is not a card). Reads Player. Scope ScopeGame.
	ModExileInsteadOfYourGraveyard ModKind = "exileInsteadOfYourGraveyard"
	// ModBottomInsteadOfYourGraveyardOrExile is "if a card would be put into your graveyard or
	// exile from anywhere this turn, put it on the bottom of your library instead"
	// (Yawgmoth's Testament, S82 gap7 batch f044, #6479): a CR 614 replacement on every zone move
	// and discard into Player's graveyard, and on every move into exile of a card Player owns, a
	// token excepted (a token is not a card). Reads Player. Scope ScopeGame.
	ModBottomInsteadOfYourGraveyardOrExile ModKind = "bottomInsteadOfYourGraveyardOrExile"
	// ModShuffleInsteadOfEnteringFromExile is "until end of turn, if one or
	// more creatures would enter from exile or after being cast from exile,
	// their owners shuffle them into their libraries instead" (Don't Blink,
	// CR 614.1a): a CR 614 replacement on a creature card's move onto the
	// battlefield from exile, or as a creature spell cast from exile
	// resolves (StackItem.CastFromZone). A token never (it comes from
	// nowhere, CR 111.1). Reads nothing. Scope ScopeGame.
	ModShuffleInsteadOfEnteringFromExile ModKind = "shuffleInsteadOfEnteringFromExile"
)

// The rules kinds (ADR 0107 §5, #1853, #1880). Not layer operations and
// not replacements: each is a CR 613.11 rule-modifying effect a
// resolving spell or ability created, read at exactly one gate —
// damageUnpreventableLocked, damageCantBeRedirectedLocked
// (unpreventable_damage.go) or playerCantGainLifeLocked
// (cant_gain_life.go). The ADR 0106 §4 "can't be countered" shape, with
// a duration.
const (
	// ModDamageCantBePrevented is "damage can't be prevented this turn"
	// (Skullcrack, CR 615.12). Scope ScopeGame: all damage. Pinned to
	// one permanent: "damage that would be dealt to that creature this
	// turn can't be prevented" (Whippoorwill). Reads nothing.
	ModDamageCantBePrevented ModKind = "damageCantBePrevented"
	// ModDamageCantBeRedirected is "… can't be dealt instead to another
	// permanent or player" (Whippoorwill): pinned to the permanent the
	// damage would be dealt to. Reads nothing.
	ModDamageCantBeRedirected ModKind = "damageCantBeRedirected"
	// ModCantGainLife is "<players> can't gain life" for a duration
	// (CR 119.7): Skullcrack's "players … this turn", Atarka's
	// Command's "your opponents … this turn", Screaming Nemesis's "they
	// … for the rest of the game". Scope ScopeGame with Player set is
	// that one player, and with Player zero every player;
	// ScopeOpponentsAndTheirCreatures is the record Controller's
	// opponents (scopeCoversPlayer). Reads Player.
	ModCantGainLife ModKind = "cantGainLife"
	// ModCantLoseLife is "<players> can't lose life" for a duration (CR
	// 119.8, Everybody Lives!): a rule gate asked before the life window
	// (lifeChangeForbiddenLocked), by the damage that would cost the life
	// (the damage is still dealt) and by the cost of paying life
	// (CanPayLifeLocked). Scope ScopeGame with Player set is that one
	// player, and with Player zero every player. Reads Player.
	ModCantLoseLife ModKind = "cantLoseLife"
	// ModCantGetPoisonCounters is "<player> can't get additional poison
	// counters this turn" (Melira, the Living Cure; CR 101.2): a rule
	// gate, not a replacement, asked before the counter window opens
	// (counterPlacementRefusedLocked). Scope ScopeGame with Player set to
	// the one player. Reads Player.
	ModCantGetPoisonCounters ModKind = "cantGetPoisonCounters"
	// ModPlayerCantGetCounters is "<player> can't get counters" for a
	// duration (Suncleanser's "That player can't get counters for as long
	// as this creature remains on the battlefield", #6241; CR 122.1, CR
	// 101.2): every kind of counter, poison, energy, experience, rad and
	// tickets alike, refused at the counter door
	// (counterPlacementRefusedLocked) before any replacement sees it.
	// Scope ScopeGame; Player is the one player, zero every player. Reads
	// Player. An on-disk identity.
	ModPlayerCantGetCounters ModKind = "playerCantGetCounters"
	// ModCantPlayLands is "<player> can't play lands this turn" (ADR
	// 0109 §4, #1895; CR 101.2, CR 305.1): Turf Wound's, Solfatara's,
	// Pardic Miner's and Moonhold's "target player …". Scope ScopeGame
	// with Player set to the one banned player. Read by
	// LandPlayGateLocked, which every land play, the enumerator and the
	// view ask. A ScopedEffect and not a CastBanRule kind so that an older
	// binary refuses the file instead of banning nothing. Reads Player.
	ModCantPlayLands ModKind = "cantPlayLands"
	// ModCantActivatePowerUp is "power-up abilities can't be activated"
	// for a duration (#4571, CR 101.2, CR 702.193): Kang the Conqueror's
	// "During that turn, power-up abilities can't be activated", queued
	// with the extra turn (TakeExtraTurn.DuringThatTurn). Scope ScopeGame:
	// every player's. Read by ActivationGateLocked (powerUpBanLocked),
	// which every activation, the enumerator and the view ask. Reads
	// nothing.
	ModCantActivatePowerUp ModKind = "cantActivatePowerUp"
	// ModCantPlayFromHand is "<players> can't play cards from their
	// hand" for a duration (ADR 0066 amendment 2026-10-10, #2559; CR
	// 101.2): Memory Vessel's "until your next turn, … they can't play
	// cards from their hand". Neither a spell cast nor a land played
	// out of the hand, and nothing out of any other zone. Scope
	// ScopeGame with Player set is that one player, and with Player
	// zero every player. Read by handPlayBanLocked, which both
	// CastGateLocked and LandPlayGateLocked ask, so every caller of
	// either gate sees it. A ScopedEffect for ModCantPlayLands' reason:
	// an older binary refuses the file instead of banning nothing.
	// Reads Player.
	ModCantPlayFromHand ModKind = "cantPlayFromHand"
	// ModCantPlayFromOwnGraveyard is "<player> can't play lands or cast
	// spells from their graveyard" this turn (ADR 0066 amendment
	// 2026-10-16, #1987; CR 101.2): the first sentence of Shaman's
	// Trance, "Other players can't play lands or cast spells from their
	// graveyards this turn." A play out of the player's OWN graveyard
	// only: a card they may cast from another player's graveyard is not
	// in "their graveyard", and nothing out of any other zone is touched.
	// Scope ScopeGame with Player set to the one banned player (never
	// zero: "other players" is a list, one mod each). Read by
	// graveyardPlayBanLocked, which both CastGateLocked and
	// LandPlayGateLocked ask. A ScopedEffect for ModCantPlayLands'
	// reason: an older binary refuses the file instead of banning
	// nothing. Reads Player.
	ModCantPlayFromOwnGraveyard ModKind = "cantPlayFromOwnGraveyard"
	// ModCantPlayLandsNamed is "lands with the chosen name can't be
	// played" for a stated duration (S82 OLD batch 573, Conjurer's Ban;
	// CR 101.2). Text is the chosen name (CR 201.2); every player is
	// banned. Read by the land-play gate (landPlayNamedBanLocked). A
	// ScopedEffect for ModCantPlayLands' reason: an older binary refuses
	// the file instead of banning nothing. Reads Text.
	ModCantPlayLandsNamed ModKind = "cantPlayLandsNamed"
	// ModPlayerCantCreateTokensOfSubtype is "<player> can't create <subtype>
	// tokens" for a duration (S8-20, Noyd, Keeper of the Void's "You can't
	// ... create Food tokens for the rest of the game"; CR 101.2, CR
	// 111.2). Scope ScopeGame with Player set to the one banned player and
	// Text the subtype. Read by the token creation (token_ban.go): a token
	// of that subtype the player would create is not created. A
	// ScopedEffect for ModCantPlayLands' reason: an older binary refuses
	// the file instead of banning nothing. Reads Player and Text.
	ModPlayerCantCreateTokensOfSubtype ModKind = "playerCantCreateTokensOfSubtype"
	// ModIgnoreEffect is "<player> ignores <the source's> effect until
	// end of turn" (ADR 0109 §4 amendment 2026-10-23, #1986; CR 116.2d):
	// Damping Engine's "That player may sacrifice a permanent of their
	// choice for that player to ignore this effect until end of turn."
	// Scope ScopeGame with Player set to the one player who ignores it;
	// the ABILITY ignored is the record's Source object (id and epoch,
	// CR 400.7), so another permanent with the same words is not
	// ignored. Written by the ignore_effect special action
	// (ignore_effect.go) and read by effectIgnoredLocked, which both
	// CastGateLocked and LandPlayGateLocked ask for each restriction
	// marked Ignorable. A ScopedEffect for ModCantPlayLands' reason: an
	// older binary refuses the file instead of locking the player out
	// again. Reads Player.
	ModIgnoreEffect ModKind = "ignoreEffect"
	// ModPayToPrevent is "until end of turn, you may pay {1} any time you
	// could cast an instant. If you do, prevent the next 1 damage that
	// would be dealt to that permanent or player this turn" (S82, #5458,
	// Guardian Angel; pay_to_prevent.go). The record's Controller may
	// pay; the recipient is its one pinned affected object, or Player on
	// a ScopeGame record. Amount is the damage one payment prevents and
	// Text its cost. Read only by the pay_to_prevent special action. A
	// ScopedEffect for ModCantPlayLands' reason: an older binary refuses
	// the file instead of dropping the grant. Reads Player, Amount, Text.
	ModPayToPrevent ModKind = "payToPrevent"
	// ModCantBecomeMonarch is "<player> can't become the monarch this
	// turn" (ADR 0096 amendment 2026-10-08, #2039; CR 725): Jared
	// Carthalion's "You can't become the monarch this turn". Scope
	// ScopeGame with Player set to the one barred player. Read by
	// playerCantBecomeMonarchLocked, which becomeMonarchLocked and the
	// CR 725.4 hand-on ask. Reads Player.
	ModCantBecomeMonarch ModKind = "cantBecomeMonarch"
	// ModLegendRuleDoesntApply is "the legend rule doesn't apply to
	// permanents you control this turn" (CR 704.5j; #3515, ADR 0032's
	// amendment of 2026-10-14): Hall of Echoes. Scope ScopeGame with
	// Player set to the player whose permanents it covers (zero covers
	// every player's). Read by legendRuleExemptControllersLocked beside
	// the printed Spec.LegendRuleExemptions, so the two compose. A stored
	// record because the printed form has no duration and the ability's
	// source is a land that is not the one granting it; swept at cleanup
	// (CR 514.2). Reads Player.
	ModLegendRuleDoesntApply ModKind = "legendRuleDoesntApply"
	// ModCardsCantEnterFromExile is "cards can't enter from exile this
	// turn" (Bad Wolf Bay's chaos ability, ADR 0216 slice 4, #4870; CR
	// 101.2): no card may enter the battlefield from exile, whoever puts
	// it there. Scope ScopeGame, Player zero. Read by entryRefusalLocked,
	// the one entry gate (entry_gate.go), so it reaches a flicker's
	// return, a reanimation from exile, a land played from exile and
	// every other way onto the battlefield whose card is leaving exile. A
	// stored record because it outlives its source, which planeswalks
	// away in the same resolution; swept at cleanup (CR 514.2). Reads
	// nothing.
	ModCardsCantEnterFromExile ModKind = "cardsCantEnterFromExile"
	// ModVoteChooser is "you choose how each player votes this turn"
	// (ADR 0146 amendment 2026-10-13, #2928; CR 701.38): Illusion of
	// Choice. Scope ScopeGame with Player set to the player who chooses.
	// Read by voteChooserLocked at every ballot of a vote, so the
	// ballot is put to that player instead of the voter; where several
	// records stand the newest one (CR 613.7) wins. Reads Player.
	ModVoteChooser ModKind = "voteChooser"
	// ModCantBeRegenerated is "<that permanent> can't be regenerated
	// this turn" (ADR 0108 §2, #1887; CR 701.19c): regeneration shields
	// are not applied to it, and are not used up, and neither is a
	// static regeneration (CR 701.19b). Pinned to the permanent, with
	// PinnedTo the duration (CR 400.7, 514.2). Read at one gate,
	// permanentCantBeRegeneratedLocked (regeneration.go). Reads nothing.
	ModCantBeRegenerated ModKind = "cantBeRegenerated"
	// ModRegenerationGainsControl is the rider of one regeneration shield:
	// "You gain control of that creature if it regenerates this way" (Debt
	// of Loyalty, CR 701.19a). Pinned to the permanent, until end of turn
	// like the shield it belongs to (CR 514.2); Player is who gains control.
	// Read, and spent, by the shield's own replacement
	// (regeneration_rider.go). Reads Player.
	ModRegenerationGainsControl ModKind = "regenerationGainsControl"
	// ModAssignsNoCombatDamage is "<that creature> assigns no combat
	// damage this turn" (ADR 0187 §4, #3569; CR 510.1a): Carrion Rats,
	// Carrion Wurm. It is a rule about how damage is ASSIGNED, not a
	// prevention (CR 615), so "damage can't be prevented" does not undo
	// it and nothing that watches for prevented damage sees it. Pinned to
	// the creature, with PinnedTo the duration (CR 400.7, 514.2). Read at
	// one gate, permanentAssignsNoCombatDamageLocked
	// (assigns_no_combat_damage.go), where the combat damage pass builds
	// its per-combatant amount. Reads nothing.
	ModAssignsNoCombatDamage ModKind = "assignsNoCombatDamage"
	// ModCantBeSacrificed is "<that permanent> can't be sacrificed this
	// turn" (#3275; CR 101.2): Slicer, Hired Muscle. Pinned to the
	// permanent, with PinnedTo the duration (CR 400.7, 514.2). Read at
	// one gate, permanentCantBeSacrificedLocked (cant_be_sacrificed.go),
	// which also reads the static form, Characteristic.CantBeSacrificed.
	// Not an ability, so losing all abilities does not end it. Reads
	// nothing.
	ModCantBeSacrificed ModKind = "cantBeSacrificed"
	// ModSkipTurns is "<player> skips their next <Amount> turns" (ADR
	// 0188 Decision 1, #3559; CR 614.10, 614.10a): Magosi, the
	// Waterveil's and Lethal Vapors' "skip your next turn". Scope
	// ScopeGame with Player set to the player who skips and Amount the
	// turns still owed; each turn skipped spends one charge, the oldest
	// record first, and a record at zero is removed. Read only by the
	// rotation seam (consumeTurnSkipLocked). A ScopedEffect and not a
	// counter on the player, so an older binary refuses the file
	// instead of handing the player a turn their card took. Reads
	// Player and Amount.
	ModSkipTurns ModKind = "skipTurns"
	// ModSkipExtraTurnStep is "skip the <Step> of that turn" (ADR 0188
	// Decision 3a, #3563; CR 614.10, 500.11): Savor the Moment's "Skip
	// the untap step of that turn". Scope ScopeGame, IndefiniteDuration,
	// with Step the step to skip and ExtraTurn the ExtraTurn.Ref the skip
	// is bound to. Read only at step entry (runStepEntryHooksLocked),
	// where the first matching step of that turn is passed over and the
	// record is spent. A record whose turn is skipped or has ended is
	// swept as the next turn begins
	// (sweepUnreachableBoundTriggersLocked). Reads Step and ExtraTurn.
	ModSkipExtraTurnStep ModKind = "skipExtraTurnStep"
)

// The block-rule kinds (ADR 0041 P8, tier 3b, #1497). These are not
// layer operations either: each one is a CR 509.1b block restriction a
// resolving spell or ability created, read by the block-rule walk
// (forEachBlockRuleLocked's third pass) rather than by the layer pass.
// See scoped_block_rules.go for what each one does and the
// registration functions that write them.
const (
	// ModCantBeBlockedExceptBy is "<creature> can't be blocked this
	// turn except by <keyword-or-subtype>" (Gingerbrute's activated
	// ability, Departed Deckhand's granted evasion). Reads Keywords and
	// Subtypes, each an any-of — a blocker matching either is allowed —
	// and Types (lower-case card types, "artifact creatures", Firefright
	// Mage, #5595), also an any-of, and Text, the allowed set as the card prints it, which the
	// refusal sentence reads. The pinned attacker(s).
	ModCantBeBlockedExceptBy ModKind = "cantBeBlockedExceptBy"
	// ModLimitBlockersPerDefender is "each opponent can't block with
	// more than N creatures this combat" (Mirri, Weatherlight Duelist's
	// attack trigger). Reads Amount. Scope ScopeOpponentsCreatures,
	// read live against the record's Controller (#1571's style: the
	// rule is about players, not a characteristic, so CR 611.2c does
	// not lock it).
	ModLimitBlockersPerDefender ModKind = "limitBlockersPerDefender"
	// ModCantBeBlockedByPlayer is "<creature> can't be blocked by
	// creatures that player controls this turn" (The Black Gate, #2172,
	// CR 509.1b). Reads Player, the chosen seat, and Text, the clause as
	// the refusal sentence reads it. The pinned attacker(s). Pure data:
	// the blocker's controller is compared to Player live, so a creature
	// that changes hands joins or leaves the barred set.
	ModCantBeBlockedByPlayer ModKind = "cantBeBlockedByPlayer"
	// ModCantBlockPlayersCreatures is "<creature> can't block creatures
	// that player controls" (Immortal Obligation, CR 509.1b). Reads Player,
	// the attackers' controller, and Text, the clause as the refusal
	// sentence reads it. The pinned BLOCKER(s). Pure data: the attacker's
	// controller is compared to Player live, so an attacker that changes
	// hands joins or leaves the barred set.
	ModCantBlockPlayersCreatures ModKind = "cantBlockPlayersCreatures"
	// ModCantBeBlockedByPower is "<creature> can't be blocked by
	// creatures with power N or less this turn" (Rhonas's Stalwart,
	// #2600, CR 509.1b). Reads Amount, N, and Text, the clause as the
	// refusal sentence reads it. The pinned attacker(s). Pure data: the
	// blocker's power is read live, as blockers are declared, so a
	// pump or a shrink on the blocker after the effect is applied
	// moves it in or out of the barred set.
	ModCantBeBlockedByPower ModKind = "cantBeBlockedByPower"
	// ModCantBeBlockedByPowerAtLeast is the other direction: "<creature>
	// can't be blocked by creatures with power N or greater this turn"
	// (Squeak By, CR 509.1b). Reads Amount, N, and Text. The pinned
	// attacker(s). Pure data, and the blocker's power is read live as
	// ModCantBeBlockedByPower's is. An on-disk identity: never renamed.
	ModCantBeBlockedByPowerAtLeast ModKind = "cantBeBlockedByPowerAtLeast"
	// ModCantBeBlockedByTokens is "<creature> can't be blocked by creature
	// tokens this turn" (Legion Loyalist, CR 509.1b). Reads Text, the
	// clause as the refusal sentence reads it. The pinned attacker(s) or
	// the locked set of them. Pure data: whether a blocker is a token is
	// read live as blockers are declared. An on-disk identity: never
	// renamed.
	ModCantBeBlockedByTokens ModKind = "cantBeBlockedByTokens"
	// ModCantBeBlockedByColor bars blockers with Colors[0], read live.
	// It uses existing Mod fields and is additive within this schema.
	ModCantBeBlockedByColor ModKind = "cantBeBlockedByColor"
	// ModCantBeBlockedBySubtypes is "<creature> can't be blocked by
	// Walls this turn" (Kick in the Door, #4100, CR 509.1b). Reads
	// Subtypes, an any-of of creature types, and Text, the clause as the
	// refusal sentence reads it. The pinned attacker(s). Pure data: the
	// blocker's creature types are read live, so a changeling counts as a
	// Wall and a creature that stops being one leaves the barred set.
	ModCantBeBlockedBySubtypes ModKind = "cantBeBlockedBySubtypes"
	// ModCantBlockSubtypes is "<creature type>s can't block this turn"
	// (Pyrophobia's Cowards, CR 509.1b). Reads Subtypes, an any-of of
	// creature types, and Text, the clause as the refusal sentence reads
	// it. Registered under ScopeCreatures with no snapshot, so a creature
	// that arrives afterwards is bound too (the effect changes no
	// characteristic, CR 611.2c) and the blocker's types are read live.
	ModCantBlockSubtypes ModKind = "cantBlockSubtypes"
	// ModCantBeBlockedByObject is "target creature can't block <this
	// creature> this turn" (a Wrinkly Monkey Shenanigans ability sticker,
	// #4307, CR 509.1b). Reads Objects[0], the one blocker the rule bars
	// as the object it is (ID and epoch, CR 400.7: the same card back from
	// another zone is a new object and is not barred), and Text, the
	// blocker's name as the refusal sentence reads it. The pinned
	// attacker(s). Pure data.
	ModCantBeBlockedByObject ModKind = "cantBeBlockedByObject"
	// ModCantBeBlockedByMoreThan is "<creature> can't be blocked by more
	// than N creatures" for a duration (Full Steam Ahead's granted "This
	// creature can't be blocked by more than one creature", CR 509.1b).
	// Reads Amount, N. The pinned attacker(s). A count rule: judged on
	// the whole declaration, the tightest maximum wins.
	ModCantBeBlockedByMoreThan ModKind = "cantBeBlockedByMoreThan"
)

// The hexproof kinds (#1651, ADR 0038's amendment of 2026-09-28). See
// cant_have.go and hexproof_bypass.go for what each one does.
const (
	// ModCantHaveKeywords is "loses <keywords> and can't have
	// <keywords>" (Arcane Lighthouse, CR 101.2). Reads Keywords. Layer
	// 6: its Apply records the tokens on Characteristic.CantHave, and
	// the strip after the layer-6 bucket removes them whatever granted
	// them, so a later grant cannot put one back.
	ModCantHaveKeywords ModKind = "cantHaveKeywords" // layer 6
	// ModWaiveHexproof is "<affected> can be the targets of spells and
	// abilities you control as though they didn't have hexproof"
	// (Detection Tower, CR 702.11). Reads nothing; the beneficiary is
	// the record's Controller. Not a layer operation: the targeting
	// choke point reads it (hexproof_bypass.go).
	ModWaiveHexproof ModKind = "waiveHexproof"
	// ModWaiveShroud is "<affected> can be the target of spells and
	// abilities controlled by <Player> as though it didn't have shroud"
	// (Autumn Willow, #5635, CR 702.18a). Reads Player, the one player
	// whose spells and abilities may ignore the shroud; refused without
	// one. Not a layer operation: the targeting choke point reads it
	// (shroud_waiver.go). Added after ModWaiveHexproof; an on-disk name,
	// never renamed.
	ModWaiveShroud ModKind = "waiveShroud"
	// ModCantBeTargetedByOpponents is "<affected> can't be the target of
	// spells or abilities your opponents control [this turn]" (Vines of
	// Vastwood, #3860). Reads nothing; "you" is the record's
	// Controller, and an opponent is any player but them. Not a layer
	// operation and not hexproof: the affected object keeps whatever
	// abilities it has, and the one clause refuses spells and abilities
	// controlled by the record's opponents even when the object itself
	// belongs to one of them. The targeting choke point reads it
	// (targeting_bar.go).
	ModCantBeTargetedByOpponents ModKind = "cantBeTargetedByOpponents"
	// ModCantBeTargetedBySpellsOrActivated is "players and permanents
	// can't be the targets of spells or activated abilities" for a
	// duration (Peace Talks, #5718). Scope ScopeGame: every player and
	// every permanent, read live (CR 611.2c). Reads nothing. A triggered
	// ability still targets, and nothing about the objects changes. The
	// targeting choke point reads it (targeting_bar_table.go).
	ModCantBeTargetedBySpellsOrActivated ModKind = "cantBeTargetedBySpellsOrActivated"
	// ModCantBeTargetedBySpellsOfColors is "<affected> can't be the
	// targets of <colour> spells [this turn]" (Autumn's Veil's "creatures
	// you control can't be the targets of blue or black spells this
	// turn", #6263). Mod.Colors names the colours (uppercase WUBRG). It
	// refuses a SPELL that has one of them, whoever controls it, and no
	// ability. Not hexproof and not protection. The targeting choke point
	// reads it (targeting_bar_colors.go).
	ModCantBeTargetedBySpellsOfColors ModKind = "cantBeTargetedBySpellsOfColors"
	// ModCantBeTargetedByOpponentSpellsOfColors is the same bar narrowed to
	// spells the effect controller's opponents control (Display of
	// Dominance's "permanents you control can't be the targets of blue or
	// black spells your opponents control this turn"). Same parameters and
	// reader; a spell its controller casts is not refused.
	ModCantBeTargetedByOpponentSpellsOfColors ModKind = "cantBeTargetedByOpponentSpellsOfColors"
)

// ModBecomeCopy is "<affected> becomes a copy of <object> [until end of
// turn]" (#1593, ADR 0043's amendment of 2026-09-28): a CR 707.2 copy
// effect with a duration and a timestamp of its own, applied to a
// permanent that is already on the battlefield. Mirage Mirror,
// Cytoshape, Mirrorweave, Shifting Woodland's delirium, Unstable
// Shapeshifter, Lazav.
//
// Reads Copy, which holds exactly ONE PrintedValues: the copied
// object's copiable values as they were when the effect began, with the
// card's "except" clause already applied. Values, never a reference —
// the copied card may be in a graveyard (Shifting Woodland, Lazav) and
// may leave it, and the copy does not end when it does.
//
// Not a layer-pass operation. A copy has to change the oracle ID every
// catalog hook keys on, which no Characteristic field carries (ADR 0043
// Decision 1), so it is MATERIALISED onto the permanent's flat printed
// fields before the layer pass runs, by materialiseDurationCopiesLocked
// (duration_copy.go). That is layer 1 by construction: layers 2-7 then
// run on its result (CR 613.1a).
const ModBecomeCopy ModKind = "becomeCopy"

// AffectedScope is a ScopedEffect's affected set as a RULE read live at
// every layer pass, instead of a set of objects locked when the effect
// began (#1571). CR 611.2c locks the set only for an effect that
// changes characteristics or control; an effect that does neither
// "modifies the rules of the game, so it can affect objects that
// weren't affected when that continuous effect began" — Bident of
// Thassa's "creatures your opponents control attack this turn if able"
// reaches a creature an opponent casts after it resolved.
//
// A closed vocabulary like ModKind, and an on-disk identity for the
// same reason: never renamed, never reused. A restore point naming a
// scope this binary does not know is refused (ErrUnknownEffectKey).
type AffectedScope string

const (
	// ScopeNone is the ordinary record: Affected is the set.
	ScopeNone AffectedScope = ""
	// ScopeOpponentsCreatures is "creatures your opponents control",
	// the "you" being the record's Controller.
	ScopeOpponentsCreatures AffectedScope = "opponentsCreatures"
	// ScopeGame is an effect that names no object at all (tier 3b,
	// #1497): Fog's "all combat damage", or a prevention shield on a
	// PLAYER, whose Mod names the player. It matches no permanent.
	ScopeGame AffectedScope = "game"
	// ScopeYourPermanents is "permanents you control", read live — the
	// "you" being the record's Controller (tier 3b, Cosmic
	// Intervention). A replacement effect is not a characteristic, so
	// CR 611.2c does not lock its set.
	ScopeYourPermanents AffectedScope = "yourPermanents"
	// ScopeYourCreatures is "creatures you control", read live — the
	// "you" being the record's Controller (#1650, Glaring Spotlight's
	// "creatures you control … can't be blocked this turn").
	ScopeYourCreatures AffectedScope = "yourCreatures"
	// ScopeCreaturesWithoutFlying is "creatures without flying", every
	// player's, read live (#1650, Falter). Whether a creature has
	// flying is a layer-6 result, so a record with this scope may only
	// carry mods that are read after the layer pass is finished — see
	// foldRuleScopedRestrictionsLocked. Registration enforces it.
	ScopeCreaturesWithoutFlying AffectedScope = "creaturesWithoutFlying"
	// ScopeOpponentsAndTheirCreatures is "your opponents and creatures
	// your opponents control", read live — the "you" being the record's
	// Controller (#1651, Detection Tower). The one scope that also
	// names PLAYERS (scopeCoversPlayer); as a permanent predicate it is
	// ScopeOpponentsCreatures.
	ScopeOpponentsAndTheirCreatures AffectedScope = "opponentsAndTheirCreatures"
	// ScopeCreatures is "creatures", every player's, read live (ADR
	// 0108 §1): Flaying Tendrils' and Malicious Malfunction's "If a
	// creature would die this turn, exile it instead" reaches a creature
	// that entered after the spell resolved (CR 611.2c).
	ScopeCreatures AffectedScope = "creatures"
	// ScopeDealtDamageBy is "creatures dealt damage by <that creature>
	// this turn" (#1946, Runesword): the creatures the object named by
	// each mod's Objects[0] has dealt damage to this turn, read live off
	// TurnTally.DamagedObjects as the rule is asked (CR 611.2c: the
	// effect changes no characteristic, so it reaches a creature damaged
	// after it began). A mod's DamageSince narrows it to the damage dealt
	// from that index of the record on. It carries only cantBeRegenerated
	// and exileIfWouldDie (dealtDamageByScopeProblem), and as a permanent
	// predicate on the layer pass it matches nothing.
	ScopeDealtDamageBy AffectedScope = "dealtDamageBy"
	// ScopeCreaturesThatArentLands is "creatures that aren't lands",
	// every player's, read live (#5277): Bumi, Unleashed's "only land
	// creatures can attack during that combat phase" is "can't attack"
	// on every creature that is not also a land. Whether an object is a
	// land is a layer-4 result (an earthbent land becomes a land
	// creature), so, like ScopeCreaturesWithoutFlying, a record with
	// this scope carries only mods read after the layer pass is
	// finished (scopeReadsLayerResult). It is judged as attackers are
	// declared (CR 508.1c) because the fold runs on every layer pass, and
	// it reaches a creature that arrives or stops being a land after the
	// effect began (CR 611.2c: it changes no characteristic).
	ScopeCreaturesThatArentLands AffectedScope = "creaturesThatArentLands"
	// ScopeCreaturesOddManaValue and ScopeCreaturesEvenManaValue are
	// "creatures with an odd (even) mana value", every player's, read
	// live (S82, Twins of Discord's "choose odd or even. Creatures with
	// mana value of that quality can't block this turn", zero is even,
	// CR 202.3). "Can't block" changes no characteristic, so CR 611.2c
	// does not lock the set and a creature that arrives later in the turn
	// is covered. A creature's mana value is a copiable value (a layer-1
	// result, and a face-down one is 0), so, like
	// ScopeCreaturesWithoutFlying, a record with this scope carries only
	// mods read after the layer pass is finished (scopeReadsLayerResult).
	// A creature whose cost the engine cannot read is in neither set.
	ScopeCreaturesOddManaValue  AffectedScope = "creaturesOddManaValue"
	ScopeCreaturesEvenManaValue AffectedScope = "creaturesEvenManaValue"
	// ScopeCreaturesPowerThreeOrLess is "creatures with power 3 or less",
	// every player's, read live (S82 OLD, Temur Charm's "creatures with
	// power 3 or less can't block this turn"). "Can't block" changes no
	// characteristic, so CR 611.2c does not lock the set: a creature that
	// arrives later, or whose power falls or rises, is judged as blockers
	// are declared (CR 509.1b). Power is a layer-7 result, so, like
	// ScopeCreaturesWithoutFlying, a record with this scope carries only
	// mods read after the layer pass is finished (scopeReadsLayerResult).
	ScopeCreaturesPowerThreeOrLess AffectedScope = "creaturesPowerThreeOrLess"
)

// KnownAffectedScope reports whether this binary can interpret s.
func KnownAffectedScope(s AffectedScope) bool {
	switch s {
	case ScopeNone, ScopeOpponentsCreatures, ScopeGame, ScopeYourPermanents,
		ScopeYourCreatures, ScopeCreaturesWithoutFlying, ScopeOpponentsAndTheirCreatures,
		ScopeCreatures, ScopeDealtDamageBy, ScopeCreaturesThatArentLands,
		ScopeCreaturesOddManaValue, ScopeCreaturesEvenManaValue,
		ScopeCreaturesPowerThreeOrLess, ScopeCreaturesExceptObjects, ScopeYourCreaturesExceptObjects,
		ScopeCreaturesMatching, ScopeOpponentsCreaturesMatching, ScopeContinuedStatic:
		return true
	}
	return false
}

// scopeReadsLayerResult reports whether a live scope's predicate reads a
// characteristic the layer pass computes (a keyword, a card type), so a
// record with it may only carry mods folded after the pass
// (foldedAfterLayers). A layer mod would read the characteristic
// half-way through the pass (#1650).
func scopeReadsLayerResult(scope AffectedScope) bool {
	return scope == ScopeCreaturesWithoutFlying || scope == ScopeCreaturesThatArentLands ||
		scope == ScopeCreaturesOddManaValue || scope == ScopeCreaturesEvenManaValue ||
		scopeMatchesQueries(scope) ||
		scope == ScopeCreaturesPowerThreeOrLess
}

// panicOnLayerModUnderLayerScope refuses, at registration, a layer mod on
// a scope that reads a layer result. A programming error in the card,
// caught by the first test that exercises it.
func panicOnLayerModUnderLayerScope(scope AffectedScope, mods []Mod, label string) {
	if !scopeReadsLayerResult(scope) {
		return
	}
	for _, m := range mods {
		if !foldedAfterLayers(scope, m.Kind) {
			panic(fmt.Sprintf("game: scoped effect %q: scope %q carries only addRestrictions, got %q", label, scope, m.Kind))
		}
	}
}

// Mod is one operation of a ScopedEffect, with its plain parameters.
// Which fields a kind reads is documented on its constructor; the rest
// stay zero and are omitted on disk.
//
// PARAMETER TYPES ARE CLOSED (ADR 0041 P1): bool, ints, strings,
// uuid.UUID, the engine's string and bit enums, and slices of those.
// Never a func, an interface, a pointer, a Card or a CardPredicate —
// TestScopedEffectIsPureData holds the line.
type Mod struct {
	Kind     ModKind  `json:"kind"`
	Types    []string `json:"types,omitempty"`
	Subtypes []string `json:"subtypes,omitempty"`
	Colors   []string `json:"colors,omitempty"`
	Keywords []string `json:"keywords,omitempty"`
	// Supertypes is ModSetTypes' "becomes a legendary …" (#2562):
	// supertypes the object gains (CR 205.4b). Refused on every other
	// kind (becomeNamedModProblem).
	Supertypes []string `json:"supertypes,omitempty"`
	// Slot and Row are ModLoseOwnAbility's: the definition slot
	// ("replacement", "triggered", "activated") and the row's index in
	// its full declared list. Refused on every other kind.
	Slot         string      `json:"slot,omitempty"`
	Row          int         `json:"row,omitempty"`
	Restrictions Restriction `json:"restrictions,omitempty"`
	// ExtraRestrictions is ModAddRestrictions' second set (CantCrew,
	// #5673), beside Restrictions because that one is full.
	ExtraRestrictions ExtraRestriction `json:"extraRestrictions,omitempty"`
	Power             int              `json:"power,omitempty"`
	Toughness         int              `json:"toughness,omitempty"`
	Player            uuid.UUID        `json:"player,omitempty"`
	// AnyOf is ModAttackPlayerIfAble's "attacks a player among these if
	// able" (Felothar, Rights and Wrongs, #6479): obeyed by attacking any
	// one of the players named. Additive within the snapshot version.
	AnyOf []uuid.UUID `json:"anyOf,omitempty"`
	// Grants is ModGrantAbilities' bundle keys, in GrantKey form.
	Grants []string `json:"grants,omitempty"`
	// Borrows is ModBorrowAbilities' lent rows, captured as the effect
	// resolved (ADR 0155 Decision 9), and SpendFrom its "you may spend
	// <colour> mana as though it were mana of any color to activate
	// those abilities" rider, a WUBRG letter or empty.
	Borrows   []LentRow `json:"borrows,omitempty"`
	SpendFrom string    `json:"spendFrom,omitempty"`
	// Unautomated names, by Lender and LenderName alone, the lenders a
	// borrowAbilities mod could not lend from because the catalog has no
	// entry for them (ADR 0155 owner decision 2): the recipient's menu
	// shows "<lender>: not automated" while the record lasts.
	Unautomated []LentRow `json:"unautomated,omitempty"`
	// Amount is ModPreventDamage's charge LEFT (tier 3b). A shield that
	// absorbs damage is replaced by a record with a lower Amount, never
	// mutated in place (see ScopedEffect's contract).
	Amount int `json:"amount,omitempty"`
	// Step and ExtraTurn are ModSkipExtraTurnStep's (ADR 0188 Decision
	// 3a): the step to skip and the ExtraTurn.Ref it is bound to. Step is
	// also ModSkipNextStep's (#6144). Refused on every other kind
	// (skipExtraTurnStepModProblem).
	Step      Step `json:"step,omitempty"`
	ExtraTurn int  `json:"extraTurn,omitempty"`
	// CombatOnly narrows ModPreventDamage to combat damage.
	CombatOnly bool `json:"combatOnly,omitempty"`
	// NoncombatOnly narrows ModAddDamage to noncombat damage (#4468,
	// Taii Wakeen's "would deal noncombat damage"). Refused on every
	// other kind, and beside CombatOnly.
	NoncombatOnly bool `json:"noncombatOnly,omitempty"`
	// Then is ModExileInsteadOfGraveyard's delayed-trigger body key: a
	// registered BodyRef's key, scheduled at the next end step for each
	// card the replacement redirects. On every prevention kind
	// (ModPreventNextFromSource, ModPreventFromSource and, since ADR 0108
	// PR 8, ModPreventDamage and ModPreventCombatDamage) it is the CR
	// 615.5 follow-up body, run with the damage prevented. A
	// restore point naming a body this binary has not registered is
	// refused (ErrUnknownEffectKey).
	Then string `json:"then,omitempty"`
	// Text is ModCantBeBlockedExceptBy's printed parameter — "creatures
	// with haste", "Spirits" — read by the refusal sentence
	// (BlockRule.Label). On ModSetName (#2562) it is the name the object
	// has (CR 612.8).
	Text string `json:"text,omitempty"`
	// Objects are the objects a mod names — the one attacking object a
	// "blocksAttacker" block requirement names (#1684;
	// BlocksAttackerMod), Provoke's "block IT", and the chosen source of
	// a ModPreventNextFromSource shield (ADR 0107 §6). Required (one
	// entry) on blocksAttacker, at most one on the shield, and refused
	// on every other mod. A slice, so
	// every other mod writes nothing and the record stays plain data
	// (ADR 0041 P1); an older binary refuses a file carrying one
	// (ADR 0041 P4), which the unknown kind already guarantees.
	Objects []ObjectRef `json:"objects,omitempty"`
	// To is the one object a prevention shield's follow-up deals its
	// damage to (ADR 0108 PR 8): Acolyte's Reward's second target,
	// Vengeful Archon's player, chosen as the shield was made and pinned
	// to the object it was (CR 400.7), so a creature that left is gone
	// and the follow-up deals nothing (the rulings). At most one entry,
	// read only with Then on a prevention kind and refused on every other
	// mod (followUpModProblem). A slice for the reason Objects is one.
	//
	// On ModRedirectDamage (ADR 0108 §9, redirect_damage.go) it is where
	// the damage is dealt instead: Beacon of Destiny's "this creature",
	// Harm's Way's "any target", pinned the same way, so a creature that
	// has left is gone and the redirection does nothing (CR 614.9).
	To []ObjectRef `json:"to,omitempty"`
	// ToSourceController is ModRedirectDamage's other destination (ADR
	// 0108 §9): "that damage is dealt to that source's controller
	// instead" (Reflect Damage, Aegis of Honor), the controller read off
	// the source's last-known information as the damage would be dealt.
	// Refused on every other kind, and beside To (redirectDamageModProblem).
	ToSourceController bool `json:"toSourceController,omitempty"`
	// Optional is ModRedirectDamage's "you may have that damage dealt to
	// you instead" (Blood of the Martyr; ADR 0108 amendment 2026-10-16,
	// #2056): the redirection is a "may" its record's controller answers
	// each time it would apply (CR 614.5's one opportunity per event).
	// Refused on every other kind, on a record that deals its damage
	// nowhere instead, and beside a charge (redirectDamageModProblem).
	Optional bool `json:"optional,omitempty"`
	// SourceZone, Queries and SpentBatch are ModPreventNextFromSource's
	// (ADR 0107 §6, #1860; prevent_next_from_source.go), refused on every
	// other kind. SourceZone is the zone the chosen source (Objects[0])
	// was in when it was chosen, so a permanent spell's shield follows it
	// onto the battlefield and a permanent's follows it as it last existed
	// (CR 609.7a). Queries is the CR 615.9 recheck, any of them. SpentBatch
	// is the event batch the shield prevented its instance of damage in
	// (CR 615.8); zero is unspent. SpentInstance (ADR 0108 PR 0) is that
	// instance itself (damage_instance.go): a spent shield keeps applying
	// to the rest of its instance and to nothing else. Both are written. A
	// record from before SpentInstance existed has SpentBatch alone and
	// reads as it did, applying for the rest of that batch.
	SourceZone ZoneKind         `json:"sourceZone,omitempty"`
	Queries    []PermanentQuery `json:"queries,omitempty"`
	// Match is the FILTER of a query-filtered scope (#6237,
	// scope_matching.go): "creatures with defender", "creatures with
	// power less than or equal to that number". Any of them matching
	// puts a creature in the record's affected set, read live at every
	// layer pass against effective characteristics.
	//
	// A field of its own rather than Queries, which is
	// ModPreventNextFromSource's CR 615.9 recheck and is policed as a
	// damage-source field: two different questions, two fields, and the
	// guard that keeps a damage field off any other kind keeps working.
	// Read only on an addRestrictions mod under a query-filtered scope
	// (matchingScopeProblem).
	Match         []PermanentQuery `json:"match,omitempty"`
	SpentBatch    uint64           `json:"spentBatch,omitempty"`
	SpentInstance DamageInstance   `json:"spentInstance,omitempty"`
	// Half is ModPreventNextFromSource's "prevent half that damage,
	// rounded down" (ADR 0108 §7 decision 4, Dark Sphere; CR 107.1a),
	// refused on every other kind. ModPreventFromSource (ADR 0108 §7)
	// reads Objects, SourceZone and Queries too, with the same meaning.
	Half bool `json:"half,omitempty"`
	// AllBut is ModPreventNextFromSource's and
	// ModPreventNextCombatFromSource's "prevent all but N of that damage"
	// (Forcefield, S82 #5642; CR 615.8): N is dealt and the rest of the
	// event's damage is prevented. Zero is the whole event. A shield that
	// would prevent nothing (damage N or less) is not applied, and so is
	// not used up (CR 609.7b). Refused beside Half and on every other kind.
	AllBut int `json:"allBut,omitempty"`
	// EachRandomUpTo is ModPreventFromSource's "each time damage is dealt
	// to <protected>, prevent X of that damage, where X is a number from 1
	// to N chosen at random each time" (Tornellan Protector, S82 S9-20; CR
	// 615.10's per-event amount): N, and a fresh X from the keyed pick
	// stream (rng.go) for every damage event the shield meets. The shield
	// is never spent. Zero is unset; refused beside a charge (Amount),
	// with AndDealtBy and on every other kind.
	EachRandomUpTo int `json:"eachRandomUpTo,omitempty"`
	// AndDealtBy is ModPreventFromSource's "dealt to and dealt by" (ADR
	// 0108 Delivery PR 7, #1904): the record's pinned objects are both
	// what the shield protects and the sources whose damage it prevents.
	// "Prevent all combat damage that would be dealt to and dealt by that
	// creature" (Maze of Ith) is one prevention effect, so it is one
	// record and one mod: it gets one opportunity at an event (CR 614.5)
	// and is applied once to a damage instance's simultaneous events
	// (CR 615.13). Refused on every other kind, and on a preventFromSource
	// that also names a source, a property, a player or a charge.
	AndDealtBy bool `json:"andDealtBy,omitempty"`
	// SourceFilter is ModPreventFromSource's description of its sources
	// beyond Queries (#2026, ADR 0108 §7 amendment of 2026-10-05): "non-",
	// "other than", a power bound, attacking or unblocked, colourless, no
	// counters of a kind, and the source's controller relative to the
	// record's. At most one entry, read as the damage would be dealt
	// (CR 609.7b), refused on every other kind and beside a pinned source
	// or AndDealtBy. A slice for the reason Objects is one.
	// ModRedirectDamage reads it too, with the same meaning (#2056:
	// Kjeldoran Royal Guard's "by unblocked creatures").
	SourceFilter []DamageSourceFilter `json:"sourceFilter,omitempty"`
	// ThenPer is ModPreventFromSource's unit for its follow-up (#2026):
	// ThenPerSource runs Then once per damage SOURCE within one damage
	// instance — "If damage from a creature source is prevented this way,
	// Comeuppance deals that much damage to that creature" is one
	// application per creature, not one for the whole combat damage step.
	// Empty is one application per record and instance, as every other
	// scoped shield's. Refused on every other kind, without Then, and with
	// any other unit.
	ThenPer PreventionUnit `json:"thenPer,omitempty"`
	// RecipientFilter is ModPreventFromSource's protected set when it is
	// not a player, "you and <types> you control", a pinned object or
	// everything (#2045, ADR 0108 §7 amendment of 2026-10-06): "to
	// creatures", "to creatures you control", "to players", "to Dogs you
	// control", "to artifact creatures". At most one entry, read as the
	// damage would be dealt (CR 611.2c, 615.1), on an unpinned record
	// that names no Player or Types and no charge; refused on every
	// other kind but ModRedirectDamage, which reads it the same way
	// (#2056: Ascent of the Worthy's "creatures you control", Blood of
	// the Martyr's "any creature"). A slice for the reason Objects is one.
	RecipientFilter []DamageRecipientFilter `json:"recipientFilter,omitempty"`
	// Sources, Recipients and Next are ModMultiplyDamage's (ADR 0108 §3,
	// #1890; multiply_damage.go), refused on every other kind. Sources is
	// "a source you control" / "a creature" when no one source is named;
	// Recipients is "to an opponent", "to a creature" and the rest (with
	// Player for "that player and their permanents"); Next is "the next
	// time", spent per instance through SpentBatch and SpentInstance as a
	// next-damage shield is. A closed vocabulary each: restore refuses a
	// value this binary does not know.
	Sources    DamageSources    `json:"sources,omitempty"`
	Recipients DamageRecipients `json:"recipients,omitempty"`
	Next       bool             `json:"next,omitempty"`
	// Copy is ModBecomeCopy's copied values (#1593): exactly one entry,
	// required on that kind and refused on every other. A slice for the
	// reason Objects is one — every other mod writes nothing, and the
	// record stays plain data with no pointer in it (ADR 0041 P1).
	Copy []PrintedValues `json:"copy,omitempty"`
	// TextBox is ModExchangeText's text box (ADR 0160): exactly one
	// entry, required on that kind and refused on every other. A slice
	// for the reason Copy is one.
	TextBox []TextBoxValues `json:"textBox,omitempty"`
	// Words is ModChangeText's change (ADR 0160's 2026-10-15
	// amendment): exactly one entry, required on that kind and refused
	// on every other.
	Words []TextWordChange `json:"words,omitempty"`
	// DamageSince is a ScopeDealtDamageBy mod's start (#1946): only the
	// TurnTally.DamagedObjects entries at this index or later count, so
	// Runesword's "if the creature deals damage to a creature this turn"
	// reads the damage dealt after the ability resolved. Zero is the
	// whole turn. Refused on every other record
	// (dealtDamageByScopeProblem).
	DamageSince int `json:"damageSince,omitempty"`
	// AfterTurn is ModAttackPermanentIfAble's turn stamp (#2567): the
	// Turn.Seq the effect began in, so the requirement binds only in a
	// later turn. ModAttackPlayerIfAble reads it too (#5630, Taunt).
	// Refused on every other kind (attackPermanentModProblem).
	AfterTurn int `json:"afterTurn,omitempty"`
	// AnyController is ModSkipNextUntapStep's "Creatures don't untap"
	// (Blinding Beam, #3995): every permanent of its Types that would
	// untap in Player's untap step, not only the ones Player controls.
	// Refused on every other kind (skipNextUntapStepModProblem).
	AnyController bool `json:"anyController,omitempty"`
	// ExileLinked is ModExileIfWouldDie's "exile it instead" linked to
	// the record's source object (CR 607.2a, S7-07): the card it exiles
	// is "exiled with" that object (Gut, Fanatical Priestess and its
	// specialized cards' "a creature card exiled with this creature").
	// Refused on every other kind (exileLinkedModProblem).
	ExileLinked bool `json:"exileLinked,omitempty"`
}

// AffectedObject is one member of a ScopedEffect's affected set: the
// key every CR 611.2c set in the engine uses — an instance plus the
// battlefield-entry stamp it carried when the effect began, so a
// permanent that left and came back is a new object the effect no
// longer follows (CR 400.7).
//
// EnteredAt 0 means "this instance, whatever its entry stamp", the
// convention `sameObjectOnBattlefieldLocked` already uses. It is how
// suspend's haste follows its card from the stack onto the battlefield
// (CR 702.62a), and it is safe only because that record's Duration
// ends the effect the moment the card stops being the object it named.
// Nothing else may write it: pin a permanent with PinObject.
//
// Unstamped is the other side of that line (#1558): a permanent that
// carries no entry stamp — a fixture's seeded card, one put onto the
// battlefield without the zone-move event — pinned EXACTLY. It matches
// that instance only while it is still unstamped, so a flicker, which
// stamps the new object, ends it (CR 400.7), the way the legacy
// closure's `== stamp` comparison always did. Before #1558 such a
// permanent was written as the wildcard and stayed matched. A new
// field rather than a sentinel stamp, so an older v7 binary refuses a
// file carrying one (ADR 0041 P4) instead of reading it as a stamp no
// object has.
//
// Controller, when set, narrows the member further: the object is
// affected only while that player controls it. Suspend's haste again —
// "it has haste until that player loses control of it".
//
// OnStack and Epoch are the stack's pin (ADR 0104, #1745): the member
// is a SPELL, named by its instance ID and the Card.ObjectEpoch it has
// on the stack. MoveCard bumps the epoch on every zone change, so the
// same card cast again is a new object the pin does not match
// (CR 400.7). A stack member never matches a permanent: the battlefield
// pass skips it (affectedPredicate), and only the stack step of the
// layer pass reads it (stackControlPassLocked). Built with
// PinStackObject, never by hand.
//
// Epoch on a BATTLEFIELD member (OnStack false, EnteredAt 0, Unstamped
// false, Epoch above zero) pins the permanent by its ObjectEpoch
// instead of its entry stamp: PinObjectByEpoch. It exists for the one
// pin that has to be taken before the entry stamp is — the permanent a
// stolen permanent spell becomes, re-pinned as it lands and before the
// zone-move event stamps it (ADR 0104, CR 400.7a). An epoch is final
// the moment MoveCard lands the card, and a card that moved from the
// stack has an epoch of at least 1, so zero stays the wildcard.
type AffectedObject struct {
	ID         uuid.UUID `json:"id"`
	EnteredAt  int64     `json:"enteredAt,omitempty"`
	Unstamped  bool      `json:"unstamped,omitempty"`
	Controller uuid.UUID `json:"controller,omitempty"`
	OnStack    bool      `json:"onStack,omitempty"`
	Epoch      int       `json:"epoch,omitempty"`
}

// PinStackObject is the affected-set member for the spell `id` on the
// stack, as the object it is now: its instance plus its ObjectEpoch
// (ADR 0104).
func PinStackObject(id uuid.UUID, epoch int) AffectedObject {
	return AffectedObject{ID: id, OnStack: true, Epoch: epoch}
}

// PinObjectByEpoch is the battlefield member for the permanent `id` as
// the object with ObjectEpoch `epoch` (ADR 0104). `epoch` must be above
// zero; zero would be the wildcard.
func PinObjectByEpoch(id uuid.UUID, epoch int) AffectedObject {
	return AffectedObject{ID: id, Epoch: epoch}
}

// memberMatches reports whether the permanent `target` is the object
// the battlefield member `a` names — by epoch for an epoch pin, by
// entry stamp otherwise. A stack member never matches a permanent.
func memberMatches(a AffectedObject, target *Card) bool {
	if a.OnStack || a.ID != target.InstanceID {
		return false
	}
	if a.Epoch > 0 && a.EnteredAt == 0 && !a.Unstamped {
		return target.ObjectEpoch == a.Epoch
	}
	return entryMatches(a.EnteredAt, a.Unstamped, target.EnteredBattlefieldAt)
}

// PinObject is the affected-set member for the permanent `id` that
// entered the battlefield at `stamp`: pinned to that stamp, or — for an
// unstamped permanent — to being unstamped. Never the wildcard.
func PinObject(id uuid.UUID, stamp int64) AffectedObject {
	return AffectedObject{ID: id, EnteredAt: stamp, Unstamped: stamp == 0}
}

// entryMatches reports whether a permanent whose entry stamp is now
// `stamp` is the object an (enteredAt, unstamped) pin names: an exact
// "still unstamped" when unstamped is set, otherwise the 0 wildcard or
// an exact stamp. The one reading of a pin, shared by the affected set
// and Duration.Pinned.
func entryMatches(enteredAt int64, unstamped bool, stamp int64) bool {
	if unstamped {
		return stamp == 0
	}
	return enteredAt == 0 || stamp == enteredAt
}

// ScopedEffect is a continuous effect created by a resolving spell or
// ability (CR 611.2), as data. See the file comment.
//
// IMMUTABILITY CONTRACT: every field
// is written once at registration and never mutated. Clone copies the
// slice into a fresh backing array and shares the inner slices.
//
// One clarification, for the one record that changes (ADR 0041 P8): a
// ModPreventDamage shield that absorbs damage is REPLACED, never
// edited — the registry slice is rebuilt with a new record at that
// position (fresh Mods, lower Amount), and a spent shield is removed.
// A clone taken before the damage keeps the old record, so an undo
// rewinds the charge.
type ScopedEffect struct {
	// Affected is the CR 611.2c set, locked when the effect began.
	Affected []AffectedObject `json:"affected"`

	// Scope, when set, replaces Affected with a rule read live at
	// every pass (#1571): the record affects whatever the rule matches
	// now, including objects that did not exist when it began. Only
	// for an effect that changes neither characteristics nor control
	// (CR 611.2c): an attack requirement, a block rule, a replacement,
	// or (#1650) a restriction such as Falter's "can't block".
	Scope AffectedScope `json:"scope,omitempty"`

	// Mods are applied each in its own layer, all at Timestamp. One
	// record may span several layers — earthbend is layer 4, 6 and 7b
	// — and that is what makes it ONE effect for CR 613.7.
	Mods []Mod `json:"mods"`

	// Source is the spell or ability's source object, as an identity:
	// what `ControlSource` names for a control change (#930), and what
	// an operator reads. Last-known information is enough.
	Source     ObjectRef `json:"source"`
	SourceName string    `json:"sourceName,omitempty"`

	// Controller is who controlled the source as the effect began —
	// the "you" of the effect, read once (CR 611.2c).
	Controller uuid.UUID `json:"controller,omitempty"`

	// Timestamp is the CR 613.7 timestamp. The two halves of an
	// exchange of control share one (CR 701.12).
	Timestamp int64 `json:"timestamp"`

	// Duration is how long the effect lasts (ADR 0063), swept by
	// `durationExpiredLocked` like every other duration in the game.
	Duration Duration `json:"duration"`

	// Label is human-readable attribution for logs and tests.
	Label string `json:"label,omitempty"`

	// Seq is the record's identity for a reader that has to name it
	// across a pause (tier 3b, ADR 0041 P8): a replacement effect's
	// ReplacementEffectID is minted from it, because a CR 616 prompt
	// holds that ID while the registry shrinks under it (a sweep, a
	// pin collected, a spent shield) and a position would then name a
	// different record. Taken from Game.scopedEffectSeq at registration,
	// and only for a record with a non-layer mod: a layer-only record
	// is never named, and leaving it zero keeps every such record the
	// bytes an earlier v7 binary wrote and reads.
	Seq int64 `json:"seq,omitempty"`
}

// modReader is which part of the engine interprets a kind (ADR 0041
// P8): the layer pass, or — for the tier 3b kinds — the replacement
// gather or the block-rule walk. The layer adapter skips every kind
// that is not its own.
type modReader uint8

const (
	readerLayer modReader = iota
	readerReplacement
	readerBlockRule
	// readerTargeting is the targeting choke point (#1651).
	readerTargeting
	// readerCopy is the layer-1 materialiser (#1593,
	// duration_copy.go): it runs before the layer pass, not in it.
	readerCopy
	// readerText is the layer-3 text-box materialiser (ADR 0160,
	// text_box.go): like readerCopy, it runs before the pass.
	readerText
	// readerRule is a CR 613.11 rules gate (ADR 0107 §5): the damage
	// prevention and redirection gates and the life-gain gate.
	readerRule
)

// modKindSpec is where a kind lives: its reader, and for a layer kind
// its place in the layer system.
type modKindSpec struct {
	reader   modReader
	layer    Layer
	subLayer SubLayer
	removes  bool // CR 613.1f ability removal (ADR 0046)
	// keepsMana narrows the removal to "except mana abilities" (S8-32).
	keepsMana bool
}

// modKinds is the closed vocabulary. A kind missing here is unknown:
// registration refuses it and restore refuses a file naming it.
var modKinds = map[ModKind]modKindSpec{
	ModSetController:    {layer: Layer2Control},
	ModAddTypes:         {layer: Layer4Type},
	ModRemoveTypes:      {layer: Layer4Type},
	ModAddSubtypes:      {layer: Layer4Type},
	ModAllCreatureTypes: {layer: Layer4Type},
	ModSetColors:        {layer: Layer5Color},
	ModAddColors:        {layer: Layer5Color},
	ModAddKeywords:      {layer: Layer6Ability},
	ModRemoveKeywords:   {layer: Layer6Ability},
	// #5948: Shay Cormac's "lose protection and ward" (lose_keyword_families.go).
	ModRemoveKeywordPrefixes: {layer: Layer6Ability},
	ModSuppressWard:          {reader: readerRule},
	ModLoseAllAbilities:      {layer: Layer6Ability, removes: true},
	// S8-32: Town-Razer Tyrant.
	ModLoseAllAbilitiesExceptMana: {layer: Layer6Ability, removes: true, keepsMana: true},
	// #1859: one own row, not every ability, so it is not `removes`.
	ModLoseOwnAbility:   {layer: Layer6Ability},
	ModAddRestrictions:  {layer: Layer6Ability},
	ModSetBasePower:     {layer: Layer7PT, subLayer: SubLayer7B_Set},
	ModSetBaseToughness: {layer: Layer7PT, subLayer: SubLayer7B_Set},
	ModModifyPT:         {layer: Layer7PT, subLayer: SubLayer7C_Modify},
	ModSwitchPT:         {layer: Layer7PT, subLayer: SubLayer7E_Switch},
	// S8-32: "can't be anything other than N/M" (pt_lock.go).
	ModLockPT: {layer: Layer7PT, subLayer: SubLayer7B_Set},
	// #1571
	ModAddAttackRequirement: {layer: Layer6Ability},
	// #3172
	ModAttackPlayerIfAble: {layer: Layer6Ability},
	// #2567: "attacks <that permanent> if able".
	ModAttackPermanentIfAble: {layer: Layer6Ability},
	// #2733
	ModGoad: {layer: Layer6Ability},
	// #1597
	ModAddBlockRequirement: {layer: Layer6Ability},
	// #1715
	ModAddBlockCapacity: {layer: Layer6Ability},
	ModBlockAnyNumber:   {layer: Layer6Ability},
	// #1584, ADR 0093 PR 4
	ModGrantAbilities: {layer: Layer6Ability},
	// ADR 0155 Decision 9 (#3202)
	ModBorrowAbilities: {layer: Layer6Ability},
	// #1879: Veiled Serpent's granted attack restriction.
	ModCantAttackUnlessDefenderControls: {layer: Layer6Ability},
	// #3400: Promise of Loyalty's "can't attack you".
	ModCantAttackPlayer: {layer: Layer6Ability},
	// ADR 0180: Elrond's granted "can't attack its owner".
	ModCantAttackOwner: {layer: Layer6Ability},
	// #1936: Hightide Hermit's "as though it didn't have defender".
	ModWaiveDefender: {layer: Layer6Ability},
	// #5368: Walking Bulwark's "assigns combat damage equal to its toughness".
	ModDamageByToughness: {layer: Layer6Ability},
	// ADR 0109 §1 (#1881): CR 305.7 from a resolved effect.
	ModSetBasicLandTypes: {layer: Layer4Type, removes: true},
	// ADR 0109 §2 (#1604): "loses all land types", Ultima's.
	ModLoseLandTypes: {layer: Layer4Type},
	// Tier 3b (ADR 0041 P8): replacement effects, not layer operations.
	ModPreventCombatDamage: {reader: readerReplacement},
	ModPreventDamage:       {reader: readerReplacement},
	// S82: Soul Echo's "remove an echo counter instead" (budgeted_shields.go).
	ModDamageRemovesCounters:   {reader: readerReplacement},
	ModExileInsteadOfLeaving:   {reader: readerReplacement},
	ModExileInsteadOfGraveyard: {reader: readerReplacement},
	// ADR 0107 §5 (#1880): Flames of the Blood Hand's replacement.
	ModGainNoLife: {reader: readerReplacement},
	// #1997: Hall of Gemstone's "lands tapped for mana produce mana of
	// the chosen color instead" (land_mana_color.go).
	ModLandManaIsColor: {reader: readerReplacement},
	// #6210: Harvest Mage's "one mana of a color of your choice instead".
	ModLandManaOfChosenColor: {reader: readerReplacement},
	// S82: False Dawn's "spells and abilities you control that would add
	// colored mana instead add that much white mana" and its spend grant
	// (mana_color_replacement.go).
	ModManaYouAddIsColor:    {reader: readerReplacement},
	ModSpendColorAsAnyColor: {reader: readerRule},
	// S82: Deep Water's "if you tap a land you control for mana, it
	// produces {U} instead of any other type" (land_mana_type_replacement.go).
	ModLandManaIsTypeForPlayer: {reader: readerReplacement},
	// S82: Johan's "attacking doesn't cause creatures you control to tap
	// this combat" (attacking_doesnt_tap.go).
	ModAttackingDoesntTap: {reader: readerRule},
	// S11-06: Ood Sphere's "can't become tapped unless they're being
	// declared as attackers" (cant_become_tapped.go).
	ModCantBecomeTapped: {reader: readerRule},
	// Pale Moon: nonbasic lands tapped for mana make colourless mana.
	ModNonbasicLandManaColorless: {reader: readerReplacement},
	// Chaos Moon: lands of one type tapped for mana make colourless mana.
	ModLandSubtypeManaColorless: {reader: readerReplacement},
	// Quarum Trench Gnomes: one land's white mana is colourless, indefinitely.
	ModLandManaWhiteToColorless: {reader: readerReplacement},
	// ADR 0108 §4 (#1823): Yawgmoth's Will's replacement.
	ModExileInsteadOfYourGraveyard: {reader: readerReplacement},
	// S82 gap7 batch f044: Yawgmoth's Testament's replacement.
	ModBottomInsteadOfYourGraveyardOrExile: {reader: readerReplacement},
	// Don't Blink: creatures entering from exile are shuffled into their
	// owners' libraries instead.
	ModShuffleInsteadOfEnteringFromExile: {reader: readerReplacement},
	// #6093: Cone of Cold's "until your next turn, creatures your
	// opponents control enter tapped" (scoped_enters_tapped.go).
	ModCreaturesEnterTappedForOpponents: {reader: readerReplacement},
	// #6260: Gather Specimens' "if a creature would enter the battlefield
	// under an opponent's control this turn, it enters under your control
	// instead" (scoped_enters_under_control.go).
	ModCreaturesEnterUnderYourControl: {reader: readerReplacement},
	// #6160: Mystic Reflection's "the next time one or more creatures or
	// planeswalkers enter this turn, they enter as copies".
	ModNextEntersAsCopies: {reader: readerReplacement},
	// S82: Pyramids' "the next time target land would be destroyed this
	// turn, remove all damage marked on it instead"
	// (next_destroy_removes_damage.go).
	ModNextDestroyRemovesDamage: {reader: readerReplacement},
	// #6147: Due Respect's and Nahiri's Lithoforming's "<permanents>
	// enter tapped this turn" (scoped_permanents_enter_tapped.go).
	ModPermanentsEnterTapped: {reader: readerReplacement},
	// #5521: Combine Guildmage's "each creature you control enters with an
	// additional +1/+1 counter this turn" (scoped_creatures_enter_with_counter.go).
	ModCreaturesEnterWithPlusOneCounter: {reader: readerReplacement},
	// ADR 0107 §6 (#1860): the next damage from a source.
	ModPreventNextFromSource: {reader: readerReplacement},
	// ADR 0108 §7 (#1904): a shield against a source that is not one-use.
	ModPreventFromSource: {reader: readerReplacement},
	// ADR 0108 PR 2 (#1890): its combat-only form, a kind of its own so
	// an older binary refuses it.
	ModPreventNextCombatFromSource: {reader: readerReplacement},
	// ADR 0108 §1 (#1886): exile instead if it would die this turn.
	ModExileIfWouldDie: {reader: readerReplacement},
	// Mistcaller: nontoken creatures that weren't cast are exiled as they enter.
	ModExileUncastCreatures: {reader: readerReplacement},
	// Hallowed Moonlight: creatures and creature tokens that weren't cast are exiled as they enter.
	ModExileUncastCreaturesAndTokens: {reader: readerReplacement},
	// ADR 0108 §3 (#1890): damage doubled or tripled this turn.
	ModMultiplyDamage: {reader: readerReplacement},
	// #4468: damage increased by N this turn (add_damage.go).
	ModAddDamage: {reader: readerReplacement},
	// S82: damage set to N this turn (set_damage.go, Equal Treatment).
	ModSetDamage: {reader: readerReplacement},
	// S82: the next damage to a permanent replaced by a body this turn
	// (next_damage_instead.go, Kill-Suit Cultist).
	ModNextDamageInstead: {reader: readerReplacement},
	// ADR 0108 §9 (#1905): damage dealt to something else instead.
	ModRedirectDamage: {reader: readerReplacement},
	// #4307 (ADR 0208, 2026-10-26): a die added to the next roll, and a
	// chooser for the roll to ignore.
	ModRollExtraDieIgnoreOne: {reader: readerReplacement},
	// ADR 0216 slice 5: Probability Flux's every roll one die more, the
	// roller ignoring one (phenomena.go).
	ModEachRollExtraDieIgnoreOne: {reader: readerReplacement},
	// S9-03: The Big Idea's next d6 rolled as two summed (dice_summed.go).
	ModRollTwoSummedNext: {reader: readerReplacement},
	// #5875: the next draw replaced by an impulse exile this turn.
	ModNextDrawExileTopPlay: {reader: readerReplacement},
	// #5641: the next draw replaced by a registered body this turn.
	ModNextDrawInstead: {reader: readerReplacement},
	// S82: Mangara's Tome's next draw replaced from its linked pile.
	ModNextDrawFromLinkedPile: {reader: readerReplacement},
	// #5612: Plagiarize's draws this turn go to its controller.
	ModDrawsGoToController: {reader: readerReplacement},
	ModDrawsDoubled:        {reader: readerReplacement},
	// #4973: Brad Boimler's one more counter of each kind this turn.
	ModOneMoreCounter: {reader: readerReplacement},
	// #5235: Prairie Dog's one more +1/+1 counter this turn.
	ModOneMorePlusOneCounter: {reader: readerReplacement},
	// #5368: Kaya, Geist Hunter's tokens doubled this turn.
	ModMultiplyTokens: {reader: readerReplacement},
	// Crafty Cutpurse: opponents' tokens are created under your control.
	ModRedirectTokens: {reader: readerReplacement},
	// ADR 0107 §5 (#1853, #1880): rules gates.
	ModDamageCantBePrevented:  {reader: readerRule},
	ModDamageCantBeRedirected: {reader: readerRule},
	ModCantGainLife:           {reader: readerRule},
	ModCantLoseLife:           {reader: readerRule},
	ModCantGetPoisonCounters:  {reader: readerRule},
	ModPlayerCantGetCounters:  {reader: readerRule},
	// ADR 0109 §4 (#1895): the land-play gate.
	ModCantPlayLands: {reader: readerRule},
	// #4571: the power-up ban, read by the activation gate.
	ModCantActivatePowerUp: {reader: readerRule},
	// ADR 0066 amendment 2026-10-10 (#2559): the hand ban, read by
	// both the cast gate and the land-play gate.
	ModCantPlayFromHand: {reader: readerRule},
	// S82: Firestorm Phoenix's one revealed, unplayable hand card, read
	// by both gates and the view (hand_card_lock.go).
	ModHandCardLocked: {reader: readerRule},
	// ADR 0066 amendment 2026-10-16 (#1987): the own-graveyard ban,
	// read by both gates.
	ModCantPlayFromOwnGraveyard: {reader: readerRule},
	// S82 OLD batch 573: Conjurer's Ban's named land-play ban.
	ModCantPlayLandsNamed: {reader: readerRule},
	// S8-20: Noyd's Food-token ban, read by the token creation.
	ModPlayerCantCreateTokensOfSubtype: {reader: readerRule},
	// ADR 0109 §4 amendment 2026-10-23 (#1986): an ignored static
	// ability, read by both gates.
	ModIgnoreEffect: {reader: readerRule},
	// S82 (#5458): Guardian Angel's pay-{1} grant (pay_to_prevent.go).
	ModPayToPrevent: {reader: readerRule},
	// ADR 0096 amendment (#2039): the monarch gate.
	ModCantBecomeMonarch: {reader: readerRule},
	// ADR 0032 amendment (#3515): the turn-limited legend-rule exemption.
	ModLegendRuleDoesntApply: {reader: readerRule},
	// ADR 0216 slice 4 (#4870): the entry gate.
	ModCardsCantEnterFromExile: {reader: readerRule},
	// ADR 0216 slice 5: Fixed Point in Time's "if a player would
	// planeswalk as a result of rolling the planar die, chaos ensues
	// instead" (phenomena.go).
	ModPlanarDieWalkIsChaos: {reader: readerRule},
	// GAP7 f218 (ADR 0231): "schemes can't be set in motion this turn"
	// (archenemy_no_schemes.go).
	ModSchemesCantBeSetInMotion: {reader: readerRule},
	// ADR 0146 amendment (#2928): who casts each player's ballot.
	ModVoteChooser: {reader: readerRule},
	// ADR 0108 §2 (#1887): the regeneration gate.
	ModCantBeRegenerated: {reader: readerRule},
	// Debt of Loyalty: the shield's rider.
	ModRegenerationGainsControl: {reader: readerRule},
	// ADR 0187 §4 (#3569): the combat-damage assignment gate.
	ModAssignsNoCombatDamage: {reader: readerRule},
	// #3275: the sacrifice gate.
	ModCantBeSacrificed: {reader: readerRule},
	// #6201: "can't phase out", read by phaseOutSetLocked
	// (phasing_extras.go).
	ModCantPhaseOut: {reader: readerRule},
	// #6239: "adapts as though it had no +1/+1 counters", read by the
	// adapt (adapt_ignores_counters.go).
	ModAdaptIgnoresCounters: {reader: readerRule},
	// #6200: Camouflage's "instead of declaring blockers", read by the
	// declare-blockers step and the block verbs (blocks_by_piles.go).
	ModBlocksByPiles: {reader: readerRule},
	// #5251: Lumbering Laundry's look at face-down creatures, read by
	// the view (face_down_look.go).
	ModLookAtFaceDownCreatures: {reader: readerRule},
	// Tier 3b (ADR 0041 P8): block-rule effects, not layer operations.
	ModCantBeBlockedExceptBy:       {reader: readerBlockRule},
	ModLimitBlockersPerDefender:    {reader: readerBlockRule},
	ModCantBeBlockedByPlayer:       {reader: readerBlockRule},
	ModCantBlockPlayersCreatures:   {reader: readerBlockRule},
	ModCantBeBlockedByPower:        {reader: readerBlockRule},
	ModCantBeBlockedByPowerAtLeast: {reader: readerBlockRule},
	ModCantBeBlockedByTokens:       {reader: readerBlockRule},
	ModCantBeBlockedByColor:        {reader: readerBlockRule},
	ModCantBeBlockedBySubtypes:     {reader: readerBlockRule},
	ModCantBlockSubtypes:           {reader: readerBlockRule},
	ModCantBeBlockedByObject:       {reader: readerBlockRule},
	ModCantBeBlockedByMoreThan:     {reader: readerBlockRule},
	// #1651: "can't have" is a layer-6 record; the waiver is read by
	// targeting.
	ModCantHaveKeywords: {layer: Layer6Ability},
	ModWaiveHexproof:    {reader: readerTargeting},
	// #5635: Autumn Willow's per-player shroud waiver.
	ModWaiveShroud: {reader: readerTargeting},
	// #3860: Vines of Vastwood's "can't be the target of spells or
	// abilities your opponents control this turn".
	ModCantBeTargetedByOpponents: {reader: readerTargeting},
	// #5718: Peace Talks' table-wide bar on spells and activated
	// abilities.
	ModCantBeTargetedBySpellsOrActivated: {reader: readerTargeting},
	// #6263: Autumn's Veil's bar on blue and black spells.
	ModCantBeTargetedBySpellsOfColors: {reader: readerTargeting},
	// Display of Dominance's opponents-only variant of the same bar.
	ModCantBeTargetedByOpponentSpellsOfColors: {reader: readerTargeting},
	// #5948: Tax Collector's timed cost increase, read by the cast pricer
	// (scoped_cost_tax.go).
	ModSpellsCostMoreForOpponents: {reader: readerRule},
	// #5514: Elspeth Conquers Death's chapter II, the same increase for
	// noncreature spells only (scoped_cost_tax.go).
	ModNoncreatureSpellsCostMoreForOpponents: {reader: readerRule},
	// S82 gap8 g003: The Five Stages of Grief's chapter I, the same increase
	// for every caster (scoped_cost_tax.go).
	ModNoncreatureSpellsCostMore: {reader: readerRule},
	// S82 gap8 g003: one draw from the bottom of the library, read by the draw
	// (draw_from_bottom.go).
	ModDrawNextFromBottom: {reader: readerRule},
	// #6093: Commander Liara Portyr's and Will Kenrith's timed reduction
	// (scoped_cost_reduction.go).
	ModSpellsCostLessForPlayer:          {reader: readerRule},
	ModExiledSpellsCostLessForPlayer:    {reader: readerRule},
	ModGraveyardSpellsCostLessForPlayer: {reader: readerRule},
	ModNamedSpellsCostLess:              {reader: readerRule},
	// S82 GAP7 f118: a card's own perpetual cost change (perpetual_cost.go).
	ModPerpetualCostLess: {reader: readerRule},
	ModPerpetualCostMore: {reader: readerRule},
	// S82 GAP8 S8-01: a card's own perpetual mana cost (perpetual_mana_cost.go),
	// read through Card.CurrentManaCost, never by the layer pass.
	ModSetManaCost: {reader: readerRule},
	ModIncorporate: {reader: readerRule},
	// S8-31: Prophet of the Planeswalker's perpetual loyalty-cost addition
	// (perpetual_loyalty_cost.go).
	ModPerpetualLoyaltyCostAdd: {reader: readerRule},
	// S82 #5473: The Dining Car's timed reduction of artifact tokens'
	// activated abilities (scoped_cost_reduction.go).
	ModArtifactTokenAbilitiesCostLess: {reader: readerRule},
	// #1593: layer 1, applied to the printed baseline before the pass.
	ModBecomeCopy: {reader: readerCopy, layer: Layer1Copy},
	// #2562: The Irencrag's "become a legendary Equipment artifact named
	// Everflame, Heroes' Legacy" (become_named.go).
	ModSetName:  {layer: Layer3Text},
	ModLoseName: {layer: Layer3Text},
	// ADR 0160: one half of an exchange of text boxes, applied to the
	// key before the pass (text_box.go).
	ModExchangeText: {reader: readerText, layer: Layer3Text},
	// ADR 0160's 2026-10-15 amendment: one word of one object's text,
	// materialised onto Card.TextWords before the pass (text_words.go).
	ModChangeText: {reader: readerText, layer: Layer3Text},
	ModSetTypes:   {layer: Layer4Type},
	// Origin of Spider-Man's "becomes a legendary … in addition to its
	// other types" (become_named.go).
	ModAddSupertypes: {layer: Layer4Type},
	// #6199: "is no longer snow".
	ModRemoveSupertypes: {layer: Layer4Type},
	// #2144: "becomes a Frog" (set_creature_types.go).
	ModSetCreatureTypes: {layer: Layer4Type},
	// #4072: "isn't a Human" (lose_subtypes.go).
	ModLoseSubtypes: {layer: Layer4Type},
	// #4691: "loses all creature types" (lose_all_creature_types.go).
	ModLoseAllCreatureTypes: {layer: Layer4Type},
	// "You may have this creature assign its combat damage as though it
	// weren't blocked" granted for a duration (assigns_as_unblocked_mod.go).
	ModAssignsAsThoughUnblocked: {layer: Layer6Ability},
	// Outmaneuver: the same with no "you may" (assigns_as_unblocked_mod.go).
	ModMustAssignAsThoughUnblocked: {layer: Layer6Ability},
	// #3398: a duration-bound attack tax, read by the attack pricer.
	ModAttackTax: {reader: readerRule},
	// #5869: its life-priced sibling (Sivitri, Dragon Master).
	ModAttackTaxLife: {reader: readerRule},
	// ADR 0188 Decision 1 (#3559): the skip-your-next-turn debt.
	ModSkipTurns: {reader: readerRule},
	// ADR 0188 Decision 3a (#3563): a step of one extra turn skipped.
	ModSkipExtraTurnStep: {reader: readerRule},
	// ADR 0058 amendment 2026-10-16 (#3995): a player-wide "don't untap
	// during <player>'s next untap step".
	ModSkipNextUntapStep: {reader: readerRule},
	// S79 (#5075): "skips all combat phases of their next turn".
	ModSkipCombatPhases: {reader: readerRule},
	// #5838: "skips their next combat phase" (Blinding Angel).
	ModSkipNextCombatPhase: {reader: readerRule},
	// #6144: "you skip your next untap/draw step" (Avizoa, Ivory Gargoyle).
	ModSkipNextStep: {reader: readerRule},
	// #6218: "during your next untap step, as you untap your
	// permanents, return this land" (Undiscovered Paradise).
	ModReturnAtNextUntap: {reader: readerRule},
	// #6226: "skips each <draw step | main phase | combat phase> this
	// turn" (Fatespinner).
	ModSkipThisTurn: {reader: readerRule},
	// #6244: "the next time you would lose the game this turn, instead
	// …" (Stunning Reversal).
	ModNextLossInstead: {reader: readerRule},
	// S82 OLD b385: "this turn, creatures can't block unless their controller
	// pays {X} for each" (War Cadence), block_tax_this_turn.go.
	ModBlockTaxThisTurn: {reader: readerRule},
	// S82 ATQ: Titania's Song's "If this enchantment leaves the
	// battlefield, this effect continues until end of turn"
	// (static_outlives_source.go).
	ModContinueStatic: {reader: readerContinuedStatic},
}

// KnownModKind reports whether this binary can interpret k.
func KnownModKind(k ModKind) bool {
	_, ok := modKinds[k]
	return ok
}

// ModKinds is the vocabulary, sorted — for tests and diagnostics.
func ModKinds() []ModKind {
	out := make([]ModKind, 0, len(modKinds))
	for k := range modKinds {
		out = append(out, k)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// ---------------------------------------------------------------
// Constructors — what effect code writes
// ---------------------------------------------------------------

// SetControllerMod is "that permanent is controlled by <player>"
// (layer 2, CR 613.1b). Reads Player.
func SetControllerMod(player uuid.UUID) Mod { return Mod{Kind: ModSetController, Player: player} }

// AddTypesMod adds card types in addition to the object's others
// (layer 4). Reads Types.
func AddTypesMod(types ...string) Mod { return Mod{Kind: ModAddTypes, Types: copyStrings(types)} }

// RemoveTypesMod removes card types (layer 4) — Enduring Curiosity's
// "it's not a creature". Reads Types. The subtypes of a removed type go
// too, unless a remaining type also allows them: the layer pass applies
// CR 205.1a to every layer-4 effect (card_type_loss.go, #2041).
func RemoveTypesMod(types ...string) Mod {
	return Mod{Kind: ModRemoveTypes, Types: copyStrings(types)}
}

// AddSubtypesMod adds subtypes in addition to the object's others
// (layer 4) — amass's "it's also an Orc", Kyoshi's Island. Reads
// Subtypes.
func AddSubtypesMod(subtypes ...string) Mod {
	return Mod{Kind: ModAddSubtypes, Subtypes: copyStrings(subtypes)}
}

// SetBasicLandTypesMod is "becomes a Forest" / "becomes the basic land
// type of your choice" (layer 4, CR 305.7, ADR 0109 §1). Reads
// Subtypes; registration refuses an empty list or a type that is not
// one of CR 305.6's five. Each type is written in the rules' spelling
// ("island" is stored "Island").
func SetBasicLandTypesMod(types ...string) Mod {
	out := make([]string, 0, len(types))
	for _, t := range types {
		out = append(out, canonicalBasicLandType(t))
	}
	return Mod{Kind: ModSetBasicLandTypes, Subtypes: out}
}

// canonicalBasicLandType is t in CR 305.6's spelling, or t unchanged
// when it is not a basic land type (so the registration check can name
// it).
func canonicalBasicLandType(t string) string {
	for _, b := range BasicLandTypes {
		if equalFoldASCII(t, b) {
			return b
		}
	}
	return t
}

// landTypesModProblem is the registration and restore check for
// ModSetBasicLandTypes: at least one type, and every one a basic land
// type. CR 305.7 is about the basic land types only; "becomes a Gate"
// is not a thing any card prints, and a record setting one would strip
// the land's mana ability with nothing to replace it. "" when sound.
func landTypesModProblem(m Mod) string {
	if m.Kind != ModSetBasicLandTypes {
		return ""
	}
	if len(m.Subtypes) == 0 {
		return "a setBasicLandTypes mod names no basic land type"
	}
	for _, t := range m.Subtypes {
		if !IsBasicLandType(t) {
			return fmt.Sprintf("a setBasicLandTypes mod names %q, which is not a basic land type", t)
		}
	}
	return ""
}

// LoseLandTypesMod is "loses all land types" (layer 4, ADR 0109 §2):
// every CR 205.3i land type goes, every other subtype stays, and no
// ability is removed. Reads nothing.
func LoseLandTypesMod() Mod { return Mod{Kind: ModLoseLandTypes} }

// AllCreatureTypesMod is "is every creature type" (layer 4,
// Characteristic.AllCreatureTypes).
func AllCreatureTypesMod() Mod { return Mod{Kind: ModAllCreatureTypes} }

// SetColorsMod sets the object's colours (layer 5). Reads Colors;
// an empty list makes it colourless.
func SetColorsMod(colors ...string) Mod { return Mod{Kind: ModSetColors, Colors: copyStrings(colors)} }

// AddColorsMod adds colours in addition to the object's others (layer
// 5, CR 105.3). Reads Colors.
func AddColorsMod(colors ...string) Mod { return Mod{Kind: ModAddColors, Colors: copyStrings(colors)} }

// AddKeywordsMod grants keyword abilities (layer 6) through
// AppendKeywordAbility, so a cumulative keyword stays cumulative and
// any other is not duplicated. Reads Keywords.
func AddKeywordsMod(keywords ...string) Mod {
	return Mod{Kind: ModAddKeywords, Keywords: copyStrings(keywords)}
}

// RemoveKeywordsMod removes keyword abilities (layer 6). Reads
// Keywords.
func RemoveKeywordsMod(keywords ...string) Mod {
	return Mod{Kind: ModRemoveKeywords, Keywords: copyStrings(keywords)}
}

// LoseAllAbilitiesMod is "loses all abilities" (layer 6, a CR 613.1f
// removal — ADR 0046), appending `keep` back as the same effect's
// grant. Reads Keywords.
func LoseAllAbilitiesMod(keep ...string) Mod {
	return Mod{Kind: ModLoseAllAbilities, Keywords: copyStrings(keep)}
}

// LoseAllAbilitiesExceptManaMod is "loses all abilities except mana
// abilities" (layer 6, CR 613.1f; CR 605.1a says which are mana
// abilities): LoseAllAbilitiesMod narrowed as Blood Sun's static is, so
// the object's own mana rows, a basic land type's intrinsic mana
// ability and a mana-only grant survive (S8-32, Town-Razer Tyrant).
func LoseAllAbilitiesExceptManaMod() Mod {
	return Mod{Kind: ModLoseAllAbilitiesExceptMana}
}

// AddRestrictionsMod adds restriction bits (layer 6, ADR 0045). Reads
// Restrictions, and ExtraRestrictions, the second set, which a caller
// sets on the returned Mod (RestrictUntilEOT).
func AddRestrictionsMod(r Restriction) Mod { return Mod{Kind: ModAddRestrictions, Restrictions: r} }

// SetBasePowerMod sets base power (layer 7b). Reads Power.
func SetBasePowerMod(n int) Mod { return Mod{Kind: ModSetBasePower, Power: n} }

// SetBaseToughnessMod sets base toughness (layer 7b). Reads Toughness.
func SetBaseToughnessMod(n int) Mod { return Mod{Kind: ModSetBaseToughness, Toughness: n} }

// AddAttackRequirementMod is a CR 508.1d attack requirement (#1571):
// "attacks … if able" with otherThan uuid.Nil, "attacks a player other
// than otherThan if able" with it set. The requirement is attributed to
// the record's source, so a refusal names the card.
func AddAttackRequirementMod(otherThan uuid.UUID) Mod {
	return Mod{Kind: ModAddAttackRequirement, Player: otherThan}
}

// AttackPlayerIfAbleMod is "attacks `player` this turn if able"
// (#3172, ModAttackPlayerIfAble). Attributed to the record's source, so a
// refusal names the card.
func AttackPlayerIfAbleMod(player uuid.UUID) Mod {
	return Mod{Kind: ModAttackPlayerIfAble, Player: player}
}

// AttackAPlayerAmongIfAbleMod is "attacks a player who <did something>
// this turn if able": an attack requirement obeyed by attacking any one of
// `players` (Felothar, Rights and Wrongs). With no player named it binds
// nothing; build no mod for an empty set.
func AttackAPlayerAmongIfAbleMod(players ...uuid.UUID) Mod {
	return Mod{Kind: ModAttackPlayerIfAble, AnyOf: append([]uuid.UUID(nil), players...)}
}

// AttackPlayerIfAbleAfterTurnMod is AttackPlayerIfAbleMod held back until
// a turn whose Turn.Seq is above `afterTurn` (#5630): pass the current
// Turn.Seq for "during <a player's> NEXT turn", as Taunt's "During target
// player's next turn, creatures that player controls attack you if able"
// does. The record's duration says which turn ends it.
func AttackPlayerIfAbleAfterTurnMod(player uuid.UUID, afterTurn int) Mod {
	return Mod{Kind: ModAttackPlayerIfAble, Player: player, AfterTurn: afterTurn}
}

// AttackPermanentIfAbleMod is "attacks <permanent> if able" (#2567,
// ModAttackPermanentIfAble): obeyed only by attacking that permanent as
// the object `permanent` names, and binding only in a turn whose
// Turn.Seq is above `afterTurn` (pass the current Turn.Seq for "during
// <a player's> next turn"; the record's duration says which turn ends
// it). Attributed to the record's source, so a refusal names the card.
func AttackPermanentIfAbleMod(permanent ObjectRef, afterTurn int) Mod {
	return Mod{Kind: ModAttackPermanentIfAble, Objects: []ObjectRef{permanent}, AfterTurn: afterTurn}
}

// attackPermanentModProblem is the registration and restore check for
// ModAttackPermanentIfAble (#2567): exactly one named permanent and a
// turn stamp that is not negative, and no turn stamp on any other kind
// but ModAttackPlayerIfAble, whose stamp is not negative either (#5630).
// "" when the mod is sound.
func attackPermanentModProblem(m Mod) string {
	if m.Kind == ModAttackPlayerIfAble {
		// #5630: Taunt's "during target player's next turn, creatures
		// that player controls attack you if able" holds the player
		// requirement back to a later turn too.
		if m.AfterTurn < 0 {
			return fmt.Sprintf("an attackPlayerIfAble mod needs a turn stamp of at least 0, got %d", m.AfterTurn)
		}
		return ""
	}
	if m.Kind != ModAttackPermanentIfAble {
		if m.AfterTurn != 0 {
			return fmt.Sprintf("mod %q carries afterTurn, which only attackPermanentIfAble reads", m.Kind)
		}
		return ""
	}
	if len(m.Objects) != 1 || m.Objects[0].ID == uuid.Nil {
		return "an attackPermanentIfAble mod needs exactly one permanent"
	}
	if m.AfterTurn < 0 {
		return fmt.Sprintf("an attackPermanentIfAble mod needs a turn stamp of at least 0, got %d", m.AfterTurn)
	}
	return ""
}

// GoadMod is goad from a resolved ability for as long as its duration
// lasts (#2733, ModGoad): `by` is the goading player.
func GoadMod(by uuid.UUID) Mod { return Mod{Kind: ModGoad, Player: by} }

// AddBlockRequirementMod is a CR 509.1c block requirement (#1597) of
// the given kind. The requirement is attributed to the record's source,
// so a refusal names the card. Registration refuses a kind this binary
// does not know, and so does restore (ErrUnknownEffectKey).
func AddBlockRequirementMod(kind BlockRequirementKind) Mod {
	return Mod{Kind: ModAddBlockRequirement, Text: string(kind)}
}

// AddLureExceptMod is "all creatures <everyone but except> controls able
// to block this creature do so" (#2050): a Lure that spares `except`'s
// creatures — You Look Upon the Tarrasque's "creatures your opponents
// control". Reads Player; a nil player would be an ordinary Lure, which
// is stronger than the printed text, so callers pass the controller.
func AddLureExceptMod(except uuid.UUID) Mod {
	return Mod{Kind: ModAddBlockRequirement, Text: string(BlockRequirementLure), Player: except}
}

// BlocksAttackerMod is "<affected creature> blocks <attacker> this turn
// if able" (#1684): Provoke, Grappling Hook, Turntimber Basilisk. The
// requirement names the attacking OBJECT, so it asks nothing once that
// creature has left the battlefield, even if its card comes back.
func BlocksAttackerMod(attacker ObjectRef) Mod {
	return Mod{Kind: ModAddBlockRequirement, Text: string(BlockRequirementBlocksAttacker), Objects: []ObjectRef{attacker}}
}

// AddBlockCapacityMod is "can block N additional creatures this turn"
// (#1715): N more attackers on top of the one every creature may
// block. Reads Amount; registration refuses N < 1.
func AddBlockCapacityMod(n int) Mod { return Mod{Kind: ModAddBlockCapacity, Amount: n} }

// BlockAnyNumberMod is "can block any number of creatures this turn"
// (#1715).
func BlockAnyNumberMod() Mod { return Mod{Kind: ModBlockAnyNumber} }

// blockCapacityModProblem is the registration and restore check for
// ModAddBlockCapacity: a positive count. "" when the mod is sound. A
// record with none would be an effect that grants nothing, and one
// with a negative count would TAKE capacity, which no card prints.
func blockCapacityModProblem(m Mod) string {
	if m.Kind == ModAddBlockCapacity && m.Amount < 1 {
		return fmt.Sprintf("an addBlockCapacity mod needs an amount of at least 1, got %d", m.Amount)
	}
	return ""
}

// blockRequirementModProblem is the registration check for a
// block-requirement mod: a known kind, and an attacker object exactly
// when the kind names one. "" when the mod is sound.
func blockRequirementModProblem(m Mod) string {
	if m.Kind != ModAddBlockRequirement {
		// ADR 0107 §6: the next-damage shield names its chosen source
		// here (nextFromSourceModProblem checks it).
		// #1946: a ScopeDealtDamageBy record names the dealer here
		// (dealtDamageByScopeProblem checks it).
		// #2567: "attacks <that permanent> if able" names the permanent
		// here (attackPermanentModProblem checks it).
		// #6087: a creaturesExceptObjects restriction names the spared
		// creatures here (exceptObjectsScopeProblem checks it).
		// #6160: Mystic Reflection names the creature to copy and the
		// entry that spent it (nextEntersAsCopiesModProblem checks it).
		// #6218: a returnAtNextUntap record names its permanent here
		// (returnAtNextUntapModProblem checks it).
		// S82: Mangara's Tome names the pile's object here
		// (replacementModProblem checks it).
		if len(m.Objects) != 0 && !isNextFromSourceKind(m.Kind) && m.Kind != ModMultiplyDamage && m.Kind != ModPreventFromSource &&
			m.Kind != ModRedirectDamage && m.Kind != ModCantBeRegenerated && m.Kind != ModExileIfWouldDie &&
			m.Kind != ModAttackPermanentIfAble && m.Kind != ModCantBeBlockedByObject && m.Kind != ModCantBeBlockedExceptBy &&
			m.Kind != ModAddRestrictions && m.Kind != ModNextEntersAsCopies && m.Kind != ModReturnAtNextUntap &&
			m.Kind != ModNextDrawFromLinkedPile &&
			// S82: Firestorm Phoenix's record names the hand card it locks.
			m.Kind != ModHandCardLocked &&
			// S82: Soul Echo's record names the permanent whose counters it spends.
			m.Kind != ModDamageRemovesCounters &&
			// S82: Johan's record names the permanent that must be untapped.
			m.Kind != ModAttackingDoesntTap &&
			// S11-06: Ood Sphere's record names the creatures it holds.
			m.Kind != ModCantBecomeTapped {
			return fmt.Sprintf("mod %q names objects, which only a blocksAttacker requirement reads", m.Kind)
		}
		return ""
	}
	kind := BlockRequirementKind(m.Text)
	if !KnownBlockRequirementKind(kind) {
		return fmt.Sprintf("names unknown block requirement %q", m.Text)
	}
	names := len(m.Objects) == 1 && m.Objects[0].ID != uuid.Nil
	if (kind == BlockRequirementBlocksAttacker) != names {
		return fmt.Sprintf("block requirement %q needs one attacking object exactly when it is blocksAttacker", m.Text)
	}
	if kind != BlockRequirementBlocksAttacker && len(m.Objects) != 0 {
		return fmt.Sprintf("block requirement %q names objects it does not read", m.Text)
	}
	if m.Player != uuid.Nil && kind != BlockRequirementLure {
		return fmt.Sprintf("block requirement %q names a player, which only a lure reads (#2050)", m.Text)
	}
	return ""
}

// GrantAbilitiesMod is "gains '<ability>'" (layer 6, ADR 0093 PR 4):
// each affected object gets the named catalog bundles, with the
// record's source as the grantor. Reads Grants. Keys are stored in
// GrantKey form; an empty key is dropped, and a mod with no key left
// is refused at registration.
func GrantAbilitiesMod(keys ...string) Mod {
	out := make([]string, 0, len(keys))
	for _, k := range keys {
		if k = GrantKey(k); k != "" {
			out = append(out, k)
		}
	}
	return Mod{Kind: ModGrantAbilities, Grants: out}
}

// CantAttackUnlessDefenderControlsMod is "can't attack unless defending
// player controls <any of qs>" from a resolved effect (#1879). Reads
// Queries; registration refuses a mod with none.
func CantAttackUnlessDefenderControlsMod(qs ...PermanentQuery) Mod {
	return Mod{Kind: ModCantAttackUnlessDefenderControls, Queries: clonePermanentQueries(qs)}
}

// CantAttackPlayerMod is "can't attack <player> or planeswalkers they
// control" from a resolved effect (#3400). Reads Player.
func CantAttackPlayerMod(player uuid.UUID) Mod {
	return Mod{Kind: ModCantAttackPlayer, Player: player}
}

// The Amount bits of a ModCantAttackPlayer. Zero is "<player> or
// planeswalkers they control", given as an ability of the record's source.
const (
	// cantAttackPlayerAndPermanents also closes the battles the player
	// controls (CantAttackPlayerOrPermanentsMod).
	cantAttackPlayerAndPermanents = 1
	// cantAttackPlayerByEffect marks the restriction as an effect of a
	// resolved ability and not an ability the creature has
	// (CantAttackPlayerThisCombatMod, #5897), so a later "loses all
	// abilities" leaves it (AttackTargetRestriction.NotAnAbility).
	cantAttackPlayerByEffect = 2
)

// CantAttackPlayerOrPermanentsMod is "can't attack you or a permanent you
// control" from a resolved effect (Immortal Obligation, CR 508.1c): the
// player, the planeswalkers they control and the battles they control.
// Reads Player.
func CantAttackPlayerOrPermanentsMod(player uuid.UUID) Mod {
	return Mod{Kind: ModCantAttackPlayer, Player: player, Amount: cantAttackPlayerAndPermanents}
}

// CantAttackPlayerByEffectMod is "<this creature> can't attack <player> or
// planeswalkers they control" as the effect of a resolved ability on the
// creature it names (Chaos Dragon's "this creature can't attack those
// players or planeswalkers they control this combat", #5897, CR 508.1c,
// 611.2a). It is CantAttackPlayerMod, except that the restriction is not
// an ability the creature gains: the record's source may be the creature
// itself and a later "loses all abilities" (CR 613.1f) still leaves it.
// Reads Player.
func CantAttackPlayerByEffectMod(player uuid.UUID) Mod {
	return Mod{Kind: ModCantAttackPlayer, Player: player, Amount: cantAttackPlayerByEffect}
}

// CantAttackOwnerMod is "gains 'This creature can't attack its owner'"
// from a resolved effect (ADR 0180 decision 6).
func CantAttackOwnerMod() Mod {
	return Mod{Kind: ModCantAttackOwner}
}

// CantAttackOwnerByEffectMod is "<it> can't attack its owner" as the
// effect of a resolved ability rather than an ability the creature gains
// (Captain's "Until end of turn, it gains haste and can't attack its
// owner", S7-21): CantAttackOwnerMod with the cantAttackPlayerByEffect
// bit, so a later "loses all abilities" (CR 613.1f) leaves it, as
// CantAttackPlayerByEffectMod's does.
func CantAttackOwnerByEffectMod() Mod {
	return Mod{Kind: ModCantAttackOwner, Amount: cantAttackPlayerByEffect}
}

// DamageByToughnessMod is "assigns combat damage equal to its toughness
// rather than its power" from a resolved effect (#5368).
func DamageByToughnessMod() Mod {
	return Mod{Kind: ModDamageByToughness}
}

// WaiveDefenderMod is "can attack as though it didn't have defender"
// from a resolved effect, for every target (#1936).
func WaiveDefenderMod() Mod {
	return Mod{Kind: ModWaiveDefender}
}

// defenderControlsModProblem is the registration and restore check for
// ModCantAttackUnlessDefenderControls: at least one query, since a
// restriction that asks for nothing would refuse every target. "" when
// the mod is sound.
func defenderControlsModProblem(m Mod) string {
	if m.Kind == ModCantAttackUnlessDefenderControls && len(m.Queries) == 0 {
		return "a cantAttackUnlessDefenderControls mod names no permanent"
	}
	// #3400: a restriction naming nobody would refuse nothing.
	if m.Kind == ModCantAttackPlayer && m.Player == uuid.Nil {
		return "a cantAttackPlayer mod names no player"
	}
	return ""
}

// SetBasePTMods is "has base power and toughness P/T" — both 7b
// halves.
func SetBasePTMods(power, toughness int) []Mod {
	return []Mod{SetBasePowerMod(power), SetBaseToughnessMod(toughness)}
}

// ModifyPTMod is "gets +P/+T" (layer 7c). Reads Power and Toughness;
// negative values shrink.
func ModifyPTMod(power, toughness int) Mod {
	return Mod{Kind: ModModifyPT, Power: power, Toughness: toughness}
}

// SwitchPTMod is "switch its power and toughness" (layer 7d, CR
// 613.4d). Reads nothing.
func SwitchPTMod() Mod { return Mod{Kind: ModSwitchPT} }

// ---------------------------------------------------------------
// Registration
// ---------------------------------------------------------------

// PinnedObjectsLocked returns the affected set for the given
// battlefield permanents, each keyed on the entry stamp it carries
// now (PinObject: an unstamped permanent is pinned exactly, not as the
// wildcard — #1558). IDs not on the battlefield are skipped, so the
// result may be empty. Caller must hold g.mu.
func (g *Game) PinnedObjectsLocked(ids ...uuid.UUID) []AffectedObject {
	out := make([]AffectedObject, 0, len(ids))
	for _, id := range ids {
		if c, ok := g.battlefieldCardLocked(id); ok {
			out = append(out, PinObject(id, c.EnteredBattlefieldAt))
		}
	}
	return out
}

// RegisterScopedEffectForEffect installs a data-backed continuous
// effect and bumps the layer version so the next recompute applies it.
// It reports false, having registered nothing, when there is nothing
// to affect or nothing to do.
//
// `sourceID` names the spell or ability's source; it is looked up for
// its identity, name and controller, and a miss stores the bare ID.
//
// It PANICS on a mod kind this binary does not know: that is a
// programming error in the caller, caught by the first test that
// exercises it, and never a state a player can reach.
//
// Caller must hold g.mu (write). Effects call this from inside the
// resolution frame, which already holds it.
func (g *Game) RegisterScopedEffectForEffect(sourceID uuid.UUID, affected []AffectedObject, mods []Mod, d Duration, label string) bool {
	return g.registerScopedEffectLocked(sourceID, affected, mods, d, label, timeNowUnixNano())
}

// registerScopedEffectLocked is the shared body with the CR 613.7
// timestamp passed in — chosen rather than read only for the two
// halves of an exchange (CR 701.12). Caller must hold g.mu (write).
func (g *Game) registerScopedEffectLocked(sourceID uuid.UUID, affected []AffectedObject, mods []Mod, d Duration, label string, ts int64) bool {
	if len(affected) == 0 || len(mods) == 0 {
		return false
	}
	// #6203: "other players can't gain control of" (Guardian Beast). A
	// control change the bar forbids does nothing, whichever card asked
	// for it.
	if g.controlChangeBarredLocked(affected, mods) {
		return false
	}
	// CR 801.10 (#9146): "all creatures get -X/-X" affects only what the
	// resolving spell or ability's controller can reach. The set is
	// locked now (CR 611.2c), so the range is applied to it once, here.
	if affected = g.affectedWithinInfluenceLocked(affected); len(affected) == 0 {
		return false
	}
	return g.appendScopedEffectLocked(sourceID, affected, ScopeNone, uuid.Nil, mods, d, label, ts)
}

// RegisterScopedRuleEffectForEffect installs a record whose affected
// set is a live RULE (AffectedScope) rather than a locked set of
// objects — CR 611.2c's "modifies the rules of the game" case, #1571.
// `controller` is the effect's "you" (the controller of the resolving
// spell or ability), which the scope reads. Reports false, registering
// nothing, for an unknown scope or no mods.
//
// Caller must hold g.mu (write).
func (g *Game) RegisterScopedRuleEffectForEffect(sourceID uuid.UUID, scope AffectedScope, controller uuid.UUID, mods []Mod, d Duration, label string) bool {
	if scope == ScopeNone || !KnownAffectedScope(scope) || len(mods) == 0 {
		return false
	}
	// #1650: a scope that reads a layer result (flying, a card type)
	// takes only a mod the post-layer fold applies. A layer mod would
	// read the characteristic half-way through the pass.
	panicOnLayerModUnderLayerScope(scope, mods, label)
	return g.appendScopedEffectLocked(sourceID, nil, scope, controller, mods, d, label, timeNowUnixNano())
}

// appendScopedEffectLocked is the one body both registrations share.
// A non-nil `controller` overrides the one read off the source.
//
// Caller must hold g.mu (write).
func (g *Game) appendScopedEffectLocked(sourceID uuid.UUID, affected []AffectedObject, scope AffectedScope, controller uuid.UUID, mods []Mod, d Duration, label string, ts int64) bool {
	// S9-21: Surprise, Nerd! turns an until-end-of-turn pump into a
	// shrink as it is created (inverted_pumps.go).
	mods = g.invertedPumpsLocked(mods, d)
	g.appendBuiltScopedEffectLocked(g.buildScopedEffectLocked(sourceID, affected, scope, controller, mods, d, label, ts))
	return true
}

// appendBuiltScopedEffectLocked mints the record's Seq (a record with a
// non-layer mod is named, so a pause can hold its identity) and puts it
// on the registry. It is the second half of appendScopedEffectLocked and
// the way a record built earlier joins the registry later: an extra
// turn's deferred effects (ExtraTurn.Effects) are built when the card
// resolves and registered when that turn begins (ADR 0188 Decision 3b).
//
// Caller must hold g.mu (write).
func (g *Game) appendBuiltScopedEffectLocked(e ScopedEffect) {
	if scopedModsAreNamed(e.Mods) {
		g.scopedEffectSeq++
		e.Seq = g.scopedEffectSeq
	}
	g.ScopedEffects = append(g.ScopedEffects, e)
	g.layerVersion.Add(1)
}

// scopedModsAreNamed reports whether a record carrying these mods is
// given a Seq: any mod read by something other than the layer pass, the
// copy fold or the text pass.
func scopedModsAreNamed(mods []Mod) bool {
	for _, m := range mods {
		if r := modKinds[m.Kind].reader; r != readerLayer && r != readerCopy && r != readerText {
			return true
		}
	}
	return false
}

// buildScopedEffectLocked validates and builds a record without
// registering it: every check appendScopedEffectLocked has always made
// (an unknown kind, a malformed mod, a duration restore would refuse
// all panic, as programming errors caught by the first test), and the
// source's epoch, name and controller read now. The record has no Seq
// yet. A non-nil `controller` overrides the one read off the source.
//
// Caller must hold g.mu (read or write).
func (g *Game) buildScopedEffectLocked(sourceID uuid.UUID, affected []AffectedObject, scope AffectedScope, controller uuid.UUID, mods []Mod, d Duration, label string, ts int64) ScopedEffect {
	for _, m := range mods {
		if !KnownModKind(m.Kind) {
			panic(fmt.Sprintf("game: scoped effect %q uses unknown mod kind %q", label, m.Kind))
		}
		if m.Kind == ModGrantAbilities && len(m.Grants) == 0 {
			panic(fmt.Sprintf("game: scoped effect %q grants no ability bundle", label))
		}
		if problem := blockRequirementModProblem(m); problem != "" {
			panic(fmt.Sprintf("game: scoped effect %q %s", label, problem))
		}
		if problem := replacementModProblem(m); problem != "" {
			panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
		}
		if problem := nextFromSourceModProblem(m); problem != "" {
			panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
		}
		if problem := multiplyDamageModProblem(m); problem != "" {
			panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
		}
		if problem := blockRuleModProblem(m); problem != "" {
			panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
		}
		if problem := hexproofModProblem(m); problem != "" {
			panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
		}
		if problem := lockPTModProblem(m); problem != "" {
			panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
		}
		if problem := loseKeywordFamiliesModProblem(m); problem != "" {
			panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
		}
		if problem := scopedCostTaxModProblem(m); problem != "" {
			panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
		}
		if problem := scopedCostReductionModProblem(m); problem != "" {
			panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
		}
		if problem := copyModProblem(m); problem != "" {
			panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
		}
		if problem := blockCapacityModProblem(m); problem != "" {
			panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
		}
		if problem := defenderControlsModProblem(m); problem != "" {
			panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
		}
		if problem := handCardLockModProblem(m); problem != "" {
			panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
		}
		if problem := landTypesModProblem(m); problem != "" {
			panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
		}
		if problem := followUpModProblem(m); problem != "" {
			panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
		}
		if problem := redirectDamageModProblem(m); problem != "" {
			panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
		}
		if problem := loseOwnAbilityModProblem(m); problem != "" {
			panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
		}
		if problem := becomeNamedModProblem(m); problem != "" {
			panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
		}
		if problem := setCreatureTypesModProblem(m); problem != "" {
			panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
		}
		if problem := loseSubtypesModProblem(m); problem != "" {
			panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
		}
		if problem := textBoxModProblem(m); problem != "" {
			panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
		}
		if problem := textWordsModProblem(m); problem != "" {
			panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
		}
		if problem := attackTaxModProblem(m); problem != "" {
			panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
		}
		if problem := borrowModProblem(m); problem != "" {
			panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
		}
		if problem := skipTurnsModProblem(m); problem != "" {
			panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
		}
		if problem := skipExtraTurnStepModProblem(m); problem != "" {
			panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
		}
		if problem := skipNextUntapStepModProblem(m); problem != "" {
			panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
		}
		if problem := exileLinkedModProblem(m); problem != "" {
			panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
		}
		if problem := skipCombatPhasesModProblem(m); problem != "" {
			panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
		}
		if problem := skipNextCombatPhaseModProblem(m); problem != "" {
			panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
		}
		if problem := skipNextStepModProblem(m); problem != "" {
			panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
		}
		if problem := returnAtNextUntapModProblem(m); problem != "" {
			panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
		}
		if problem := skipThisTurnModProblem(m); problem != "" {
			panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
		}
		if problem := blockTaxThisTurnModProblem(m); problem != "" {
			panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
		}
		if problem := nextLossInsteadModProblem(m); problem != "" {
			panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
		}
		if problem := attackPermanentModProblem(m); problem != "" {
			panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
		}
	}
	if problem := stackPinProblem(affected, mods); problem != "" {
		panic(fmt.Sprintf("game: scoped effect %q %s", label, problem))
	}
	if problem := recipientFilterScopeProblem(scope, mods); problem != "" {
		panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
	}
	if problem := dealtDamageByScopeProblem(scope, mods); problem != "" {
		panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
	}
	if problem := exceptObjectsScopeProblem(scope, mods); problem != "" {
		panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
	}
	// #6237: a query-filtered record carries one addRestrictions mod per
	// filter, each with at least one query (scope_matching.go).
	if problem := matchingScopeProblem(scope, mods); problem != "" {
		panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
	}
	// S82: a continued static names one catalog key, under its own scope
	// (static_outlives_source.go).
	if problem := continueStaticModProblem(scope, mods); problem != "" {
		panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
	}
	// ADR 0109 Shared machinery 2: a duration restore would refuse is a
	// programming error at registration, caught by the first test.
	if problem := d.Problem(); problem != "" {
		panic(fmt.Sprintf("game: scoped effect %q: %s", label, problem))
	}
	e := ScopedEffect{
		Affected:  append([]AffectedObject(nil), affected...),
		Scope:     scope,
		Mods:      cloneMods(mods),
		Source:    ObjectRef{ID: sourceID},
		Timestamp: ts,
		Duration:  d,
		Label:     label,
	}
	if src, ok := g.LookupCardForEffect(sourceID); ok {
		e.Source.Epoch = src.ObjectEpoch
		e.SourceName = src.Name
		e.Controller = src.Controller
	}
	if controller != uuid.Nil {
		e.Controller = controller
	}
	return e
}

func cloneMods(mods []Mod) []Mod {
	if len(mods) == 0 {
		return nil
	}
	out := make([]Mod, len(mods))
	for i, m := range mods {
		m.Types = copyStrings(m.Types)
		m.Subtypes = copyStrings(m.Subtypes)
		m.Colors = copyStrings(m.Colors)
		m.Keywords = copyStrings(m.Keywords)
		m.Supertypes = copyStrings(m.Supertypes)
		m.Grants = copyStrings(m.Grants)
		m.Borrows = append([]LentRow(nil), m.Borrows...)
		m.Unautomated = append([]LentRow(nil), m.Unautomated...)
		m.Objects = append([]ObjectRef(nil), m.Objects...)
		m.To = append([]ObjectRef(nil), m.To...)
		m.Queries = clonePermanentQueries(m.Queries)
		m.Match = clonePermanentQueries(m.Match)
		m.SourceFilter = cloneSourceFilters(m.SourceFilter)
		m.RecipientFilter = cloneRecipientFilters(m.RecipientFilter)
		m.Copy = clonePrintedValuesSlice(m.Copy)
		m.TextBox = cloneTextBoxSlice(m.TextBox)
		m.Words = cloneTextWordChanges(m.Words)
		out[i] = m
	}
	return out
}

// cloneScopedEffects copies the registry into a fresh backing array.
// Entries are immutable, so their inner slices are shared, exactly as
// every other duration registry clone does.
func cloneScopedEffects(in []ScopedEffect) []ScopedEffect {
	if len(in) == 0 {
		return nil
	}
	out := make([]ScopedEffect, len(in))
	copy(out, in)
	return out
}

// ---------------------------------------------------------------
// Sweep
// ---------------------------------------------------------------

// sweepScopedEffectsLocked drops records whose duration has run out,
// through the one function that decides what a duration means. Same
// fresh-slice rule as every duration sweep, for the same reason:
// the backing array is shared with every undo snapshot.
//
// Returns whether it dropped anything; the caller bumps the layer
// version. Caller must hold g.mu.
func (g *Game) sweepScopedEffectsLocked(endOfTurn bool) bool {
	if len(g.ScopedEffects) == 0 {
		return false
	}
	kept := make([]ScopedEffect, 0, len(g.ScopedEffects))
	for _, e := range g.ScopedEffects {
		if !g.durationExpiredLocked(e.Duration, endOfTurn) {
			kept = append(kept, e)
		}
	}
	if len(kept) == len(g.ScopedEffects) {
		return false
	}
	if len(kept) == 0 {
		kept = nil
	}
	g.ScopedEffects = kept
	return true
}

// ---------------------------------------------------------------
// The layer-pass adapter
// ---------------------------------------------------------------

// scopedEffectContinuousEffectsLocked adapts every live record into
// one ContinuousEffect per mod. The closures are built here, by the
// running binary, from the record's data — so they are REBUILT on
// every pass and never persisted, which is the whole point.
//
// MEMOISED (#1558). Rebuilding a stub source, a predicate and one
// closure per mod on every recompute cost 100 records on one creature
// about 300 allocations per pass over the legacy closure statics they
// replace — before tier 3a moves Giant Growth and crew onto this path.
// The adaptation depends on nothing but the records (every closure
// reads the board it is handed at call time), so the output is reused
// for as long as the registry holds the same records in the same
// order: see scopedEffectAdapterMemo for what "the same" means and why
// it is record identity rather than the layer version.
//
// The slice returned is capped at its length, so a caller that appends
// to it — activeStaticAbilitiesLocked does — copies rather than
// writing into the memo's backing array.
//
// Caller must hold g.mu in write mode (the recompute pass does).
func (g *Game) scopedEffectContinuousEffectsLocked() []ContinuousEffect {
	if len(g.ScopedEffects) == 0 {
		g.scopedEffectMemo = scopedEffectAdapterMemo{}
		return nil
	}
	if !g.scopedEffectMemo.matches(g.ScopedEffects) {
		g.scopedEffectMemo = scopedEffectAdapterMemo{
			keys:    scopedEffectKeys(g.ScopedEffects),
			effects: adaptScopedEffects(g.ScopedEffects),
		}
	}
	out := g.scopedEffectMemo.effects
	return out[:len(out):len(out)]
}

// scopedEffectAdapterMemo is the adapter's output and the identity of
// every record it was built from, position by position.
//
// WHY IDENTITY AND NOT layerVersion. The layer version is bumped by
// every registration and sweep, but it is not monotone: an undo stores
// the snapshot's version plus one (restoreFromLocked), so the same
// number can name two different registries, and a memo keyed on it
// could hand back a record the undo took away. A record's identity
// cannot collide that way. Records are immutable once registered and
// every registration and restore allocates its Mods afresh
// (cloneMods, deepCopyScopedEffects), so &Mods[0] names one record for
// as long as anything points at it — and the memo's own key keeps it
// alive, so the address cannot be reused while the memo holds it.
// Clone shares the inner slices, which is fine: the same address is
// the same immutable record, in either game.
//
// A cloned Game does not copy the memo (cloneLocked lists its fields
// and this is not one of them), and nothing mutates a memo in place —
// a rebuild assigns new slices — so two games can never write through
// a shared one.
type scopedEffectAdapterMemo struct {
	keys    []scopedEffectMemoKey
	effects []ContinuousEffect
}

// scopedEffectMemoKey is one record's identity. The pointers do the
// work; the scalars are the fields the adapter reads that are not
// behind them, compared so a key is never trusted on the pointers
// alone.
type scopedEffectMemoKey struct {
	mods       *Mod
	affected   *AffectedObject
	nMods      int
	nAffected  int
	scope      AffectedScope
	controller uuid.UUID
	source     uuid.UUID
	sourceName string
	timestamp  int64
}

func scopedEffectKeyOf(e *ScopedEffect) scopedEffectMemoKey {
	k := scopedEffectMemoKey{
		nMods:      len(e.Mods),
		nAffected:  len(e.Affected),
		scope:      e.Scope,
		controller: e.Controller,
		source:     e.Source.ID,
		sourceName: e.SourceName,
		timestamp:  e.Timestamp,
	}
	if len(e.Mods) > 0 {
		k.mods = &e.Mods[0]
	}
	if len(e.Affected) > 0 {
		k.affected = &e.Affected[0]
	}
	return k
}

func scopedEffectKeys(records []ScopedEffect) []scopedEffectMemoKey {
	out := make([]scopedEffectMemoKey, len(records))
	for i := range records {
		out[i] = scopedEffectKeyOf(&records[i])
	}
	return out
}

// matches reports whether the memo was built from exactly these
// records, in this order.
func (m *scopedEffectAdapterMemo) matches(records []ScopedEffect) bool {
	if m.keys == nil || len(m.keys) != len(records) {
		return false
	}
	for i := range records {
		if m.keys[i] != scopedEffectKeyOf(&records[i]) {
			return false
		}
	}
	return true
}

// adaptScopedEffects is the adaptation itself: one ContinuousEffect
// per mod, every closure built from the record's data.
func adaptScopedEffects(records []ScopedEffect) []ContinuousEffect {
	n := 0
	for i := range records {
		n += len(records[i].Mods)
	}
	out := make([]ContinuousEffect, 0, n)
	for i := range records {
		e := records[i]
		// A stub source: the one reader is setController's
		// ControlSource, which wants the instance ID.
		src := &Card{InstanceID: e.Source.ID, Name: e.SourceName, Controller: e.Controller}
		applies := affectedPredicate(e.Affected)
		if e.Scope != ScopeNone {
			applies = scopePredicate(e.Scope, e.Controller)
		}
		for _, m := range e.Mods {
			if m.Kind == ModContinueStatic {
				// A departed source's static, row by row
				// (static_outlives_source.go).
				out = append(out, continuedStaticEffects(e, m)...)
				continue
			}
			spec, ok := modKinds[m.Kind]
			if !ok || spec.reader != readerLayer {
				// Unknown: unreachable, since registration and restore
				// both refuse it. Not a layer kind: the replacement
				// gather reads it (scoped_replacements.go).
				continue
			}
			if foldedAfterLayers(e.Scope, m.Kind) {
				// #1650: a live-rule restriction is applied once the
				// pass is over (foldRuleScopedRestrictionsLocked).
				continue
			}
			apply := modApply(m)
			if m.Kind == ModBorrowAbilities {
				// ADR 0155 Decision 9: the captured rows, written in
				// this record's timestamp slot.
				apply = borrowModApply(m, e.Label)
			}
			out = append(out, staticContinuousEffect{
				ability: StaticAbility{
					Layer:            spec.layer,
					SubLayer:         spec.subLayer,
					RemovesAbilities: spec.removes,
					// S8-32: "except mana abilities".
					KeepsManaAbilities: spec.keepsMana,
					AppliesTo:          applies,
					Apply:              apply,
					// ModGrantAbilities (ADR 0093 PR 4): the same
					// declaration a granting static makes, so the
					// engine writes the grant in this slot with the
					// record's source as the grantor. Nil for every
					// other kind.
					GrantAbilities: m.Grants,
				},
				source:    src,
				timestamp: e.Timestamp,
				lockedSet: e.Scope == ScopeNone,
			})
		}
	}
	return out
}

// affectedPredicate is the AppliesTo for a pinned set.
func affectedPredicate(set []AffectedObject) func(*Card, *Game, *Card) bool {
	return func(target *Card, _ *Game, _ *Card) bool {
		if target == nil {
			return false
		}
		for _, a := range set {
			// A stack member names a spell, and this pass is asking
			// about a permanent (ADR 0104).
			if !memberMatches(a, target) {
				continue
			}
			if a.Controller != uuid.Nil && target.Controller != a.Controller {
				continue
			}
			return true
		}
		return false
	}
}

// scopePredicate is the AppliesTo for a live-rule record (#1571). An
// unknown scope matches nothing — unreachable, since registration and
// restore both refuse one.
func scopePredicate(scope AffectedScope, controller uuid.UUID) func(*Card, *Game, *Card) bool {
	switch scope {
	case ScopeOpponentsCreatures, ScopeOpponentsAndTheirCreatures:
		return func(target *Card, g *Game, _ *Card) bool {
			return target != nil && target.IsCreature() && g.IsOpponent(controller, target.Controller)
		}
	case ScopeYourPermanents:
		return func(target *Card, _ *Game, _ *Card) bool {
			return target != nil && target.Controller == controller
		}
	case ScopeYourCreatures:
		return func(target *Card, _ *Game, _ *Card) bool {
			return target != nil && target.IsCreature() && target.Controller == controller
		}
	case ScopeCreaturesWithoutFlying:
		return func(target *Card, _ *Game, _ *Card) bool {
			return target != nil && target.IsCreature() && !HasKeyword(target, "flying")
		}
	case ScopeCreatures:
		return func(target *Card, _ *Game, _ *Card) bool {
			return target != nil && target.IsCreature()
		}
	case ScopeCreaturesThatArentLands:
		return func(target *Card, _ *Game, _ *Card) bool {
			return target != nil && target.IsCreature() && !target.IsLand()
		}
	case ScopeCreaturesPowerThreeOrLess:
		return func(target *Card, _ *Game, _ *Card) bool {
			return target != nil && target.IsCreature() && target.CurrentPower() <= 3
		}
	case ScopeCreaturesOddManaValue, ScopeCreaturesEvenManaValue:
		wantOdd := scope == ScopeCreaturesOddManaValue
		return func(target *Card, g *Game, _ *Card) bool {
			if target == nil || g == nil || !target.IsCreature() {
				return false
			}
			mv, ok := g.ManaValueForEffect(*target)
			return ok && (mv%2 != 0) == wantOdd
		}
	}
	// ScopeGame names no object, so it matches none.
	return func(*Card, *Game, *Card) bool { return false }
}

// foldedAfterLayers reports whether a record's mod is applied by
// foldRuleScopedRestrictionsLocked rather than in its layer bucket: a
// restriction whose affected set is a live rule (#1650).
func foldedAfterLayers(scope AffectedScope, kind ModKind) bool {
	if scope == ScopeNone {
		return false
	}
	// Walking Desecration (scope_matching.go): an attack requirement over a
	// query-filtered set reads the finished creature types too.
	return kind == ModAddRestrictions || (kind == ModAddAttackRequirement && scopeMatchesQueries(scope))
}

// foldRuleScopedRestrictionsLocked applies every live-rule restriction
// record once the layer pass is over (#1650). Two examples are Falter's
// "creatures without flying can't block this turn" and Glaring
// Spotlight's "creatures you control … can't be blocked this turn".
//
// WHY THE SET IS LIVE. CR 611.2c locks the affected set of an effect
// from a resolving spell or ability only when the effect changes
// characteristics or control. "Can't block" and "can't be blocked"
// change neither, and CR 613 gives a restriction no layer at all
// (restrictions.go). So the effect reaches a creature that arrives,
// becomes a creature, or loses flying after the spell resolved, and
// stops reaching one that gains flying. A pinned record (`Affected`,
// the single-target RestrictUntilEOT) is a different effect, "target
// creature can't block", and stays in its layer.
//
// WHY AFTER THE PASS. The scope reads the object's FINISHED
// characteristics. "Without flying" is a layer-6 result, and a layer-6
// bucket sorted by timestamp would ask the question before a
// later-timestamped flying grant had applied. Restriction bits are only
// ever OR'd in and no layer reads them, so applying them after layer 7
// changes nothing else. The records are read afresh on every pass and
// hold no closure, so undo and a restore point carry them as data.
//
// Caller must hold g.mu in write mode (the layer pass does).
func (g *Game) foldRuleScopedRestrictionsLocked() {
	if g.Battlefield == nil {
		return
	}
	for i := range g.ScopedEffects {
		e := &g.ScopedEffects[i]
		if e.Scope == ScopeNone {
			continue
		}
		var bits Restriction
		var extra ExtraRestriction
		var reqs []AttackRequirement
		for _, m := range e.Mods {
			if !foldedAfterLayers(e.Scope, m.Kind) {
				continue
			}
			if m.Kind == ModAddAttackRequirement {
				reqs = append(reqs, AttackRequirement{OtherThan: m.Player, Source: e.Source.ID, SourceName: e.SourceName})
				continue
			}
			bits |= m.Restrictions
			extra |= m.ExtraRestrictions
		}
		if bits == 0 && extra == 0 && len(reqs) == 0 {
			continue
		}
		applies := scopePredicate(e.Scope, e.Controller)
		switch {
		case e.Scope == ScopeCreaturesExceptObjects:
			// #6087: the spared objects ride the record's mods.
			applies = exceptObjectsPredicate(e.Mods)
		case e.Scope == ScopeYourCreaturesExceptObjects:
			// S82 OLD b411: the same spared objects, among the record
			// controller's creatures only (your_creatures_except_objects.go).
			applies = yourCreaturesExceptObjectsPredicate(e.Mods, e.Controller)
		case scopeMatchesQueries(e.Scope):
			// #6237: the filter rides the record's mods, as the spared
			// objects do (scope_matching.go).
			applies = matchingQueriesPredicate(e.Mods, e.Scope, e.Controller)
		}
		for j := range g.Battlefield.Cards {
			target := &g.Battlefield.Cards[j]
			if target.effective == nil || !applies(target, g, nil) {
				continue
			}
			target.effective.Restrictions |= bits
			target.effective.ExtraRestrictions |= extra
			if len(reqs) > 0 {
				// A fresh slice: the effective view may share its backing
				// array with another view.
				target.effective.AttackRequirements = append(append([]AttackRequirement(nil), target.effective.AttackRequirements...), reqs...)
			}
		}
	}
}

// modApply is the interpreter: what each kind does to a
// Characteristic. The only code in the engine that gives a ModKind its
// meaning.
func modApply(m Mod) func(*Characteristic, *Card, *Game, *Card) {
	switch m.Kind {
	case ModSetController:
		player := m.Player
		return func(ch *Characteristic, _ *Card, _ *Game, src *Card) {
			ch.Controller = player
			// #930: whoever wrote Controller last in this bucket won
			// CR 613.7, and the control-change event names it.
			if src != nil {
				ch.ControlSource = src.InstanceID
				ch.ControlEffectController = src.Controller
			}
		}
	case ModAddTypes:
		types := m.Types
		return func(ch *Characteristic, _ *Card, _ *Game, _ *Card) {
			for _, t := range types {
				if !typeListHas(ch.Types, t) {
					ch.Types = append(ch.Types, t)
				}
			}
		}
	case ModRemoveTypes:
		types := m.Types
		return func(ch *Characteristic, _ *Card, _ *Game, _ *Card) {
			kept := make([]string, 0, len(ch.Types))
			for _, t := range ch.Types {
				if !typeListHas(types, t) {
					kept = append(kept, t)
				}
			}
			ch.Types = kept
		}
	case ModAddSubtypes:
		subtypes := m.Subtypes
		return func(ch *Characteristic, _ *Card, _ *Game, _ *Card) {
			for _, s := range subtypes {
				if !typeListHas(ch.Subtypes, s) {
					ch.Subtypes = append(ch.Subtypes, s)
				}
			}
		}
	case ModAllCreatureTypes:
		return func(ch *Characteristic, _ *Card, _ *Game, _ *Card) {
			ch.AllCreatureTypes = true
		}
	case ModSetTypes:
		types, subtypes, supertypes := m.Types, m.Subtypes, m.Supertypes
		return func(ch *Characteristic, _ *Card, _ *Game, _ *Card) {
			ch.setTypes(types, subtypes, supertypes)
		}
	case ModAddSupertypes:
		supertypes := m.Supertypes
		return func(ch *Characteristic, _ *Card, _ *Game, _ *Card) {
			ch.addSupertypes(supertypes)
		}
	case ModRemoveSupertypes:
		supertypes := m.Supertypes
		return func(ch *Characteristic, _ *Card, _ *Game, _ *Card) {
			ch.RemoveSupertypes(supertypes)
		}
	case ModLoseSubtypes:
		subtypes := m.Subtypes
		return func(ch *Characteristic, _ *Card, _ *Game, _ *Card) {
			ch.loseSubtypes(subtypes)
		}
	case ModLoseAllCreatureTypes:
		return func(ch *Characteristic, _ *Card, _ *Game, _ *Card) {
			ch.loseAllCreatureTypes()
		}
	case ModAssignsAsThoughUnblocked:
		return func(ch *Characteristic, _ *Card, _ *Game, _ *Card) {
			ch.AssignsAsThoughUnblocked = true
		}
	case ModMustAssignAsThoughUnblocked:
		return func(ch *Characteristic, _ *Card, _ *Game, _ *Card) {
			ch.MustAssignAsThoughUnblocked = true
		}
	case ModSetCreatureTypes:
		subtypes := m.Subtypes
		return func(ch *Characteristic, _ *Card, _ *Game, _ *Card) {
			ch.setCreatureTypes(subtypes)
		}
	case ModLoseName:
		return func(ch *Characteristic, _ *Card, _ *Game, _ *Card) {
			ch.Name = ""
			ch.AllNonlegendaryCreatureNames = false
			ch.AllCardNames = false
		}
	case ModSetName:
		name := m.Text
		return func(ch *Characteristic, _ *Card, _ *Game, _ *Card) {
			ch.Name = name
			// CR 612.8: "loses any names it had" (#6257).
			ch.AllNonlegendaryCreatureNames = false
			ch.AllCardNames = false
		}
	case ModSetBasicLandTypes:
		// The engine has already emptied the abilities (removes: true,
		// ADR 0046); this is the subtype half of CR 305.7.
		subtypes := m.Subtypes
		return func(ch *Characteristic, _ *Card, _ *Game, _ *Card) {
			ch.SetLandSubtypes(subtypes)
		}
	case ModLoseLandTypes:
		return func(ch *Characteristic, _ *Card, _ *Game, _ *Card) {
			ch.LoseLandTypes()
		}
	case ModSetColors:
		colors := m.Colors
		return func(ch *Characteristic, _ *Card, _ *Game, _ *Card) {
			ch.Colors = copyStrings(colors)
		}
	case ModAddColors:
		colors := m.Colors
		return func(ch *Characteristic, _ *Card, _ *Game, _ *Card) {
			for _, c := range colors {
				if !typeListHas(ch.Colors, c) {
					ch.Colors = append(ch.Colors, c)
				}
			}
		}
	case ModAddKeywords, ModLoseAllAbilities, ModLoseAllAbilitiesExceptMana:
		// loseAllAbilities: the engine empties the list for a
		// RemovesAbilities effect before Apply runs (ADR 0046), so
		// Apply only appends what the same effect grants back.
		keywords := m.Keywords
		return func(ch *Characteristic, _ *Card, _ *Game, _ *Card) {
			for _, kw := range keywords {
				ch.Abilities = AppendKeywordAbility(ch.Abilities, kw)
			}
		}
	case ModLoseOwnAbility:
		return loseOwnAbilityApply(m)
	case ModRemoveKeywordPrefixes:
		return removeKeywordPrefixesApply(copyStrings(m.Keywords))
	case ModRemoveKeywords:
		keywords := m.Keywords
		// CR 702.22b (#6142): a permanent that loses banding loses every
		// "bands with other" ability as well.
		losesBanding := false
		for _, kw := range keywords {
			if strings.EqualFold(kw, KeywordBanding) {
				losesBanding = true
			}
		}
		return func(ch *Characteristic, _ *Card, _ *Game, _ *Card) {
			kept := make([]string, 0, len(ch.Abilities))
			for _, a := range ch.Abilities {
				drop := losesBanding && strings.HasPrefix(strings.ToLower(a), KeywordBandsWithOtherPrefix)
				for _, kw := range keywords {
					if drop {
						break
					}
					if strings.EqualFold(a, kw) {
						drop = true
						break
					}
				}
				if !drop {
					kept = append(kept, a)
				}
			}
			ch.Abilities = kept
		}
	case ModAddRestrictions:
		bits, extra := m.Restrictions, m.ExtraRestrictions
		return func(ch *Characteristic, _ *Card, _ *Game, _ *Card) {
			ch.Restrictions |= bits
			ch.ExtraRestrictions |= extra
		}
	case ModCantHaveKeywords:
		return cantHaveApply(m.Keywords)
	case ModSetBasePower:
		n := m.Power
		return func(ch *Characteristic, _ *Card, _ *Game, _ *Card) { ch.Power = n }
	case ModSetBaseToughness:
		n := m.Toughness
		return func(ch *Characteristic, _ *Card, _ *Game, _ *Card) { ch.Toughness = n }
	case ModAddAttackRequirement:
		otherThan := m.Player
		return func(ch *Characteristic, _ *Card, _ *Game, src *Card) {
			r := AttackRequirement{OtherThan: otherThan}
			if src != nil {
				r.Source, r.SourceName = src.InstanceID, src.Name
			}
			ch.AttackRequirements = append(ch.AttackRequirements, r)
		}
	case ModAttackPlayerIfAble:
		must, after := m.Player, m.AfterTurn
		parts := make([]string, 0, len(m.AnyOf))
		for _, id := range m.AnyOf {
			parts = append(parts, id.String())
		}
		anyOf := strings.Join(parts, ",")
		return func(ch *Characteristic, _ *Card, _ *Game, src *Card) {
			r := AttackRequirement{MustAttack: must, MustAttackAnyOf: anyOf, AfterTurn: after}
			if src != nil {
				r.Source, r.SourceName = src.InstanceID, src.Name
			}
			ch.AttackRequirements = append(ch.AttackRequirements, r)
		}
	case ModAttackPermanentIfAble:
		var permanent ObjectRef
		if len(m.Objects) > 0 {
			permanent = m.Objects[0]
		}
		after := m.AfterTurn
		return func(ch *Characteristic, _ *Card, _ *Game, src *Card) {
			r := AttackRequirement{MustAttackPermanent: permanent, AfterTurn: after}
			if src != nil {
				r.Source, r.SourceName = src.InstanceID, src.Name
			}
			ch.AttackRequirements = append(ch.AttackRequirements, r)
		}
	case ModGoad:
		by := m.Player
		return func(ch *Characteristic, _ *Card, _ *Game, src *Card) {
			ch.AttackRequirements = append(ch.AttackRequirements, GoadRequirements(src, by)...)
		}
	case ModCantAttackUnlessDefenderControls:
		qs := clonePermanentQueries(m.Queries)
		return func(ch *Characteristic, _ *Card, _ *Game, src *Card) {
			r := AttackTargetRestriction{DefenderMustControl: qs}
			if src != nil {
				r.Source, r.SourceName = src.InstanceID, src.Name
			}
			ch.AttackTargetRestrictions = append(ch.AttackTargetRestrictions, r)
		}
	case ModCantAttackPlayer:
		protected := m.Player
		battles := m.Amount&cantAttackPlayerAndPermanents != 0
		byEffect := m.Amount&cantAttackPlayerByEffect != 0
		return func(ch *Characteristic, _ *Card, _ *Game, src *Card) {
			r := AttackTargetRestriction{NotPlayer: protected, NotPlayerBattles: battles, NotAnAbility: byEffect}
			if src != nil {
				r.Source, r.SourceName = src.InstanceID, src.Name
			}
			ch.AttackTargetRestrictions = append(ch.AttackTargetRestrictions, r)
		}
	case ModDamageByToughness:
		return func(ch *Characteristic, _ *Card, _ *Game, _ *Card) {
			ch.DamageByToughnessAlways = true
		}
	case ModWaiveDefender:
		return func(ch *Characteristic, _ *Card, _ *Game, src *Card) {
			w := DefenderWaiver{}
			if src != nil {
				w.Source, w.SourceName = src.InstanceID, src.Name
			}
			ch.DefenderWaivers = append(ch.DefenderWaivers, w)
		}
	case ModCantAttackOwner:
		byEffect := m.Amount&cantAttackPlayerByEffect != 0
		return func(ch *Characteristic, c *Card, _ *Game, _ *Card) {
			r := AttackTargetRestriction{NotOwner: true, NotAnAbility: byEffect}
			if c != nil {
				// The creature's own (granted) ability: see the kind.
				r.Source, r.SourceName = c.InstanceID, c.Name
			}
			ch.AttackTargetRestrictions = append(ch.AttackTargetRestrictions, r)
		}
	case ModAddBlockRequirement:
		kind := BlockRequirementKind(m.Text)
		var attacker ObjectRef
		if len(m.Objects) > 0 {
			attacker = m.Objects[0]
		}
		except := m.Player
		return func(ch *Characteristic, _ *Card, _ *Game, src *Card) {
			r := BlockRequirement{Kind: kind, Attacker: attacker, ExceptController: except}
			if src != nil {
				r.Source, r.SourceName = src.InstanceID, src.Name
			}
			ch.BlockRequirements = append(ch.BlockRequirements, r)
		}
	case ModAddBlockCapacity:
		n := m.Amount
		return func(ch *Characteristic, _ *Card, _ *Game, _ *Card) {
			ch.AdditionalBlocks += n
		}
	case ModBlockAnyNumber:
		return func(ch *Characteristic, _ *Card, _ *Game, _ *Card) {
			ch.BlocksAnyNumber = true
		}
	case ModModifyPT:
		p, t := m.Power, m.Toughness
		return func(ch *Characteristic, _ *Card, _ *Game, _ *Card) {
			ch.Power += p
			ch.Toughness += t
		}
	case ModSwitchPT:
		return func(ch *Characteristic, _ *Card, _ *Game, _ *Card) {
			SwitchPowerAndToughness(ch)
		}
	case ModLockPT:
		return lockPTApply(m.Power, m.Toughness)
	}
	return nil
}

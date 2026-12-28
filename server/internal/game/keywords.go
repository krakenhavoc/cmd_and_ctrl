package game

// keywords.go is the single read surface for combat-keyword data.
// Every combat consumer in the engine (DeclareAttacker gate, block
// validation, damage substep collection, flash cast gate) goes
// through the helpers here instead of inline
// `for _, a := range card.Effective().Abilities` loops. Centralising
// the reader means one canonical tokeniser, one normalisation, and
// one place to fix a typo.
//
// Keywords are bare strings in Characteristic.Abilities. The S16
// layer engine already exposes them (Lord of Atlantis appends
// "islandwalk" in its Layer 6 Apply); the S18 `Spec.PrintedKeywords`
// catalog slot feeds the same slice via a synthesized layer-6
// StaticAbility at catalog load time, so a card's own printed
// keywords AND grants from other cards both land in
// Effective().Abilities on the battlefield.
//
// Off the battlefield (cards in hand, library, graveyard, exile),
// HasKeyword falls back to the card's own `Keywords` slice and then
// to CatalogPrintedKeywords — the catalog-side hook populated by
// wire.go. The layer engine only maintains Effective() for
// battlefield cards, so flash (the only keyword that matters off
// the battlefield today) needs this fallback to gate a cast of an
// Ambush Viper from the caster's hand — or, since #319 / #320, of
// any of the ~640 cards that print flash and have no catalog entry,
// from hand or from the command zone.
//
// Added in S18 sub-PR 2.

import (
	"sort"
	"strings"
)

// canonicalKeywords is the set of keyword abilities this engine
// actually enforces — the S18 table, one entry per consumer in the
// combat / cast paths above, plus the S23 targeting pair (hexproof,
// shroud), whose consumer is the targeting choke point in
// targets.go, plus S25's indestructible, whose consumer is the
// destruction path (indestructible.go). The tokens are the canonical
// lowercase wire form; the client's KEYWORD_ICONS map is keyed by
// exactly these strings.
//
// The set is deliberately CLOSED. Scryfall publishes a `keywords`
// array carrying every mechanic printed on a card — "Prepared",
// "Waterbend", "Cycling", "Ward" — and the deck importer filters
// against this table before stamping Card.Keywords. Letting the
// rest through would put strings the engine can't act on into
// Characteristic.Abilities, where they would render as badges the
// player can't rely on and read as promises the rules layer never
// makes. A keyword joins this table in the same change that
// teaches the engine to honour it.
var canonicalKeywords = map[string]bool{
	"flying":        true,
	"reach":         true,
	"first strike":  true,
	"double strike": true,
	// S8-17 (last_strike.go): the Un combat damage keywords.
	KeywordLastStrike:   true,
	KeywordTripleStrike: true,
	"deathtouch":        true,
	"lifelink":          true,
	"trample":           true,
	// Trample over planeswalkers (CR 702.19c, #5501) is trample with one
	// exception: attacking a planeswalker, the excess past its loyalty may
	// go to its controller. Its consumer is the combat damage pass
	// (trample_over_planeswalkers.go).
	KeywordTrampleOverPlaneswalkers: true,
	KeywordTantrum:                  true,
	"vigilance":                     true,
	"menace":                        true,
	"defender":                      true,
	"haste":                         true,
	"flash":                         true,
	"hexproof":                      true,
	"shroud":                        true,
	// S25 (#77): indestructible's consumer is the destruction path,
	// not combat or targeting — see indestructible.go for the rule
	// and for the list of things it deliberately does not stop.
	"indestructible": true,
	// changeling (CR 702.73) joins the table in S26, in the same
	// change that teaches Card.HasSubtype to honour it — which is
	// the rule the table's closedness encodes. Its consumer is not
	// in this file: it is HasAllCreatureTypes in creature_types.go,
	// and through it every "of the chosen type" / "shares a creature
	// type" read in the engine.
	KeywordChangeling: true,
	// partner (CR 702.124) joins with #6162. Its rules are deck
	// construction and are enforced there (ADR 0144), from the printed
	// text, not from this token; the token is here so a PERMANENT has the
	// ability where the layer system can see it, which is what an effect
	// that counts it reads (Akroma, Vision of Ixidor's "+1/+1 if it has
	// … partner"). CR 702.124n: an effect that names "partner" without a
	// variant means partner, partner—[text] and partner with [name], so
	// all three are this one token (Scryfall's "Partner" covers the first
	// two, and "Partner with" is mapped in CanonicalKeywords); choose a
	// Background and Doctor's companion are not partner here.
	KeywordPartner: true,
	// Landwalk (CR 702.14) joins with #705, in the same change that
	// teaches BlockPairRefusalLocked to read the defending player's
	// lands (landwalk.go). One token per kind the engine enforces;
	// the rarer variants join with their first card (desertwalk;
	// snow and legendary landwalk, #6143). landwalkTokens in
	// landwalk.go is the other half of this list, and
	// TestLandwalkTokensAreCanonical keeps the two in step.
	"plainswalk":         true,
	"islandwalk":         true,
	"swampwalk":          true,
	"mountainwalk":       true,
	"forestwalk":         true,
	"desertwalk":         true,
	"nonbasic landwalk":  true,
	"basic landwalk":     true,
	"artifact landwalk":  true,
	"snow landwalk":      true,
	"legendary landwalk": true,
	"snow plainswalk":    true,
	"snow islandwalk":    true,
	"snow swampwalk":     true,
	"snow mountainwalk":  true,
	"snow forestwalk":    true,
	"fear":               true,
	"intimidate":         true,
	"shadow":             true,
	"horsemanship":       true,
	"skulk":              true,
	// ratmanship joins with Mister Cheddar, Cheese Sliver (S82 S9-20), in
	// the change that teaches BlockPairRefusalLocked its reminder text.
	KeywordRatmanship: true,
	// nimble joins with Brigid, Who's Seen Some Stuff (S82 S11-12), in
	// the change that teaches BlockPairRefusalLocked its reminder text.
	KeywordNimble: true,
	// thoughtweft joins with Brigid, Who's Seen Some Stuff (S82 GAP12):
	// the layer-6 step that lends printed keyword abilities between the
	// creatures that have it (thoughtweft.go).
	KeywordThoughtweft: true,
	// cycling (CR 702.29) joins with #660, in the same change that
	// teaches the engine to honour it: a cycling ability is a real
	// CR 602 activation from hand now (effects.Cycling,
	// ActivatedAbilityShape.Zones), and cycling a card emits
	// EventCycle. Unlike the combat keywords above it has no
	// consumer IN the engine's rules paths — the ability is on the
	// card, not in a table — so the token's job is the badge and
	// the ADR 0037 coverage signal, which is exactly what it was
	// being withheld for.
	//
	// Typecycling's printed keywords ("basic landcycling",
	// "plainscycling", "slivercycling") are separate Scryfall tokens
	// and stay OUT. They are one per creature type and one per land
	// type — dozens of strings for a badge that would say less than
	// the cycling row the hand card now shows — and the one card
	// that prints one today (Sylvan Reclamation) is an instant,
	// which has no badge row at all.
	"cycling": true,
	// protection (CR 702.16) joins with #662, in the same change that
	// teaches all four of its DEBT checks to read it — targeting
	// (CanBeTargetedBy, below), attachment (attach.go), damage
	// (builtin_replacements.go) and blocking (block_legality.go).
	//
	// It is the table's one PARAMETERISED entry, and so the one entry
	// that is not itself a wire token. The tokens are "protection
	// from <quality>" and they are minted by ProtectionTokens
	// (protection.go), which is also the only thing that parses them;
	// CanonicalKeywords refuses a bare "protection", because a badge
	// that does not say what it protects from is a promise the rules
	// layer cannot keep. See docs/decisions/0072-protection.md §1.
	KeywordProtection: true,
	// foretell (CR 702.143) joins with #658, in the same change that
	// teaches the engine to honour it: foretelling is a real CR 116.2
	// special action now (game.PerformSpecialAction), the exiled card
	// is a CR 702.143b face-down object its owner may look at, and
	// the cast out of exile rides a per-instance CastPermission
	// priced at the foretell cost.
	//
	// Like cycling, its consumer is not a table in this file — the
	// keyword is on the card, not in the combat or targeting paths —
	// so the token's job is the badge and the ADR 0037 coverage
	// signal. What it must NOT do is join before the mechanic works:
	// a badge promising foretell on a card the engine can only
	// hard-cast is the half-a-card failure ADR 0037 §5 forbids.
	"foretell": true,
	// suspend (CR 702.62) joins with #659, in the same change that
	// teaches the engine to honour it: the special action, the time
	// counters, the exile-zone upkeep countdown (#925's
	// TriggeredAbility.Zones), the free cast when the last one comes
	// off and CR 702.62a's haste. Same reasoning as foretell above —
	// the consumer is the card, not a table in this file, so the
	// token's job is the badge and the ADR 0037 coverage signal, and
	// it must not arrive before the mechanic does.
	"suspend": true,
	// madness (CR 702.35) joins with #657, in the same change that
	// teaches the engine to honour it: the discard replacement over
	// #650's one discard event, the exile-zone trigger that offers
	// the cast (#925's Zones dimension), and the per-instance
	// CastPermission keyed "madness" with TimingFlash that carries
	// CR 608.2g. Same reasoning as foretell and suspend above — the
	// consumer is the card, not a table in this file, so the token's
	// job is the badge and the ADR 0037 coverage signal, and it must
	// not arrive before the mechanic does.
	"madness": true,
	// disturb (CR 702.146) joins with #1855 (ADR 0107 §4), in the same
	// change that teaches the engine to honour it: an alternative cost
	// that casts the card's back face out of its owner's graveyard
	// (AlternativeCost.CastsFace, faceForClaimLocked), on the stack and
	// the battlefield back face up. Same reasoning as foretell and
	// suspend above — the consumer is the card file's offer, not a
	// table in this file, so the token's job is the badge and the ADR
	// 0037 coverage signal.
	"disturb": true,
	// more than meets the eye (CR 702.162) and living metal (CR
	// 702.161) join with #1856 (ADR 0152 §1, §4), in the same change
	// that teaches the engine to honour them: the first is disturb's
	// back-face offer with no zone binding (effects.MoreThanMeetsTheEye),
	// the second a layer-4 static the card file declares on the back
	// face (effects.LivingMetal, owner decision 3). Same reasoning as
	// disturb above — the consumer is the card file, so the token's job
	// is the badge and the ADR 0037 coverage signal.
	"more than meets the eye": true,
	"living metal":            true,
	// assist (CR 702.132a) joins with #1857 (ADR 0150 §4), in the same
	// change that teaches the cast path to honour it: cast_spell's
	// `assist_player`, the cast parked on the helper's pay_amount, and
	// the re-run that pays both players or neither (assist.go). Its
	// consumer is castSpellLocked, which reads it off the card being
	// cast (HasAssist), so a printed assist stamped by the importer
	// works with no catalog entry.
	KeywordAssist: true,
	// plot (CR 702.170) joins with #1342, in the same change that
	// teaches the engine to honour it: the CR 116.2 special action
	// from hand (SpecialActionPlot, plot.go) and the free later cast
	// out of exile that #1318's PlotExiledCardForEffect already
	// granted. Same reasoning as foretell and suspend above — the
	// consumer is the card, not a table in this file, so the token's
	// job is the badge and the ADR 0037 coverage signal.
	"plot": true,
	// phasing (CR 702.26) joins with #1199, in the same change that
	// teaches the engine to honour it — which is the closedness rule
	// this table states. Unlike foretell, suspend and madness above,
	// its consumer IS in the engine and is one function:
	// performPhasingLocked (phasing.go) reads it off the effective
	// characteristics to decide which of the active player's
	// permanents phase out during CR 502.1's turn-based action.
	//
	// Reading it off Effective().Abilities rather than off Keywords is
	// what makes Shimmer's "each land of the chosen type has phasing"
	// and Vanishing's aura work like a printed one, and what makes a
	// permanent that has lost all abilities stop phasing.
	//
	// Stamped by the deck importer like every other canonical token,
	// so the ~70 printed-phasing permanents of the Mirage and Visions
	// cycle are correct with no catalog entry at all. See
	// KeywordPhasing in phasing.go and ADR 0084.
	KeywordPhasing: true,
	// infect (CR 702.90), wither (CR 702.80) and toxic (CR 702.164)
	// join with #748, in the same change that teaches the one damage
	// tail to honour them (damage_tail.go, ADR 0056): damage from a
	// source with infect or wither becomes -1/-1 counters on a
	// creature, infect damage to a player becomes poison counters,
	// and toxic adds its total in poison on combat damage to a player
	// — all placed through the CR 614 counter window.
	//
	// Toxic is stored as its FAMILY key, the way protection is, and
	// is not itself a wire token: the tokens are "toxic N", minted by
	// CanonicalToxicToken, and CanonicalKeywords refuses a bare
	// "toxic" because it names no amount. It is also the table's one
	// CUMULATIVE keyword (CR 702.164b), read only through ToxicTotal.
	KeywordInfect: true,
	KeywordWither: true,
	KeywordToxic:  true,
	// prowess (CR 702.108) joins with #706, in the same change that
	// teaches the engine to honour it — and it is the table's first
	// TRIGGERED keyword. Its consumer is keywordTriggersFor
	// (prowess.go), which TriggersForCard asks for one trigger per
	// instance in the effective ability list, so a printed prowess
	// (stamped by the deck importer, no catalog entry needed), a
	// token's and a layer-6 grant all fire. It is CUMULATIVE, like
	// toxic (CR 702.108b: each instance triggers separately), so
	// AppendKeywordAbility keeps every granted instance. ADR 0014
	// amendment 2026-09-24 records why it is a token and not a
	// constructor like ward and cascade.
	KeywordProwess: true,
	// evolve (CR 702.100) joins with #1805 (ADR 0106 §3), in the same
	// change that teaches the engine to honour it. It is the table's
	// second TRIGGERED keyword and works exactly like prowess: its
	// consumer is keywordTriggersFor, which hands TriggersForCard one
	// evolve trigger (evolve.go) per instance on the effective ability
	// list, so a printed, token or granted evolve all fire with no
	// catalog entry. CUMULATIVE (CR 702.100d: each instance triggers
	// separately), so AppendKeywordAbility keeps every granted instance.
	KeywordEvolve: true,
	// annihilator (CR 702.86) joins with #2073 (ADR 0113 §2), in the
	// same change that teaches the engine to honour it. The third
	// TRIGGERED keyword, built like prowess and evolve
	// (keywordTriggersFor, annihilator.go), and NUMBERED like toxic:
	// stored as its family key, the tokens are "annihilator N" minted
	// by CanonicalAnnihilatorToken, and a bare "annihilator" is
	// refused. CUMULATIVE (CR 702.86b: each instance triggers
	// separately).
	KeywordAnnihilator: true,
	// renown (CR 702.112) joins with #2049 (ADR 0071 amendment
	// 2026-10-09), in the same change that teaches the engine to honour
	// it. A TRIGGERED keyword built like annihilator (keywordTriggersFor,
	// renown.go) and NUMBERED like it: stored as its family key, the
	// tokens are "renown N" minted by CanonicalRenownToken, and a bare
	// "renown" is refused. CUMULATIVE (CR 702.112c: each instance
	// triggers separately).
	KeywordRenown: true,
	// modular (CR 702.43) joins with #2012, in the same change that
	// teaches the engine to honour it. NUMBERED like annihilator: the
	// tokens are "modular N" minted by CanonicalModularToken, and a
	// bare "modular" is refused. Its consumers are modular.go: an entry
	// replacement per instance (gathered like riot's) and a dies trigger
	// per instance (ltbKeywordTriggersFor). CUMULATIVE (CR 702.43b).
	KeywordModular: true,
	// exalted (CR 702.83) joins with #2538 (ADR 0101 amendment
	// 2026-10-08), in the same change that teaches the engine to honour
	// it. The fourth TRIGGERED keyword, built like prowess
	// (keywordTriggersFor, exalted.go), replacing the catalog
	// constructor the Hierarchs carried. CUMULATIVE (CR 113.2c), and an
	// exalted counter is one instance per counter.
	KeywordExalted: true,
	// melee (CR 702.121) joins with #4722, in the same change that
	// teaches the engine to honour it. A TRIGGERED keyword built like
	// exalted (keywordTriggersFor, melee.go), so a printed, token or
	// granted melee ("Other creatures you control have melee", Titania,
	// Proud Pummeler) all trigger. CUMULATIVE (CR 702.121b: each
	// instance triggers separately).
	KeywordMelee: true,
	// rampage (CR 702.23) joins with #5769, in the same change that
	// teaches the engine to honour it. A TRIGGERED keyword built like
	// melee (keywordTriggersFor, rampage.go) and NUMBERED like
	// annihilator: stored as its family key, the tokens are "rampage N"
	// minted by CanonicalRampageToken, and a bare "rampage" is refused.
	// CUMULATIVE (CR 702.23c: each instance triggers separately).
	KeywordRampage: true,
	// enlist (CR 702.154) joins with #5658, in the same change that
	// teaches the engine to honour it (enlist.go): the optional cost to
	// attack is read off the attacker with HasKeyword, and the linked
	// "when you do" is a keyword trigger (keywordTriggersFor). Not
	// cumulative: an attacker enlists at most one creature.
	KeywordEnlist: true,
	// rebound (CR 702.88) joins with #1854 (ADR 0107 §3), in the same
	// change that teaches the engine to honour it. Its consumer is the
	// stack's graveyard route (routeStackCardToGraveyardLocked, through
	// spellRebounds in rebound.go), which reads it off the resolving
	// spell with HasKeyword, so a deck-imported card works with no
	// catalog entry. Redundant (CR 702.88c): one instance or several
	// is one exile and one delayed trigger.
	KeywordRebound: true,
	// cipher (CR 702.99) joins with #3867, in the same change that
	// teaches the engine to honour it. Its consumer is the end of a
	// spell's resolution (finishSpellResolutionStageLocked, through
	// askCipherLocked in cipher.go), which reads it off the resolving
	// card with HasKeyword, so a deck-imported card is encoded with no
	// catalog entry; what the copy then does is the catalog's.
	KeywordCipher: true,
	// paradigm (CR 702.192) joins with #1866, in the same change that
	// teaches the engine to honour it. Its consumer is the stack's
	// graveyard route (routeStackCardToGraveyardLocked, through
	// spellHasParadigm in paradigm.go), which reads it off the resolving
	// spell with HasKeyword, so a deck-imported card works with no
	// catalog entry. One instance or several is one exile and, the first
	// time a name resolves, one delayed trigger.
	KeywordParadigm: true,
	// ascend (CR 702.131) joins with #2696 (ADR 0096's 2026-10-08
	// amendment), in the same change that teaches the engine to honour
	// it. Its consumers are citysBlessingSweepLocked (the static on a
	// permanent) and ascendSpellLocked (the spell ability on an instant
	// or sorcery), both in citys_blessing.go, and both read it with
	// HasKeyword, so a deck-imported card works with no catalog entry.
	KeywordAscend: true,
	// storied (CR 702.195) joins with #4475 (ADR 0096's 2026-10-29
	// amendment), in the same change that teaches the engine to honour
	// it. Its consumer is earnedDesignationsSweepLocked
	// (earned_designations.go), which reads it with HasKeyword, so a
	// deck-imported card works with no catalog entry.
	KeywordStoried: true,
	// sunburst (CR 702.44) joins with #1552 (ADR 0109 §11 decision 2),
	// in the same change that teaches the engine to honour it as a
	// keyword. Its consumer is ownEntryCountersLocked (enter_as_copy_static.go),
	// which counts the instances on the RESOLVING stack card — printed,
	// deck-imported, or given to the spell on the stack (Lux Artillery,
	// Solar Array) — and seeds the counters onto the entry event before
	// the CR 614 window opens. CUMULATIVE (CR 702.44d: each instance
	// works separately), so a printed sunburst under Lux Artillery
	// counts the colours twice.
	KeywordSunburst: true,
	// split second (CR 702.61) joins with #1519, in the same change
	// that teaches the engine to READ it. The rule itself was built in
	// S13.1 — CastSpell, both activation paths, the enumerator and the
	// wire all ask Game.SplitSecondActive — but only a sandbox flag no
	// client sends ever set it, so a Krosan Grip could be answered.
	// Its consumer is castHasSplitSecond (split_second.go), which
	// stamps StackItem.SplitSecond at announce from HasKeyword. A
	// spell's keyword, so it is read off the card as it is cast, never
	// off a layer-6 list: nothing in print grants it.
	KeywordSplitSecond: true,
	// riot (CR 702.136) and unleash (CR 702.98) join with #1556 (ADR
	// 0109 §10), in the same change that teaches the engine to honour
	// them. Both are entry replacements, so their consumer is the CR
	// 614 window: the entry look-ahead (entry_lookahead.go) computes the
	// entering permanent as it would exist on the battlefield (CR
	// 614.12) and the gather derives one replacement per instance it
	// reports (riot.go). Unleash's second half, "can't block as long as
	// it has a +1/+1 counter on it", is folded into the restrictions
	// after the layer pass (foldUnleashLocked). Both are CUMULATIVE
	// (CR 702.136b; CR 113.2c for unleash), so a printed instance and a
	// granted one are two questions.
	KeywordRiot:    true,
	KeywordUnleash: true,
	// soulbond (CR 702.95) joins with #5675, in the same change that
	// teaches the engine to pair two creatures (soulbond.go). Its two
	// triggered abilities are catalog rows (effects.Soulbond) that read
	// this token off the layered ability list, so a token copy that
	// "loses soulbond" (Mirage Phalanx) keeps the card's other text and
	// never asks to pair.
	KeywordSoulbond: true,
	// flanking (CR 702.25) joins with #5757. CR 702.25a shrinks only
	// "a creature without flanking", so a flanking creature blocking
	// another has to have the keyword, and before this entry no real
	// permanent did: the importer dropped Scryfall's "Flanking".
	// Stamped by the importer like every other canonical token. Since
	// #5784 it is also a TRIGGERED keyword like exalted
	// (keywordTriggersFor, flanking.go): one trigger per instance, so a
	// printed, imported or granted flanking triggers and a creature
	// that loses it does not. CUMULATIVE (CR 702.25b).
	KeywordFlanking: true,
	// ingest (CR 702.115) joins with S82 seam S10-14 (#6479), in the same
	// change that teaches the engine to honour it: a TRIGGERED keyword
	// built like flanking (keywordTriggersFor, ingest.go), so a printed,
	// imported or granted ingest (Oddric, Lunar Marquis) triggers and a
	// creature that loses it does not. CUMULATIVE (CR 702.115b).
	KeywordIngest: true,
	// alpha strike (Unfinity's Aardwolf's Advantage, S82 gap7 f158, #6479)
	// is first strike for one combat pairing: a creature with it has first
	// strike as long as it is blocking, or being blocked by, a creature
	// that comes after it alphabetically (alpha_strike.go). It is read
	// once, when the first combat damage step's participants are taken
	// (firstStrikeStepParticipantSetLocked).
	KeywordAlphaStrike: true,
	// double team (S82 GAP7 seam S7-15, #6479) joins in the same change
	// that teaches the engine to honour it: an Alchemy keyword the CR
	// does not define, a TRIGGERED keyword built like melee
	// (keywordTriggersFor, double_team.go). CUMULATIVE (CR 113.2c).
	KeywordDoubleTeam: true,
	// prismatic (S82 GAP8 seam S8-34, #6479) joins in the same change that
	// teaches the engine to honour it: an Alchemy keyword the CR does not
	// define, "Mana of any type can be spent to cast prismatic spells"
	// (prismatic.go). Its consumer is the one cast pricer.
	KeywordPrismatic: true,
	// proliferatelink (Phyrexian Seedling, a Mystery Booster 2 playtest
	// card; S82 GAP6) joins in the change that teaches the damage tail to
	// honour it (proliferatelink.go): damage dealt by the source also
	// makes its controller proliferate that many times.
	KeywordProliferatelink: true,
	// banding (CR 702.22) joins with #5723 (ADR 0224), in the same change
	// that teaches the engine to honour it (banding.go): the attack
	// declaration's bands (CR 702.22c-e), a blocker of one member
	// blocking the band (CR 702.22h-i), and the damage division handed
	// to the other player (CR 702.22j-k). Every consumer reads the token
	// off the layered ability list, so printed, imported and granted
	// banding (Helm of Chatzuk) are the same. Not cumulative
	// (CR 702.22m). "Bands with other [quality]" is not this token: it
	// is its own parameterised token, read by bands_with_other.go (#6142).
	KeywordBanding: true,
	// undying (CR 702.93) and persist (CR 702.79) join with #2075 (ADR
	// 0113 §4). Dies triggers: harvestLTB derives one per instance on
	// the LAST-KNOWN ability list (undying_persist.go), so a printed,
	// token or granted instance works with no catalog entry.
	// CUMULATIVE (CR 113.2c).
	KeywordUndying: true,
	KeywordPersist: true,
	// oildying (Hound of Urabrask, S82 gap7 batch f059): undying over oil
	// counters, the same dies trigger, CUMULATIVE like its model.
	KeywordOildying: true,
	// devoid (CR 702.114a) joins with #2152, in the same change that
	// teaches the engine to honour it. Like changeling it is a
	// CHARACTERISTIC-DEFINING ability rather than a combat or timing
	// rule, so its consumer is the colour derivation (printedColorsOf,
	// via Card.printsDevoid in devoid.go): an unstamped devoid card is
	// colourless in every zone instead of the colour of its mana cost.
	// Stamped by the deck importer like every other canonical token, so
	// the ~130 devoid cards are colourless with no catalog entry. See
	// devoid.go for why a stamped colour list still wins (CR 707.9d).
	KeywordDevoid: true,
	// daybound and nightbound (CR 702.145) join with #2561 (ADR 0132),
	// in the same change that teaches the engine to honour them. Their
	// consumer is daynight.go: the designation they set going, the
	// transform they trigger and the guard that makes a permanent with
	// either ability transform for nothing else. Stamped by the deck
	// importer from each face's own keyword lines like every other
	// canonical token, so a werewolf works with no catalog entry.
	KeywordDaybound:   true,
	KeywordNightbound: true,
	// start your engines! (CR 702.179) joins with #2122 (ADR 0138). Its
	// consumer is speed.go's state-based action, which gives a player
	// with no speed who controls a permanent with it speed 1. Stamped
	// by the deck importer like every other canonical token, so an
	// uncatalogued speed card still starts its controller's speed.
	KeywordStartYourEngines: true,
	// decayed (CR 702.147) joins with #2650, in the same change that
	// teaches the engine to honour it. Its consumers are decayed.go:
	// keywordTriggersFor derives its attack trigger, and
	// foldDecayedLocked adds its "can't block" after the layer pass, so
	// a decayed token, a deck-imported card or a decayed counter works
	// with no catalog entry. CUMULATIVE (CR 113.2c).
	KeywordDecayed: true,
	// read ahead (CR 702.155) joins with #2123, in the same change that
	// teaches the engine to honour it. Its consumers are read_ahead.go:
	// the entry look-ahead reports it and the gather derives the
	// "choose a chapter" entry replacement, and fireSagaChaptersLocked
	// (sagas.go) applies its chapter rule. REDUNDANT (CR 702.155c).
	// Stamped by the deck importer like every other canonical token; a
	// Saga with no catalog chapters has no final chapter to choose up
	// to, and enters with the one lore counter of any unknown Saga.
	KeywordReadAhead: true,

	// aggressive (S7-12) joins with its consumer, addAggressiveCombatLocked
	// (aggressive.go): the additional combat phase after the first, in
	// which only creatures with aggressive may attack.
	KeywordAggressive: true,

	// deworded (Mystery Booster 2's Muraganda Eldrazi, S82 GAP8b, #6479)
	// joins with its consumer, Card.HasNoAbilities (deworded.go): a
	// creature with it counts as having no abilities while every ability
	// it has still works.
	KeywordDeworded: true,
}

// KeywordChangeling is the canonical token for changeling (CR
// 702.73a — "this card is every creature type"). Named because it is
// read from three packages and a typo in any of them would silently
// turn a changeling back into a Shapeshifter.
//
// It is the one keyword in the table whose meaning is not a combat or
// timing rule but a CHARACTERISTIC: it answers a question about the
// card's types, in every zone, and so it is consulted by HasSubtype
// rather than by the combat engine.
const KeywordChangeling = "changeling"

// KeywordPartner is the partner ability as a permanent has it (#6162,
// CR 702.124n): partner, partner—[text] and partner with [name] alike.
const KeywordPartner = "partner"

// KeywordFlanking is the canonical token for flanking (CR 702.25a):
// each instance is one engine trigger (flanking.go, #5784), and the
// trigger reads it off the blocker (#5757).
const KeywordFlanking = "flanking"

// KeywordAlphaStrike is the canonical token for alpha strike, see the
// canonicalKeywords entry.
const KeywordAlphaStrike = "alpha strike"

// CanBeTargetedBy reports whether the spell or ability `src`
// describes may choose this card as a target, under the CR 702
// protection-style keywords the engine honours:
//
//   - shroud (CR 702.18a) — can't be the target of spells or
//     abilities AT ALL, its own controller's included.
//   - hexproof (CR 702.11b) — can't be the target of spells or
//     abilities your OPPONENTS control.
//   - hexproof from [quality] (CR 702.11e) — the same, but only for a
//     source with the quality (hexproof_from.go).
//   - protection (CR 702.16b) — can't be the target of spells with
//     the stated quality, or of abilities from a SOURCE with it.
//
// The three are not the same shape, and that is the whole reason
// this function takes a TargetSource rather than a caster ID.
// Hexproof asks who is casting; protection asks what is casting. A
// white player's Lightning Bolt is red; a red player's Sol Ring
// ability is colourless. #662 threaded the source through every
// targeting call site so the second question could be asked here.
//
// Ward is still deliberately ABSENT, for the reason ADR 0038 §7
// gives and #95 confirmed by shipping it elsewhere: CR 702.21a makes
// ward a TRIGGERED ability, not a targeting restriction. A warded
// permanent is a perfectly legal target; the trigger then counters
// the spell unless its controller pays. Enforcing it here would
// refuse the target outright instead of offering the payment. It
// lives in cards/effects/ward.go.
//
// Only the battlefield is checked. All three keywords are abilities
// of a permanent (CR 113.6 — a continuous effect from a static
// ability applies only while its source is on the battlefield, and
// the printed abilities name a permanent), so a creature card
// sitting in a graveyard that happens to print hexproof is a legal
// target for Regrowth. Without this zone guard the off-battlefield
// ability fallback — which reads the card's own printed Keywords —
// would wrongly protect it there.
//
// Players are not covered HERE, and since #1197 that is a split
// rather than a gap: hexproof and protection on a PLAYER (Leyline of
// Sanctity, Teferi's Protection) are answered by
// canPlayerBeTargetedByLocked in player_statics.go, at the same two
// targeting call sites and on the same `targeting` switch. A
// TargetPlayer ref goes there; a TargetCard ref comes here. Two
// stores, because a player has no Characteristic and no layer — one
// rule, because both read the same protection grammar.
//
// nil card returns true: a caller that has lost the card has an
// existence problem, not a targeting one, and the zone walk that
// wraps this reports that separately.
//
// This exported form has no game, so it honours no "as though it
// didn't have hexproof" waiver (#1560) and no restriction about a zone
// (ADR 0109 §6). The engine's own targeting paths call
// canBeTargetedByLocked, which does both.
func CanBeTargetedBy(c *Card, zone ZoneKind, src TargetSource) bool {
	return canBeTargetedBy(nil, c, zone, src)
}

// canBeTargetedByLocked is CanBeTargetedBy as the targeting choke
// point in targets.go asks it: with the game, so a static on the
// battlefield may waive hexproof (hexproof_bypass.go, #1560) or forbid
// targeting a whole zone (targeting_restriction.go, ADR 0109 §6).
// Caller must hold g.mu with fresh layers.
func (g *Game) canBeTargetedByLocked(c *Card, zone ZoneKind, src TargetSource) bool {
	return g.canBeTargetedWithLocked(g.activeTargetingRestrictionsLocked(), c, zone, src)
}

// canBeTargetedWithLocked is canBeTargetedByLocked with the live
// targeting restrictions already gathered, for a walk that asks about a
// whole zone. The restriction is asked BEFORE the battlefield guard in
// canBeTargetedBy, because a rule about a graveyard is about a card the
// object's own keywords never reach (CR 601.2c, 101.2).
func (g *Game) canBeTargetedWithLocked(rs targetingRestrictions, c *Card, zone ZoneKind, src TargetSource) bool {
	// CR 801.4 (ADR 0250 §3): nor can an object outside that range.
	if !g.objectWithinInfluenceLocked(src.Controller, c, zone) {
		return false
	}
	if rs.refuses(g, c, zone, src) {
		return false
	}
	return canBeTargetedBy(g, c, zone, src)
}

// canBeTargetedBy is the shared body. `g` may be nil, which waives
// nothing.
//
// The waiver is asked only once hexproof alone would refuse, so a
// board with no hexproof on it never walks the battlefield for one,
// and it waives ONLY hexproof: shroud is refused before it is asked
// and protection after, exactly as they were before it existed. Shroud
// has its own waiver, scoped to one player (shroud_waiver.go, #5635).
func canBeTargetedBy(g *Game, c *Card, zone ZoneKind, src TargetSource) bool {
	if c == nil || zone != ZoneBattlefield {
		return true
	}
	if HasKeyword(c, "shroud") && !g.shroudWaivedLocked(c, src.Controller) {
		return false
	}
	// #5718: "permanents can't be the targets of spells or activated
	// abilities" -- a table-wide record (targeting_bar_table.go).
	if g.tableTargetingBarLocked(src) {
		return false
	}
	// #3860: "can't be the target of spells or abilities your opponents
	// control" -- a record, not a keyword, so no hexproof waiver touches
	// it (targeting_bar.go).
	if g.scopedTargetingBarLocked(c, src.Controller) {
		return false
	}
	// #6263: "can't be the targets of blue or black spells" -- a record
	// that asks the source's colours, spells only (targeting_bar_colors.go).
	if g.colorSpellTargetingBarLocked(c, src) {
		return false
	}
	// #6196: "can't be the target of Aura spells", "of white spells or
	// abilities from white sources", "of abilities from artifact
	// sources", "of spells unless it attacked or blocked this turn" — a
	// static on the permanent reading a QUALITY of the source, with
	// protection's matcher and none of protection's other clauses
	// (source_targeting_bar.go). Ahead of hexproof, as the other bars
	// are: no hexproof waiver lifts it.
	if _, barred := g.sourceTargetingBarLocked(c, src); barred {
		return false
	}
	if HasKeyword(c, "hexproof") && opponentsOrNoGame(g, c.Controller, src.Controller) && !g.hexproofBypassedLocked(c, src.Controller) {
		return false
	}
	// CR 702.11e: "hexproof from [quality]" is hexproof that refuses
	// only a source with the quality, so it asks the source, as
	// protection does, and the opponent test, as hexproof does. It
	// takes the same waiver: "as though it didn't have hexproof"
	// waives the variant too (hexproof_from.go).
	if hexproofFromRefuses(g, c, src) && !g.hexproofBypassedLocked(c, src.Controller) {
		return false
	}
	// CR 702.16b. The pre-test is cheap and the snapshot is not, so
	// a board with no protection on it pays one ability-list walk.
	if HasProtection(c) && ProtectedFrom(g, c, src.Characteristics()) {
		return false
	}
	// #6203: an Aura spell can't target a permanent it can't enchant
	// ("can't be enchanted", "… by other Auras"; CR 303.4).
	if src.IsSpell() && src.Object != nil && g.auraBarredFromHostLocked(src.Object, c, true) {
		return false
	}
	return true
}

// CanonicalKeywordTable returns every entry of canonicalKeywords,
// sorted. It is a copy: the table stays closed, and nothing outside
// this file can add to it.
//
// The entries are the table's KEYS, which is not quite the set of
// wire tokens: protection and toxic are stored as their bare family
// names (KeywordProtection, KeywordToxic) and every real token is
// "protection from <quality>" or "toxic N" (see CanonicalKeywords). The public roadmap
// (internal/roadmap) reads this to prove that every keyword the
// engine enforces has an entry on the page.
func CanonicalKeywordTable() []string {
	out := make([]string, 0, len(canonicalKeywords))
	for kw := range canonicalKeywords {
		out = append(out, kw)
	}
	sort.Strings(out)
	return out
}

// KeywordLineParts splits one oracle line into the items a
// keyword-ability line would list, for CanonicalKeywords to read one
// at a time. Today's Oracle wording separates keywords with commas
// ("Flying, vigilance"); older wording still on some cards uses
// semicolons ("Flying; trample; rampage 4" on Teeka's Dragon, "Trample;
// rampage 2" on Gorilla Berserkers), so both separate items (#5791).
// Empty items are kept, as strings.Split keeps them, so a caller that
// reads the first item reads what the line actually starts with.
//
// The three readers of printed text — deck.keywordLineCounts,
// deck.isSentenceLine and coverage.keywordOnlyLine — all split here,
// so the importer and the coverage signal agree on what a keyword line
// is. Splitting is not the same as accepting: an item is a keyword only
// if CanonicalKeywords says so, and each reader decides what a line
// with other items in it is.
func KeywordLineParts(line string) []string {
	return strings.Split(strings.ReplaceAll(line, ";", ","), ",")
}

// CanonicalKeyword normalises one printed keyword string to the
// engine's wire token, reporting whether the engine knows it.
// Scryfall capitalises its keyword arrays as the card prints them
// ("Flying", "First strike", "Double strike"), so normalisation is
// a lowercase plus a whitespace trim; anything outside
// canonicalKeywords returns ("", false).
//
// Exported for the deck importer, which is the only caller —
// keeping the table in this package means the reader
// (HasKeyword) and the writer (deck.printedKeywords) can never
// drift on spelling. Added with the #317 / #319 / #320 fix.
//
// One printed clause can be more than one ability — "protection from
// Demons and from Dragons" is two (CR 702.16m) — so a caller
// scanning printed TEXT wants CanonicalKeywords below. This singular
// form answers false for such a clause rather than picking one of
// the two.
func CanonicalKeyword(s string) (string, bool) {
	kws, ok := CanonicalKeywords(s)
	if !ok || len(kws) != 1 {
		return "", false
	}
	return kws[0], true
}

// CanonicalKeywords is the plural form: the engine tokens one printed
// keyword-ability clause stands for, or ("", false) for a clause the
// engine does not enforce.
//
// Protection (CR 702.16) is the only keyword that can yield more than
// one token, and the only one whose token carries a parameter. The
// three readers that scan printed TEXT — deck.printedKeywords,
// deck.keywordLineCounts and coverage.keywordOnlyLine — call this, so what
// the importer stamps and what the ADR 0037 coverage signal believes
// can never drift. A quality protection.go's closed grammar cannot
// parse yields NOTHING, which leaves the card flagged unimplemented
// and errs weaker.
//
// A bare "Protection" is refused for the same reason: Scryfall's
// keywords array carries it on every protection card and the quality
// lives only in the oracle text, so taking the array at its word
// would stamp a badge with nothing behind it (ADR 0038 §6 made the
// same call for "Hexproof from").
func CanonicalKeywords(s string) ([]string, bool) {
	kw := strings.ToLower(strings.TrimSpace(s))
	if kw == KeywordProtection || kw == KeywordToxic || kw == KeywordAnnihilator || kw == KeywordRenown || kw == KeywordModular || kw == KeywordRampage {
		return nil, false
	}
	if canonicalKeywords[kw] {
		return []string{kw}, true
	}
	// "Partner with" is Scryfall's array entry for partner with [name]
	// (CR 702.124j), one of the abilities CR 702.124n calls partner. Only
	// the bare array entry: a printed "Partner with Pir" line also carries
	// a triggered ability (the search), so it is not a keyword-only line.
	if kw == "partner with" {
		return []string{KeywordPartner}, true
	}
	// Toxic (CR 702.164) is the other parameterised keyword: "Toxic 2"
	// is one token, "toxic 2", and a bare "toxic" was refused above
	// because Scryfall's array carries only the word and the amount
	// lives in the oracle line (ADR 0056 Decision 1).
	if tok, ok := CanonicalToxicToken(s); ok {
		return []string{tok}, true
	}
	// Annihilator (CR 702.86) is numbered the same way: "Annihilator 4"
	// is one token, "annihilator 4" (ADR 0113 §2).
	if tok, ok := CanonicalAnnihilatorToken(s); ok {
		return []string{tok}, true
	}
	// Renown (CR 702.112) too: "Renown 2" is one token, "renown 2"
	// (#2049).
	if tok, ok := CanonicalRenownToken(s); ok {
		return []string{tok}, true
	}
	// Modular (CR 702.43), #2012: "Modular 2" is "modular 2".
	if tok, ok := CanonicalModularToken(s); ok {
		return []string{tok}, true
	}
	// Rampage (CR 702.23), #5769: "Rampage 2" is "rampage 2".
	if tok, ok := CanonicalRampageToken(s); ok {
		return []string{tok}, true
	}
	if toks, ok := ProtectionTokens(s); ok {
		return toks, true
	}
	// Hexproof from [quality] (CR 702.11e) is parameterised the same
	// way: Scryfall's array says only "Hexproof from" and the quality
	// is in the oracle line, so a card's token comes from the line scan
	// and a bare "hexproof from" is refused (ADR 0038 §6 and its
	// amendment of 2026-10-13).
	if q, ok := ParseHexproofFromQuality(s); ok {
		return []string{HexproofFromToken(q)}, true
	}
	return nil, false
}

// HasKeyword reports whether the card has the named keyword. kw
// must be a canonical lowercase token (see docs/adding-cards.md "Adding a
// combat-keyword card" for the table): "flying", "reach",
// "first strike", "double strike", "deathtouch", "lifelink",
// "trample", "vigilance", "menace", "defender", "haste", "flash",
// "hexproof", "shroud", "indestructible", "changeling", fear,
// intimidate, shadow, horsemanship, skulk, infect, wither, prowess, evolve,
// "split second", rebound, sunburst, devoid, and the landwalk tokens ("islandwalk", "nonbasic landwalk", …). Toxic is NOT
// asked through here: its token carries an amount, so it is read with
// ToxicTotal. Nor is annihilator, read with AnnihilatorAmounts,
// renown, read with RenownAmounts, or rampage, read with
// RampageAmounts.
//
// On-battlefield: reads c.Effective().Abilities, so keywords granted
// by static abilities (Lord of Atlantis's islandwalk on other
// Merfolk) are included alongside the card's own printed keywords.
// Off-battlefield: falls back to the card's own `Keywords` (every
// deck-imported card since #317 / #319 / #320; token templates
// before that) and then CatalogPrintedKeywords(c.OracleID), which
// returns the `Spec.PrintedKeywords` slot. Granted keywords
// don't apply off the battlefield (CR 113.6 — continuous effects
// from static abilities only apply while the source permanent is on
// the battlefield), so the fallback is correct.
//
// nil card returns false (makes caller code that handles missing
// lookups terser).
func HasKeyword(c *Card, kw string) bool {
	if c == nil || kw == "" {
		return false
	}
	found := false
	forEachAbilityToken(c, func(a string) bool {
		if a == kw {
			found = true
			return false
		}
		return true
	})
	return found
}

// forEachAbilityToken walks the card's ability tokens in the zone
// rules HasKeyword documents, calling fn until it returns false.
// Allocation-free, because it is on the targeting and combat hot
// paths.
//
// Factored out of HasKeyword for ProtectionQualities (#662), which
// asks the same question of the same list and must not grow a second
// copy of the zone rules: a protection granted by an Equipment's
// layer-6 static and a protection the card prints have to answer
// alike, in every zone, or the four DEBT checks disagree with each
// other.
//
// nil card walks nothing.
func forEachAbilityToken(c *Card, fn func(token string) bool) {
	if c == nil {
		return
	}
	// Battlefield path: the layer engine populates `effective` on
	// entry. In practice the recompute pass ensures `effective` is
	// non-nil on battlefield cards before any consumer reads it.
	if c.effective != nil {
		for _, a := range c.effective.Abilities {
			if !fn(a) {
				return
			}
		}
		return
	}
	// ADR 0107 §3, CR 613.1f: a keyword the stack step of the layer
	// pass gave a SPELL ("that spell gains rebound"). Before the
	// face-down guard below, because a face-down spell has no text of
	// its own but can still be given an ability by an effect.
	for _, a := range c.stackGranted {
		if !fn(a) {
			return
		}
	}
	// CR 708.2a, ADR 0069: a face-down permanent has no text and so
	// no keywords. CatalogKey already answers "" for it, but
	// Card.Keywords is the deck importer's own road and bypasses the
	// catalog entirely — without this guard a face-down Ambush Viper
	// would still have flash.
	if c.FaceDownIsPermanent() {
		return
	}
	// Off-battlefield path: the card's own printed keywords first
	// (S21 sub-PR 1 — a token template's keywords are plain data on
	// the Card and always were), then the catalog. Lookup-miss
	// (non-catalog card) returns nil → no keywords. A spell's changed
	// words read as its text now says them (CR 612.2, #3872).
	for _, a := range c.TextWords.keywords(c.Keywords) {
		if !fn(a) {
			return
		}
	}
	// CR 122.1b / ADR 0101 Decision 4: a keyword counter on a card in
	// another zone gives it that keyword. On the battlefield the layer
	// pass has already put it in `effective` above.
	for _, a := range keywordCounterTokens(c) {
		if !fn(a) {
			return
		}
	}
	// S10-01: the card's own conditional keywords in every zone
	// (all_zones_self.go); on the battlefield they are in `effective`.
	if s := allZonesSelfOff(c); s != nil {
		for _, a := range s.Keywords {
			if !fn(a) {
				return
			}
		}
	}
	if CatalogPrintedKeywords == nil {
		return
	}
	// The empty KEY is the skip, not an empty oracle ID (ADR 0083
	// decision 3). A token reaches the catalog under its token key
	// like every other object; no token template declares
	// PrintedKeywords today — its keywords ride the Card above — so
	// this is the gate asking the right question rather than a
	// behaviour change.
	key := catalogKeyOf(c)
	if key == "" {
		return
	}
	for _, a := range c.PrintedKeywordsHonouringCopy(CatalogPrintedKeywords(key)) {
		if !fn(a) {
			return
		}
	}
}

// HasSummoningSickness reports whether the card is currently unable
// to attack or to activate an ability with {T} or {Q} in its cost,
// per CR 302.6 — it is a CREATURE, it entered the battlefield this
// turn, and it does not have haste.
//
// The creature test is part of the rule, not a caller's garnish.
// CR 302.6 is written about creatures and nothing else: a Treasure
// token, a Sol Ring and a Fabled Passage are not creatures, and
// their controller may tap them the turn they arrive. #530: this
// helper used to answer on SummonedThisTurn alone, which made every
// mana rock, fetchland and Treasure played this turn read as
// unusable. The engine's write paths each carried their own
// `card.IsCreature() &&` prefix and so stayed correct, but the wire
// (protocol/view.go) called the helper bare and shipped
// `summoning_sick: true` for every permanent that entered this
// turn, so the client greyed abilities the server would have
// allowed — the two player reports #365 and #368. Those `IsCreature`
// prefixes are now redundant rather than load-bearing; they are
// left in place as documentation at the point of use.
//
// Creature-hood is read at call time, which is what CR 302.6 asks
// for: the clock runs on continuous CONTROL since the turn began,
// not on when the permanent became a creature. So a Vehicle crewed
// this turn but on the battlefield since last turn is not sick and
// can attack, while one that landed this turn is sick however early
// it was crewed. Same for a manland animated the turn it entered.
// Callers reading types after a state change must have called
// RecomputeLayersIfStaleLocked, exactly as for CurrentPower.
//
// Haste is a read-time bypass, NOT a clear-on-ETB: a creature that
// gains haste mid-turn (e.g. via Anger in graveyard, or a Concerted
// Effort-style grant) should be able to attack immediately that
// turn without waiting for next untap. Conversely, a creature that
// loses haste mid-turn (rare but possible via type-change effects)
// correctly becomes sick until next untap. Keeping
// `SummonedThisTurn` a pure "when did this permanent enter" flag
// decouples the two independent state changes.
//
// nil card returns false.
func HasSummoningSickness(c *Card) bool {
	if c == nil {
		return false
	}
	if !c.SummonedThisTurn {
		return false
	}
	// CR 302.6 gates creatures. Everything else is free the turn it
	// arrives.
	if !c.IsCreature() {
		return false
	}
	return !HasKeyword(c, "haste")
}

package game

// infect_wither_toxic.go is ADR 0056's grammar and arithmetic for the
// three damage-result keywords: what the tokens look like, and what
// damage from a source that has them DOES to its target (CR 120.3).
//
// It landed first as the READ side (#1082), ahead of the wiring. The
// wiring is now in: damage_tail.go snapshots the three facts onto the
// tail through damageSourceTraitsOfCard, and its two landing functions
// call DamageToCreature and DamageToPlayer below and put the counters
// that come out through the CR 614 counter window
// (placeDamageResultCountersLocked), so a Vorinclex, a Solemnity or
// the Vizier of Remedies ruling sees them as the RESULTS they are.
//
// The three tokens joined canonicalKeywords in the same change
// (keywords.go), which is the rule that table states: the deck
// importer stamps what the table admits, and admitting `infect` before
// the tail branched would have badged 47 cards with a rule the engine
// did not keep.

import (
	"strconv"
)

// KeywordInfect and KeywordWither are the canonical tokens for
// CR 702.90 and CR 702.80. Named constants for the same reason
// KeywordChangeling is: they are read from the damage tail, the
// importer, the coverage scan and the client's icon map, and a typo
// in any one of them would silently turn an infect creature back
// into a vanilla one.
const (
	KeywordInfect = "infect"
	KeywordWither = "wither"
)

// KeywordToxic is the bare word CR 702.164 spells with a number after
// it. It is NOT a token on its own: a bare "toxic" names no amount,
// and Scryfall's `keywords` array carries exactly that bare word with
// the N living only in the oracle line. It is the FAMILY key
// canonicalKeywords stores, the way KeywordProtection is: the wire
// tokens are "toxic N", minted by CanonicalToxicToken, and
// CanonicalKeywords refuses the bare word for the same reason it
// refuses a bare "protection".
const KeywordToxic = "toxic"

// ToxicValue parses one ability token as CR 702.164's numbered
// keyword, reporting the N it carries.
//
// The grammar is deliberately tight: the word, exactly one space, and
// a positive decimal integer, with nothing after it. "toxic" alone,
// "toxic 0", "toxic  2", "toxic two" and "toxic 2 1" all answer
// false. Leading zeros are accepted and normalised away, because
// Scryfall's oracle text is the source and it has printed odd
// spacing before; a second space is not the same keyword and guessing
// which one was meant is how a badge ends up lying.
//
// Case and surrounding whitespace are normalised, the same lowercase
// plus trim CanonicalKeywords applies, so a raw oracle line can be
// handed straight in.
func ToxicValue(token string) (int, bool) {
	return numberedKeywordValue(token, KeywordToxic)
}

// CanonicalToxicToken normalises one printed toxic clause to the
// engine's wire form — "Toxic 01" becomes "toxic 1" — reporting
// whether it is one at all.
//
// The sibling of CanonicalKeyword for the one keyword in ADR 0056
// that carries a parameter, and, like ProtectionTokens, the only
// thing that mints the token. CanonicalKeywords calls it, so the deck
// importer, its keyword-line scan and the coverage scan all agree on
// what a printed toxic line is.
func CanonicalToxicToken(s string) (string, bool) {
	n, ok := ToxicValue(s)
	if !ok {
		return "", false
	}
	return KeywordToxic + " " + strconv.Itoa(n), true
}

// ToxicTotal is the card's total toxic value: the sum of the N of
// EVERY `toxic N` ability it has, duplicates included (CR 702.164b —
// "a creature's total toxic value is the sum of all N values of toxic
// abilities that creature has").
//
// This is the only way toxic is read. HasKeyword(c, "toxic") is not,
// and cannot be: the token carries its amount, and a Rat that prints
// toxic 1 under Karumonix's "other Rats you control have toxic 1" has
// a total of 2, not "toxic: yes".
//
// It walks the same ability list in the same zone order HasKeyword
// documents (forEachAbilityToken), so a granted toxic and a printed
// one answer alike on the battlefield, and a card in hand answers off
// its own printed keywords. nil card returns 0.
func ToxicTotal(c *Card) int {
	total := 0
	forEachAbilityToken(c, func(a string) bool {
		if n, ok := ToxicValue(a); ok {
			total += n
		}
		return true
	})
	return total
}

// AppendKeywordAbility appends a keyword token to an ability list
// under the rule the keyword itself has: a CUMULATIVE keyword is
// appended every time, a redundant one only once.
//
// Every keyword in this engine before toxic is redundant when
// repeated (CR 702.80d, 702.90f, 702.15f — a second instance of
// wither, infect or lifelink does nothing), which is why the catalog's
// grant helpers all dedupe on apply and why nothing noticed. Toxic is
// the first keyword where the second instance is the whole point, so
// the dedupe has to become a decision instead of a habit: ADR 0056
// Decision 1 gives it one home, and the catalog's keyword GRANT
// helpers (GrantToAttached, KeywordGrant, GrantKeywordUntilEOT and
// their siblings) append through it. Prowess is the second (#706, CR
// 702.108b): each instance is its own trigger.
//
// The one place that must NOT use it is the synthesised static that
// re-applies a card's own PRINTED keywords: printedCharacteristic has
// already put them in the baseline, and re-appending a printed
// "toxic 1" through here would count it twice.
//
// An empty token is dropped: an ability list with "" in it renders as
// a blank badge.
func AppendKeywordAbility(abilities []string, kw string) []string {
	if kw == "" {
		return abilities
	}
	if !KeywordIsCumulative(kw) {
		for _, a := range abilities {
			if a == kw {
				return abilities
			}
		}
	}
	return append(abilities, kw)
}

// KeywordIsCumulative reports whether repeating this token means
// something: prowess, evolve, riot and unleash, by name, and toxic (CR 702.164b), which is
// recognised by its grammar rather than by a second table, so a
// `toxic 2` that nothing has taught this file about still counts
// twice when it is granted twice.
//
// Exported so it is the single source of truth for the question
// outside this package too — the deck importer (#1510) reads it to
// decide whether a keyword printed twice on one card ("Prowess,
// prowess") should import as one instance or two, and
// printedCharacteristic's merge reads it to decide whether the
// catalog's own PrintedKeywords and the imported Card.Keywords should
// be unioned (present at most once) or taken as the higher of the
// two counts.
func KeywordIsCumulative(kw string) bool {
	// Prowess (CR 702.108b, #706): "if a creature has multiple
	// instances of prowess, each triggers separately", so a second
	// grant is a second trigger and must survive the append.
	if kw == KeywordProwess {
		return true
	}
	// Evolve (CR 702.100d, #1805): the same sentence, the same answer.
	if kw == KeywordEvolve {
		return true
	}
	// Riot (CR 702.136b, #1556): "If a permanent has multiple instances
	// of riot, each works separately" — two instances are two choices.
	// Unleash has no rule of its own on the point, so CR 113.2c's
	// general one applies: "each instance functions independently", and
	// each is its own "you may have it enter with an additional +1/+1
	// counter".
	if kw == KeywordRiot || kw == KeywordUnleash {
		return true
	}
	// Sunburst (CR 702.44d, #1552): "if an object has multiple
	// instances of sunburst, each one works separately".
	if kw == KeywordSunburst {
		return true
	}
	// Annihilator (CR 702.86b, #2073): each instance triggers
	// separately, so a granted "annihilator 2" beside a printed
	// "annihilator 4" is two triggers. Recognised by its grammar, like
	// toxic.
	if _, ok := AnnihilatorValue(kw); ok {
		return true
	}
	// Renown (CR 702.112c, #2049): each instance triggers separately,
	// so a granted "renown 1" (Aragorn, Hornburg Hero) beside a printed
	// one is two triggers.
	if _, ok := RenownValue(kw); ok {
		return true
	}
	// Modular (CR 702.43b, #2012): each instance works separately.
	if _, ok := ModularValue(kw); ok {
		return true
	}
	// Rampage (CR 702.23c, #5769): each instance triggers separately.
	if _, ok := RampageValue(kw); ok {
		return true
	}
	// Undying and persist (#2075, ADR 0113 §4): no rule of their own on
	// the point, so CR 113.2c's "each instance functions independently"
	// — each instance is its own dies trigger.
	if kw == KeywordUndying || kw == KeywordPersist || kw == KeywordOildying {
		return true
	}
	// Exalted (#2538, ADR 0101 amendment 2026-10-08): no rule of its
	// own on the point, so CR 113.2c — each instance is its own
	// trigger, and the Emissary of Soulfire ruling makes each exalted
	// counter one more.
	if kw == KeywordExalted {
		return true
	}
	// Decayed (#2650): no rule of its own on the point, so CR 113.2c —
	// each instance is its own attack trigger.
	if kw == KeywordDecayed {
		return true
	}
	// Melee (#4722): CR 702.121b, each instance triggers separately.
	if kw == KeywordMelee {
		return true
	}
	// Flanking (#5784): CR 702.25b, each instance triggers separately,
	// so Agility on a creature that prints flanking is two triggers.
	if kw == KeywordFlanking {
		return true
	}
	// Ingest (S10-14, #6479): CR 702.115b, each instance triggers
	// separately.
	if kw == KeywordIngest {
		return true
	}
	// Double team (S7-15, #6479): no rule of its own, so CR 113.2c —
	// each instance functions independently (double_team.go).
	if kw == KeywordDoubleTeam {
		return true
	}
	_, ok := ToxicValue(kw)
	return ok
}

// DamageResultSource is the part of a damage source's snapshot that
// decides WHICH RESULT its damage has (CR 120.3), as opposed to how
// much damage there is (the CR 614 window settles that first) or what
// rides along with it (deathtouch, lifelink, the commander tally).
//
// It is a struct rather than three arguments because all three are
// read off the source at the same moment, for the same reason: the
// damage tail is a snapshot taken when the event is CREATED, so that
// a CR 616 prompt answered after the source has died still deals the
// damage the source had. ADR 0056 Decision 2 puts these three fields
// on `damageTail` and fills them from one reader alongside deathtouch
// and lifelink; this type is the shape that reader returns.
type DamageResultSource struct {
	// Infect is CR 702.90: damage to a player is poison counters
	// instead of life loss, damage to a creature is -1/-1 counters
	// instead of marked damage.
	Infect bool

	// Wither is CR 702.80: damage to a CREATURE is -1/-1 counters
	// instead of marked damage. It says nothing about players, which
	// is why wither damage to a player is ordinary life loss.
	Wither bool

	// ToxicTotal is the source's CR 702.164b total toxic value, summed
	// over every instance. Read by the player branch only, and only
	// for combat damage.
	ToxicTotal int

	// Proliferatelink is "Damage dealt by this creature also causes you to
	// proliferate that many times" (Phyrexian Seedling, S82 GAP6): not a
	// counter result, so Any ignores it; read by proliferateLinkLocked
	// after the damage lands. Additive.
	Proliferatelink bool `json:",omitempty"`
}

// SourceDamageResultTraits reads the three keywords off a damage
// source card.
//
// It takes a card rather than an ID on purpose: ADR 0056 Decision 2
// makes finding the source — battlefield, then the stack, then
// last-known information — ONE reader shared with deathtouch and
// lifelink, and that reader belongs next to them in the tail. This
// function is what it calls once it has the card, so the "which
// keywords" half cannot drift from the "which card" half by living
// in a different file from either.
//
// nil card carries none of the three. That is what "a source with
// infect" means for a spell that has left the stack or a source the
// engine can no longer see, and it is the same answer deathtouch and
// lifelink give today.
func SourceDamageResultTraits(c *Card) DamageResultSource {
	if c == nil {
		return DamageResultSource{}
	}
	return DamageResultSource{
		Infect:     HasKeyword(c, KeywordInfect),
		Wither:     HasKeyword(c, KeywordWither),
		ToxicTotal: ToxicTotal(c),
		// S82 GAP6.
		Proliferatelink: HasKeyword(c, KeywordProliferatelink),
	}
}

// DamageResultTraitsOfAbilities is SourceDamageResultTraits over a bare
// ability list — a departed permanent's last-known Characteristic
// (#1396, CR 608.2h: a source that has left deals its damage with the
// keywords it had as it last existed). The record holds Effective() as
// it last stood, so its tokens are exactly what HasKeyword and
// ToxicTotal read off the live card, and this answers the same way.
func DamageResultTraitsOfAbilities(abilities []string) DamageResultSource {
	var s DamageResultSource
	for _, a := range abilities {
		switch a {
		case KeywordInfect:
			s.Infect = true
		case KeywordWither:
			s.Wither = true
		case KeywordProliferatelink:
			s.Proliferatelink = true
		default:
			if n, ok := ToxicValue(a); ok {
				s.ToxicTotal += n
			}
		}
	}
	return s
}

// Any reports whether this source changes the result of its damage at
// all. The fast path for the branches: a board with no infect, wither
// or toxic on it answers one bool and lands exactly as it does today.
func (s DamageResultSource) Any() bool {
	return s.Infect || s.Wither || s.ToxicTotal > 0
}

// DamageToCreature splits settled damage to a creature into the two
// results CR 120.3d and CR 120.3e allow: -1/-1 counters when the
// source has infect or wither, marked damage otherwise. Never both —
// they are alternatives, not additions, unlike the CR 120.3c loyalty
// clause, which is additive and is not this function's business.
//
// `amount` is the POST-replacement number. A non-positive amount is
// fully prevented damage and has no result at all: no counters, no
// mark (ADR 0056, and the Grafted Exoskeleton ruling — prevented
// damage gives no counters).
//
// Infect and wither together are still one set of counters. CR 702.90
// and CR 702.80 name the same result, and a source with both is not
// dealt with twice.
//
// What this function does NOT answer, because the rules put it
// elsewhere: deathtouch (CR 702.2b is about damage DEALT, so the
// lethal flag is set whether or not the counters are replaced away),
// the planeswalker and battle clauses, and how many counters
// actually land once the counter window has had them — which is the
// Vizier of Remedies ruling, and why the caller places them through
// the window rather than writing them.
func (s DamageResultSource) DamageToCreature(amount int) (minusOneCounters, markedDamage int) {
	if amount <= 0 {
		return 0, 0
	}
	if s.Infect || s.Wither {
		return amount, 0
	}
	return 0, amount
}

// DamageToPlayer splits settled damage to a player into poison
// counters and life loss (CR 120.3a, 120.3b, 120.3g).
//
// Infect replaces the life loss with that much poison. Toxic ADDS its
// total on top, and only for COMBAT damage — the toxic rulings are
// explicit that it "doesn't change the amount of combat damage" and
// does nothing on noncombat damage or on damage to a creature or
// planeswalker. Wither is absent here by design: CR 702.80 is about
// creatures, so a wither source hitting a player just loses them life.
//
// The poison is returned as ONE number, not as an infect number and a
// toxic number, because CR 120.4c processes a damage event into its
// results in one step: under a halving replacement a single event of
// 3 gives 1, where two events of 2 and 1 would give 1 + 0. ADR 0056
// Decision 4 rejects the two-placement shape for exactly that reason.
//
// The toxic total is not scaled by the amount: a damage doubler
// changes the life loss and leaves the poison alone, which is what
// the Pestilent Syphoner ruling says. A non-positive amount is
// prevented damage and gives neither result, so a Fog stops the
// poison too.
//
// The caller still owes the damage event everything that is about
// damage rather than about its result: the CR 903.10a commander
// tally accrues on infect combat damage like any other, lifelink
// credits the damage amount, and EventDealDamage fires either way.
// Only the life change is replaced here, which is why infect damage
// fires no EventChangeLife and no "whenever a player loses life".
func (s DamageResultSource) DamageToPlayer(amount int, combat bool) (poison, lifeLoss int) {
	if amount <= 0 {
		return 0, 0
	}
	if s.Infect {
		poison = amount
	} else {
		lifeLoss = amount
	}
	if combat && s.ToxicTotal > 0 {
		poison += s.ToxicTotal
	}
	return poison, lifeLoss
}

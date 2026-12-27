package game

import "github.com/google/uuid"

// player_statics.go — CR 702.16b and CR 702.11c: the abilities a
// PLAYER has, and the one place they are read.
//
// ADR 0072 §10 listed this as out of scope with one reason: "Player
// carries no ability slice, so 'you have protection from everything'
// has nowhere to live and no consumer". The ADR's 2026-09-22
// amendment (#1197) gives it both, and this file is the both.
//
// NOTHING IN THE GRAMMAR CHANGES. A player's protection is the same
// token a permanent's is, parsed by the same closed-grammar reader in
// protection.go, matched against the same source snapshot. What is new
// is a second kind of thing that can HAVE a quality. That is why
// PlayerStatic.Keyword is a string in the engine's existing vocabulary
// rather than a player-side enum: "protection from everything" means
// one thing in this engine and exactly one file parses it.
//
// TWO SOURCES, AND ONLY ONE OF THEM IS STORED:
//
//   - DERIVED — a permanent on the battlefield whose printed static is
//     "You have hexproof" (Leyline of Sanctity, Aegis of the Gods).
//     Declared as effects.Spec.PlayerKeywords, read through
//     CatalogPlayerKeywords on every query and written nowhere. Two
//     Leylines therefore compose, and one of them leaving cannot
//     revoke the other's grant — the argument CatalogHandSize
//     (#338) and land_drops.go both make at length.
//
//   - GRANTED — a resolved spell or triggered ability, "you gain
//     protection from everything until your next turn" (Teferi's
//     Protection, The One Ring). This one HAS to be stored: the source
//     is in a graveyard a moment after it resolves, which is the same
//     reason ScopedEffect exists. It carries a CR 611.2 Duration and
//     is swept through durationExpiredLocked, the one function ADR
//     0063 says decides when any continuous effect in this game ends.
//
// WHY NOT A ScopedEffect. The registry next door looks like the
// obvious home and is the wrong one: a ScopedEffect is adapted into a
// ContinuousEffect and applied by the CR 613 layer pass, whose Apply
// signature is (*Characteristic, *Card) — a characteristic of an
// OBJECT. A player has no Characteristic and no layer, exactly as
// Spec.NoMaxHandSize and Spec.CostModifiers already argue for
// themselves. So this is a third thing beside the two registries, and
// a small one: a token, an attribution and a duration.
//
// THREE CONSUMERS, one predicate each, all of them a branch that
// already existed and returned early:
//
//	targeting   canPlayerBeTargetedByLocked   targets.go               CR 702.11c / 702.16b / 702.18a
//	damage      protectionPreventsDamageLocked builtin_replacements.go CR 702.16e
//	attachment  attachmentLegalLocked          attach.go               CR 702.16c
//
// Since #1195, #1200 and #1316 three other kinds of entry ride this
// slice and have readers of their own: a granted cast-timing statement
// (PlayerStatic.Timing, castTimingVerdictLocked in cast_timing.go),
// "your life total can't change" (PlayerStatic.LifeTotalLocked,
// playerLifeTotalCantChangeLocked in life_lock.go) and a granted
// cast-BAN (PlayerStatic.CastBan, castBanForbidsLocked in cast_ban.go).
// None of the three carries a Keyword, so none reaches the walk below.
// Nor do the two that came later: "you can't lose this turn"
// (PlayerStatic.GameEnd, game_end_gates.go) and "your spells can't be
// countered this turn" (PlayerStatic.CantBeCountered,
// counter_shield_grants.go).
//
// The bot's move enumerator and the client's legal_targets follow by
// construction: both read legalTargetsLocked, which is the targeting
// consumer. Neither learns the rule, so neither can disagree with it.

// KeywordHexproof is CR 702.11's token. Named here because it is now
// read from two packages and spelled in card files, and a typo in a
// hand-written token grants nothing at all — the same argument
// ProtectionFromChosenPlayer carries in protection.go.
const KeywordHexproof = "hexproof"

// KeywordShroud is CR 702.18's token: "this permanent or player can't
// be the target of spells or abilities". On a player it is granted by
// Gilded Light (#5842) and read by canPlayerBeTargetedByLocked, which,
// unlike for hexproof, does not ask who controls the source.
const KeywordShroud = "shroud"

// KeywordFlying is the token a player has while an effect says they
// "gain flying" (Sarah's Wings, S82 gap7 batch f042, #6479). The rule it
// carries is "players with flying can't be dealt damage by creatures without
// flying" (playerFlyingPreventsDamageLocked); it is not a combat ability.
const KeywordFlying = "flying"

// PlayerStatic is ONE ability a player has, with the duration it has
// it for. The player-level twin of ScopedEffect, and deliberately
// much less: no closure, no layer, no timestamp.
//
// IMMUTABILITY CONTRACT, the same one ScopedEffect and CastPermission
// carry: every field is written once at registration and never
// mutated. Clone copies the slice into a fresh backing array and the
// sweep replaces the slice rather than compacting it, so an undo
// snapshot taken mid-turn still holds the grants that were live when
// it was taken.
//
// PLAIN DATA by construction, which is what lets it be mirrored into
// the snapshot rather than rebuilt, and what keeps it out of the
// restorability census: there is no closure here for a restore to
// fail to bring back.
type PlayerStatic struct {
	// Keyword is an engine ability token, in the same vocabulary a
	// Card's abilities use: "hexproof", or a protection token that
	// ParseProtectionQuality accepts ("protection from everything").
	//
	// A token this engine cannot parse grants nothing at all, which
	// is the direction protection.go's closed grammar already errs
	// in. Build protection tokens with the constants and constructors
	// in protection.go, never by hand.
	//
	// EMPTY on a timing statement (see Timing below), which is what
	// keeps one out of playerAbilityTokensLocked's answer.
	Keyword string `json:"keyword"`

	// Timing is a granted cast-TIMING statement — "you may cast
	// spells this turn as though they had flash" (Emergence Zone),
	// "until your next turn, you may cast sorcery spells as though
	// they had flash" (Teferi, Time Raveler's +1). CR 307.1 and
	// CR 702.8; #1195, cast_timing.go.
	//
	// The zero value (`Timing.Timing == TimingNormal`) says nothing
	// and is what every ability grant carries, so the two kinds of
	// entry are told apart by the payload rather than by a
	// discriminator field.
	//
	// It is HERE rather than in a registry of its own because a
	// granted timing statement and a granted "you have hexproof" are
	// the same kind of thing — an ability a PLAYER has for a CR 611.2
	// duration — and a second player-level slice would have meant two
	// sweeps, two clones, two snapshot fields and two readings of one
	// Duration. #1195 shipped its own for a day and folded it onto
	// this one. Its READER is castTimingVerdictLocked, not
	// playerAbilityTokensLocked: a timing statement is not a token
	// and has no protection quality to parse.
	//
	// Plain data, like everything else here — CastTimingRule is
	// flags, two strings and a zone.
	//
	// No `omitzero`: this field is part of GameSnapshot's graph
	// (PlayerSnapshot.Statics[].Timing). When the module's floor was
	// below Go 1.24 a build on an older toolchain always wrote it while
	// a newer one omitted it at its zero value — the divergence #1492
	// found. It is always written; omitzero_tag_guard_test.go holds that.
	Timing CastTimingRule `json:"timing"`

	// LifeTotalLocked is "your life total can't change" (CR 119.7,
	// CR 119.8) — Teferi's Protection, Teferi's Reproach. #1200,
	// ADR 0085, life_lock.go.
	//
	// The THIRD payload, and the third kind of entry on this slice.
	// Like Timing it carries no Keyword, which is what keeps it out
	// of playerAbilityTokensLocked's answer: the kinds are told apart
	// by their payload rather than by a discriminator field, for the
	// reason Timing's comment gives above.
	//
	// It is HERE for the same reason Timing is — one slice, one
	// sweep, one durationExpiredLocked read, one clone and one
	// snapshot field — and because a life-total lock is a statement
	// about a PLAYER for a CR 611.2 duration, which is exactly what
	// this slice is for. ADR 0085 Decision 1 has the argument against
	// the registry #1200 named (Game.TurnScopedReplacements, whose
	// closures are censused `dropped`).
	//
	// Its READER is playerLifeTotalCantChangeLocked, not
	// playerAbilityTokensLocked: the lock is not an ability the
	// player HAS and has no protection quality to parse. The DERIVED
	// half — Platinum Emperion's printed static — is not in this
	// slice at all, exactly as Leyline of Sanctity's hexproof is not.
	LifeTotalLocked bool `json:"lifeTotalLocked,omitempty"`

	// LifeFloorOne is "damage that would reduce your life total to less
	// than 1 reduces it to 1 instead" (Angel's Grace, #3172). Another
	// payload-told kind of entry, like LifeTotalLocked, with no Keyword.
	// The damage is still dealt in full (lifelink, "is dealt damage"
	// triggers and the commander tally see all of it); only the life it
	// costs is capped, so the part that cost no life rides the event as
	// DamageNotLifeLoss. Its READER is playerLifeFloorLocked
	// (life_floor.go).
	LifeFloorOne bool `json:"lifeFloorOne,omitempty"`

	// LifeLossLocked is "you can't lose life" for a duration (Courageous
	// Resolve's fateful hour, S82 GAP batch 120; CR 119.8). Another
	// payload-told kind of entry, like LifeTotalLocked, with no Keyword:
	// where that lock stops every life change, this one stops only a LOSS,
	// so the player can still gain life. Its READER is
	// playerLifeLossLockedLocked (life_lock.go).
	LifeLossLocked bool `json:"lifeLossLocked,omitempty"`

	// CreaturesEnterWithCounters is "each creature you control enters with
	// N additional <kind> counters on it" for a duration (Arlinn, the
	// Pack's Hope's +1, #3172). Another payload-told kind of entry; its
	// READER is the playerEntryCountersReplacement built-in
	// (player_entry_counters.go). Nil on every other kind of entry.
	CreaturesEnterWithCounters *EntryCounterGrant `json:"creaturesEnterWithCounters,omitempty"`

	// CastBan is a granted "you/they can't cast …" statement with a
	// CR 611.2 duration — Avatar's Wrath's "until your next turn, your
	// opponents can't cast spells from anywhere other than their
	// hands", Mandate of Peace's "your opponents can't cast spells this
	// turn". #1316, ADR 0066's 2026-09-23 amendment, cast_ban.go.
	//
	// The FOURTH payload, and the fourth kind of entry on this slice.
	// Like Timing and LifeTotalLocked it carries no Keyword, which is
	// what keeps it out of playerAbilityTokensLocked's answer; unlike
	// them it needs its own presence bit rather than reading one off a
	// zero value, because CastBanRule's own zero value (no exception,
	// no count) is Mandate of Peace's actual ban and not "nothing to
	// say" — CastBanRule.Kind is that bit, CastBanNone its zero value.
	//
	// Its READER is castBanForbidsLocked, consulted from CastGateLocked
	// beside the battlefield's CastRestrictions — the third source that
	// function's own doc comment reserved. There is no DERIVED half:
	// every printed permanent that restricts casting already has one
	// (CastRestriction, cast_gate.go), and nothing in the catalog needs
	// a battlefield-derived ban with a DURATION, which is the one thing
	// a permanent's continued presence already gives it for free.
	//
	// No `omitzero`, for Timing's reason above (#1492).
	CastBan CastBanRule `json:"castBan"`

	// GameEnd is a granted "you can't lose the game this turn" /
	// "your opponents can't win the game this turn" (CR 104.3,
	// Angel's Grace). #749, ADR 0057's 2026-09-24 amendment,
	// game_end_gates.go.
	//
	// The FIFTH payload, told apart like the others by its payload:
	// a zero GameEndGate says nothing. Its Scope is relative to the
	// player this entry is on — the caster — so "your opponents
	// can't win" is one entry, not one per opponent. Its READER is
	// forEachGameEndGateLocked. A GameEndGrant rather than a
	// GameEndGate because it carries no While: a granted gate has no
	// permanent to read a condition off.
	//
	// No `omitzero`, for Timing's reason above (#1492): it is always
	// written, and a zero grant reads back as "says nothing".
	GameEnd GameEndGrant `json:"gameEnd"`

	// CantBeCountered is a granted "<these> spells can't be countered
	// this turn" (Veil of Summer, Domri, Anarch of Bolas's +1) or a
	// one-use "the next <this kind of> spell you cast this turn can't
	// be countered" (Insist, Mistrise Village). ADR 0106 §4 decisions 2
	// and 3, #1806, counter_shield_grants.go.
	//
	// The SIXTH payload. Its presence bit is CounterShieldGrant.Active,
	// for CastBan's reason: the zero grant (every spell, "you
	// control") is Veil of Summer's real one, not "nothing to say".
	// Like every payload but Keyword it carries no Keyword, which keeps
	// it out of playerAbilityTokensLocked's answer. Its READERS are the
	// counter gate (counterShieldGrantedLocked, for a turn grant) and
	// the cast (spendCounterShieldPromisesLocked, for a promise, which
	// is never read at the gate).
	//
	// No `omitzero`, for Timing's reason above (#1492).
	CantBeCountered CounterShieldGrant `json:"cantBeCountered"`

	// NextSpell is a one-use "the next <kind> spell you cast <this turn>
	// <does X>" promise: flash, a cost reduction, an extra counter, can't
	// be countered. #1852, next_spell_promise.go. The EIGHTH payload,
	// told apart by NextSpellPromise.Active; it carries no Keyword. Its
	// READERS are the timing verdict (flash), the cost pass (reduction)
	// and the cast (the spend). No `omitzero`, for Timing's reason above.
	NextSpell NextSpellPromise `json:"nextSpell"`

	// KeepManaColors is a granted "you don't lose unspent <colour>
	// mana as steps and phases end" for a duration (The Last Agni Kai's
	// "until end of turn, you don't lose unspent red mana"). #2166,
	// mana_keep.go. The SEVENTH payload, told apart by its payload: a
	// non-empty list is the presence bit, and like the others it
	// carries no Keyword. Its READER is manaKeepColorsLocked, the
	// step-boundary sweep. Colours are "W"/"U"/"B"/"R"/"G"/"C".
	KeepManaColors []string `json:"keepManaColors,omitempty"`

	// HandSize is a granted change to the player's maximum hand size for
	// a duration: "your maximum hand size is reduced by three for the
	// rest of the game" (Inspired Idea), "you have no maximum hand size
	// until your next turn" (Enter the Infinite). ADR 0113's amendment
	// of 2026-10-08 (#2108), max_hand_size.go. Told apart from the
	// other payloads by HandSizeGrant.Active; it carries no Keyword. Its
	// READER is EffectiveMaxHandSizeLocked, which folds it with the
	// battlefield statics in CR 613.11 timestamp order. No `omitzero`,
	// for Timing's reason above (#1492).
	HandSize HandSizeGrant `json:"handSize"`

	// CantAttack is a granted "this player can't attack <Protected> or
	// permanents they control during their next turn" (The Second
	// Doctor's How Civil of You). ADR 0063's amendment of 2026-10-08
	// (#2109), cant_attack_player.go; the 2026-10-10 amendment (#2719)
	// added a "this turn" window and a narrower CantAttackScope
	// (Sandswirl Wanderglyph, Web of Inertia, Jace, Multiverse
	// Architect). The TENTH payload, told apart by
	// CantAttackGrant.Protected being non-nil; it carries no Keyword.
	// It is stored on the RESTRICTED player. Its READER is
	// playerCantAttackRefusalLocked, called from
	// canAttackTargetWithLocked. No `omitzero`, for Timing's reason
	// above (#1492).
	CantAttack CantAttackGrant `json:"cantAttack"`

	// ActivationTiming is a granted "you may activate loyalty abilities of
	// <subtype> planeswalkers you control any time you could cast an
	// instant" for a duration (Jace's Machinations). #2797,
	// activation_timing_grant.go. The ELEVENTH payload, told apart by
	// ActivationTimingGrant.Timing being non-empty; it carries no Keyword.
	// Its READER is activationTimingVerdictLocked, which folds it with the
	// derived statements of the battlefield and the emblems. No
	// `omitzero`, for Timing's reason above (#1492).
	ActivationTiming ActivationTimingGrant `json:"activationTiming"`

	// HandRevealed is a granted "<player> plays with their hand revealed"
	// for a duration (Stromgald Spy's "for as long as this creature
	// remains on the battlefield"). ADR 0199, #3953, hand_revealed.go.
	// The TWELFTH payload, told apart by the bit; it carries no Keyword.
	// It is stored on the player whose hand is revealed. Its READER is
	// HandRevealedLocked, which folds it with the battlefield statics
	// (Telepathy, Revelation).
	HandRevealed bool `json:"handRevealed,omitempty"`

	// AttackDirection is a granted "each player may attack only the
	// nearest opponent in <direction> and planeswalkers controlled by
	// that opponent" for a duration (Teyo, Geometric Tactician's −2,
	// "until your next turn"). ADR 0206, #4197, attack_direction.go. The
	// THIRTEENTH payload, told apart by a non-empty direction; it
	// carries no Keyword. It is written on EVERY player by one grant.
	// Its READER is attackDirectionRefusalLocked, called from
	// canAttackTargetWithLocked, which folds it with the battlefield's
	// derived rules (Pramikon, Sky Rampart).
	AttackDirection AttackDirection `json:"attackDirection,omitempty"`

	// ManaAbility is a granted player mana ability for a duration:
	// Channel's "until end of turn, any time you could activate a mana
	// ability, you may pay 1 life. If you do, add {C}." #4885,
	// player_mana_ability.go. The FOURTEENTH payload, told apart by
	// being non-nil; it carries no Keyword. Its READERS are
	// PlayerManaAbilitiesLocked (the view and the enumerator) and
	// ActivatePlayerManaAbility. Written once, never mutated, so the
	// shallow copy clonePlayerStatics makes shares it safely.
	ManaAbility *PlayerManaAbility `json:"manaAbility,omitempty"`

	// CantActivateAbilities is a granted "<player> can't activate
	// abilities" for a duration (Sen Triplets' "this turn, that player
	// can't cast spells or activate abilities", #5922),
	// player_activation_ban.go. The FIFTEENTH payload, told apart by the
	// bit; it carries no Keyword. It is stored on the RESTRICTED player,
	// and it reaches every ability, mana abilities included: the clause
	// names no exception (CR 602.5, CR 605.1a). Its READER is
	// playerActivationBanLocked, the first source ActivationGateLocked
	// asks.
	CantActivateAbilities bool `json:"cantActivateAbilities,omitempty"`

	// NonManaOnly narrows a CantActivateAbilities grant to abilities that
	// aren't mana abilities (Abeyance's "that player can't activate
	// abilities that aren't mana abilities", CR 605.1a). Additive: unset
	// is the whole-ban Sen Triplets reads.
	NonManaOnly bool `json:"nonManaOnly,omitempty"`

	// CantActivateLoyaltyAbilities is a granted "<player> can't activate
	// planeswalkers' loyalty abilities" for a duration (Revel in Silence,
	// #5502), player_activation_ban.go. The SIXTEENTH payload, told apart
	// by the bit; it carries no Keyword. Stored on the RESTRICTED player.
	// It reaches only a loyalty ability whose source is a planeswalker
	// (CR 606.1); its READER is playerLoyaltyBanLocked, the second source
	// ActivationGateLocked asks.
	CantActivateLoyaltyAbilities bool `json:"cantActivateLoyaltyAbilities,omitempty"`

	// ManaCounterPool is The Snapstone Wielder's "for the rest of the
	// game, … During each of your turns, you can spend mana of any color
	// equal to the number of mana counters you have" (S82 GAP12, #6479,
	// mana_counter_pool.go), granted for an indefinite duration as the
	// game begins. The SEVENTEENTH payload, told apart by the bit; it
	// carries no Keyword. Its READERS are manaCounterPoolSourceLocked
	// (the offer and its activation).
	ManaCounterPool bool `json:"manaCounterPool,omitempty"`

	// Source is the card that granted it, for the log and for the
	// view's attribution. Never read by any rule: a granted ability
	// outlives its source, which is the whole reason it is stored
	// here rather than derived from the battlefield.
	Source uuid.UUID `json:"source,omitempty"`

	// Label is human-readable attribution ("Teferi's Protection —
	// protection from everything"). Not a rules input.
	Label string `json:"label,omitempty"`

	// Duration is how long the player has it (CR 611.2), read by the
	// same durationExpiredLocked every other continuous effect in the
	// game is ended by. The zero value is "until end of turn".
	Duration Duration `json:"duration,omitempty"`
}

// CatalogPlayerKeywords returns the player-level abilities a
// battlefield permanent with this catalog key grants its CONTROLLER —
// []string{"hexproof"} for Leyline of Sanctity and Aegis of the Gods,
// nil for everything else. Populated at init time by the cards/effects
// package from effects.Spec.PlayerKeywords. A nil hook (no catalog
// wired) means no player has a derived ability.
//
// Derived rather than written, for the reason CatalogHandSize
// spells out: a "set on enter, restore on leave" design has to answer
// "restore to what?", and gets two real cases wrong — two Leylines,
// where the first to leave would strip a hexproof the second is still
// granting, and a player whose abilities were changed by something
// else in between. Derivation has no stored value to strand, so
// neither case exists, and undo needs no new state to clone.
var CatalogPlayerKeywords func(oracleID string) []string

// PlayerKeywordIf is a permanent's printed static that gives its
// CONTROLLER an ability only while a condition holds: "During your
// turn, you and this creature have hexproof" (Gruul Spellbreaker,
// CR 702.11c), "As long as Captain America has a shield counter on him,
// you … have hexproof". #2013, ADR 0072's 2026-10-16 amendment.
//
// The conditional twin of CatalogPlayerKeywords' plain token, and
// DERIVED for the same reason: nothing is written to the player, so the
// condition is asked on every query (CR 611.3a — a static ability's
// effect is not locked in) and the answer changes the moment the turn
// does, with nothing to sweep and nothing for undo to carry.
//
// Declared in the catalog, never stored: While is a closure and a
// PlayerStatic is plain data, which is why a granted ability can't carry
// one and this type is not a PlayerStatic.
type PlayerKeywordIf struct {
	// Keyword is the token, in PlayerKeywords' vocabulary: "hexproof",
	// a "hexproof from …" or a "protection from …" token.
	Keyword string
	// While is the condition, asked with the granting permanent as it is
	// on the battlefield now. Nil grants nothing (the weaker direction).
	// It runs under g.mu, read or write, so it may only READ, and it
	// must not ask a player's abilities: that would recurse into this
	// walk.
	While func(g *Game, source Card) bool
	// Label is the printed sentence for the tile's ability row ("During
	// your turn, you have hexproof."). Not a rules input.
	Label string
}

// CatalogPlayerKeywordsIf returns the conditional player abilities a
// battlefield permanent with this catalog key grants its controller,
// nil for everything else. Populated from effects.Spec.PlayerKeywordsIf
// and read beside CatalogPlayerKeywords by the same walk. A nil hook
// means no permanent grants a conditional one.
var CatalogPlayerKeywordsIf func(oracleID string) []PlayerKeywordIf

// GrantPlayerStaticForEffect gives `player` an ability for a duration
// — "you gain protection from everything until your next turn". The
// *ForEffect surface: caller must hold g.mu (write), which a
// resolution frame already does.
//
// `keyword` is an engine token; an empty one is a no-op rather than an
// error, so a card file that computed its token and got nothing grants
// nothing rather than granting "".
//
// Build the duration with the constructors in duration.go —
// g.UntilYourNextTurnDuration(p) for both of this seam's cards. The
// zero value is "until end of turn", so a caller that forgets gets the
// shortest answer rather than a permanent one.
func (g *Game) GrantPlayerStaticForEffect(player uuid.UUID, keyword, label string, source uuid.UUID, d Duration) {
	if keyword == "" {
		return
	}
	p := g.playerByIDLocked(player)
	if p == nil {
		return
	}
	p.Statics = append(p.Statics, PlayerStatic{
		Keyword:  keyword,
		Source:   source,
		Label:    label,
		Duration: d,
	})
}

// playerAbilityTokensLocked is THE reader: every ability `p` has right
// now, derived grants first and stored ones after, in the order a
// reader would expect to see them explained.
//
// The player-side twin of forEachAbilityToken (keywords.go), and like
// it a walk with an early-out rather than a slice, because every
// consumer is asking a yes/no question and the common answer is "this
// player has nothing at all".
//
// THE DURATION IS TESTED HERE as well as in the sweep. The sweep is
// hygiene, run at known moments (cleanup, the beginning of a turn);
// the reader is the truth and has to be right between them — a
// protection that ends as your next turn begins must not still be
// answering during the priority round that ends the previous turn.
// That is the posture CastPermissionActiveForEffect takes for exactly
// the same reason.
//
// Caller must hold g.mu (read or write).
func (g *Game) playerAbilityTokensLocked(p *Player, fn func(token string) bool) {
	if p == nil {
		return
	}
	if (CatalogPlayerKeywords != nil || CatalogPlayerKeywordsIf != nil) && g.Battlefield != nil {
		// The battlefield's permanents, then p's face-up schemes, whose
		// statics function from the command zone (CR 314.4): I Am
		// Untouchable's "You ... have hexproof".
		sources := make([]*Card, 0, len(g.Battlefield.Cards))
		for i := range g.Battlefield.Cards {
			sources = append(sources, &g.Battlefield.Cards[i])
		}
		sources = append(sources, g.faceUpSchemeSourcesLocked(p)...)
		for _, c := range sources {
			if c.Controller != p.ID {
				continue
			}
			// CatalogAbilityKey, not CatalogKey: "you have hexproof"
			// is a static ability of the permanent, so a Leyline that
			// has lost its abilities (layer 6) stops granting it. The
			// empty KEY is the skip, so a token is walked like any
			// other permanent (ADR 0083 decision 3).
			key := catalogAbilityKeyOf(c)
			if key == "" {
				continue
			}
			if CatalogPlayerKeywords != nil {
				for _, tok := range CatalogPlayerKeywords(key) {
					if tok = derivedPlayerToken(c, tok); tok == "" {
						continue
					}
					if !fn(tok) {
						return
					}
				}
			}
			// #2013: "during your turn, you … have hexproof". The
			// condition is asked here, on every query, with the
			// permanent as it is now (CR 611.3a).
			if CatalogPlayerKeywordsIf != nil {
				for _, kw := range CatalogPlayerKeywordsIf(key) {
					if kw.While == nil || !kw.While(g, *c) {
						continue
					}
					tok := derivedPlayerToken(c, kw.Keyword)
					if tok == "" {
						continue
					}
					if !fn(tok) {
						return
					}
				}
			}
		}
	}
	for _, s := range p.Statics {
		// #1195: an entry carrying a cast-timing statement is not an
		// ability token and has no keyword to offer. Skipped before
		// the duration is read, because the cheapest way to not be
		// this walk's business is to say so first.
		if s.Keyword == "" {
			continue
		}
		if g.durationExpiredLocked(s.Duration, false) {
			continue
		}
		if !fn(s.Keyword) {
			return
		}
	}
}

// derivedPlayerToken is the token a granting permanent's declared one
// stands for. #2742: the chosen card type is on the granting permanent,
// so it is read here, where the permanent is in hand; nothing chosen is
// "" and grants nothing. Every other token is itself.
func derivedPlayerToken(c *Card, tok string) string {
	if tok == ProtectionFromTheChosenCardType {
		return ProtectionFromCardType(c.ChosenOption)
	}
	if tok == ProtectionFromTheChosenCardName {
		return ProtectionFromCardName(c.ChosenName)
	}
	return tok
}

// PlayerAbilitiesForEffect is the *ForEffect surface over the reader:
// every ability this player has right now, as tokens, in the order
// above. For the protocol projection's badge and for card files that
// want to ask.
//
// Caller must hold g.mu (read or write).
func (g *Game) PlayerAbilitiesForEffect(p *Player) []string {
	var out []string
	g.playerAbilityTokensLocked(p, func(tok string) bool {
		out = append(out, tok)
		return true
	})
	return out
}

// PlayerHasKeywordLocked reports whether the player has a bare ability
// token — "hexproof". Not for protection: a protection token carries a
// parameter and is asked with PlayerProtectedFromLocked.
//
// Caller must hold g.mu (read or write).
func (g *Game) PlayerHasKeywordLocked(p *Player, keyword string) bool {
	found := false
	g.playerAbilityTokensLocked(p, func(tok string) bool {
		if tok == keyword {
			found = true
			return false
		}
		return true
	})
	return found
}

// PlayerProtectedFromLocked is the player-side MatchedProtection: does
// this player have protection from a source with these
// characteristics, and if so WHICH quality refused (CR 702.16b)?
//
// The quality is returned for the same reason the object side returns
// it: the player-facing sentence names it ("you have protection from
// everything"), and naming it is the whole reason the token keeps the
// card's own spelling.
//
// A nil src is an unknown source and matches nothing — except
// "protection from everything", which CR 702.16j says names no
// characteristic to look up. Identical to the object side, on purpose.
//
// Caller must hold g.mu (read or write).
func (g *Game) PlayerProtectedFromLocked(p *Player, src *Characteristic) (ProtectionQuality, bool) {
	var (
		out   ProtectionQuality
		found bool
	)
	g.playerAbilityTokensLocked(p, func(tok string) bool {
		q, ok := ParseProtectionQuality(tok)
		if !ok {
			return true
		}
		// No bindProtectionQuality: CR 702.16k's "the chosen player"
		// quality lives on a PERMANENT's as-enters choice (#980) and a
		// player has no such field. A player-quality token granted to
		// a player therefore protects from nobody, which is the weaker
		// half of that gap and the direction this engine errs in. No
		// catalogued card prints it — see ADR 0072's amendment §A4.
		//
		// "Each of your opponents" (#2745) is bound, to this player.
		q = bindPlayerProtectionQuality(p.ID, q)
		if q.matchesAt(g, src) {
			out, found = q, true
			return false
		}
		return true
	})
	return out, found
}

// canPlayerBeTargetedByLocked is the targeting choke point's player
// half: may the spell or ability `src` describes choose this player as
// a target?
//
// The object-side twin is CanBeTargetedBy (keywords.go), whose doc
// comment used to end "players are not covered… TargetPlayer refs pass
// this gate by not reaching it". They reach it now.
//
//   - hexproof (CR 702.11c) — can't be the target of spells or
//     abilities your OPPONENTS control. So the test is the
//     CONTROLLER's, and a hexproof player may still target THEMSELVES.
//     That half is load-bearing rather than a nicety: Leyline of
//     Sanctity must not stop you casting your own Sylvan Library, and
//     a player who could not target themselves could not pay a cost or
//     aim their own drain.
//   - protection (CR 702.16b) — can't be the target of spells with the
//     stated quality, or of abilities from a SOURCE with it. Tested
//     against the source OBJECT, never its controller, exactly as it
//     is for a permanent.
//   - shroud (CR 702.18a) — can't be the target of spells or abilities,
//     WHOEVER controls them (#5842, Gilded Light). Unlike hexproof it
//     asks no question about the source, so a shrouded player's own
//     spell can't target them either, and no hexproof waiver (Kaya,
//     #1560) reaches it: those statics name hexproof, not shroud.
//
// A nil player returns true — a caller that has lost the seat has an
// existence problem, which the walk that wraps this reports
// separately.
//
// ONE WALK, and the source snapshot built at most once inside it.
// This is the hottest reader of the three: the targeting enumeration
// asks it once per seat, and the view asks the enumeration once per
// card a viewer could cast. Nearly every seat in nearly every game
// has no abilities at all, so the walk ends immediately and
// src.Characteristics() — which copies a Characteristic — is never
// reached.
//
// Caller must hold g.mu (read or write).
func (g *Game) canPlayerBeTargetedByLocked(p *Player, src TargetSource) bool {
	if p == nil {
		return true
	}
	// CR 801.4 (ADR 0250 §3): a player outside the range of influence of
	// the source's controller can't be its target.
	if !g.WithinInfluenceLocked(src.Controller, p.ID) {
		return false
	}
	// #5718: "players can't be the targets of spells or activated
	// abilities" (Peace Talks) -- a table-wide record, asked before the
	// player's own abilities (targeting_bar_table.go).
	if g.tableTargetingBarLocked(src) {
		return false
	}
	var (
		chars     *Characteristic
		charsRead bool
		allowed   = true
	)
	g.playerAbilityTokensLocked(p, func(tok string) bool {
		if tok == KeywordShroud {
			// CR 702.18a asks nothing: no spell or ability, the
			// player's own included.
			allowed = false
			return false
		}
		if tok == KeywordHexproof {
			// CR 702.11c asks WHO, and only who — unless a static
			// on the battlefield lets this source's controller
			// target the player as though they didn't have it
			// (Kaya, Bane of the Dead; #1560).
			if g.IsOpponent(p.ID, src.Controller) && !g.playerHexproofBypassedLocked(p, src.Controller) {
				allowed = false
				return false
			}
			return true
		}
		// CR 702.11d: "hexproof from [quality]" on a player (Veil of
		// Summer). The opponent test is hexproof's, the quality test
		// protection's, and the waiver is hexproof's too.
		if IsHexproofFromToken(tok) {
			hq, hok := ParseHexproofFromQuality(tok)
			if !hok || !g.IsOpponent(p.ID, src.Controller) {
				return true
			}
			if !charsRead {
				chars, charsRead = src.Characteristics(), true
			}
			if hq.Matches(chars) && !g.playerHexproofBypassedLocked(p, src.Controller) {
				allowed = false
				return false
			}
			return true
		}
		q, ok := ParseProtectionQuality(tok)
		if !ok {
			return true
		}
		if !charsRead {
			chars, charsRead = src.Characteristics(), true
		}
		// Bound the way PlayerProtectedFromLocked binds — see its
		// comment.
		q = bindPlayerProtectionQuality(p.ID, q)
		if q.matchesAt(g, chars) {
			allowed = false
			return false
		}
		return true
	})
	return allowed
}

// CanPlayerBeTargetedByForEffect is the *ForEffect surface over the
// targeting predicate, for catalog HasLegalTarget clauses and the
// protocol projection. Caller must hold g.mu.
func (g *Game) CanPlayerBeTargetedByForEffect(playerID uuid.UUID, src TargetSource) bool {
	return g.canPlayerBeTargetedByLocked(g.playerByIDLocked(playerID), src)
}

// sweepPlayerStaticsLocked drops every stored player ability whose
// duration has run out. `endOfTurn` is handed straight to
// durationExpiredLocked, which is the only code that decides what a
// duration means.
//
// Runs beside sweepScopedStaticsLocked at all three of its moments —
// the cleanup step (CR 514.2), the beginning of a turn (the "until
// your next turn" boundary) and the top of a layer recompute — because
// it is the same sweep and a second schedule would be a second thing
// to keep in step.
//
// Allocates a fresh slice rather than compacting in place with s[:0]:
// the backing array is shared with every undo snapshot Clone has
// taken, so an in-place compaction would rewrite history. Same trap
// sweepScopedStaticsLocked exists to avoid.
//
// Idempotent, which matters because CR 514.3a can give a turn a second
// cleanup step and because the layer recompute runs it every pass.
//
// Caller must hold g.mu (write).
func (g *Game) sweepPlayerStaticsLocked(endOfTurn bool) {
	for _, p := range g.Seats {
		if p == nil || len(p.Statics) == 0 {
			continue
		}
		kept := make([]PlayerStatic, 0, len(p.Statics))
		for _, s := range p.Statics {
			if !g.durationExpiredLocked(s.Duration, endOfTurn) {
				kept = append(kept, s)
			}
		}
		if len(kept) == len(p.Statics) {
			continue
		}
		if len(kept) == 0 {
			kept = nil
		}
		p.Statics = kept
	}
}

// clonePlayerStatics copies a player's ability slice into a fresh
// backing array. The entries are plain data written once at
// registration (see the immutability contract on PlayerStatic), so a
// value copy per entry is all the isolation an undo snapshot needs;
// what must not be shared is the ARRAY, because the sweep replaces the
// slice.
//
// Mirrors cloneCastPermissions, the field this one is modelled on.
func clonePlayerStatics(in []PlayerStatic) []PlayerStatic {
	if len(in) == 0 {
		return nil
	}
	out := make([]PlayerStatic, len(in))
	copy(out, in)
	return out
}

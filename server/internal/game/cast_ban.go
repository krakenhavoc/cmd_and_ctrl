package game

import "github.com/google/uuid"

// cast_ban.go — #1316, ADR 0066's 2026-09-23 amendment and ADR 0085's:
// a CAST RESTRICTION created by a RESOLVING SPELL, with a CR 611.2
// duration.
//
// cast_gate.go's CastGateLocked answered "may this player cast this
// spell at all" from two sources — a static on a permanent
// (CastRestriction) and the spell's own condition (CastConditionFor) —
// and named the gap this file closes: a ban with a DURATION, Silence's
// "this turn" and Reflector Mage's "until your next turn". This file is
// the gate's third source. (ADR 0109 §5 later gave the first source a
// second home, an emblem; that is cast_gate.go's, not this file's.)
//
// A permanent's printed ban needs no duration: the source's continued
// presence on the battlefield already IS the duration, which is
// exactly what CastRestriction already gives it. A RESOLVED SPELL's
// ban has no such source a moment later — Avatar's Wrath and Mandate
// of Peace both exile themselves — so the statement has to be STORED,
// against a player, for a stated window. That is the shape #1195 built
// for a per-player cast-TIMING statement (CastTimingRule) and #1200
// built for "your life total can't change" (LifeTotalLocked): a fourth
// payload on PlayerStatic, told apart from the other three by its own
// presence bit rather than by a discriminator field.
//
// ONE READ, EVERY CALLER FOR FREE. Unlike CastTimingRule and
// LifeTotalLocked, a cast ban has no read of its own to add at each
// call site — CastGateLocked already IS that one read, and its callers
// (castSpellLocked, legal's cast enumeration, protocol's castStampsFor)
// already ask it. Extending CastGateLocked's
// insides is extending all three at once, and the wire needs no new
// field either: `cant_cast` already means "an effect prevents this
// cast", stamped from CastGateLocked's own error, so a card silenced by
// Avatar's Wrath greys exactly the way one silenced by Rule of Law
// already does.

// CastBanKind is what a granted "can't cast" statement says. The zero
// value, CastBanNone, says nothing — the presence bit CastBanRule
// needs because its own zero value ("no exception, no count") would
// otherwise BE Mandate of Peace's outright ban, which is a real
// statement and not "no statement at all". The same problem
// GrantTiming's TimingNormal solves for CastTimingRule.
type CastBanKind string

const (
	// CastBanNone is "no ban" — the zero value, so a PlayerStatic
	// carrying an unrelated grant (a keyword, a timing statement, a
	// life-total lock) is invisible to castBanForbidsLocked.
	CastBanNone CastBanKind = ""

	// CastBanOutright is "can't cast spells", optionally narrowed to
	// every zone but one — Mandate of Peace's "your opponents can't
	// cast spells this turn" (no exception) and Avatar's Wrath's "your
	// opponents can't cast spells from anywhere other than their
	// hands" (ExceptFromZone: ZoneHand).
	CastBanOutright CastBanKind = "outright"

	// CastBanNamed is "can't cast spells with the same name as that
	// creature" (Reflector Mage, ADR 0066's 2026-10-19 amendment): the
	// filter's Named is the one name, and an empty Named bans nothing.
	//
	// A kind of its own rather than CastBanOutright with a name filter,
	// for the rollback direction of the snapshot rule: a binary from
	// before this kind reads a restore point it did not write, drops
	// `filter.named`, and would restore an OUTRIGHT ban on every spell.
	// Under its own kind that binary reads an unknown kind, which
	// forbids nothing (the default arm of CastBanRule.forbids), so the
	// worst a rollback does is end the ban early -- weaker than printed,
	// never stronger.
	CastBanNamed CastBanKind = "named"

	// CastBanMaxPerTurn is "can't cast more than N spells", granted for
	// a duration rather than printed on a permanent — the shape Rule of
	// Law's clause would take if a resolving spell rather than a static
	// ability ever said it (#1316's third named case; no catalogued
	// card uses it yet). Counted off the same per-turn tally
	// EachPlayerMaxSpellsPerTurn reads (Game.CastTallyFor), so a
	// granted cap and a printed one can never disagree about what "one
	// spell this turn" means.
	CastBanMaxPerTurn CastBanKind = "max_per_turn"

	// CastBanManaValue is "can't cast spells with mana value N" (Living
	// Breakthrough, S82): the rule's ManaValue is the one value, read off the
	// spell being cast as ManaValueForEffect reads it (a card in a hand or
	// another zone has X as 0, CR 202.3e), and the filter narrows it further
	// the way it does the outright kind.
	//
	// A kind of its own, for CastBanNamed's reason: a binary from before it
	// drops `manaValue` on a restore point it did not write, and an outright
	// ban would then forbid every spell. Under an unknown kind it forbids
	// nothing, so a rollback only ends the ban early, weaker than printed.
	CastBanManaValue CastBanKind = "mana_value"

	// CastBanThisCard is "you can't cast it again this turn" (Identify the
	// Culprit, S8-21): the rule's Card is the one card the ban reaches, by
	// its instance ID, which a card keeps as it moves between zones. A
	// kind of its own, for CastBanNamed's reason: a binary from before it
	// drops `card` on a restore point it did not write, and under an
	// unknown kind it forbids nothing, so a rollback only ends the ban
	// early, weaker than printed.
	CastBanThisCard CastBanKind = "this_card"
)

// CastBanRule is the RULES half of a granted per-player "can't cast"
// statement (CR 101.2's "can't", CR 611.2's duration). It carries no
// player, no source and no duration — PlayerStatic already has those,
// exactly as CastTimingRule carries none of its own for the same
// reason (player_statics.go).
//
// Plain data, like every other payload on that slice: Clone copies it
// by value and the snapshot mirrors it rather than rebuilding it.
type CastBanRule struct {
	// Kind is the presence bit; see CastBanNone's comment.
	Kind CastBanKind `json:"kind,omitempty"`

	// Filter narrows which SPELLS the ban covers. The zero filter is
	// "spells", which is both proof cards on this seam; no catalogued
	// card narrows a granted ban by type yet, but the field costs
	// nothing to have (PermissionFilter's zero value already matches
	// everything, so an unset Filter is not a second thing to test).
	//
	// No `omitzero`: this is part of GameSnapshot's serialization
	// graph (PlayerStatic.CastBan.Filter), which writes it at its zero
	// value too; omitzero_tag_guard_test.go holds that (#1492).
	Filter PermissionFilter `json:"filter"`

	// ExceptFromZone is the one zone this ban does NOT reach — Avatar's
	// Wrath's "from anywhere other than their hands" is
	// ExceptFromZone: ZoneHand, the banned player's own. Zero means the
	// ban reaches every zone, which is Mandate of Peace and every card that says only "can't
	// cast spells" with no zone clause at all.
	ExceptFromZone ZoneKind `json:"exceptFromZone,omitempty"`

	// MaxPerTurn is CastBanMaxPerTurn's printed number. Ignored for
	// CastBanOutright, where zero spells is not what either proof card
	// says — an outright ban is "always forbids", not "forbids at
	// zero", which is why the two need different Kinds rather than one
	// letting MaxPerTurn's zero value stand for "no count".
	MaxPerTurn int `json:"maxPerTurn,omitempty"`

	// ManaValue is CastBanManaValue's printed number. Zero is a real value
	// (the ban on mana value 0), which is why the kind and not this field
	// is the presence bit. Ignored by every other kind. Additive.
	ManaValue int `json:"manaValue,omitempty"`

	// OnTurnBegun, when it is not zero, limits the ban to the banned
	// player's own turn that is their OnTurnBegun-th (Player.TurnsBegun
	// reads that number during it): "each opponent can't cast instant or
	// sorcery spells during that player's next turn" (Azor, the
	// Lawbringer, #5531). Before that turn and after it the ban reaches
	// nothing, and so does any other player's turn. The duration still
	// ends the effect with that turn (UntilEndOfYourNextTurnDuration).
	// Additive; zero is a ban with no turn limit.
	OnTurnBegun int `json:"onTurnBegun,omitempty"`

	// Card is CastBanThisCard's one card, its instance ID as text (a
	// string so an unset rule writes nothing, and a Clone copies it by
	// value). Ignored by every other kind. Additive (S8-21).
	Card string `json:"card,omitempty"`
}

// NextTurnNumberForEffect is the TurnsBegun value `player` has during their
// next turn, for a CastBanRule.OnTurnBegun. Caller must hold g.mu.
func (g *Game) NextTurnNumberForEffect(player uuid.UUID) int {
	return g.turnsBegunForLocked(player) + 1
}

// forbids reports whether this rule bans `playerID` from casting
// `card` out of `zone` right now. The rule's own predicate, called
// once per live entry by castBanForbidsLocked — CR 611.2's duration is
// tested by the caller, not here, exactly as CastTimingRule.CoversCast
// leaves its own duration to castTimingVerdictLocked.
func (r CastBanRule) forbids(g *Game, playerID uuid.UUID, card Card, zone ZoneKind) bool {
	if r.OnTurnBegun != 0 && (!g.IsActiveTeamPlayerLocked(playerID) || g.turnsBegunForLocked(playerID) != r.OnTurnBegun) {
		return false
	}
	switch r.Kind {
	case CastBanOutright:
		if !r.Filter.Matches(card) {
			return false
		}
		if r.ExceptFromZone == ZoneHand {
			return !FromOwnHand(playerID, card.Owner, zone)
		}
		return r.ExceptFromZone == "" || zone != r.ExceptFromZone
	case CastBanNamed:
		return r.Filter.Named != "" && r.Filter.Matches(card)
	case CastBanManaValue:
		mv, ok := g.ManaValueForEffect(card)
		return ok && mv == r.ManaValue && r.Filter.Matches(card)
	case CastBanThisCard:
		return r.Card != "" && r.Card == card.InstanceID.String()
	case CastBanMaxPerTurn:
		if !r.Filter.Matches(card) {
			return false
		}
		return g.CastTallyFor(playerID).Total >= r.MaxPerTurn
	default:
		return false
	}
}

// GrantCastBanForEffect stores a per-player cast ban for a duration —
// "until your next turn, your opponents can't cast spells from
// anywhere other than their hands" (Avatar's Wrath), "your opponents
// can't cast spells this turn" (Mandate of Peace). The *ForEffect
// surface: caller must hold g.mu (write), which a resolution frame
// already does.
//
// It writes a PlayerStatic carrying no Keyword, no Timing statement
// and no LifeTotalLocked bit — the fourth kind of entry on that slice,
// told apart from the other three by CastBanRule.Kind, exactly as
// Timing is told apart by TimingNormal and LifeTotalLocked by its own
// plain bool.
//
// `rule.Kind == CastBanNone` is a no-op, so a card file that computed
// its rule and got nothing bans nothing rather than banning "".
//
// Build the duration with the constructors in duration.go —
// DurationUntilYourNextTurn for Avatar's Wrath,
// g.UntilEndOfTurnDuration() for Mandate of Peace (also the zero-value
// default, so a card file that forgets the window gets the narrowest
// real one rather than a permanent ban — the same direction every
// other *ForEffect default in this file errs in).
func (g *Game) GrantCastBanForEffect(player uuid.UUID, rule CastBanRule, label string, source uuid.UUID, d Duration) {
	if player == uuid.Nil || rule.Kind == CastBanNone {
		return
	}
	p := g.playerByIDLocked(player)
	if p == nil {
		return
	}
	if d.IsZero() {
		d = g.UntilEndOfTurnDuration()
	}
	p.Statics = append(p.Statics, PlayerStatic{
		CastBan:  rule,
		Source:   source,
		Label:    label,
		Duration: d,
	})
}

// castBanForbidsLocked is THE reader: does any live granted ban stop
// `playerID` from casting `card` out of `zone` right now? Returns the
// PlayerStatic's own Label and Source for CantCastError's attribution
// — the same two fields a battlefield CastRestriction's Label and
// Source populate it with, so a refused cast names the card that said
// no whichever of the two sources answered.
//
// THE DURATION IS TESTED HERE, not folded into a separate liveness
// check, for the reason playerAbilityTokensLocked and
// castTimingVerdictLocked both give: the sweep is hygiene run at known
// moments, and this read has to be right between them — a ban that
// ends as your next turn begins must not still answer during the
// priority round that ends the previous turn.
//
// The first entry that forbids wins; CantCastError carries one reason,
// and CR 101.2 does not ask which "can't" arrived first among several.
//
// Caller must hold g.mu (read or write).
func (g *Game) castBanForbidsLocked(playerID uuid.UUID, card Card, zone ZoneKind) (label string, source uuid.UUID, forbidden bool) {
	p := g.playerByIDLocked(playerID)
	if p == nil {
		return "", uuid.Nil, false
	}
	for _, s := range p.Statics {
		if s.CastBan.Kind == CastBanNone {
			continue
		}
		if g.durationExpiredLocked(s.Duration, false) {
			continue
		}
		if s.CastBan.forbids(g, playerID, card, zone) {
			return s.Label, s.Source, true
		}
	}
	return "", uuid.Nil, false
}

package game

import (
	"fmt"
	"strings"

	"github.com/google/uuid"
)

// scoped_block_rules.go is ADR 0041 phase 3's tier 3b for block-rule
// effects (Decision P8, #1497): a CR 509.1b block restriction a
// resolving spell or ability creates is a ScopedEffect record, not a
// closure in Game.TurnScopedBlockRules.
//
// WHAT IT REPLACED. Game.TurnScopedBlockRules was a slice of BlockRule
// values — three closures each (Pair, Count, Limit) — emptied wholesale
// at cleanup. A table holding one was not a restore point
// (ContinuationCensus.TurnScopedBlockRules).
//
// WHAT IT IS NOW. Mod kinds whose reader is the block-rule walk
// rather than the layer pass (modKindSpec.reader):
//
//   - cantBeBlockedExceptBy — Gingerbrute's activated ability, Departed
//     Deckhand's granted evasion: the pinned attacker(s), reading
//     Keywords and Subtypes (each an any-of) and Text, the printed
//     allowed set;
//   - cantBeBlockedByPlayer — The Black Gate: the pinned attacker, and
//     the Player whose creatures may not block it (#2172);
//   - cantBeBlockedByPower — bars blockers at or below Amount;
//   - cantBeBlockedByPowerAtLeast — bars blockers at or above Amount;
//   - cantBeBlockedByTokens — Legion Loyalist's "can't be blocked by
//     creature tokens this turn": the pinned attacker(s), reading Text;
//   - cantBeBlockedByColor — Skrelv's chosen-color evasion, reading
//     the blocker's effective colors against Colors[0];
//   - limitBlockersPerDefender — Mirri, Weatherlight Duelist's attack
//     trigger: ScopeOpponentsCreatures, reading Amount;
//   - cantBeBlockedBySubtypes — Kick in the Door's "can't be blocked
//     by Walls this turn" (#4100): the pinned attacker, reading
//     Subtypes (an any-of) and Text.
//
// forEachBlockRuleLocked's third walk (forEachScopedBlockRuleLocked)
// adapts every live record into the BlockRule the pair, count and
// limit checks already consume — built by the RUNNING binary from the
// record's data, the same "rebuilt, never persisted" status the layer
// adapter and the replacement gather have.
//
// UNLIKE THE REPLACEMENT KINDS, a block-rule closure is built fresh on
// every walk and captures the record's fields BY VALUE rather than
// reading them back by Seq at call time. That is safe here for a
// reason the replacement kinds don't share: block declaration never
// pauses on a CR 616 prompt the way replacement ordering can, so a
// BlockRule this walk hands to a check is used and discarded within
// the same locked call that built it — there is no later moment at
// which the record could have changed under it. Every such record
// still takes a Seq (appendScopedEffectLocked stamps one on any
// non-layer mod), but nothing here reads it back.

// blockRuleModProblem is registration's check on a block-rule mod's
// parameters, mirroring replacementModProblem. Registration panics on
// a problem: every caller is an engine function, so a bad parameter is
// a programming error in it.
func blockRuleModProblem(m Mod) string {
	switch m.Kind {
	case ModCantBeBlockedExceptBy:
		if m.Text == "" {
			return "a cantBeBlockedExceptBy rule needs Text, the printed allowed set"
		}
		if len(m.Keywords) == 0 && len(m.Subtypes) == 0 && len(m.Objects) == 0 && len(m.Supertypes) == 0 && len(m.Colors) == 0 && len(m.Types) == 0 {
			return "a cantBeBlockedExceptBy rule needs at least one keyword, subtype, supertype, card type, color or object"
		}
		for _, t := range m.Types {
			if t == "" || t != strings.ToLower(t) {
				return "a cantBeBlockedExceptBy rule's card types must be lower-case words (\"artifact\")"
			}
		}
		for _, c := range m.Colors {
			if len(c) != 1 || !strings.Contains("WUBRG", c) {
				return "a cantBeBlockedExceptBy rule's colors must be WUBRG letters"
			}
		}
	case ModCantBeBlockedByPlayer:
		if m.Player == uuid.Nil {
			return "a cantBeBlockedByPlayer rule needs the Player whose creatures can't block"
		}
		if m.Text == "" {
			return "a cantBeBlockedByPlayer rule needs Text, the clause the refusal sentence reads"
		}
	case ModCantBlockPlayersCreatures:
		if m.Player == uuid.Nil {
			return "a cantBlockPlayersCreatures rule needs the Player whose creatures can't be blocked"
		}
		if m.Text == "" {
			return "a cantBlockPlayersCreatures rule needs Text, the clause the refusal sentence reads"
		}
	case ModCantBlockSubtypes:
		if m.Text == "" || len(m.Subtypes) == 0 {
			return "a cantBlockSubtypes rule needs Subtypes and Text, the clause the refusal sentence reads"
		}
	case ModCantBeBlockedByColor:
		if len(m.Colors) != 1 || !strings.Contains("WUBRG", m.Colors[0]) || len(m.Colors[0]) != 1 {
			return "a cantBeBlockedByColor rule needs one WUBRG color"
		}
		if m.Text == "" {
			return "a cantBeBlockedByColor rule needs its printed barred set"
		}
	case ModCantBeBlockedByPower, ModCantBeBlockedByPowerAtLeast:
		if m.Text == "" {
			return "a cantBeBlockedByPower rule needs Text, the clause the refusal sentence reads"
		}
	case ModCantBeBlockedBySubtypes:
		if m.Text == "" || len(m.Subtypes) == 0 {
			return "a cantBeBlockedBySubtypes rule needs Subtypes and Text, the clause the refusal sentence reads"
		}
	case ModCantBeBlockedByTokens:
		if m.Text == "" {
			return "a cantBeBlockedByTokens rule needs Text, the clause the refusal sentence reads"
		}
	case ModCantBeBlockedByObject:
		if len(m.Objects) != 1 || m.Objects[0].ID == uuid.Nil {
			return "a cantBeBlockedByObject rule needs exactly one blocker object"
		}
		if m.Text == "" {
			return "a cantBeBlockedByObject rule needs Text, the blocker's name as the refusal sentence reads it"
		}
	case ModCantBeBlockedByMoreThan:
		if m.Amount < 1 {
			return fmt.Sprintf("a cantBeBlockedByMoreThan rule needs a maximum of at least 1, got %d", m.Amount)
		}
	case ModLimitBlockersPerDefender:
		if m.Amount < 1 {
			return fmt.Sprintf("a limitBlockersPerDefender rule needs an amount of at least 1, got %d", m.Amount)
		}
	}
	return ""
}

// ---------------------------------------------------------------
// Constructors — what card-facing effect code writes
// ---------------------------------------------------------------

// CantBeBlockedExceptByMod is "<creature> can't be blocked except by
// <keyword-or-subtype>" (Gingerbrute, Departed Deckhand). `keywords`
// and `subtypes` are each an any-of — a blocker matching either is
// allowed; `text` is the allowed set as the card prints it, read by
// the refusal sentence.
func CantBeBlockedExceptByMod(keywords, subtypes []string, text string) Mod {
	return Mod{Kind: ModCantBeBlockedExceptBy, Keywords: copyStrings(keywords), Subtypes: copyStrings(subtypes), Text: text}
}

// CantBeBlockedExceptBySupertypesMod is "<creature> can't be blocked except by
// <supertype> creatures" (Rime Transfusion's "except by snow creatures"): a
// blocker that is a creature with one of `supertypes` may block. `text` is the
// allowed set as the card prints it.
func CantBeBlockedExceptBySupertypesMod(supertypes []string, text string) Mod {
	return Mod{Kind: ModCantBeBlockedExceptBy, Supertypes: copyStrings(supertypes), Text: text}
}

// CantBeBlockedExceptByColorsMod is "<creature> can't be blocked this turn
// except by <color> creatures" (Dread Charge): a blocker of one of `colors`
// (WUBRG, an any-of) may block. `text` is the allowed set as printed.
func CantBeBlockedExceptByColorsMod(colors []string, text string) Mod {
	return Mod{Kind: ModCantBeBlockedExceptBy, Colors: copyStrings(colors), Text: text}
}

// CantBeBlockedExceptByObjectsMod is CantBeBlockedExceptByMod whose
// allowed set also names particular creatures (#6200, Raging River's
// "except by creatures with flying and creatures in a pile with the
// chosen label"): a blocker with one of `keywords`, or one of `objects`
// as the object it is now, may block.
func CantBeBlockedExceptByObjectsMod(keywords []string, objects []ObjectRef, text string) Mod {
	return Mod{Kind: ModCantBeBlockedExceptBy, Keywords: copyStrings(keywords), Objects: cloneObjectRefs(objects), Text: text}
}

// LimitBlockersPerDefenderMod is "each opponent can't block with more
// than N creatures this combat" (Mirri, Weatherlight Duelist), read
// per DEFENDING PLAYER against the record's affected scope
// (ScopeOpponentsCreatures).
func LimitBlockersPerDefenderMod(n int) Mod {
	return Mod{Kind: ModLimitBlockersPerDefender, Amount: n}
}

// CantBeBlockedByMoreThanMod is "<creature> can't be blocked by more than
// N creatures" for a duration (Full Steam Ahead, CR 509.1b).
func CantBeBlockedByMoreThanMod(n int) Mod {
	return Mod{Kind: ModCantBeBlockedByMoreThan, Amount: n}
}

// CantBeBlockedByPlayerMod is "<creature> can't be blocked by creatures
// that player controls this turn" (The Black Gate, #2172). `text` is
// the barred set as the refusal sentence reads it ("creatures Bob
// controls").
func CantBeBlockedByPlayerMod(player uuid.UUID, text string) Mod {
	return Mod{Kind: ModCantBeBlockedByPlayer, Player: player, Text: text}
}

// CantBeBlockedByPowerMod is "<creature> can't be blocked by creatures
// with power N or less this turn" (Rhonas's Stalwart, #2600). `text` is
// the barred set as the refusal sentence reads it ("creatures with
// power 2 or less").
func CantBeBlockedByPowerMod(n int, text string) Mod {
	return Mod{Kind: ModCantBeBlockedByPower, Amount: n, Text: text}
}

// CantBeBlockedByPowerAtLeastMod is "<creature> can't be blocked by
// creatures with power N or greater this turn" (Squeak By). `text` is the
// barred set as the refusal sentence reads it ("creatures with power 3 or
// greater").
func CantBeBlockedByPowerAtLeastMod(n int, text string) Mod {
	return Mod{Kind: ModCantBeBlockedByPowerAtLeast, Amount: n, Text: text}
}

// CantBeBlockedByTokensMod is "<creature> can't be blocked by creature
// tokens this turn" (Legion Loyalist, CR 509.1b). `text` is the barred set as
// the refusal sentence reads it ("creature tokens").
func CantBeBlockedByTokensMod(text string) Mod {
	return Mod{Kind: ModCantBeBlockedByTokens, Text: text}
}

// CantBeBlockedByColorMod bars creatures of the named color from
// blocking the affected creature. A multicolored blocker matches any
// one of its colors; colorless blockers do not match.
func CantBeBlockedByColorMod(color string) Mod {
	return Mod{Kind: ModCantBeBlockedByColor, Colors: []string{color}, Text: ColorName(color) + " creatures"}
}

// CantBeBlockedBySubtypesMod is "<creature> can't be blocked by Walls
// this turn" (Kick in the Door, #4100). `subtypes` is an any-of of
// creature types; `text` is the barred set as the refusal sentence
// reads it ("Walls").
func CantBeBlockedBySubtypesMod(subtypes []string, text string) Mod {
	return Mod{Kind: ModCantBeBlockedBySubtypes, Subtypes: copyStrings(subtypes), Text: text}
}

// CantBlockPlayersCreaturesMod is "<creature> can't block creatures that
// player controls" (Immortal Obligation): the pinned blocker(s) may not
// block any creature `player` controls, read live. `text` is the clause as
// the refusal sentence reads it.
func CantBlockPlayersCreaturesMod(player uuid.UUID, text string) Mod {
	return Mod{Kind: ModCantBlockPlayersCreatures, Player: player, Text: text}
}

// CantBlockSubtypesMod is "<creature type>s can't block this turn"
// (Pyrophobia): every creature of one of `subtypes` (an any-of) may block
// no attacker. `text` is the clause as the refusal sentence reads it.
func CantBlockSubtypesMod(subtypes []string, text string) Mod {
	return Mod{Kind: ModCantBlockSubtypes, Subtypes: copyStrings(subtypes), Text: text}
}

// CantBeBlockedByObjectMod is "<creature> can't be blocked by <that
// creature> this turn", the pairwise form: "target creature can't block
// this creature this turn" (a Wrinkly Monkey Shenanigans ability sticker,
// #4307). `blocker` names the barred creature as the object it is now;
// `text` is its name as the refusal sentence reads it.
func CantBeBlockedByObjectMod(blocker ObjectRef, text string) Mod {
	return Mod{Kind: ModCantBeBlockedByObject, Objects: []ObjectRef{blocker}, Text: text}
}

// ---------------------------------------------------------------
// The block-rule walk's adapter
// ---------------------------------------------------------------

// forEachScopedBlockRuleLocked is forEachBlockRuleLocked's third walk:
// every live ScopedEffect record whose mod is a block-rule kind,
// adapted into the BlockRule the pair, count and limit checks already
// consume. Walked after the battlefield and (today) nothing else, so a
// permanent's printed rule is reported first.
//
// Caller must hold g.mu (read or write) with fresh layers. Reads only.
func (g *Game) forEachScopedBlockRuleLocked(fn func(rule BlockRule, source *Card) bool) {
	for i := range g.ScopedEffects {
		e := &g.ScopedEffects[i]
		for _, m := range e.Mods {
			if modKinds[m.Kind].reader != readerBlockRule {
				continue
			}
			if !fn(blockRuleFromScopedMod(*e, m), nil) {
				return
			}
		}
	}
}

// blockRuleFromScopedMod builds the BlockRule the walk hands to a
// check, from one mod of one record. See the file comment for why the
// closures below capture their inputs by value rather than reading the
// record back by Seq.
func blockRuleFromScopedMod(e ScopedEffect, m Mod) BlockRule {
	switch m.Kind {
	case ModCantBeBlockedExceptBy:
		affected := affectedPredicate(e.Affected)
		byTrait := blockRuleAllowedPredicate(m.Keywords, m.Subtypes)
		if len(m.Supertypes) > 0 {
			// Rime Transfusion's "except by snow creatures": a blocker that is a
			// creature with one of the supertypes is allowed too.
			byKind, supers := byTrait, copyStrings(m.Supertypes)
			byTrait = func(c *Card) bool {
				if byKind(c) {
					return true
				}
				if c == nil || !c.IsCreature() {
					return false
				}
				for _, st := range supers {
					if c.HasSupertype(st) {
						return true
					}
				}
				return false
			}
		}
		if len(m.Types) > 0 {
			// Firefright Mage's "except by artifact creatures": a creature
			// blocker that has one of the card types is allowed too, read live.
			byOther, types := byTrait, copyStrings(m.Types)
			byTrait = func(c *Card) bool {
				if byOther(c) {
					return true
				}
				if c == nil || !c.IsCreature() {
					return false
				}
				for _, t := range types {
					if hasCardType(c, t) {
						return true
					}
				}
				return false
			}
		}
		if len(m.Colors) > 0 {
			// Dread Charge's "except by black creatures": a creature blocker
			// of one of the colors is allowed too, read live.
			byOther, colors := byTrait, copyStrings(m.Colors)
			byTrait = func(c *Card) bool {
				if byOther(c) {
					return true
				}
				if c == nil || !c.IsCreature() {
					return false
				}
				for _, col := range colors {
					if c.HasColor(col) {
						return true
					}
				}
				return false
			}
		}
		// #6200: Raging River's piles. A blocker named by one of the
		// record's Objects, as the object it was when the piles were
		// made (CR 400.7), is allowed too.
		objects := cloneObjectRefs(m.Objects)
		allowed := func(c *Card) bool {
			if byTrait(c) {
				return true
			}
			for _, o := range objects {
				if c != nil && c.InstanceID == o.ID && c.ObjectEpoch == o.Epoch {
					return true
				}
			}
			return false
		}
		return BlockRule{
			Reason: BlockReasonCantBeBlockedExceptBy,
			Label:  m.Text,
			Pair: func(g *Game, attacker, blocker, _ *Card) bool {
				return affected(attacker, g, nil) && !allowed(blocker)
			},
		}
	case ModCantBeBlockedByPlayer:
		affected := affectedPredicate(e.Affected)
		barred := m.Player
		return BlockRule{
			Reason: BlockReasonCantBeBlockedBy,
			Label:  m.Text,
			Pair: func(g *Game, attacker, blocker, _ *Card) bool {
				return blocker != nil && blocker.Controller == barred && affected(attacker, g, nil)
			},
		}
	case ModCantBlockPlayersCreatures:
		affected := affectedPredicate(e.Affected)
		barred := m.Player
		return BlockRule{
			Reason: BlockReasonCantBlockAttacker,
			Label:  m.Text,
			Pair: func(g *Game, attacker, blocker, _ *Card) bool {
				return attacker != nil && attacker.Controller == barred && affected(blocker, g, nil)
			},
		}
	case ModCantBeBlockedByColor:
		affected := affectedPredicate(e.Affected)
		color := m.Colors[0]
		return BlockRule{
			Reason: BlockReasonCantBeBlockedBy, Label: m.Text,
			Pair: func(g *Game, attacker, blocker, _ *Card) bool {
				return blocker != nil && blocker.HasColor(color) && affected(attacker, g, nil)
			},
		}
	case ModCantBeBlockedByPower:
		affected := affectedPredicate(e.Affected)
		n := m.Amount
		return BlockRule{
			Reason: BlockReasonCantBeBlockedBy,
			Label:  m.Text,
			Pair: func(g *Game, attacker, blocker, _ *Card) bool {
				// The power the comparison rules use (CR 208.1,
				// negative power included), read live.
				return blocker != nil && blocker.PowerForComparison() <= n && affected(attacker, g, nil)
			},
		}
	case ModCantBeBlockedByPowerAtLeast:
		affected := affectedPredicate(e.Affected)
		n := m.Amount
		return BlockRule{
			Reason: BlockReasonCantBeBlockedBy,
			Label:  m.Text,
			Pair: func(g *Game, attacker, blocker, _ *Card) bool {
				return blocker != nil && blocker.PowerForComparison() >= n && affected(attacker, g, nil)
			},
		}
	case ModCantBeBlockedByTokens:
		affected := affectedPredicate(e.Affected)
		return BlockRule{
			Reason: BlockReasonCantBeBlockedBy,
			Label:  m.Text,
			Pair: func(g *Game, attacker, blocker, _ *Card) bool {
				return blocker != nil && blocker.IsToken() && affected(attacker, g, nil)
			},
		}
	case ModCantBeBlockedBySubtypes:
		affected := affectedPredicate(e.Affected)
		// The same subtype test the "except by" kind's allowed set uses,
		// with no keywords: a blocker of one of these creature types is
		// barred.
		barred := blockRuleAllowedPredicate(nil, m.Subtypes)
		return BlockRule{
			Reason: BlockReasonCantBeBlockedBy,
			Label:  m.Text,
			Pair: func(g *Game, attacker, blocker, _ *Card) bool {
				return barred(blocker) && affected(attacker, g, nil)
			},
		}
	case ModCantBlockSubtypes:
		inScope := scopePredicate(e.Scope, e.Controller)
		barred := blockRuleAllowedPredicate(nil, m.Subtypes)
		return BlockRule{
			Reason: BlockReasonCantBlockAttacker,
			Label:  m.Text,
			Pair: func(g *Game, _, blocker, _ *Card) bool {
				return blocker != nil && barred(blocker) && inScope(blocker, g, nil)
			},
		}
	case ModCantBeBlockedByObject:
		affected := affectedPredicate(e.Affected)
		var barred ObjectRef
		if len(m.Objects) > 0 {
			barred = m.Objects[0]
		}
		return BlockRule{
			Reason: BlockReasonCantBeBlockedBy,
			Label:  m.Text,
			Pair: func(g *Game, attacker, blocker, _ *Card) bool {
				return blocker != nil && barred.ID != uuid.Nil && blocker.InstanceID == barred.ID &&
					blocker.ObjectEpoch == barred.Epoch && affected(attacker, g, nil)
			},
		}
	case ModCantBeBlockedByMoreThan:
		affected := affectedPredicate(e.Affected)
		n := m.Amount
		return BlockRule{
			Count: func(g *Game, attacker, _ *Card) (int, int) {
				if attacker == nil || !affected(attacker, g, nil) {
					return 0, 0
				}
				return 0, n
			},
		}
	case ModLimitBlockersPerDefender:
		// scopePredicate, not a hand-rolled "blocker.Controller != you":
		// the record's Scope (ScopeOpponentsCreatures) is what
		// RegisterScopedRuleEffectForEffect demanded at registration,
		// so the walk reads it back rather than re-deriving the same
		// answer a second way.
		inScope, n := scopePredicate(e.Scope, e.Controller), m.Amount
		return BlockRule{
			Limit: func(g *Game, blocker, _ *Card) int {
				if blocker == nil || !inScope(blocker, g, nil) {
					return 0
				}
				return n
			},
			LimitPerDefender: true,
			Label:            e.Label,
		}
	}
	return BlockRule{}
}

// blockRuleAllowedPredicate is ModCantBeBlockedExceptBy's "allowed"
// test on the BLOCKER: true when it carries one of the keywords or one
// of the subtypes. Mirrors effects.HasKeyword / effects.OfCreatureType
// (cards/effects/targets.go), which the catalog-printed twin of this
// rule (CatalogBlockRules) uses.
func blockRuleAllowedPredicate(keywords, subtypes []string) func(c *Card) bool {
	return func(c *Card) bool {
		if c == nil {
			return false
		}
		for _, kw := range keywords {
			if HasKeyword(c, kw) {
				return true
			}
		}
		if c.IsCreature() {
			for _, st := range subtypes {
				if c.HasSubtype(st) {
					return true
				}
			}
		}
		return false
	}
}

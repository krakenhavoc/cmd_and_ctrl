package effects

import (
	"strconv"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// block_rules.go — the card side of #750: constructors for
// Spec.BlockRules, the CR 509.1b block restrictions that carry a
// PARAMETER ("can't be blocked except by Walls", "can't be blocked by
// creatures with power 2 or less", "can't be blocked by more than one
// creature"). The engine half — slot 4 of BlockPairRefusalLocked, the
// count bounds DeclareBlockers judges, the two registries — is
// game/block_rules.go. See ADR 0045's addendum, Decision 11, and its
// 2026-09-24 amendment.
//
// A rule is two things, and the constructors keep them apart:
//
//   - a SCOPE, which says whose creatures the rule binds relative to
//     the permanent that carries it: the permanent itself (OnSelf),
//     the creature it is attached to (OnAttached), creatures its
//     controller controls (ControlledBySourceController), or any
//     creature matching a predicate (OnMatching);
//   - the RULE, which says what is refused for the creatures in
//     scope: every blocker outside a set (CantBeBlockedExceptBy), every
//     blocker inside one (CantBeBlockedBy), every blocker while a
//     condition holds (CantBeBlockedWhile), a bound on how many may
//     block (MaxBlockers, MinBlockers), or — on the other side of the
//     pair — which attackers a creature may not block
//     (CantBlockAttackers).
//
// One rule has no scope, because its printed line has none:
// NoMoreThanNCanBlockEachCombat, the whole-combat limit (#1507).
//
//	BlockRules: []game.BlockRule{
//	    CantBeBlockedExceptBy(OnAttached(), OfCreatureType("Wall"), "Walls"),   // Prowler's Helm
//	    CantBeBlockedByPowerAtMost(OnSelf(), 2), // Legolas Greenleaf
//	    MaxBlockers(OnAttached(), 1),                                            // Vorrac Battlehorns
//	},
//
// Why the scope is not optional. The rule is read off every permanent
// on the battlefield for every (attacker, blocker) pair the engine
// considers, so a Pair function that forgets to ask "is this MY
// attacker?" binds every attacker at the table — a Prowler's Helm
// that makes the whole board unblockable except by Walls. Taking the
// scope as an argument makes that mistake impossible to write.
//
// Predicates are the targeting vocabulary (CardPredicate, targets.go),
// evaluated with the rule source's CONTROLLER as the caster, so
// YouControl() inside a rule means "the controller of the permanent
// that prints it". Everything reads effective characteristics live,
// at the moment the block is checked (CR 509.1b), and nothing is
// re-checked after the declaration.

// BlockScope picks the creatures a block rule binds, relative to the
// permanent carrying the rule. It is read only by the CatalogBlockRules
// constructors below, for a rule a permanent prints on itself; the
// turn-scoped twin (CantBeBlockedThisTurnExceptBy) is a
// cantBeBlockedExceptBy ScopedEffect record instead (ADR 0041 phase 3
// tier 3b, #1497), pinned to its target directly rather than through a
// scope — its source is the effect that created it, which may have
// left the battlefield since (CR 611.2b), so its Pair reports no
// source either.
//
// Reads only — it runs inside the engine's read-only block check.
type BlockScope func(g *game.Game, c, source *game.Card) bool

// OnSelf — "this creature": the permanent that carries the rule.
func OnSelf() BlockScope {
	return func(_ *game.Game, c, source *game.Card) bool {
		return source != nil && c.InstanceID == source.InstanceID
	}
}

// OnAttached — "equipped creature" / "enchanted creature": the
// creature the carrying Equipment or Aura is attached to. Re-read on
// every check, so moving the Equipment moves the rule with it.
func OnAttached() BlockScope {
	return func(_ *game.Game, c, source *game.Card) bool {
		return source != nil && source.IsAttachedTo(c.InstanceID)
	}
}

// ControlledBySourceController — "creatures you control", where "you"
// is the controller of the permanent carrying the rule.
func ControlledBySourceController() BlockScope {
	return func(_ *game.Game, c, source *game.Card) bool {
		return source != nil && c.Controller == source.Controller
	}
}

// OnMatching binds every creature the predicate accepts, with the
// rule source's controller as the predicate's caster ("Slivers",
// "non-Spirit creatures"). Usable on either side of the pair.
func OnMatching(pred CardPredicate) BlockScope {
	return func(g *game.Game, c, source *game.Card) bool {
		return pred(g, blockRuleCaster(source), *c)
	}
}

// YourRingBearer — "your Ring-bearer" (CR 701.54e): the creature on
// the battlefield that the rule source's controller controls and that
// has the Ring-bearer designation. On the Ring emblem the source's
// controller is the emblem's owner (CR 114.2), so each player's Ring
// binds only their own Ring-bearer (ADR 0114 §5).
func YourRingBearer() BlockScope {
	return func(_ *game.Game, c, source *game.Card) bool {
		return source != nil && game.IsRingBearerOf(*c, source.Controller)
	}
}

// PowerLessThanSource — "creatures with power less than this
// creature's power" (Champion of Lambholt). Both sides read the power
// the comparison rules use (CR 208.1, negative power included), live.
func PowerLessThanSource() BlockScope {
	return func(_ *game.Game, c, source *game.Card) bool {
		return source != nil && c.PowerForComparison() < source.PowerForComparison()
	}
}

// blockRuleCaster is the "you" a rule's predicates are evaluated
// against: the controller of the permanent carrying it, or nobody for
// a rule with no source.
func blockRuleCaster(source *game.Card) uuid.UUID {
	if source == nil {
		return uuid.Nil
	}
	return source.Controller
}

// --- attacker-side pair rules -----------------------------------

// CantBeBlockedExceptBy — "<scope> can't be blocked except by
// <allowed>" (Prowler's Helm's Walls, Departed Deckhand's Spirits,
// Canopy Cover's "creatures with flying or reach"). Every blocker the
// predicate does NOT accept is refused. `label` is the allowed set as
// the card prints it; the player reads it in the refusal sentence.
func CantBeBlockedExceptBy(attackers BlockScope, allowed CardPredicate, label string) game.BlockRule {
	return game.BlockRule{
		Reason: game.BlockReasonCantBeBlockedExceptBy,
		Label:  label,
		Pair: func(g *game.Game, attacker, blocker, source *game.Card) bool {
			return attackers(g, attacker, source) && !allowed(g, blockRuleCaster(source), *blocker)
		},
	}
}

// CantBeBlockedBy — "<scope> can't be blocked by <forbidden>" (Legolas
// Greenleaf's "creatures with power 2 or less"). The open form: only
// blockers the predicate accepts are refused.
func CantBeBlockedBy(attackers BlockScope, forbidden CardPredicate, label string) game.BlockRule {
	return game.BlockRule{
		Reason: game.BlockReasonCantBeBlockedBy,
		Label:  label,
		Pair: func(g *game.Game, attacker, blocker, source *game.Card) bool {
			return attackers(g, attacker, source) && forbidden(g, blockRuleCaster(source), *blocker)
		},
	}
}

// CantBeBlockedByPowerAtMost — "<scope> can't be blocked by creatures
// with power N or less" (Questing Beast, daunt). Unlike CantBeBlockedBy
// with PowerLE it also tells the view which blockers are barred (#7550,
// game/blocker_bars.go), so use it for this wording.
func CantBeBlockedByPowerAtMost(attackers BlockScope, n int) game.BlockRule {
	return game.BlockRuleBarring(attackers, game.BlockerBar{Kind: game.BlockerPowerAtMost, Amount: n},
		"creatures with power "+strconv.Itoa(n)+" or less")
}

// CantBeBlockedByPowerAtLeast — "<scope> can't be blocked by creatures
// with power N or greater" (Old Fat Spider).
func CantBeBlockedByPowerAtLeast(attackers BlockScope, n int) game.BlockRule {
	return game.BlockRuleBarring(attackers, game.BlockerBar{Kind: game.BlockerPowerAtLeast, Amount: n},
		"creatures with power "+strconv.Itoa(n)+" or greater")
}

// CantBeBlockedByGreaterPower — "<scope> can't be blocked by creatures
// with greater power" (Locke, Treasure Hunter; the Ring, ADR 0114 §5):
// skulk's comparison (CR 702.118b) without the keyword, live on both
// sides. `label` is the forbidden set as the card prints it.
func CantBeBlockedByGreaterPower(attackers BlockScope, label string) game.BlockRule {
	return game.BlockRuleBarring(attackers, game.BlockerBar{Kind: game.BlockerPowerGreater}, label)
}

// CantBeBlockedByLesserPower — "<scope> can't be blocked by creatures
// with power less than this creature's" (Aura Gnarlid), live on both
// sides, so a pump raises the bar.
func CantBeBlockedByLesserPower(attackers BlockScope, label string) game.BlockRule {
	return game.BlockRuleBarring(attackers, game.BlockerBar{Kind: game.BlockerPowerLess}, label)
}

// BlockerAgainstAttacker is a condition on a blocker that is read
// against the attacker it would block, or its controller's board, so it
// cannot be a CardPredicate, which sees one card. Reads only, live, as
// the block is declared (CR 509.1b).
type BlockerAgainstAttacker func(g *game.Game, attacker, blocker *game.Card) bool

// CantBeBlockedByComparing — "<scope> can't be blocked by <blockers
// that compare to it>" (Kraken of the Straits' "power less than the number
// of Islands you control"). CantBeBlockedBy for a condition that reads the
// attacker as well as the blocker. A plain comparison with the attacker's
// own power is CantBeBlockedByGreaterPower or CantBeBlockedByLesserPower.
// `label` is the forbidden set as the card prints it.
func CantBeBlockedByComparing(attackers BlockScope, forbidden BlockerAgainstAttacker, label string) game.BlockRule {
	return game.BlockRule{
		Reason: game.BlockReasonCantBeBlockedBy,
		Label:  label,
		Pair: func(g *game.Game, attacker, blocker, source *game.Card) bool {
			return attackers(g, attacker, source) && forbidden(g, attacker, blocker)
		},
	}
}

// CantBeBlockedWhile — "<scope> can't be blocked as long as <cond>"
// (Thieves' Tools: "as long as its power is 3 or less"). The
// condition is on the ATTACKER and is read when the block is checked,
// so it refuses every blocker or none. It reports the plain
// cant_be_blocked reason — the player reads "can't be blocked", which
// is what the card says while the condition holds.
func CantBeBlockedWhile(attackers BlockScope, cond CardPredicate) game.BlockRule {
	return game.BlockRule{
		Reason: game.BlockReasonCantBeBlocked,
		Pair: func(g *game.Game, attacker, _, source *game.Card) bool {
			return attackers(g, attacker, source) && cond(g, blockRuleCaster(source), *attacker)
		},
	}
}

// --- blocker-side pair rules ------------------------------------

// CantBlockAttackers — "<blockers> can't block <attackers>". The rule
// on the BLOCKER's side of the pair: Champion of Lambholt's "creatures
// with power less than this creature's power can't block creatures
// you control" is
//
//	CantBlockAttackers(PowerLessThanSource(), ControlledBySourceController(), …)
//
// `label` is the whole clause as a sentence fragment; the refusal
// reads "<blocker> can't block <attacker>: <label>."
func CantBlockAttackers(blockers, attackers BlockScope, label string) game.BlockRule {
	return game.BlockRule{
		Reason: game.BlockReasonCantBlockAttacker,
		Label:  label,
		Pair: func(g *game.Game, attacker, blocker, source *game.Card) bool {
			return blockers(g, blocker, source) && attackers(g, attacker, source)
		},
	}
}

// CantBlockAttackersPowerAtMost — "<blockers> can't block creatures with
// power N or less" (Sidar Kondo of Jamuraa). CantBlockAttackers with
// PowerLE on the attackers, except that it also tells the view which
// attackers each blocker can't block (#8392, game/blocker_bars.go), so use
// it for this wording. `label` is the whole clause, as CantBlockAttackers'.
func CantBlockAttackersPowerAtMost(blockers BlockScope, n int, label string) game.BlockRule {
	return game.BlockRuleBarringAttackers(blockers, game.AttackerBar{Kind: game.AttackerPowerAtMost, Amount: n}, label)
}

// CantBlockAttackersPowerAtLeast — "<blockers> can't block creatures with
// power N or greater" (Ironclaw Orcs). The other bound of
// CantBlockAttackersPowerAtMost.
func CantBlockAttackersPowerAtLeast(blockers BlockScope, n int, label string) game.BlockRule {
	return game.BlockRuleBarringAttackers(blockers, game.AttackerBar{Kind: game.AttackerPowerAtLeast, Amount: n}, label)
}

// CantBlockOrBeBlockedBy — "<scope> can't block or be blocked by
// <other>" (Avatar Kuruk's Spirit token: "This token can't block or be
// blocked by non-Spirit creatures"). Two rules, one per side of the
// pair, because they refuse different pairs and report different
// reasons: the scoped creature attacking and an `other` creature
// blocking it, and the scoped creature blocking an `other` attacker.
//
// `label` names the other creatures as printed ("non-Spirit
// creatures").
func CantBlockOrBeBlockedBy(scope BlockScope, other CardPredicate, label string) []game.BlockRule {
	return []game.BlockRule{
		CantBeBlockedBy(scope, other, label),
		CantBlockAttackers(scope, OnMatching(other), "it can't block "+label),
	}
}

// --- count rules ------------------------------------------------

// MaxBlockers — "<scope> can't be blocked by more than N creatures"
// (Hungering Hydra, Vorrac Battlehorns, Alpha Authority: one). Judged
// on the whole declaration by DeclareBlockers, which refuses a set
// that would exceed it with too_many_blockers; the tightest maximum on
// the battlefield wins.
func MaxBlockers(attackers BlockScope, n int) game.BlockRule {
	return game.BlockRule{
		Count: func(g *game.Game, attacker, source *game.Card) (int, int) {
			if !attackers(g, attacker, source) {
				return 0, 0
			}
			return 0, n
		},
	}
}

// MinBlockers — "<scope> can't be blocked except by N or more
// creatures" (Rampaging Ceratops: three). Menace's two is built into
// the engine and needs no rule; the largest minimum wins, so a menace
// creature under this rule needs three. A minimum above a maximum
// makes the attacker unblockable (ADR 0045 addendum, Decision 12).
func MinBlockers(attackers BlockScope, n int) game.BlockRule {
	return game.BlockRule{
		Count: func(g *game.Game, attacker, source *game.Card) (int, int) {
			if !attackers(g, attacker, source) {
				return 0, 0
			}
			return n, 0
		},
	}
}

// --- whole-combat limit -----------------------------------------

// NoMoreThanNCanBlockEachCombat — "No more than N creatures can block
// each combat" (Silent Arbiter and Dueling Grounds: one; Caverns of
// Despair: two). BlockRule.Limit, the whole-combat bound ADR 0045's
// Decision 12 reserved and #1507 built: every blocker in the combat
// counts, whoever controls it and whichever attacker it blocks, and
// DeclareBlockers refuses a declaration that would go past it with
// declaration_limit (Decision 43).
//
// No scope argument, unlike every rule above, because the printed
// line has none: it binds every creature at the table, the Arbiter's
// own controller's included. The attack half of the same card is an
// AttackLimit (attack_limits.go), not a BlockRule.
func NoMoreThanNCanBlockEachCombat(n int) game.BlockRule {
	return game.BlockRule{
		Limit: func(_ *game.Game, _, _ *game.Card) int { return n },
	}
}

// EachOpponentCantBlockWithMoreThanN — "each opponent can't block with
// more than N creatures this combat" (Mirri, Weatherlight Duelist's
// attack trigger: one). A Limit rule with LimitPerDefender, so each
// opponent's blockers are counted on their own: in a four-player game
// every opponent may block with one creature, and one opponent's
// block never uses up another's (#1534, ADR 0045 Decision 47).
//
// Registered on resolution as a ScopeOpponentsCreatures ScopedEffect
// record (ADR 0041 phase 3 tier 3b, #1497) — WITHOUT a snapshot: the
// line is a rule about players, not a change to any creature's
// characteristics, so CR 611.2c does not lock the affected set, and a
// creature an opponent flashes in afterwards is bound too. "Each
// opponent" is read at resolution against the ability's controller,
// and the rule outlives Mirri (CR 611.2b).
//
// "This combat" ends with the combat phase it resolved in (CR 511.3), so
// an extra combat the same turn is not bound by it. Resolved outside a
// combat, there is no combat to limit and nothing is registered.
//
// `label` is the whole clause the refusal sentence reads, card name
// included, because a ScopeOpponentsCreatures record has no source
// permanent to name.
type EachOpponentCantBlockWithMoreThanN struct {
	N     int
	Label string
}

// Apply registers the record. Caller is inside the resolution frame
// (holds g.mu write).
func (r EachOpponentCantBlockWithMoreThanN) Apply(ctx *Context) error {
	if r.N <= 0 {
		return nil
	}
	thisCombat, ok := ctx.Game.UntilEndOfCombatDuration()
	if !ok {
		return nil
	}
	ctx.Game.RegisterScopedRuleEffectForEffect(ctx.Source(), game.ScopeOpponentsCreatures, ctx.Controller(),
		[]game.Mod{game.LimitBlockersPerDefenderMod(r.N)}, thisCombat,
		eotLabel(r.Label, "each opponent's blocks are limited this combat"))
	return nil
}

// --- until end of turn ------------------------------------------

// CantBeBlockedThisTurnExceptBy registers a block rule for the rest of
// the turn — "<this creature / target creature> can't be blocked this
// turn except by creatures with haste" (Gingerbrute), "… except by
// Spirits" (Departed Deckhand's {3}{U}). It is a cantBeBlockedExceptBy
// ScopedEffect record (ADR 0041 phase 3 tier 3b, #1497), pinned to
// Target at resolution (CR 611.2c) exactly as BoostUntilEOT's is: a
// creature that enters later is not covered, and one that leaves and
// returns is a new object (CR 400.7) and is not covered either.
//
// `Keywords` and `Subtypes` are each an any-of — a blocker matching
// either is allowed — and `Text` is the allowed set as the card prints
// it, which the refusal sentence reads:
//
//	CantBeBlockedThisTurnExceptBy{Target: id, Keywords: []string{"haste"}, Text: "creatures with haste"}
//	CantBeBlockedThisTurnExceptBy{Target: id, Subtypes: []string{"Spirit"}, Text: "Spirits"}
type CantBeBlockedThisTurnExceptBy struct {
	// Target pins the rule to one permanent.
	Target uuid.UUID
	// Keywords is an any-of: a blocker with one of these is allowed.
	Keywords []string
	// Subtypes is an any-of: a blocker with one of these effective
	// creature types is allowed (a changeling passes for any of them).
	Subtypes []string
	// Supertypes is an any-of: a blocker that is a creature with one of these
	// supertypes is allowed ("except by snow creatures", Rime Transfusion).
	Supertypes []string
	// Colors is an any-of of WUBRG letters: a creature blocker of one of these
	// colors is allowed ("except by black creatures", Dread Charge).
	Colors []string
	// Types is an any-of of lower-case card types: a creature blocker with one
	// of them is allowed ("except by artifact creatures and/or red creatures",
	// Firefright Mage).
	Types []string
	// Text is the allowed set as the card prints it — "creatures with
	// haste", "Spirits" — read by the refusal sentence.
	Text string
	// Label names the effect in logs and the continuation census.
	Label string
}

// Apply registers the record. Caller is inside the resolution frame
// (holds g.mu write).
func (r CantBeBlockedThisTurnExceptBy) Apply(ctx *Context) error {
	if len(r.Keywords) == 0 && len(r.Subtypes) == 0 && len(r.Supertypes) == 0 && len(r.Colors) == 0 && len(r.Types) == 0 {
		return nil
	}
	mod := game.CantBeBlockedExceptByMod(r.Keywords, r.Subtypes, r.Text)
	mod.Supertypes = append([]string(nil), r.Supertypes...)
	mod.Colors = append([]string(nil), r.Colors...)
	mod.Types = append([]string(nil), r.Types...)
	return ScopedEffectFor{
		Target:   r.Target,
		Mods:     []game.Mod{mod},
		Duration: DurationUntilEndOfTurn(ctx),
		Label:    eotLabel(r.Label, "can't be blocked this turn except by "+r.Text),
	}.Apply(ctx)
}

// --- conditional "can't block" (#1879) ---------------------------

// CantBlockUnless — "This creature can't block unless <condition>"
// (CR 509.1b): while the condition fails, the creature carrying the rule
// may block no attacker. `cond` is asked of the rule source's
// controller, the card's "you", live as blockers are declared, and
// `label` is the clause the player reads after the refusal: "Goblin Goon
// can't block Grizzly Bears: <label>."
//
//	BlockRules: []game.BlockRule{CantBlockUnless(YouHaveCardsInHandAtLeast(4),
//	    "it can't block unless its controller has four or more cards in hand")}, // Vantress Gargoyle
func CantBlockUnless(cond func(g *game.Game, you uuid.UUID) bool, label string) game.BlockRule {
	return CantBlockAttackerUnless(func(g *game.Game, _ *game.Card, you uuid.UUID) bool { return cond(g, you) }, label)
}

// CantBlockAttackerUnless is CantBlockUnless with a condition that also
// reads the attacker it would block.
//
//	BlockRules: []game.BlockRule{CantBlockAttackerUnless(YouControlMoreThanTheAttackingPlayer(QueryType("creature")),
//	    "it can't block unless its controller controls more creatures than the attacking player")}, // Goblin Goon
func CantBlockAttackerUnless(cond func(g *game.Game, attacker *game.Card, you uuid.UUID) bool, label string) game.BlockRule {
	self := OnSelf()
	return game.BlockRule{
		Reason: game.BlockReasonCantBlockAttacker,
		Label:  label,
		Pair: func(g *game.Game, attacker, blocker, source *game.Card) bool {
			return self(g, blocker, source) && !cond(g, attacker, source.Controller)
		},
	}
}

// YouControlMoreThanTheAttackingPlayer — "you control more <permanents>
// than attacking player", the condition of Goblin Goon's, Mogg Toady's
// and Monstrous Hound's "can't block" halves. The attacking player is the
// active player (CR 506.2), and under shared team turns the attacker's
// controller (CR 805.10c). Counts are of effective characteristics.
func YouControlMoreThanTheAttackingPlayer(queries ...game.PermanentQuery) func(*game.Game, *game.Card, uuid.UUID) bool {
	return func(g *game.Game, attacker *game.Card, you uuid.UUID) bool {
		attacking := AttackingPlayerOf(g, attacker)
		if attacking == uuid.Nil {
			return false
		}
		return g.CountMatchingForEffect(you, queries) > g.CountMatchingForEffect(attacking, queries)
	}
}

// YouHaveCardsInHandAtLeast — "you have N or more cards in hand", the
// condition of Vantress Gargoyle's "can't block" half. A hand's size is
// public.
func YouHaveCardsInHandAtLeast(n int) func(*game.Game, uuid.UUID) bool {
	return func(g *game.Game, you uuid.UUID) bool {
		return B14HandSize(g, you) >= n
	}
}

// CantBlockAlone — "This creature can't block alone" (#5396: Toby,
// Beastie Befriender's Beast token; CR 506.5, 509.1b). A restriction on
// the creature itself: a declaration in which it is its controller's
// only blocker is illegal. Another blocker of theirs, on any attacker
// (one that can't block alone too), makes it legal; so does a teammate's
// under shared team turns (CR 805.10d). No scope: the rule
// is always about the permanent that prints it. See
// game.BlockRule.NotAlone.
func CantBlockAlone() game.BlockRule {
	return game.BlockRule{NotAlone: true}
}

// CantBlockUnlessNOtherCreaturesBlock — "This creature can't block
// unless at least N other creatures block" (Orcish Conscripts, #6197;
// CR 509.1b). The companion family of CantBlockAlone, which is this
// with N = 1. The others counted are the same defending player's
// (CR 802.4b), or their team's under shared team turns (CR 805.10d), on
// any attacker.
func CantBlockUnlessNOtherCreaturesBlock(n int) game.BlockRule {
	return game.BlockRule{NotAlone: true, NotAloneMinOthers: n}
}

// CantBlockUnlessACreatureWithGreaterPowerBlocks — "This creature can't
// block unless a creature with greater power also blocks" (Okk, #6197;
// CR 509.1b). Power is compared as blockers are declared (CR 208.1).
func CantBlockUnlessACreatureWithGreaterPowerBlocks() game.BlockRule {
	return game.BlockRule{NotAlone: true, NotAloneOthersPowerGreater: true}
}

// BlockableAsThoughNoLandwalk — "creatures with <tokens> can be blocked
// as though they didn't have <tokens>" (Quagmire's swampwalk, Lord
// Magnus's plainswalk and forestwalk; #6195). The waiver binds every
// attacking creature at the table, which is what the printed line says:
// it has no scope. Each token is a landwalk keyword as the engine
// spells it ("swampwalk"). The creatures keep the keyword; only the
// CR 702.14c evasion is waived.
func BlockableAsThoughNoLandwalk(tokens ...string) game.BlockRule {
	return game.BlockRule{IgnoreLandwalk: tokens}
}

// BlockableAsThoughNoLandwalkAtAll — Staff of the Ages' "creatures with
// landwalk abilities can be blocked as though they didn't have those
// abilities" (#6195): every landwalk keyword is waived.
func BlockableAsThoughNoLandwalkAtAll() game.BlockRule {
	return game.BlockRule{IgnoreAllLandwalk: true}
}

// CanBlockAsThoughItHadReach — "This creature can block Dragons as
// though it had reach" (Dragon Hunter, #6250; CR 702.9b, 702.17b). The
// waiver is about the permanent that prints it and about the attackers
// the queries name: it blocks a flying Dragon and still cannot block a
// flying anything else, and it does not gain reach, so a card that
// counts creatures with reach does not see it.
func CanBlockAsThoughItHadReach(queries ...game.PermanentQuery) game.BlockRule {
	return game.BlockRule{ReachAgainst: queries}
}

// CanBlockShadowAsThoughItHadShadow — "This creature can block creatures with
// shadow as though it had shadow" (Heartwood Dryad; CR 702.28b). The waiver is
// about the permanent that prints it: it blocks a creature with shadow, still
// blocks creatures without shadow as it always could, and does not gain shadow.
func CanBlockShadowAsThoughItHadShadow() game.BlockRule {
	return game.BlockRule{ShadowAgainstShadow: true}
}

// EnchantedCreatureCanBlockIgnoringLandwalk — "Enchanted creature can block
// creatures with landwalk abilities as though they didn't have those
// abilities" (Street Savvy; CR 702.14c). The waiver is about the creature the
// Aura is attached to and only when it blocks: it keeps blocking every other
// attacker as it always could, and the attackers keep their landwalk, so they
// are still unblockable by anyone else the evasion binds.
func EnchantedCreatureCanBlockIgnoringLandwalk() game.BlockRule {
	return game.BlockRule{HostIgnoresLandwalk: true}
}

// EnchantedCanBlockShadowAsThoughItDidntHaveShadow — "Enchanted creature can
// block creatures with shadow as though they didn't have shadow" (Aether Web;
// CR 702.28b). Printed on an Aura, it waives the shadow restriction for the
// creature the Aura is attached to; that creature does not gain shadow.
func EnchantedCanBlockShadowAsThoughItDidntHaveShadow() game.BlockRule {
	return game.BlockRule{ShadowForHost: true}
}

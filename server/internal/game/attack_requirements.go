package game

import (
	"errors"
	"strings"

	"github.com/google/uuid"
)

// attack_requirements.go is CR 508.1d on the attack declaration:
// "attacks each combat if able", "creatures your opponents control
// attack this turn if able" (Bident of Thassa), and goad's two
// requirements — "attacks each combat if able and attacks a player
// other than the goading player if able" (CR 701.15b). #1571, ADR 0045
// amendment of 2026-09-24, Decisions 48-52.
//
// # The rule, and why it is counted over a whole declaration
//
// CR 508.1d: the active player checks every requirement on the
// creatures they could attack with, and "the number of requirements
// that are being obeyed must be maximized" — the maximum possible
// "without disobeying any restrictions". A requirement that would need
// a COST paid is not counted toward that maximum (the same rule, "if
// a creature can't attack unless a cost is paid, that player isn't
// required to pay that cost").
//
// That is a property of a complete declaration, never of one creature:
// under Silent Arbiter two creatures that must attack cannot both, and
// either alone is legal. So nothing here refuses "this creature" — it
// refuses a DECLARATION that obeys fewer requirements than it could.
//
// # How it is judged in an engine whose declaration is incremental
//
// The declaration verbs stage one creature (DeclareAttacker) or a set
// (DeclareAttackers) at a time, and the active player says "done" by
// passing priority (attackers.go). So the rule is split along that
// line, exactly as ADR 0045 Decision 15 sketched for blocking
// requirements:
//
//   - reach(D) is the most requirements any completion of the staged
//     declaration D could obey: the requirements D already obeys plus
//     the best FREE, restriction-legal addition of the creatures that
//     are not attacking yet (attackRequirementReachLocked). An empty
//     declaration's reach is CR 508.1d's maximum.
//   - A declaration VERB is refused when it lowers reach — when, after
//     it, some requirement that could still have been obeyed no longer
//     can. Declaring a goaded creature at its goader while another
//     opponent is open, or a creature with no requirement into Silent
//     Arbiter's only slot while one that must attack waits. Every verb
//     that is accepted keeps reach where it was, so reach never falls
//     below the maximum.
//   - The CHECKPOINT is the active player's pass in the step (and
//     AdvanceStep leaving it): refused while a free addition would
//     still obey another requirement. Because reach never fell, a
//     declaration that passes the checkpoint obeys the maximum.
//
// Judging reach rather than recomputing the maximum from scratch at
// the pass keeps the sandbox from wedging: a board that changes under
// a half-made declaration (a goad cast mid-step, an attack limit that
// arrives) can only ever ask for more ADDITIONS, never demand that the
// player unwind something already staged, and the legal-move
// enumerator always has an addition to offer when the pass is withheld.
//
// # What a requirement is
//
// Card-side requirements ride Characteristic.AttackRequirements,
// written by ordinary layer statics (Zurgo's own, Grand Melee's on
// every creature, Bident's floating one on "creatures your opponents
// control"), so the layer pass decides WHO is affected and a duration
// decides WHEN it ends — no second vocabulary. Goad's pair is read off
// Card.Goads here, because goad is a per-object marker with its own
// lifetime (CR 701.15a), not a continuous effect a static describes.
//
// # The search
//
// Without an attack limit every creature is independent and the
// maximum is a sum of per-creature bests. With one (Silent Arbiter,
// Crawlspace, The Eternal Wanderer) creatures compete for slots, and
// the most requirements obeyable is a maximum-weight assignment of
// creatures to attack targets under per-target and combat-wide
// capacities. Every limit counts either every attack or the attacks on
// one target (attack_limits.go), so the capacities are a two-level
// family and a small min-cost flow solves it exactly
// (maxRequirementAssignment). Only creatures that carry a requirement
// take part: one with none adds nothing, and leaving it home is always
// at least as good.
//
// A player-level requirement ("each opponent must attack with at least
// one creature", #6087) is one requirement however many creatures carry
// it, and the search adds it as a reward the first obeying attack
// collects: see attack_requirements_player.go.

// AttackRequirement is one CR 508.1d requirement on one creature.
//
// Five shapes, told apart by OtherThan, MostLifeOpponentOf, MustAttack
// (MustAttack: "attacks that player this turn if able", encore, #3172)
// and MustAttackPermanent ("attacks Gideon Jura if able", #2567):
//
//   - OtherThan == uuid.Nil: "attacks each combat if able" — obeyed by
//     attacking anything.
//   - OtherThan set: "attacks a player other than OtherThan if able"
//     (goad, Kardur) — obeyed only by attacking a PLAYER who is not
//     OtherThan. An attack on a planeswalker or a battle obeys the
//     plain requirement and not this one, which is what makes a
//     goaded creature attack a player rather than a walker when it
//     can (CR 701.15b says "player").
//   - MostLifeOpponentOf set: "attacks an opponent with the most life
//     among your opponents each combat if able" (Galactus, Devourer of
//     Worlds, #2744) — obeyed only by attacking a player who is an
//     opponent of MostLifeOpponentOf and has the most life of them.
//     Life is read when the attack is judged, so a tie offers each of
//     the tied opponents.
//   - MustAttackPermanent set: "attacks <that permanent> if able"
//     (Gideon Jura, Gideon, Battle-Forged, #2567) — obeyed only by
//     attacking that permanent as the object it was when the effect
//     began (CR 400.7). An attack on its controller, or on another of
//     their planeswalkers, obeys nothing. A permanent that has left, or
//     that the creature cannot attack for free, is never offered by the
//     search, so nothing is owed and the creature may attack anything or
//     stay home (the Gideon Jura rulings).
//
// AfterTurn, when above zero, holds a requirement back until a turn
// whose Turn.Seq is above it (#2567): "during <a player's> next turn"
// does not reach the turn the effect was made in, even when a loyalty
// ability was activated at instant speed during that player's own turn.
//
// IfSourceAttacks makes any of the shapes conditional on its Source
// being declared as an attacker (#5840, Viashino Bey: "If this creature
// attacks, all creatures you control attack if able"). CR 508.1d counts
// requirements "that say a creature attacks if able, or that it attacks
// if some condition is met"; this one's condition is part of the very
// declaration being judged, so it exists only in a declaration that has
// its source in it. See "A requirement gated on its source attacking"
// above attackRequirementsOfLocked.
//
// Pure data, so the Characteristic that carries it stays copyable.
type AttackRequirement struct {
	// Source is the permanent (or the resolved spell or ability's
	// source) whose text imposes the requirement; uuid.Nil for goad.
	Source uuid.UUID
	// SourceName is that source's name as the refusal sentence names
	// it. Captured when the requirement is written, because a floating
	// effect's source is usually in a graveyard by the time anybody
	// asks.
	SourceName string
	// GoadedBy is the goading player, for goad's two requirements
	// (CR 701.15b); uuid.Nil for every other source.
	GoadedBy uuid.UUID
	// OtherThan, when set, makes this "attacks a player other than
	// OtherThan if able".
	OtherThan uuid.UUID
	// MostLifeOpponentOf, when set, makes this "attacks an opponent
	// with the most life among MostLifeOpponentOf's opponents if able"
	// (#2744). It is the requirement's "you", the controller of the
	// source that imposes it.
	MostLifeOpponentOf uuid.UUID
	// MustAttack, when set, makes this "attacks MustAttack this turn if
	// able" (#3172, encore): obeyed only by attacking that player
	// themself. An attack on their planeswalker or battle obeys the plain
	// requirement and not this one, as for OtherThan.
	MustAttack uuid.UUID
	// MustAttackAnyOf, when set, makes this "attacks a player among these
	// this turn if able" (Felothar, Rights and Wrongs, #6479): obeyed only
	// by attacking one of those players themself. Additive in the snapshot.
	// It is the players' IDs joined with commas, a string so the requirement
	// stays comparable (it is a map key).
	MustAttackAnyOf string `json:"mustAttackAnyOf,omitempty"`
	// MustAttackPermanent, when set, makes this "attacks that permanent
	// if able" (#2567): obeyed only by attacking the permanent whose
	// instance is ID while its ObjectEpoch is still Epoch (CR 400.7).
	MustAttackPermanent ObjectRef
	// AfterTurn, when above zero, is the Turn.Seq the requirement was
	// made in: it binds only in a later turn (#2567, "during that
	// player's next turn"). attackRequirementsOfLocked leaves it out
	// until then.
	AfterTurn int
	// IfSourceAttacks, when set, makes the requirement exist only in a
	// declaration in which Source is attacking (#5840). It never binds
	// Source itself: "if this attacks, this attacks if able" asks
	// nothing. Additive in the snapshot (it rides last-known
	// characteristics): a file written before it has none set, and a
	// binary that drops it misreads only last-known information, which
	// no attack declaration is judged against.
	IfSourceAttacks bool
	// IfAnotherYouControlAttacks, when set, makes the requirement exist
	// only in a declaration in which another creature controlled by the
	// requirement's creature's controller is attacking: Ekundu Cyclops'
	// "If a creature you control attacks, this creature also attacks if
	// able" (#6197, CR 508.1d). The same monotone gate as
	// IfSourceAttacks, with the condition read off the declaration rather
	// than off one source, so staging an attacker can only raise reach.
	// Additive in the snapshot for IfSourceAttacks's reason.
	IfAnotherYouControlAttacks bool
	// IfAnotherWithCounterAttacks, when set to a counter kind, makes the
	// requirement exist only in a declaration in which a creature other than
	// its own creature, with a counter of that kind on it, is attacking:
	// Magnetic Web's "If a creature with a magnet counter on it attacks, all
	// creatures with magnet counters on them attack if able" (S82 OLD batch
	// 760, CR 508.1d). The same monotone gate as IfAnotherYouControlAttacks,
	// with the condition read off the declaration, so staging an attacker
	// can only raise reach. Additive in the snapshot for IfSourceAttacks's
	// reason.
	IfAnotherWithCounterAttacks string
	// AtLeastOneCreature, when set, makes the requirement its creature's
	// CONTROLLER's rather than the creature's own: "each opponent must
	// attack with at least one creature each combat if able" (Seeker of
	// Slaanesh, Trove of Temptation, #6087). It is ONE requirement for
	// CR 508.1d's count however many creatures carry it, obeyed when at
	// least one of that player's attacking creatures attacks a target its
	// shape accepts. Only two shapes are read with it: the plain one
	// (anything) and AttacksPlayerOrTheirPlaneswalkers. See
	// attack_requirements_player.go.
	AtLeastOneCreature bool
	// AttacksPlayerOrTheirPlaneswalkers, when set, makes this "attacks
	// AttacksPlayerOrTheirPlaneswalkers or a planeswalker they control if
	// able" (Trove of Temptation's "you or a planeswalker you control",
	// #6087): obeyed by an attack on that player or on a planeswalker that
	// player controls as the attack is judged, never on a battle.
	//
	// Both fields are additive in the snapshot for IfSourceAttacks's
	// reason: they ride last-known characteristics only, and their zero
	// values are every requirement before them.
	AttacksPlayerOrTheirPlaneswalkers uuid.UUID
}

// AnyPlayerSentinel is the OtherThan of "attacks a player each combat if
// able" (Nahiri, the Unforgiving, #5479): an ID that is never a player, so
// "a player other than it" is every player and no planeswalker or battle.
// An on-disk identity: never changed.
var AnyPlayerSentinel = uuid.MustParse("00000000-0000-4000-8000-00000000a771")

// AttackAPlayerIfAbleMod is "attacks a player each combat if able": an
// attack requirement obeyed only by an attack on a player, any player.
func AttackAPlayerIfAbleMod() Mod { return AddAttackRequirementMod(AnyPlayerSentinel) }

// obeyedBy reports whether an attack at `target` obeys r. uuid.Nil is
// "not attacking", which obeys nothing.
//
// Caller must hold g.mu.
func (r AttackRequirement) obeyedBy(g *Game, target uuid.UUID) bool {
	if target == uuid.Nil {
		return false
	}
	if r.MostLifeOpponentOf != uuid.Nil {
		return g.isMostLifeOpponentLocked(r.MostLifeOpponentOf, target)
	}
	if r.MustAttack != uuid.Nil {
		return target == r.MustAttack
	}
	if r.MustAttackAnyOf != "" {
		return strings.Contains(r.MustAttackAnyOf, target.String())
	}
	if p := r.AttacksPlayerOrTheirPlaneswalkers; p != uuid.Nil {
		if target == p {
			return g.classifyAttackTargetLocked(target) == AttackTargetPlayer
		}
		c := findBattlefieldCard(g, target)
		return c != nil && c.Controller == p && g.classifyAttackTargetLocked(target) == AttackTargetPlaneswalker
	}
	if r.MustAttackPermanent.ID != uuid.Nil {
		if target != r.MustAttackPermanent.ID {
			return false
		}
		c := findBattlefieldCard(g, target)
		return c != nil && c.ObjectEpoch == r.MustAttackPermanent.Epoch
	}
	if r.OtherThan == uuid.Nil {
		return true
	}
	// AnyPlayer: "attacks a player each combat if able" (Nahiri, the
	// Unforgiving), obeyed by attacking any player and by nothing else.
	return target != r.OtherThan && g.classifyAttackTargetLocked(target) == AttackTargetPlayer
}

// isMostLifeOpponentLocked reports whether `target` is a player still
// in the game who is an opponent of `you` and has the most life among
// your opponents (#2744).
//
// Caller must hold g.mu.
func (g *Game) isMostLifeOpponentLocked(you, target uuid.UUID) bool {
	if !g.IsOpponent(you, target) || g.classifyAttackTargetLocked(target) != AttackTargetPlayer {
		return false
	}
	most, found := 0, false
	var targetLife int
	targetIn := false
	for _, p := range g.Seats {
		if p == nil || !g.IsOpponent(you, p.ID) || p.Eliminated {
			continue
		}
		if !found || p.Life > most {
			most, found = p.Life, true
		}
		if p.ID == target {
			targetLife, targetIn = p.Life, true
		}
	}
	return targetIn && targetLife == most
}

// attackRequirementsOfLocked is every requirement on `c` right now:
// what the layer pass wrote onto its effective characteristic, plus
// goad's pair (CR 701.15b) for every player whose goad is on it.
//
// Goad adds TWO requirements, not one, and the difference is
// observable under CR 508.1d's counting: attacking the goader obeys
// one of them, attacking anybody else obeys both, so a goaded creature
// that can reach another player must.
//
// And each goader adds their own pair (#1598, CR 701.15c). Goaded by A
// and B, an attack on C obeys all four, one on A or B obeys three, so
// the counting alone makes the creature attack a player who goaded it
// neither time when it can. Goaded by EVERY opponent, each attack on a
// player obeys the same number, so it must attack and may attack any
// of them — which is CR 701.15c's fallback, with no case of its own.
//
// A requirement held back to a later turn (AttackRequirement.AfterTurn,
// #2567) is not on the list until that turn: it does not exist yet as
// far as CR 508.1d is concerned.
//
// # A requirement gated on its source attacking
//
// A requirement with IfSourceAttacks (#5840, Viashino Bey) is on the
// list only when `assign`, the declaration being judged, has its
// source attacking, and never on the source itself. So reach(D) counts
// it only for a D that already has the source in it, and never for a
// completion that would add the source: declaring nothing obeys the
// maximum (the requirement does not exist), while staging the source
// raises reach by every free attack the others could make, and the
// checkpoint then refuses the pass until they make them. Staging it
// can never lower reach on that account, and nothing undeclares an
// attacker, so the "every accepted verb keeps reach" argument above
// still holds. The source's own other requirements, and its slot
// under an attack limit, are counted as for any creature, so it is
// refused where its attack would cost another creature's requirement
// (Zurgo's one slot under Silent Arbiter).
//
// Caller must hold g.mu with fresh layers.
func (g *Game) attackRequirementsOfLocked(c *Card, assign map[uuid.UUID]uuid.UUID) []AttackRequirement {
	if c == nil {
		return nil
	}
	var out []AttackRequirement
	// The Kami Knight (S10-14): goad effects do nothing to a creature
	// that can't be goaded, the marker and a continuous goad alike.
	noGoad := goadsSuppressed(c)
	// One player's goads are one set of CR 701.15b requirements however many
	// effects made them (ADR 0045 Decision 53, #9648): two Auras, or an Aura
	// and the marker, ask no more than one of them does. Different goaders
	// still count apart.
	type goadKey struct{ by, otherThan uuid.UUID }
	var goaded map[goadKey]bool
	firstGoad := func(by, otherThan uuid.UUID) bool {
		k := goadKey{by, otherThan}
		if goaded[k] {
			return false
		}
		if goaded == nil {
			goaded = map[goadKey]bool{}
		}
		goaded[k] = true
		return true
	}
	for _, r := range c.Effective().AttackRequirements {
		if r.GoadedBy != uuid.Nil && (noGoad || !firstGoad(r.GoadedBy, r.OtherThan)) {
			continue
		}
		if r.AfterTurn > 0 && g.Turn.Seq <= r.AfterTurn {
			continue
		}
		if r.IfSourceAttacks && (r.Source == c.InstanceID || assign[r.Source] == uuid.Nil) {
			continue
		}
		if r.IfAnotherYouControlAttacks && !g.anotherOfControllerAttacksLocked(c, assign) {
			continue
		}
		if r.IfAnotherWithCounterAttacks != "" && !g.anotherWithCounterAttacksLocked(c, assign, r.IfAnotherWithCounterAttacks) {
			continue
		}
		out = append(out, r)
	}
	for _, gd := range c.Goads {
		if noGoad {
			break
		}
		for _, r := range [...]AttackRequirement{{GoadedBy: gd.By}, {GoadedBy: gd.By, OtherThan: gd.By}} {
			if firstGoad(r.GoadedBy, r.OtherThan) {
				out = append(out, r)
			}
		}
	}
	return out
}

// anotherOfControllerAttacksLocked reports whether `assign` has a
// creature other than `c` attacking that `c`'s controller controls: the
// condition of an IfAnotherYouControlAttacks requirement (#6197).
//
// Caller must hold g.mu.
func (g *Game) anotherOfControllerAttacksLocked(c *Card, assign map[uuid.UUID]uuid.UUID) bool {
	for id, target := range assign {
		if id == c.InstanceID || target == uuid.Nil {
			continue
		}
		if o := findBattlefieldCard(g, id); o != nil && o.Controller == c.Controller {
			return true
		}
	}
	return false
}

// anotherWithCounterAttacksLocked reports whether `assign` has a creature
// other than `c` attacking that has a counter of `kind` on it: the condition
// of an IfAnotherWithCounterAttacks requirement.
//
// Caller must hold g.mu.
func (g *Game) anotherWithCounterAttacksLocked(c *Card, assign map[uuid.UUID]uuid.UUID, kind string) bool {
	for id, target := range assign {
		if id == c.InstanceID || target == uuid.Nil {
			continue
		}
		if o := findBattlefieldCard(g, id); o != nil && o.Counters[kind] > 0 {
			return true
		}
	}
	return false
}

// requirementWeightLocked is how many of `reqs` an attack at `target`
// obeys. A player-level requirement (AtLeastOneCreature, #6087) is not
// the creature's own and is counted once per declaration instead
// (attackGroupsLocked). Caller must hold g.mu.
func (g *Game) requirementWeightLocked(reqs []AttackRequirement, target uuid.UUID) int {
	n := 0
	for _, r := range reqs {
		if !r.AtLeastOneCreature && r.obeyedBy(g, target) {
			n++
		}
	}
	return n
}

// attackRequirementsJudgedLocked reports whether this combat's attack
// declaration has already passed its checkpoint, after which nothing
// here judges anything: the rules' declaration is over, and a creature
// that arrives, or is goaded, afterwards was never asked to attack
// (CR 508.1d applies at the declaration). Also true outside the
// declare-attackers step.
//
// Caller must hold g.mu.
func (g *Game) attackRequirementsJudgedLocked() bool {
	return g.Turn.Step != StepDeclareAttackers || g.attacksDeclared
}

// reqCandidate is one of the declaring player's creatures that carries
// a requirement: the targets it could attack FOR FREE, and how many of
// its requirements each would obey. Pairs that obey nothing are left
// out — they never help the search.
type reqCandidate struct {
	id    uuid.UUID
	name  string
	reqs  []AttackRequirement
	pairs []reqPair
}

type reqPair struct {
	target uuid.UUID
	weight int
}

// attackRequirementCandidatesLocked lists the declaring player's
// creatures that carry at least one requirement and are NOT in
// `assign`, with every free, legal target that obeys something. Only
// AttackerEligible creatures are candidates — a tapped, summoning-sick
// or "can't attack" creature cannot be asked to attack, which is
// CR 508.1d's "without disobeying any restrictions".
//
// "Free" is CR 508.1d's cost clause: a pair whose CR 508.1h tax is not
// zero is not counted, so a requirement never forces a payment.
//
// Caller must hold g.mu with fresh layers.
//
// `gb` is the player-level requirements (#6087) the declaration does not
// obey yet: a pair that obeys none of the creature's own requirements is
// still offered when its target would obey one of those.
func (g *Game) attackRequirementCandidatesLocked(ap uuid.UUID, assign map[uuid.UUID]uuid.UUID, gb groupBonus) []reqCandidate {
	if ap == uuid.Nil || g.Battlefield == nil {
		return nil
	}
	var targets []AttackTargetRef
	var out []reqCandidate
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if _, attacking := assign[c.InstanceID]; attacking {
			continue
		}
		if !AttackerEligible(c, ap) {
			continue
		}
		// #4154: a creature whose cost to attack its controller
		// declined can't attack this combat, and CR 508.1d asks no
		// requirement of it ("that player is not required to pay
		// that cost").
		if g.attackDeclinedLocked(c.InstanceID) {
			continue
		}
		reqs := g.attackRequirementsOfLocked(c, assign)
		if len(reqs) == 0 && gb.empty() {
			continue
		}
		if targets == nil {
			targets = g.AttackTargetsForEffect(ap)
		}
		cand := reqCandidate{id: c.InstanceID, name: c.Effective().Name, reqs: reqs}
		for _, t := range targets {
			// ADR 0106 §2 (#1794), CR 508.1d "without disobeying any
			// restrictions": a target this creature may not attack
			// (Xantcha's owner) obeys nothing, so with only its owner
			// to attack, nothing is owed. Nor does a target its
			// defender is not waived for (#1936: a goaded Weathered
			// Sentinels owes an attack only at a player who attacked
			// its controller last turn), one its controller's grant
			// forbids (#2109), or one off the direction in force (ADR
			// 0206: with Pramikon choosing left, a goaded creature owes
			// an attack only at its controller's next opponent). The
			// declaration-time predicate answers all of them at once.
			if g.canAttackTargetWithLocked(c, t.ID) != nil {
				continue
			}
			w := g.requirementWeightLocked(reqs, t.ID)
			if w == 0 && gb.gain(t.ID) == 0 {
				continue
			}
			if !g.priceAttackDeclarationLocked([]AttackDeclaration{{Attacker: c.InstanceID, Target: t.ID}}).IsFree() {
				continue
			}
			cand.pairs = append(cand.pairs, reqPair{target: t.ID, weight: w})
		}
		if len(cand.pairs) > 0 {
			out = append(out, cand)
		}
	}
	return out
}

// attackCapacity is how many MORE creatures the attack limits on the
// battlefield let attack, given the attacks in some assignment: a
// combat-wide room (-1 for unlimited) and a room per target.
type attackCapacity struct {
	global    int
	perTarget map[uuid.UUID]int
}

// attackCapacityLocked reads every active attack limit against
// `assign`. A limit already over its Max (it arrived late, Decision
// 44) leaves room 0.
//
// Caller must hold g.mu with fresh layers.
func (g *Game) attackCapacityLocked(assign map[uuid.UUID]uuid.UUID) attackCapacity {
	cp := attackCapacity{global: -1}
	for _, l := range g.activeAttackLimitsLocked() {
		room := l.limit.Max - l.countIn(assign)
		if room < 0 {
			room = 0
		}
		var key uuid.UUID
		switch l.limit.Scope {
		case AttackLimitEachCombat:
			if cp.global < 0 || room < cp.global {
				cp.global = room
			}
			continue
		case AttackLimitAttackingYou:
			if l.source == nil {
				continue
			}
			key = l.source.Controller
		case AttackLimitAttackingThis:
			if l.source == nil {
				continue
			}
			key = l.source.InstanceID
		case AttackLimitOnlyAlone:
			// Combat-wide, and only once its own creature attacks:
			// before that it limits nobody, and the creature itself is
			// kept out of a declaration that has any attacker by
			// attackRequirementReachLocked.
			if !l.sourceAttacksIn(assign) {
				continue
			}
			if cp.global < 0 || room < cp.global {
				cp.global = room
			}
			continue
		default:
			continue
		}
		if cp.perTarget == nil {
			cp.perTarget = map[uuid.UUID]int{}
		}
		if cur, ok := cp.perTarget[key]; !ok || room < cur {
			cp.perTarget[key] = room
		}
	}
	return cp
}

// maxRequirementAssignment is the most requirements the candidates can
// obey together under `cp`, and one assignment that does it (candidate
// id -> target; a candidate left home is absent).
//
// A min-cost flow, source -> creature (1) -> target (1, cost -weight)
// -> target's room -> combat-wide room -> sink, augmented one creature
// at a time along the cheapest path while that path still gains
// something. Every arc out of the source carries 1, so each
// augmentation seats one creature and the loop runs at most once per
// candidate; with no negative cycle in the starting network the
// residual graph never grows one, which is what keeps Bellman-Ford
// exact here.
func maxRequirementAssignment(cands []reqCandidate, cp attackCapacity) (int, map[uuid.UUID]uuid.UUID) {
	return maxRequirementAssignmentWithGroups(cands, cp, groupBonus{})
}

// maxRequirementAssignmentWithGroups is maxRequirementAssignment with
// the player-level requirements `gb` (#6087) on top: each is worth one
// to the FIRST creature whose attack obeys it and nothing to the rest, a
// concave reward the network carries as a pair of parallel arcs (a
// cap-1 arc that pays it, beside a free arc), so successive shortest
// paths still solve it exactly. The requirements are laminar — "any
// attack" on the combat-wide node, "that player or their planeswalkers"
// on a node per player between the targets and it — which is what lets
// one network hold them.
func maxRequirementAssignmentWithGroups(cands []reqCandidate, cp attackCapacity, gb groupBonus) (int, map[uuid.UUID]uuid.UUID) {
	if len(cands) == 0 {
		return 0, nil
	}
	// Target nodes, in first-seen order so the witness is deterministic.
	var targets []uuid.UUID
	tIndex := map[uuid.UUID]int{}
	for _, c := range cands {
		for _, p := range c.pairs {
			if _, ok := tIndex[p.target]; !ok {
				tIndex[p.target] = len(targets)
				targets = append(targets, p.target)
			}
		}
	}
	n, m := len(cands), len(targets)
	// Player nodes (#6087), one per player a residual "that player or
	// their planeswalkers" requirement names, between the targets and
	// the combat-wide node.
	var players []uuid.UUID
	pIndex := map[uuid.UUID]int{}
	for _, t := range targets {
		if p, ok := gb.playerOf[t]; ok && gb.perPlayer[p] > 0 {
			if _, seen := pIndex[p]; !seen {
				pIndex[p] = len(players)
				players = append(players, p)
			}
		}
	}
	np := len(players)
	src, gnode, sink := 0, 1+n+m+np, 2+n+m+np
	nodes := sink + 1
	const inf = 1 << 30

	type arc struct{ to, rev, cap, cost int }
	// Grown by append rather than make([][]arc, nodes): CodeQL reads the
	// summed lengths as a possible overflow in an allocation size.
	var graph [][]arc
	for len(graph) < nodes {
		graph = append(graph, nil)
	}
	addArc := func(u, v, capacity, cost int) {
		graph[u] = append(graph[u], arc{to: v, rev: len(graph[v]), cap: capacity, cost: cost})
		graph[v] = append(graph[v], arc{to: u, rev: len(graph[u]) - 1, cap: 0, cost: -cost})
	}
	pairArc := make([]map[int]bool, n)
	for i, c := range cands {
		addArc(src, 1+i, 1, 0)
		pairArc[i] = map[int]bool{}
		for _, p := range c.pairs {
			pairArc[i][len(graph[1+i])] = true
			addArc(1+i, 1+n+tIndex[p.target], 1, -p.weight)
		}
	}
	for j, t := range targets {
		room := inf
		if r, ok := cp.perTarget[t]; ok {
			room = r
		}
		next := gnode
		if p, ok := gb.playerOf[t]; ok {
			if pi, ok := pIndex[p]; ok {
				next = 1 + n + m + pi
			}
		}
		addArc(1+n+j, next, room, 0)
	}
	for pi, p := range players {
		addArc(1+n+m+pi, gnode, 1, -gb.perPlayer[p])
		addArc(1+n+m+pi, gnode, inf, 0)
	}
	global := inf
	if cp.global >= 0 {
		global = cp.global
	}
	if gb.any > 0 && global > 0 {
		addArc(gnode, sink, 1, -gb.any)
		if global > 1 {
			addArc(gnode, sink, global-1, 0)
		}
	} else {
		addArc(gnode, sink, global, 0)
	}

	total := 0
	for {
		dist := make([]int, len(graph))
		prevNode := make([]int, len(graph))
		prevArc := make([]int, len(graph))
		for i := range dist {
			dist[i] = inf
			prevNode[i] = -1
		}
		dist[src] = 0
		for iter := 0; iter < nodes; iter++ {
			changed := false
			for u := 0; u < nodes; u++ {
				if dist[u] == inf {
					continue
				}
				for k, a := range graph[u] {
					if a.cap > 0 && dist[u]+a.cost < dist[a.to] {
						dist[a.to] = dist[u] + a.cost
						prevNode[a.to] = u
						prevArc[a.to] = k
						changed = true
					}
				}
			}
			if !changed {
				break
			}
		}
		if dist[sink] >= 0 {
			break
		}
		for v := sink; v != src; v = prevNode[v] {
			u := prevNode[v]
			a := &graph[u][prevArc[v]]
			a.cap--
			graph[v][a.rev].cap++
		}
		total -= dist[sink]
	}
	witness := map[uuid.UUID]uuid.UUID{}
	for i, c := range cands {
		for ai, a := range graph[1+i] {
			if pairArc[i][ai] && a.cap == 0 {
				witness[c.id] = targets[a.to-1-n]
			}
		}
	}
	return total, witness
}

// attackRequirementReach is the result of one reach computation: the
// requirements the staged declaration obeys, the best free addition,
// and the witness addition.
type attackRequirementReach struct {
	obeyed   int
	addition int
	witness  map[uuid.UUID]uuid.UUID
	cands    []reqCandidate
}

func (r attackRequirementReach) total() int { return r.obeyed + r.addition }

// attackRequirementReachLocked is reach(assign): the requirements the
// declaring player's attacking creatures obey in `assign`, plus the
// most a free, restriction-legal addition of their other creatures
// could obey on top — with every attack in `assign`, whoever controls
// it, counted against the attack limits.
//
// Caller must hold g.mu with fresh layers. Reads only.
func (g *Game) attackRequirementReachLocked(ap uuid.UUID, assign map[uuid.UUID]uuid.UUID) attackRequirementReach {
	var out attackRequirementReach
	for id, target := range assign {
		c := findBattlefieldCard(g, id)
		if c == nil || c.Controller != ap {
			continue
		}
		out.obeyed += g.requirementWeightLocked(g.attackRequirementsOfLocked(c, assign), target)
	}
	// #6087: the player-level requirements, each counted once.
	groupsObeyed, gb := g.attackGroupsLocked(ap, assign)
	out.obeyed += groupsObeyed
	out.cands = g.attackRequirementCandidatesLocked(ap, assign, gb)
	cp := g.attackCapacityLocked(assign)
	loners := g.onlyAloneAttackersLocked()
	best := func(cands []reqCandidate) (int, map[uuid.UUID]uuid.UUID) {
		if len(loners) == 0 {
			return maxRequirementAssignmentWithGroups(cands, cp, gb)
		}
		// "Can only attack alone" (AttackLimitOnlyAlone, CR 506.5): such
		// a creature can join only an empty declaration, and then nothing
		// joins it. So the best addition is the better of the others
		// without it, and it attacking alone. A declaration that already
		// has an attacker leaves it out; one where it already attacks
		// leaves no room (attackCapacityLocked).
		var rest, alone []reqCandidate
		for _, c := range cands {
			if loners[c.id] {
				alone = append(alone, c)
			} else {
				rest = append(rest, c)
			}
		}
		addition, witness := maxRequirementAssignmentWithGroups(rest, cp, gb)
		if len(assign) > 0 || cp.global == 0 {
			return addition, witness
		}
		notAlone := g.notAloneSourcesLocked()
		for _, c := range alone {
			if _, ok := notAlone[c.id]; ok {
				// Can only attack alone and can't attack alone: it
				// can never attack (CR 508.1c).
				continue
			}
			for _, p := range c.pairs {
				if r, ok := cp.perTarget[p.target]; ok && r <= 0 {
					continue
				}
				if w := p.weight + gb.gain(p.target); w > addition {
					addition = w
					witness = map[uuid.UUID]uuid.UUID{c.id: p.target}
				}
			}
		}
		return addition, witness
	}
	out.addition, out.witness = best(out.cands)
	// "Can't attack alone" (AttackLimitNotAlone, CR 506.5): a completion
	// whose one attacker is such a creature counts only if a companion
	// can be declared beside it for free.
	// S11-07: and under "You can't attack with an odd number of
	// creatures", a completion that can end even.
	return g.reachWithEvenNumberLocked(ap, assign, g.reachWithoutLoneNotAloneLocked(assign, out, best), best)
}

// onlyAloneAttackersLocked is every creature an active "can only attack
// alone" limit is about (AttackLimitOnlyAlone), or nil.
//
// Caller must hold g.mu with fresh layers.
func (g *Game) onlyAloneAttackersLocked() map[uuid.UUID]bool {
	var out map[uuid.UUID]bool
	for _, l := range g.activeAttackLimitsLocked() {
		if l.limit.Scope != AttackLimitOnlyAlone || l.source == nil {
			continue
		}
		if out == nil {
			out = map[uuid.UUID]bool{}
		}
		out[l.source.InstanceID] = true
	}
	return out
}

// anyAttackRequirementLocked is the fast path every caller takes
// first: does any creature the declaring player controls carry a
// requirement at all? False at nearly every table, and then nothing
// below builds an assignment.
//
// Caller must hold g.mu with fresh layers.
func (g *Game) anyAttackRequirementLocked(ap uuid.UUID) bool {
	if ap == uuid.Nil || g.Battlefield == nil {
		return false
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != ap || !c.IsCreature() {
			continue
		}
		if c.IsGoaded() || len(c.Effective().AttackRequirements) > 0 {
			return true
		}
	}
	return false
}

// ErrAttackRequirement is returned when an attack declaration, or the
// active player's pass that ends it, would obey fewer CR 508.1d
// requirements than it could. The error actually returned is an
// *AttackRequirementError naming the creature and the requirement.
// Nothing was declared, tapped or paid.
var ErrAttackRequirement = errors.New("game: the attack declaration does not obey every requirement it could")

// AttackRequirementError names the requirement a refused declaration
// (or pass) leaves unobeyed although it could be obeyed. It wraps
// ErrAttackRequirement.
type AttackRequirementError struct {
	// Attacker is the creature carrying the requirement, and
	// AttackerName its name.
	Attacker     uuid.UUID
	AttackerName string
	// Requirement is the requirement itself.
	Requirement AttackRequirement
	// GoaderName / OtherThanName are the display names of the players
	// Requirement names, for the sentence.
	GoaderName    string
	OtherThanName string
	// MustAttackName is the display name of Requirement.MustAttack, or
	// of Requirement.AttacksPlayerOrTheirPlaneswalkers (#6087).
	MustAttackName string
	// MustAttackPermanentName is the name of the permanent
	// Requirement.MustAttackPermanent names (#2567), read as the refusal
	// is built.
	MustAttackPermanentName string
}

// Error is the debug form.
func (e *AttackRequirementError) Error() string {
	return "game: " + e.Sentence(uuid.Nil)
}

// Unwrap makes errors.Is(err, ErrAttackRequirement) hold.
func (e *AttackRequirementError) Unwrap() error { return ErrAttackRequirement }

// Sentence is the player-facing explanation addressed to `viewer`,
// built server-side so the client never re-derives a requirement
// (ADR 0045 §6):
//
//	"Zurgo Helmsmasher must attack this combat if able."
//	"Grizzly Bears must attack this combat if able (Grand Melee)."
//	"Grizzly Bears is goaded by you and must attack a player other than you if able."
//	"Galactus, Devourer of Worlds must attack an opponent with the most life if able."
//	"Grizzly Bears must attack Gideon Jura if able."
//	"Grizzly Bears must attack if able, because Viashino Bey is attacking."
//	"At least one creature must attack this combat if able (Seeker of Slaanesh)."
func (e *AttackRequirementError) Sentence(viewer uuid.UUID) string {
	who := nameOr(e.AttackerName, "That creature")
	r := e.Requirement
	player := func(id uuid.UUID, name string) string {
		if id != uuid.Nil && id == viewer {
			return "you"
		}
		return nameOr(name, "that player")
	}
	if r.AtLeastOneCreature {
		// #6087: the requirement is the player's, so the sentence names
		// no creature.
		s := "At least one creature must attack this combat if able"
		if p := r.AttacksPlayerOrTheirPlaneswalkers; p != uuid.Nil {
			if p == viewer {
				s = "At least one creature must attack you or a planeswalker you control this combat if able"
			} else {
				s = "At least one creature must attack " + nameOr(e.MustAttackName, "that player") + " or a planeswalker they control this combat if able"
			}
		}
		if r.SourceName != "" {
			s += " (" + r.SourceName + ")"
		}
		return s + "."
	}
	if r.MostLifeOpponentOf != uuid.Nil {
		s := who + " must attack an opponent with the most life if able"
		if r.SourceName != "" && r.SourceName != e.AttackerName {
			s += " (" + r.SourceName + ")"
		}
		return s + "."
	}
	if r.MustAttackPermanent.ID != uuid.Nil {
		target := nameOr(e.MustAttackPermanentName, "that permanent")
		s := who + " must attack " + target + " if able"
		if r.SourceName != "" && r.SourceName != e.AttackerName && r.SourceName != target {
			s += " (" + r.SourceName + ")"
		}
		return s + "."
	}
	if r.MustAttackAnyOf != "" {
		s := who + " must attack one of the players its effect names this turn if able"
		if r.SourceName != "" && r.SourceName != e.AttackerName {
			s += " (" + r.SourceName + ")"
		}
		return s + "."
	}
	if r.MustAttack != uuid.Nil {
		s := who + " must attack " + player(r.MustAttack, e.MustAttackName) + " this turn if able"
		if r.SourceName != "" && r.SourceName != e.AttackerName {
			s += " (" + r.SourceName + ")"
		}
		return s + "."
	}
	if r.GoadedBy != uuid.Nil {
		s := who + " is goaded by " + player(r.GoadedBy, e.GoaderName)
		if r.OtherThan == AnyPlayerSentinel {
			return s + " and must attack a player if able."
		}
		if r.OtherThan != uuid.Nil {
			return s + " and must attack a player other than " + player(r.OtherThan, e.OtherThanName) + " if able."
		}
		return s + " and must attack this combat if able."
	}
	var s string
	if r.OtherThan == AnyPlayerSentinel {
		s = who + " must attack a player if able"
	} else if r.OtherThan != uuid.Nil {
		s = who + " must attack a player other than " + player(r.OtherThan, e.OtherThanName) + " if able"
	} else if r.IfSourceAttacks {
		// #5840: the requirement exists only because its source is
		// attacking, so the sentence says that rather than "this
		// combat", which would read as owed whatever the player does.
		return who + " must attack if able, because " + nameOr(r.SourceName, "another creature") + " is attacking."
	} else if r.IfAnotherYouControlAttacks {
		// #6197: owed only because another creature of the same
		// controller is attacking.
		return who + " must attack if able, because another creature its controller controls is attacking."
	} else if r.IfAnotherWithCounterAttacks != "" {
		return who + " must attack if able, because another creature with a " + r.IfAnotherWithCounterAttacks + " counter on it is attacking."
	} else {
		s = who + " must attack this combat if able"
	}
	if r.SourceName != "" && r.SourceName != e.AttackerName {
		s += " (" + r.SourceName + ")"
	}
	return s + "."
}

// attackRequirementErrorLocked builds the refusal for creature `id`,
// naming the first of its requirements that `lost` (the target it now
// has, or uuid.Nil) fails and `could` (the target it could have had)
// obeys.
//
// Caller must hold g.mu.
func (g *Game) attackRequirementErrorLocked(id uuid.UUID, reqs []AttackRequirement, lost, could uuid.UUID) *AttackRequirementError {
	e := &AttackRequirementError{Attacker: id}
	if c := findBattlefieldCard(g, id); c != nil {
		e.AttackerName = c.Effective().Name
	}
	// The creature's own requirements first, then a player-level one
	// (#6087) its attack would obey.
	found := false
	for _, group := range []bool{false, true} {
		for _, r := range reqs {
			if r.AtLeastOneCreature == group && r.obeyedBy(g, could) && !r.obeyedBy(g, lost) {
				e.Requirement, found = r, true
				break
			}
		}
		if found {
			break
		}
	}
	if p := g.playerByIDLocked(e.Requirement.GoadedBy); p != nil {
		e.GoaderName = p.Name
	}
	if p := g.playerByIDLocked(e.Requirement.OtherThan); p != nil {
		e.OtherThanName = p.Name
	}
	if p := g.playerByIDLocked(e.Requirement.MustAttack); p != nil {
		e.MustAttackName = p.Name
	}
	if p := g.playerByIDLocked(e.Requirement.AttacksPlayerOrTheirPlaneswalkers); p != nil {
		e.MustAttackName = p.Name
	}
	if id := e.Requirement.MustAttackPermanent.ID; id != uuid.Nil {
		if c := findBattlefieldCard(g, id); c != nil {
			e.MustAttackPermanentName = c.Effective().Name
		}
	}
	return e
}

// explainReachDropLocked names the requirement a reach drop from
// `before` to `after` costs: a creature the before-witness (or the
// before-declaration) had obeying more than the after-state lets it.
//
// Caller must hold g.mu.
func (g *Game) explainReachDropLocked(ap uuid.UUID, beforeAssign, afterAssign map[uuid.UUID]uuid.UUID, before, after attackRequirementReach) *AttackRequirementError {
	planned := func(assign map[uuid.UUID]uuid.UUID, r attackRequirementReach, id uuid.UUID) uuid.UUID {
		if t, ok := assign[id]; ok {
			return t
		}
		return r.witness[id]
	}
	// The requirements as they stood BEFORE: a drop is something that
	// could have been obeyed and no longer can, and a requirement the
	// new declaration brings into being (#5840, its source just staged)
	// was never obeyable before it. Every one that existed before still
	// exists after, since no verb takes an attacker out.
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != ap {
			continue
		}
		reqs := g.attackRequirementsOfLocked(c, beforeAssign)
		if len(reqs) == 0 {
			continue
		}
		could := planned(beforeAssign, before, c.InstanceID)
		now := planned(afterAssign, after, c.InstanceID)
		if g.requirementWeightLocked(reqs, could) > g.requirementWeightLocked(reqs, now) {
			return g.attackRequirementErrorLocked(c.InstanceID, reqs, now, could)
		}
	}
	// The drop is spread across creatures in a way no single one
	// shows (two creatures trading one limit slot); name the first
	// creature the before-plan used.
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if t, ok := before.witness[c.InstanceID]; ok {
			return g.attackRequirementErrorLocked(c.InstanceID, g.withoutObeyedGroupsLocked(ap, g.attackRequirementsOfLocked(c, beforeAssign), beforeAssign), uuid.Nil, t)
		}
	}
	return &AttackRequirementError{}
}

// attackRequirementRefusalLocked is the verb-side check (CR 508.1d):
// nil when staging `decls` on top of the current declaration keeps
// every requirement that could still be obeyed obeyable, and the
// refusal naming one that it makes unobeyable otherwise.
//
// Only judged for the active player's creatures, inside
// declare_attackers, before the declaration's checkpoint. An entry
// naming a creature that is already attacking RE-POINTS it, as the
// verbs do.
//
// Caller must hold g.mu with fresh layers. Reads only.
func (g *Game) attackRequirementRefusalLocked(decls []AttackDeclaration) *AttackRequirementError {
	if len(decls) == 0 || g.attackRequirementsJudgedLocked() {
		return nil
	}
	ap := g.activePlayerIDLocked()
	if g.sharedTeamLocked() {
		// CR 805.10b: each player on the active team answers for their
		// own creatures.
		if c := findBattlefieldCard(g, decls[0].Attacker); c != nil && g.IsActiveTeamPlayerLocked(c.Controller) {
			ap = c.Controller
		}
	}
	if !g.anyAttackRequirementLocked(ap) {
		return nil
	}
	before := g.currentAttackAssignmentLocked()
	after := make(map[uuid.UUID]uuid.UUID, len(before))
	for a, t := range before {
		after[a] = t
	}
	for _, d := range decls {
		after[d.Attacker] = d.Target
	}
	rb := g.attackRequirementReachLocked(ap, before)
	ra := g.attackRequirementReachLocked(ap, after)
	if ra.total() >= rb.total() {
		return nil
	}
	return g.explainReachDropLocked(ap, before, after, rb, ra)
}

// AttackRequirementRefusalForEffect is attackRequirementRefusalLocked
// for the legal-move enumerator: the moves it offers are exactly the
// ones the verbs accept (#544).
//
// Caller must hold g.mu with fresh layers. Reads only.
func (g *Game) AttackRequirementRefusalForEffect(decls []AttackDeclaration) *AttackRequirementError {
	return g.attackRequirementRefusalLocked(decls)
}

// attackRequirementsUnmetLocked is the checkpoint's question: the
// refusal for the active player's declaration as it stands, or nil
// when no free addition would obey another requirement (or the
// declaration has already been judged).
//
// Caller must hold g.mu with fresh layers. Reads only.
func (g *Game) attackRequirementsUnmetLocked() *AttackRequirementError {
	return g.attackRequirementsUnmetForLocked(g.attackDeclaringPlayerLocked())
}

// attackRequirementsUnmetForLocked is attackRequirementsUnmetLocked for
// the player `ap`, whose creatures' requirements it judges.
//
// Caller must hold g.mu with fresh layers. Reads only.
func (g *Game) attackRequirementsUnmetForLocked(ap uuid.UUID) *AttackRequirementError {
	if g.attackRequirementsJudgedLocked() {
		return nil
	}
	if !g.anyAttackRequirementLocked(ap) {
		return nil
	}
	assign := g.currentAttackAssignmentLocked()
	r := g.attackRequirementReachLocked(ap, assign)
	if r.addition == 0 {
		return nil
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		t, ok := r.witness[c.InstanceID]
		if !ok {
			continue
		}
		return g.attackRequirementErrorLocked(c.InstanceID, g.withoutObeyedGroupsLocked(ap, g.attackRequirementsOfLocked(c, assign), assign), uuid.Nil, t)
	}
	return &AttackRequirementError{}
}

// AttackDeclarationOverForEffect reports whether this combat's attack
// declaration is over (CR 508.1, #3621): locked in with no requirement
// left owed, or finished by the active player's pass. The declaration
// verbs refuse with ErrAttackersAlreadyDeclared from then on, so the
// enumerator offers no further attacks — the same function the verb
// reads (#544).
//
// Caller must hold g.mu.
func (g *Game) AttackDeclarationOverForEffect() bool {
	return g.attackDeclarationOverLocked()
}

// attackDeclarationOverLocked is the one test behind the refusal and
// the enumerator's silence: the declaration has passed its checkpoint
// (attacksDeclared) AND announced at least one attacker. The second
// half is deliberate. A pass with NOTHING declared is the active
// player declining to attack, which the step's table of responses can
// still outlive (an instant resolves, priority comes back); closing
// the declaration on it would turn "pass, let a trick resolve, then
// attack" — which this engine has always allowed — into a refusal for
// no rules reason the issues name. combatHadAttackers, not a scan of
// announcedAttacks, because an announced attacker that has since
// died (killed in response to its own trigger) left the declaration
// closed all the same.
//
// Caller must hold g.mu.
func (g *Game) attackDeclarationOverLocked() bool {
	return g.attacksDeclared && g.combatHadAttackers
}

// AttackRequirementsUnmetForEffect is attackRequirementsUnmetLocked
// for the enumerator (which withholds the active player's pass while
// it is non-nil) and the view.
//
// Caller must hold g.mu with fresh layers. Reads only.
func (g *Game) AttackRequirementsUnmetForEffect() *AttackRequirementError {
	return g.attackRequirementsUnmetLocked()
}

// MustAttackForEffect lists the creatures the active player owes an
// attack with right now: while the checkpoint would refuse the pass,
// every eligible, not-yet-attacking creature that could be declared
// at a free target obeying one of its requirements without lowering
// reach. Under Silent Arbiter with two creatures that must attack,
// both are listed until one of them attacks — either is a legal
// answer. Empty whenever the pass would be accepted.
//
// It is the view's `must_attack` stamp and the enumerator's set of
// "required" attack moves, so the two agree by construction.
//
// Caller must hold g.mu with fresh layers. Reads only.
func (g *Game) MustAttackForEffect() map[uuid.UUID][]uuid.UUID {
	if g.attackRequirementsUnmetLocked() == nil {
		// #4973: a declaration that is one creature that can't attack
		// alone owes a companion while a free one could join it
		// (attack_not_alone.go). Any of them answers it.
		return g.attackAloneCompanionsLocked()
	}
	ap := g.attackDeclaringPlayerLocked()
	before := g.currentAttackAssignmentLocked()
	base := g.attackRequirementReachLocked(ap, before)
	out := map[uuid.UUID][]uuid.UUID{}
	for _, c := range base.cands {
		for _, p := range c.pairs {
			after := make(map[uuid.UUID]uuid.UUID, len(before))
			for a, t := range before {
				after[a] = t
			}
			after[c.id] = p.target
			if g.attackLimitRefusalLocked([]AttackDeclaration{{Attacker: c.id, Target: p.target}}) != nil {
				continue
			}
			if g.attackRequirementReachLocked(ap, after).total() < base.total() {
				continue
			}
			out[c.id] = append(out[c.id], p.target)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// markAttackDeclarationJudgedLocked records that this combat's attack
// declaration has passed its checkpoint. Cleared with the rest of
// combat (clearAttackAnnouncementsLocked).
//
// Caller must hold g.mu in write mode.
func (g *Game) markAttackDeclarationJudgedLocked() {
	if g.Turn.Step == StepDeclareAttackers {
		if !g.attacksDeclared {
			g.recordHadToAttackLocked()
			g.recordCouldAttackLocked()
		}
		g.attacksDeclared = true
	}
}

// attackCheckpointLocked is the checkpoint itself, run where the
// active player says the declaration is done — their pass in the
// step, and AdvanceStep leaving it. Refuses with the unmet
// requirement; otherwise records the declaration as judged.
//
// Caller must hold g.mu in write mode, with the cursor in
// declare_attackers.
func (g *Game) attackCheckpointLocked() error {
	if g.attackRequirementsJudgedLocked() {
		return nil
	}
	g.RecomputeLayersIfStaleLocked()
	players := g.attackCheckpointPlayersLocked()
	for _, p := range players {
		if e := g.attackRequirementsUnmetForLocked(p); e != nil {
			return e
		}
	}
	// #4973, CR 506.5 / 508.1c: a declaration that is one creature that
	// can't attack alone is refused while a free companion could join
	// it; when none can, that creature is taken out of it.
	if err := g.attackAloneCheckpointLocked(); err != nil {
		return err
	}
	// S11-07, CR 508.1c: a declaration of an odd number of creatures under
	// Rule with an Even Hand is refused; the player adds a creature or
	// takes one back (UndeclareAttacker).
	for _, p := range players {
		if err := g.attackParityCheckpointLocked(p); err != nil {
			return err
		}
	}
	g.markAttackDeclarationJudgedLocked()
	return nil
}

// attackCheckpointRefusalLocked is what attackCheckpointLocked would
// refuse the declaration with, or nil. It takes nothing out.
//
// Caller must hold g.mu with fresh layers. Reads only.
func (g *Game) attackCheckpointRefusalLocked() error {
	if e, _ := g.attackAloneUnmetLocked(); e != nil {
		return e
	}
	for _, p := range g.attackCheckpointPlayersLocked() {
		if e := g.attackRequirementsUnmetForLocked(p); e != nil {
			return e
		}
		if e, _ := g.attackParityUnmetLocked(p); e != nil {
			return e
		}
	}
	return nil
}

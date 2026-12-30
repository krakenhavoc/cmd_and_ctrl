// Package legal enumerates the moves a seat may make right now.
//
// It is the keystone of the S31 bot work (ADR 0033 §1): a policy —
// heuristic or model-backed — never invents an action, it picks an
// index into the closed list this package produces. The same list is
// what the client will consume so its timing predicates stop
// re-deriving the rules in TypeScript.
//
// Contract. Every Move returned by EnumerateFor would be ACCEPTED by
// actions.Dispatch if sent as-is by that seat right now — that is the
// soundness guarantee a bot depends on, and the tests hold it by
// dispatching every enumerated move against a cloned game. The
// converse is deliberately NOT promised: the engine is a sandbox and
// accepts plenty (a fifth land, a tapped attacker, a sacrifice for no
// reason) that is not a legal move in Magic. Where the engine is lax,
// this package is strict; where a verb is a sandbox affordance rather
// than a game action (move_card, change_life, advance_step, loyalty
// deltas), it is not enumerated at all.
//
// Locking. EnumerateFor takes the game's read lock through
// ReadSnapshot (which also refreshes the layer engine) and uses only
// the *ForEffect / *Locked read surfaces inside it, exactly as the
// protocol projection does. Callers must not hold g.mu.
package legal

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Kind groups moves so a policy can reason about them coarsely
// ("is there anything but pass?") before looking at labels.
type Kind string

const (
	KindPass     Kind = "pass"
	KindLand     Kind = "land"
	KindCast     Kind = "cast"
	KindActivate Kind = "activate"
	KindMana     Kind = "mana"
	KindAttack   Kind = "attack"
	KindBlock    Kind = "block"
	KindChoice   Kind = "choice"
	KindMulligan Kind = "mulligan"
	// KindSpecialAction is a CR 116.2 special action — foretell,
	// suspend. Its own kind rather than an activation, because a
	// special action uses no stack and is not an ability, and a
	// policy that prices "what does this put on the stack" must be
	// able to tell them apart. ADR 0062 Decision 4.
	KindSpecialAction Kind = "special_action"
	// KindFinishBlocks is a defending player's "done declaring
	// blockers" (finish_blocks, CR 509.1). Its own kind rather than a
	// pass, because it is not one: since #1501 nobody holds priority
	// while a defender is declaring, so this is how a defender — a bot
	// included — finishes, and a client must not read it as "the
	// viewer may pass priority". Offered only while the seat's
	// declaration is pending, and marked AlwaysLegal: it is the
	// declaration's unconditional answer, so a seat whose policy
	// declines every block still has a move that ends the declaration.
	KindFinishBlocks Kind = "finish_blocks"
	// KindOpeningRoll is a move of the opening roll (ADR 0121 §4): a
	// seat's own d20 (roll_opening) and the winner's choice of who
	// takes the first turn (choose_starting_player). While the roll is
	// open these are the only moves anyone is offered, and no hand
	// exists yet. Its own kind so a policy can recognise the window
	// without parsing labels, and so nothing that prices game moves
	// ever prices one.
	KindOpeningRoll Kind = "opening_roll"
	// KindUndeclareAttack takes one staged attacker back out of the
	// declaration in progress (undeclare_attacker, S82 S11-07). Its own
	// kind rather than an attack, because it declares nothing: a client
	// must not read it as "this creature may attack". Offered only while
	// an odd declaration under "You can't attack with an odd number of
	// creatures" withholds the pass, and marked AlwaysLegal.
	KindUndeclareAttack Kind = "undeclare_attack"
)

// Wire action types this package emits. Kept as strings rather than
// actions.Type so protocol may one day import legal without a cycle
// (actions imports protocol). legal_test asserts each equals the
// actions constant it mirrors.
const (
	TypePassPriority        = "pass_priority"
	TypeCastSpell           = "cast_spell"
	TypeActivateAbility     = "activate_ability"
	TypeActivateManaAbility = "activate_mana_ability"
	TypeDeclareAttacker     = "declare_attacker"
	// TypeUndeclareAttacker takes one staged attacker back (S82 S11-07),
	// offered only while an odd declaration under "You can't attack with
	// an odd number of creatures" withholds the pass.
	TypeUndeclareAttacker = "undeclare_attacker"
	// TypeDeclareAttackers is the set-shaped attack declaration, offered
	// only as the confirmation of a declaration another player chose
	// (#4154): the chosen attackers at their targets, the costs paid.
	TypeDeclareAttackers = "declare_attackers"
	TypeDeclareBlocker   = "declare_blocker"
	// TypeDeclareBlockers is the set-shaped block declaration (#750).
	// Emitted for a block that is legal only as a GROUP — the two
	// creatures a menace attacker takes — which cannot be sent as
	// two TypeDeclareBlocker moves because the first would be
	// refused for too_few_blockers.
	TypeDeclareBlockers  = "declare_blockers"
	TypeFinishBlocks     = "finish_blocks"
	TypeResolveChoice    = "resolve_choice"
	TypeKeepHand         = "keep_hand"
	TypeMulligan         = "mulligan"
	TypeDiscardSelection = "discard_selection"
	TypeSpecialAction    = "special_action"
	// TypeOutsidePlay is #3955's Wish right: name a card to play.
	TypeOutsidePlay = "outside_play"
	// ADR 0121 §4: the opening roll's two seat-scoped verbs. Never
	// host_roll_remaining (a bot is never the host) and never a table
	// roll (it changes nothing in the game).
	TypeRollOpening          = "roll_opening"
	TypeChooseStartingPlayer = "choose_starting_player"

	// TypeMulliganExileHand is Serum Powder's third answer in the
	// mulligan window (#6126): exile the hand, draw that many cards.
	TypeMulliganExileHand = "mulligan_exile_hand"
	// TypeMulliganRevealLook is No-Regrets Egret's answer in the
	// mulligan window (S9-13): reveal it, look at the top of the library.
	TypeMulliganRevealLook = "mulligan_reveal_look"
)

// Move is one fully-specified thing a seat may do right now. Type
// and Params are exactly the wire ActionPayload fields that perform
// it; Player is the seat (the wire Player field for player-scoped
// actions). Label is human-readable and stable enough to show in a
// menu or feed to a model. Source is the instance ID of the card the
// move is about, when there is one.
type Move struct {
	Type   string          `json:"type"`
	Player uuid.UUID       `json:"player"`
	Params json.RawMessage `json:"params,omitempty"`
	Kind   Kind            `json:"kind"`
	Label  string          `json:"label"`
	Source uuid.UUID       `json:"source,omitempty"`

	// AlwaysLegal marks a move the engine cannot refuse whatever
	// else happens between enumeration and dispatch: passing
	// priority, and a choice kind's one unconditional answer (a
	// search's "fail to find", CR 701.23b).
	//
	// Every enumerated move is legal when it is enumerated — that is
	// this package's contract. AlwaysLegal is the stronger claim
	// that it is STILL legal after the board has moved or after some
	// other answer to the same prompt was rejected, and it exists so
	// an automated seat has somewhere to go when its preferred move
	// keeps bouncing. A seat owing a choice is offered nothing but
	// that choice's answers, so without it a bot whose every
	// considered answer is rejected has no pass to fall back on and
	// stops playing, holding the table (#544, #499).
	//
	// Only mark an answer whose acceptance depends on nothing. When
	// in doubt leave a kind unmarked: the cost is a bot that sleeps,
	// which is what it did before.
	AlwaysLegal bool `json:"always_legal,omitempty"`
	// ControlledPlay is the controlled_play prompt this move answers
	// (ADR 0166 §4): one of the ways to make Word of Command's forced
	// play, or "it can't be played". The client lists exactly these
	// moves in that prompt, and the wire cap never folds them away.
	ControlledPlay string `json:"controlled_play,omitempty"`
	// ResolutionCast is the resolution_cast prompt this move answers
	// (#2947, CR 608.2g): one way of casting a copy during the
	// resolution that made it, or "don't cast". The client lists exactly
	// these moves in that prompt, and the wire cap never folds them.
	ResolutionCast string `json:"resolution_cast,omitempty"`
	// Cost is what the move charges its own controller beyond the
	// mana, in the components Params cannot name. Nil — most moves
	// that are not casts — means "nothing but mana and the choices
	// Params already lists". A cast always carries one, because it
	// states the cast's total mana (MoveCost.Mana, ADR 0136 §2).
	Cost *MoveCost `json:"cost,omitempty"`

	// TargetsStack is true when at least one of this move's chosen
	// targets is an object ON THE STACK — a spell, or an activated or
	// triggered ability (CR 115.4). It is what lets the client's smart
	// autopass tell a counterspell-shaped response (Counterspell,
	// Stifle) apart from any other instant or activated ability: the
	// former answers something the table is already looking at, the
	// latter is offense that happens to be available right now. See
	// targetsStackObject.
	TargetsStack bool `json:"targets_stack,omitempty"`

	// HasTargets is true when this move chooses at least one target, on
	// the stack or anywhere else. It is what lets the
	// client's smart autopass tell an activated ability that answers
	// something (Prodigal Sorcerer, an outlet that exiles a target) from
	// an untargeted value ability (Mind Stone, a fetch land, a Clue,
	// cycling), which is no reason to stop on an opponent's spell
	// (#2853). Like TargetsStack it is per ANNOUNCEMENT, so a modal move
	// with a targeted and an untargeted mode ships both, correctly split.
	HasTargets bool `json:"has_targets,omitempty"`

	// Interacts is true on an activation (or a mana ability) with no
	// target that can still answer something on the stack: a sacrifice
	// outlet, regeneration, protection or indestructible, phasing, a
	// blink, damage prevention, a pump or counters (#2853, owner answer
	// 2). Smart autopass stops for it as it does for a targeted ability.
	// Pure value (draw, mana, a fetch, tokens, scry) never sets it. See
	// untargetedFlags (ADR 0142: the row's declared Purpose.Answers; an
	// undeclared row sets it). Owner answer 4: a "Sacrifice this creature"
	// move also sets it while an opponent's stack item targets the
	// creature. #3555: protect, survive, pump, prevent and sac_outlet set it only
	// while an opponent's stack item threatens the seat (stackThreatens),
	// and otherwise set CombatInteracts.
	Interacts bool `json:"interacts,omitempty"`

	// CombatInteracts is true on an activation with no target that
	// changes attacks or blocks without answering a spell: crew, a
	// manland or an animated artifact, a granted evasion or combat
	// keyword, "can block an additional creature", a creature token
	// (#2871). Smart autopass counts it only in a combat window, so it
	// is a bit of its own rather than part of Interacts. Never set
	// alongside Interacts. Read from the row's combat-tier answers
	// (untargetedFlags, ADR 0142), and set while a "Sacrifice this creature"
	// move's creature attacks or blocks (owner answer 4).
	CombatInteracts bool `json:"combat_interacts,omitempty"`

	// CombatDefenderOnly narrows CombatInteracts: the ability makes a
	// creature token (or populates, or amasses), which matters only as
	// a blocker, so smart autopass counts it only while the viewer is
	// a defending player in this combat (owner answer, #2871): its only
	// combat answer is makes_blocker (ADR 0142). Only ever set alongside
	// CombatInteracts.
	CombatDefenderOnly bool `json:"combat_defender_only,omitempty"`

	// ValueOnly is true on a cast whose announcement is declared to
	// answer nothing (#2877, ADR 0142's amendment of 2026-10-30): the
	// card, the chosen modes or the alternative cost declare exactly
	// game.AnswerValue (Opt, Brainstorm, Fact or Fiction), it targets
	// nothing on the stack, and its costs give up no creature
	// (castValueOnly). Smart autopass does not count it as a response to
	// an opponent's stack item unless the player asks it to; in an
	// opponent's combat and end step it is an instant like any other. A
	// cast that declares nothing never sets it. Never set on an
	// activation, whose answers are Interacts and CombatInteracts.
	ValueOnly bool `json:"value_only,omitempty"`

	// AnswersNow is whether this cast, activation or mana move can answer
	// what is happening now (ADR 0009's amendment of 2026-10-30, #4734):
	// true when one of its declared answers (ADR 0142) matches the window
	// the seat holds priority in, false when none does. Nil, and absent
	// on the wire, on a move that keeps today's class: one that declares
	// nothing, exactly `value`, or `remove`. A ValueOnly cast is false in
	// the seat's own combat with an empty stack, where its postcombat main
	// phase is still to come (#7816). An untargeted {T} activation
	// is true at the end step just before the seat's turn, where it would
	// be lost, even when it declares only `value` (#7542). A special action
	// carries it only as true, on a foretell or suspend from a hand over
	// its maximum size at the seat's own empty end step (#7547). Computed
	// for the seat being enumerated (answer_window.go), so smart autopass
	// in the browser and in the MCP seat read one answer. A reader that
	// knows it reads it first and ignores Interacts, CombatInteracts and
	// CombatDefenderOnly on that move; those keep their meaning for every
	// other reader.
	AnswersNow *bool `json:"answers_now,omitempty"`

	// IdleHint is set on a LEGAL cast that would do nothing if it
	// resolved on the board as it stands, and says why, for the player:
	// "Overloaded, this does nothing right now: there's no spell you
	// don't control." (#1918). Advice, like Cost: the move is still
	// offered and still accepted, because CR 601.2c only asks a spell
	// for legal targets and an overloaded spell has none (CR 702.96a).
	//
	// Deliberately narrow. Only an alternative cost that turns
	// "target" into "each" sets it (overload, game.AlternativeCost
	// ClearsTargets), and only when the clause it replaced matches
	// nothing — read WITHOUT the targeting gate, because "each" is not
	// targeting (CR 702.96b) and a hexproof creature is still swept.
	// It is not a general "this move does nothing" detector. See
	// idleCastHint.
	IdleHint string `json:"idle_hint,omitempty"`

	// Value marks a move whose answer is an open set the rules state,
	// rather than one point of it (ADR 0122 §6.2). Nil — almost every
	// move — means Params is the whole answer. See MoveValue.
	Value *MoveValue `json:"value,omitempty"`
}

// Value kinds. Wire tokens, stable once shipped.
const (
	// ValueCardName: the move's params.card_name may be any card name
	// (CR 201.2). The enumerator's names are suggestions; the server
	// validates a free one as it does a person's — trimmed, non-empty,
	// at most 200 characters.
	ValueCardName = "card_name"
	// ValueCreatureCardName: the move's params.card_name may be the name
	// of any creature card (#6097, CR 201.4b-d). The server checks a free
	// one against the card database and refuses any other name.
	ValueCreatureCardName = "creature_card_name"
	// ValueWord: the move's params.word may be any answer the choose_word
	// prompt takes (S82 seam S8-35): an artist the card database credits,
	// or a letters-only word of the prompt's length.
	ValueWord = "word"
	// ValueX: the move's params.x_value may be any whole number from
	// Min to Max. Every value in the range is payable with the move's
	// other params unchanged; the enumerator offers Max.
	ValueX = "x"
)

// MoveValue is the open set a move's answer may come from. Only two
// answers are open sets by the rules and too wide to list point by
// point: a card name (any, or a creature card's), and X. A move carries one only when every value
// in the set is an answer the server accepts with the rest of the
// move's params as they are, so a client that substitutes a value
// sends a move this package stands behind.
//
// Advice about the move, like Cost and IdleHint: never part of the
// action payload.
type MoveValue struct {
	Kind string `json:"kind"`
	// Min and Max bound an X (ValueX). Absent for a card name.
	Min *int `json:"min,omitempty"`
	Max *int `json:"max,omitempty"`
}

// MaxAnnouncedX is the largest X the engine accepts at any
// announcement (game.MaxAnnouncedX, #3895), for a client of this
// package that may not import internal/game.
const MaxAnnouncedX = game.MaxAnnouncedX

// openX is the MoveValue for an X announced anywhere from lo to hi.
// hi stops at MaxAnnouncedX, so the range never offers an X the
// engine refuses.
func openX(lo, hi int) *MoveValue {
	if lo < 0 {
		lo = 0
	}
	hi = min(hi, MaxAnnouncedX)
	if hi < lo {
		return nil
	}
	return &MoveValue{Kind: ValueX, Min: &lo, Max: &hi}
}

// MoveCost is the half of a move's price that Params does not carry.
//
// Params names every cost component the ACTOR chooses — which
// permanent is sacrificed, which cards are discarded — because the
// engine needs those choices to perform the move at all. It says
// nothing about the components the card simply CHARGES: Necropotence's
// 1 life, Griselbrand's 7, a planeswalker's −3. Those live on the
// ability shape in internal/game, which a policy may not import
// (ADR 0033 §3), so a policy holding only the wire payload prices
// "Pay 7 life: Draw seven cards" exactly like "{T}: Add {G}" — and a
// bot handed Griselbrand activates itself to 0 (#74).
//
// It rides beside Params rather than inside it on purpose. The Move
// doc promises Params is EXACTLY the ActionPayload that performs the
// move, so that {type, player, params} can be sent back unaltered;
// a field the dispatcher never reads has no business in there. This
// one is advice about the move, not part of it.
//
// A POINTER so that the frame budget is untouched by moves that cost
// nothing: no `cost` key is serialised for them at all.
type MoveCost struct {
	// Life is what the controller pays at announce (CR
	// 119.4). Always positive — the enumerator has already checked
	// the seat can pay it, and a seat that can pay exactly its whole
	// life total legally may, which is the trap.
	Life int `json:"life,omitempty"`

	// PhyrexianLife is the part of Life that pays Phyrexian symbols
	// instead of mana (CR 107.4f, #1677) — 2 per symbol the move's
	// `phyrexian_life` names. It is already INCLUDED in Life; it is
	// broken out because it buys nothing. A printed life cost is the
	// only evidence of how much an ability does, so a policy may read
	// it as a payoff proxy (heuristic Config.LifePayoff); life spent
	// on a Phyrexian symbol is the same spell at a different price,
	// and a policy that proxied it would prefer paying life to paying
	// mana it has.
	PhyrexianLife int `json:"phyrexian_life,omitempty"`

	// TargetTaxLife is the part of Life that a permanent charges for what
	// the spell TARGETS (CR 601.2f, #3860): Terror of the Peaks' "spells
	// your opponents cast that target this creature cost an additional 3
	// life". Already INCLUDED in Life, and broken out for
	// PhyrexianLife's reason: it buys nothing. A printed life cost is the
	// only evidence of how much an ability does, so a policy may read it
	// as a payoff proxy; life spent because the spell names a taxed
	// permanent is the same spell at a worse price, and a policy that
	// proxied it would prefer the taxed target.
	TargetTaxLife int `json:"target_tax_life,omitempty"`

	// Loyalty is a loyalty ability's counter delta (CR 606.4),
	// SIGNED as printed: +1 adds a counter, −3 removes three. Zero
	// covers both "[0]" and "not a loyalty ability"; the two are the
	// same price even though they are not the same thing, and a
	// policy that needs to tell them apart has the label.
	Loyalty int `json:"loyalty,omitempty"`

	// Counters are the counters a "remove N counters" cost takes, and
	// from which permanent (#625). Params names the permanent the
	// actor chose (counter_source_ids) but not the kind or number the
	// CARD charges, and the self form names nothing at all — so a
	// policy reading only Params would price Heart of Kiran's
	// alternative crew as free and happily crew it by killing a
	// 1-loyalty planeswalker. Loyalty above is priced against the
	// move's source; this is priced against CardID, which is usually a
	// different permanent.
	Counters []CounterPrice `json:"counters,omitempty"`

	// Mana is a mana cost string the move charges that `params`
	// cannot name. Three kinds of move carry it:
	//
	//   - An attack: the CR 508.1h attack tax (ADR 0080, #1063), "{2}"
	//     for an attack into Propaganda. An attack has no printed cost,
	//     so the tax is nowhere else on the wire, and a policy that may
	//     not import internal/game (ADR 0033 §3) would price an attack
	//     under Ghostly Prison exactly like a free one.
	//   - A cast, always (ADR 0136 §2, owner answer 1): the TOTAL mana
	//     the cast charges (CR 601.2f), which the printed cost on the
	//     CardView is not. It is the cost the enumerator's payment
	//     check paid: the printed cost or the claimed alternative cost
	//     (CR 118.9), the commander tax (CR 903.8), the mana of the
	//     announced additional costs, every increase and reduction on
	//     the board, and less what the move's delve payment exiles,
	//     with X settled at the move's X — "{5}{G}{U}" for Tatyova
	//     with {2} of tax. Phyrexian symbols the move pays with life
	//     are struck (they are on Life); the rest render as their
	//     coloured half, because the move pays them with mana. "{0}"
	//     for a cast that charges no mana. See castManaCost.
	//   - An option_pick answer whose option costs mana (#2854):
	//     Winter's Chill's "pay {2}" carries "{2}". `params` names only
	//     the option's index; the engine pays the cost when it is
	//     chosen.
	//
	// A cost STRING rather than a number because that is what the
	// engine charges and concatenates ("{2}{2}" for two taxes), and a
	// policy that only wants the size reads its generic total.
	Mana string `json:"mana,omitempty"`

	// Hand is how many cards a "Discard your hand" cost (#1600) throws
	// away if the move is made now — Lion's Eye Diamond, Null Brooch,
	// Slate of Ancestry. Every other discard names its cards in
	// `params.discard_ids`; this one names none (the engine refuses
	// ids for it), so without this field a policy would read the
	// whole hand as free. Zero for an empty hand, which pays the cost.
	Hand int `json:"hand,omitempty"`

	// Energy is the energy counters the move removes from the seat
	// (CR 107.14, ADR 0129 §7): a "Pay N {E}" activation's N, or N + X
	// for "Pay X {E}" at the move's X. The params name no amount, so
	// without it a policy would read Aethertorch Renegade's "Pay eight
	// {E}" as free. Always positive when present: the enumerator has
	// already checked the seat has the energy.
	Energy int `json:"energy,omitempty"`

	// Exert is true when the move exerts its own source as part of the
	// cost (ADR 0130 §4, CR 701.43a): Steward of Solidarity's "{T},
	// Exert this creature:", Arena of Glory's "Exert this land". The
	// source won't untap during the seat's next untap step. The params
	// name nothing for it, so without this a policy would price the
	// activation as a plain {T}. An exert cost is always payable, so the
	// enumerator gates nothing on it.
	Exert bool `json:"exert,omitempty"`

	// RevealHand is true when the move reveals the seat's whole hand to
	// the table as its cost (#3250, CR 602.2b) — Sasaya, Orochi
	// Ascendant. The params name no card, so without it a policy would
	// read the activation as free and could repeat it every priority.
	// A reveal is always payable (an empty hand pays it).
	RevealHand bool `json:"reveal_hand,omitempty"`

	// Mill is how many cards the move mills off the seat's own library
	// as its cost (#3870; the component is #3845's "Mill N cards",
	// CR 701.17a) — Sinister Concoction's "Mill a card", Rot Farm
	// Skeleton's "Mill four cards", Millikin's mana row. The params name
	// no card, so without it a policy would read the library it pays as
	// free. Always positive when present: the enumerator has already
	// checked the library holds that many (CR 701.17b, CR 118.3).
	Mill int `json:"mill,omitempty"`

	// LibraryExile is how many cards the move exiles off the top of the
	// seat's own library as its cost (#3966; the component is ADR 0109
	// §7's "Exile the top N cards of your library", AbilityCost.
	// ExileFromLibraryTop) — Seasoned Tactician's four, Arc-Slogger's
	// ten, Phyrexian Devourer's one. Mill's sibling: the params name no
	// card, so without it a policy would read the library it pays as
	// free. Always positive when present: the enumerator has already
	// checked the library holds that many (CR 118.3).
	LibraryExile int `json:"library_exile,omitempty"`

	// Poison is the poison counters the move gives the seat (#4613,
	// CR 122.1f): a ward payment, "Ward—Get five poison counters". The
	// params name no amount, so without it a policy would read the accept
	// branch as free and pay it at nine poison. Always positive when
	// present. Always payable: the enumerator gates nothing on it, and a
	// payment that would reach ten loses the game (CR 704.5c), which a
	// policy prices as such.
	Poison int `json:"poison,omitempty"`

	// Blight is the -1/-1 counters a "Blight N" cost PUTS on a creature
	// the seat controls (#4684, CR 701.68a) — Gristle Glutton's "{T},
	// Blight 1:". The params name the creature (`blight_ids`) but not N,
	// so without it a policy would read the blight as free. Counter is
	// always "-1/-1" and N always positive. A creature the counters kill
	// is a legal payment (CR 701.68b asks only that they can be put), so
	// the price may be the whole creature.
	Blight *CounterPrice `json:"blight,omitempty"`
}

// withBlight adds a "Blight N" payment on `creature` to a (possibly nil)
// MoveCost (#4684). Nil stays nil when nothing is blighted.
func withBlight(c *MoveCost, creature []uuid.UUID, n int) *MoveCost {
	if n <= 0 || len(creature) != 1 {
		return c
	}
	out := MoveCost{}
	if c != nil {
		out = *c
	}
	out.Blight = &CounterPrice{CardID: creature[0], Counter: game.CounterMinusOne, N: n}
	return &out
}

// withLibraryExile adds an "Exile the top N cards of your library"
// payment to a (possibly nil) MoveCost (#3966). Nil stays nil for zero
// cards.
func withLibraryExile(c *MoveCost, n int) *MoveCost {
	if n <= 0 {
		return c
	}
	out := MoveCost{}
	if c != nil {
		out = *c
	}
	out.LibraryExile = n
	return &out
}

// withMill adds a "Mill N cards" payment to a (possibly nil) MoveCost
// (#3870). Nil stays nil for zero cards.
func withMill(c *MoveCost, n int) *MoveCost {
	if n <= 0 {
		return c
	}
	out := MoveCost{}
	if c != nil {
		out = *c
	}
	out.Mill = n
	return &out
}

// withRevealHand marks a (possibly nil) MoveCost as revealing the
// seat's hand (#3250). Nil stays nil when the cost does not.
func withRevealHand(c *MoveCost, reveal bool) *MoveCost {
	if !reveal {
		return c
	}
	out := MoveCost{}
	if c != nil {
		out = *c
	}
	out.RevealHand = true
	return &out
}

// withExert marks a (possibly nil) MoveCost as exerting the move's
// source (ADR 0130 §4). Nil stays nil when the cost does not exert.
func withExert(c *MoveCost, exert bool) *MoveCost {
	if !exert {
		return c
	}
	out := MoveCost{}
	if c != nil {
		out = *c
	}
	out.Exert = true
	return &out
}

// withHandDiscard adds a "Discard your hand" count to a (possibly nil)
// MoveCost. Nil stays nil for zero cards.
func withHandDiscard(c *MoveCost, n int) *MoveCost {
	if n <= 0 {
		return c
	}
	out := MoveCost{}
	if c != nil {
		out = *c
	}
	out.Hand = n
	return &out
}

// withEnergy adds an energy payment to a (possibly nil) MoveCost (ADR
// 0129 §7). Nil stays nil for zero energy.
func withEnergy(c *MoveCost, n int) *MoveCost {
	if n <= 0 {
		return c
	}
	out := MoveCost{}
	if c != nil {
		out = *c
	}
	out.Energy = n
	return &out
}

// CounterPrice is one counter-removal component of a move's cost.
type CounterPrice struct {
	// CardID is the permanent the counters come off. The move's own
	// source for a "from this" cost.
	CardID uuid.UUID `json:"card_id"`
	// Counter is the kind removed: "loyalty", "+1/+1", "gold".
	Counter string `json:"counter"`
	// N is how many, always positive.
	N int `json:"n"`
}

// confirmAcceptCost is what a confirm's accept branch charges: the life it
// declares (#547) and the poison counters it gives (#4613). Nil when it
// charges neither.
func confirmAcceptCost(c *game.PendingChoice) *MoveCost {
	cost := moveCost(c.LifeCost, 0)
	if c.PoisonCost <= 0 {
		return cost
	}
	if cost == nil {
		cost = &MoveCost{}
	}
	cost.Poison = c.PoisonCost
	return cost
}

// moveCost returns the MoveCost for a set of components, or nil when
// they are all free. Nil rather than a zero struct so the pointer's
// omitempty does the work and a cost-free move stays byte-identical
// on the wire to what it was before MoveCost existed.
func moveCost(life, loyalty int) *MoveCost {
	if life == 0 && loyalty == 0 {
		return nil
	}
	return &MoveCost{Life: life, Loyalty: loyalty}

}

// phyrexianLifeLabel is the label suffix of a payment that spends life
// on `symbols` symbols of a mana cost. It says "instead of mana" and not
// "for Phyrexian mana": the life may buy a printed {B/P} or a {B} a
// life-for-mana grant (K'rrik, ADR 0131) lets its controller pay for, and
// the move does not say which.
func phyrexianLifeLabel(symbols int) string {
	return fmt.Sprintf(" paying %d life instead of mana", symbols*game.PhyrexianLifePerSymbol)
}

// withTargetTax adds the life a cast's targets charge (CR 601.2f,
// #3860) to a (possibly nil) MoveCost, counted in Life and broken out in
// TargetTaxLife. The same shape as withPhyrexianLife.
func withTargetTax(c *MoveCost, life int) *MoveCost {
	if life <= 0 {
		return c
	}
	out := MoveCost{}
	if c != nil {
		out = *c
	}
	out.Life += life
	out.TargetTaxLife += life
	return &out
}

// withPhyrexianLife adds `symbols` Phyrexian symbols paid with life
// to a (possibly nil) MoveCost — to Life, because that is what the
// controller pays at announce, and to PhyrexianLife, because that
// part of it buys nothing (#1677). Returns a fresh value; nil stays
// nil for zero symbols.
func withPhyrexianLife(c *MoveCost, symbols int) *MoveCost {
	if symbols <= 0 {
		return c
	}
	out := MoveCost{}
	if c != nil {
		out = *c
	}
	points := symbols * game.PhyrexianLifePerSymbol
	out.Life += points
	out.PhyrexianLife += points
	return &out
}

// withCounterPrice adds a counter-removal component to a (possibly
// nil) MoveCost, returning a fresh value so no two moves share one.
func withCounterPrice(c *MoveCost, p CounterPrice) *MoveCost {
	out := MoveCost{}
	if c != nil {
		out = *c
		out.Counters = append([]CounterPrice(nil), c.Counters...)
	}
	out.Counters = append(out.Counters, p)
	return &out
}

// Options tunes the expansion caps. The zero value is usable.
type Options struct {
	// MaxExpansionPerSource caps how many concrete moves one source
	// card may expand into across its targets, modes and cost
	// choices. Combat and choices are capped separately by their own
	// structure. Default 12.
	MaxExpansionPerSource int

	// MaxX caps the X the enumerator will try for an {X} spell when
	// searching for the largest affordable value. Default 20. A search
	// bound on the bot, not a rule; a larger value is read as
	// MaxAnnouncedX, the most the engine accepts.
	MaxX int

	// OrderTargets ranks a clause's candidate targets before
	// MaxExpansionPerSource is applied, so that what survives the cap
	// is the part of the board that matters (#687, ADR 0033 §1).
	//
	// Nil — the default, and what every non-bot caller passes — keeps
	// the candidates in LegalTargetsForEffect order, which is what
	// the enumerator did before this field existed.
	//
	// A HOOK rather than a scorer in this package, and that is the
	// layering decision ADR 0033 §1's amendment records. Ranking a
	// board is a POLICY question; `legal` states the rules and must
	// not import `aiseat` (which imports it). So the enumerator asks
	// for an order and the seat that wants one supplies it —
	// aiseat.TargetOrderer, implemented by the heuristic with the
	// same Weights it scores every other decision with, rather than a
	// second scorer that could disagree with the first.
	OrderTargets TargetOrder

	// FullestTargetSets, with OrderTargets, also offers a multi-target
	// clause's fullest set on each side of the table ahead of the
	// per-source cap (#6716, fullestSets in cast.go): Lord Windgrace's
	// "up to six target nonland permanents" is offered six opposing
	// permanents, not only single picks. False, the default and what
	// every non-bot caller passes, enumerates as before.
	FullestTargetSets bool

	// SmallestSetPerCard, with OrderTargets, also offers an optional
	// choose_cards prompt with a set rule, inside the per-source cap, the
	// smallest set the rule accepts that holds each of its best-ranked
	// candidates (#8408, smallestSetsPerCard in choices.go). Winter,
	// Cynical Opportunist's "exile any number of cards with four or more
	// card types among them" was offered one prefix of the graveyard per
	// size, so a permanent deep in it came only with ten cards it need not
	// exile. False, the default and what every non-bot caller passes,
	// enumerates as before.
	SmallestSetPerCard bool

	// EveryOpeningBottom, with OrderTargets, offers every answer to the
	// London mulligan's bottom pick (CR 103.5), past the per-source cap
	// (#8590, openingBottomLimit in opening_bottom.go). The walk spent
	// its 12 moves in hand order, so a pick of 2 of 7 was offered only
	// pairs holding the hand's first or second card, and a pick of 3 of
	// 7 offered 12 of 35. False, the default and what every non-bot
	// caller passes, enumerates as before.
	EveryOpeningBottom bool

	// OrderCostFuel prices the cards a CARD-SHAPED COST would eat —
	// the blue card Force of Will pitches, the five cards an Uro
	// escapes with — so the payment the enumerator offers first is the
	// one the seat would miss least (#1013, ADR 0033 §1's amendment).
	//
	// Nil — the default, and what every non-bot caller passes — leaves
	// the candidates in AltCostCandidatesLocked's ZONE order, which is
	// what the enumerator did before this field existed.
	//
	// A HOOK for exactly OrderTargets' reason, and it is a second field
	// rather than a second meaning for that one because the two ask
	// OPPOSITE questions about different objects. OrderTargets ranks
	// the board by importance and the enumerator keeps the top of it;
	// this ranks a seat's own cards by what it would lose, and the
	// enumerator spends the BOTTOM of it. A policy that answered one
	// with the other would pitch its best card every time.
	OrderCostFuel CostFuelOrder

	// OrderRingBearer ranks the candidates of a ring_bearer prompt
	// (ADR 0114 §4, §7) — "choose your Ring-bearer" — so the creature
	// the seat most wants to be legendary and evasive reaches
	// MaxExpansionPerSource first.
	//
	// Nil — the default, and what every non-bot caller passes — keeps
	// the candidates in battlefield order.
	//
	// A third hook rather than OrderTargets or OrderCostFuel because
	// it asks a third question: not "what matters on somebody else's
	// board" and not "what would I miss least", but "which of MY
	// creatures do I most want carrying the Ring". Higher sorts
	// earlier, like OrderTargets.
	OrderRingBearer RingBearerOrder

	// OrderDiscard prices the cards in the seat's hand for the
	// cleanup-step discard to hand size (CR 514.1), so the enumerator
	// offers the subset made of the cards the seat would miss least
	// first (#6592). Without it a discard of three from ten offered
	// only subsets holding the hand's first two cards: the 12-move cap
	// is spent in hand order, and a bot at ten lands that wanted to
	// pitch three lands was never offered them.
	//
	// Nil — the default, and what every non-bot caller passes — keeps
	// the hand order.
	//
	// A fourth hook rather than OrderCostFuel because a discard is not
	// a cost: the seat that owes it pays nothing for it, and a policy
	// that priced its own cleanup discard as fuel would change every
	// enumeration that already reads OrderCostFuel. Lower sorts
	// earlier, like OrderCostFuel.
	OrderDiscard DiscardOrder

	// OrderUntap ranks the lands of an "untap up to N lands" prompt
	// (UntapOrder, untap_order.go, #7634). Nil, the default, keeps the
	// prompt's own order.
	OrderUntap UntapOrder

	// OrderSearch ranks the candidates of a library search (SearchOrder,
	// search_order.go, #8154), so the cards the seat wants most reach
	// MaxExpansionPerSource first. Nil, the default, keeps the library's
	// order.
	OrderSearch SearchOrder

	// KeepManaSources prices the seat's own untapped mana sources by
	// what leaving each one untapped is worth while a cast is paid
	// (#6677, #6678): a land of the colour a held instant needs, a
	// creature that can block, a land with an ability of its own. A
	// cast's move then names the sources worth keeping in
	// `locked_sources`, the lock-tap list a player sends, most valuable
	// first and each only while the cast stays affordable without it
	// (keepLocks), so the engine's auto-tapper pays from the rest.
	//
	// Nil — the default, and what every non-bot caller passes — locks
	// nothing, and the auto-tapper chooses from every source as before.
	//
	// A fifth hook rather than OrderCostFuel because it asks about mana
	// the seat KEEPS, not a cost it pays: no source it names is spent,
	// and the engine's payment rules are untouched. Only a price above 0
	// asks for a lock; higher is locked first, and sources priced exactly
	// the same are locked together or not at all (a held card's reserve).
	KeepManaSources ManaKeepOrder

	// FloatSpareFor names the card the seat casts next (own-pool,
	// #10161, owner decision of 2026-12-30): every cast move of another
	// card carries it as `float_for`, and the engine's auto-tapper may tap
	// a source that makes more than that cast needs (Sol Ring's second
	// {C}) and leave the spare floating for it. KeepManaSources locks a
	// source whole, so it can't say "tap Sol Ring now and keep half of
	// it"; this can. An order only: the moves offered, and whether each
	// is affordable, are unchanged.
	//
	// uuid.Nil, the default and what every non-bot caller passes, names
	// nothing, and the auto-tapper weighs every held card as before.
	FloatSpareFor uuid.UUID

	// OfferX names more X values to announce for a cast whose X is paid
	// in life and whose mana cost has no {X} (#6711: Toxic Deluge), or
	// paid in mana alone, a kicker's {X} included (#8259: Thieving
	// Skydiver). The enumerator announces the largest X the seat can pay
	// and stops there, so a policy that wants X=5 at 34 life was handed
	// X=33. Each value it returns inside the move's open X range is
	// offered as one more move, the same cast with another x_value and
	// the mana that X charges, out of the budget the target walk left, as
	// the all-life and full delve payments are (#1013).
	//
	// #8753: it is asked the same way about an activation from the hand
	// that discards its own card and has {X} in its mana cost ("Cycling
	// {X}{G}{G}"), with that card's ID (offer_hand_x.go).
	// #8946: and the same for an activation whose X is paid in energy alone
	// (Sphinx of the Revelation's "Pay X {E}: Draw X cards."), asked about
	// the activation's source (activation_x_offer.go).
	//
	// Nil, the default and what every non-bot caller passes, offers the
	// one announcement as before. A sixth hook rather than OrderTargets
	// because it asks for moves the enumerator would not make, not an
	// order among those it would.
	OfferX XOffer

	// Source asks for one card's moves only (ADR 0122 §6.2): every move
	// whose card is this instance, and every block on or by it. Naming
	// a card also lifts every count cap — MaxExpansionPerSource, MaxX
	// and the package's own policy caps — to ExpandCeiling, and stops
	// the list at ExpandCeiling moves. What is still cut is reported in
	// EnumerateReport's cuts, never hidden.
	//
	// uuid.Nil — the default, and what the view and the bot pass —
	// enumerates the whole seat under the ordinary caps.
	Source uuid.UUID

	// Choice is Source for a decision that is not a card's: a pending
	// choice's ID, or CleanupDiscardChoice. It lifts the caps the same
	// way. When both are set, Choice wins.
	Choice string

	// foldTriggerOrdersOver is set only by EnumerateReportViewLocked,
	// the view's enumeration (#9310). A trigger_order prompt that
	// offers more orders than this keeps only its first, the collected
	// order: the view's wire cap keeps one move per (source, kind, ...)
	// and every order of one prompt shares that key, so the cap would
	// drop the rest anyway, after building a label naming every trigger
	// and a payload of every ID for each of them. Zero, which is every
	// other caller's, offers every order.
	foldTriggerOrdersOver int
}

// RingBearerOrder prices one candidate of a ring_bearer prompt for the
// seat choosing: HIGHER is a better Ring-bearer, and sorts earlier.
// The sort is stable, so equal prices keep the battlefield order.
//
// An ordering rather than a filter: nothing it returns can make a
// candidate legal or illegal.
type RingBearerOrder func(c TargetCandidate) float64

// DiscardOrder prices one card in the seat's hand for its cleanup-step
// discard: HIGHER is more valuable to KEEP, and the enumerator offers
// the cheapest first. The sort is stable, so equal prices keep the hand
// order. An ordering rather than a filter: every subset of the owed
// size stays legal.
type DiscardOrder func(c TargetCandidate) float64

// ManaKeepOrder prices one of the seat's untapped mana sources (c) for a
// cast: what leaving it untapped is worth. HIGHER is locked first; 0 or
// less is never locked. Sources with exactly the same price are one
// group, locked whole or not at all. The cast is named because a held
// instant's colours are worth keeping for every cast but its own, and
// only as far as the cast's own mana leaves room for them.
type ManaKeepOrder func(cast ManaKeepCast, c TargetCandidate) float64

// XOffer names the X values worth announcing for `card`, a cast whose X is
// paid in life or in mana, a hand card cycled for X (#8753), or the source
// of an activation whose X is paid in energy (#8946), inside the open range
// lo..hi (Options.OfferX, #6711, #8259).
// Values outside the range, and the one already announced, are ignored.
type XOffer func(card uuid.UUID, lo, hi int) []int

// ManaKeepCast is the cast a ManaKeepOrder is asked about.
type ManaKeepCast struct {
	// Spell is the card being cast.
	Spell uuid.UUID
	// Mana is what the cast charges in mana, as the move's Cost.Mana
	// says it: X, the commander tax and every reduction included.
	Mana string
}

// TargetCandidate is one object a target clause could be pointed at,
// as the ordering hook sees it: an identity and nothing else.
//
// Nothing else, deliberately. The hook lives above the
// hidden-information boundary (ADR 0033 §3) and resolves these IDs
// against the seat's own filtered view; handing it characteristics
// read off the authoritative game would be the one thing that
// boundary exists to prevent.
type TargetCandidate struct {
	// ID is the player's seat ID, or the card's instance ID.
	ID uuid.UUID
	// Player is true when the candidate is a seat rather than an
	// object.
	Player bool
	// Source is the card or permanent whose targets are being ordered
	// (the enumerator's scope: the spell being cast, the permanent whose
	// row is activated, a prompt's source), so a policy can order a
	// removal spell's candidates differently from a pump's (#7781).
	// uuid.Nil when the enumerator is walking no card.
	Source uuid.UUID
	// Beneficial is true when the clause being ordered declares that it
	// helps what it picks (game.TargetSpec.Beneficial), so a policy can
	// put its own side first for it (#7854). It is a fact about the
	// clause, printed on the card, not about the candidate. Set for a
	// spell's and an activated ability's clauses; false for a retarget
	// and for every other hook.
	Beneficial bool
	// Helps is true when the clause is a chosen mode's whose declared
	// purpose only gives the player it picks something: a token, cards
	// drawn (no more discarded), life or an extra turn, and nothing taken
	// (Prismari Command's "Target player creates a Treasure token",
	// bot281). The catalog seldom declares those clauses Beneficial, and a
	// policy that orders players by threat sent each of the capped offers'
	// Treasures to an opponent. Set for a modal cast's clauses only.
	Helps bool
	// Damage is the fixed damage the clause's chosen mode declares it
	// deals to its pick (Kolaghan's Command's "deals 2 damage to any
	// target", bot281), so a policy can put the creatures it kills ahead
	// of the players' faces. Zero for anything else, and for a modal
	// cast's damage that isn't a fixed number.
	Damage int
	// Tap is true when a CostFuelOrder is asked about a permanent the
	// cost would TAP rather than spend (ADR 0135 §1: a tap alternative
	// cost). The policy prices tapping it, not losing it.
	Tap bool
	// Discard is true when a CostFuelOrder is asked about a card an
	// activated ability's discard cost would discard (#8544: Survival of
	// the Fittest's "Discard a creature card"). The card goes to its
	// owner's graveyard, so the policy may credit what it does there.
	Discard bool
	// Saves is how much generic mana spending this candidate saves the
	// cast (ADR 0135 §4, owner decision 5): an emerge payment's
	// reduction, the sacrificed permanent's mana value as the pricer
	// takes it off. The policy prices the saving in its own units and
	// subtracts it from what the candidate is worth to keep, so a spent
	// six-drop can rank ahead of a token that saves nothing. A harmonize
	// tap (#3931) sets it beside Tap: the tapped creature's power as the
	// pricer takes it off. Zero for every other cost.
	Saves int
}

// TargetOrder prices one candidate target for the enumerating seat.
// Higher sorts earlier; the sort is STABLE, so equal scores keep the
// engine's own candidate order and two enumerations of one board
// always produce the same move list.
//
// It is an ordering rather than a filter: nothing it returns can add
// or remove a legal target, only decide which ones reach the cap.
type TargetOrder func(c TargetCandidate) float64

// CostFuelOrder prices one card a CARD-SHAPED COST could eat, for the
// seat that would spend it: HIGHER is more valuable to KEEP.
//
// The enumerator spends the CHEAPEST first, which is the opposite end
// from TargetOrder's, and the reason the two are different types
// despite the same signature — a policy that returned one where the
// other was wanted would pitch its best card and target its worst, and
// neither mistake would fail to compile. The candidate is always a
// card (TargetCandidate.Player is never set).
//
// It is an ordering rather than a filter: nothing it returns can make
// a payment legal or illegal, only decide which payment is offered
// first. The sort is STABLE, so equal prices keep the engine's own
// zone order and two enumerations of one board agree.
type CostFuelOrder func(c TargetCandidate) float64

const (
	defaultMaxExpansionPerSource = 12
	defaultMaxX                  = 20
)

func (o Options) withDefaults() Options {
	if o.expanding() {
		o.MaxExpansionPerSource = ExpandCeiling
		o.MaxX = ExpandCeiling
	}
	if o.MaxExpansionPerSource <= 0 {
		o.MaxExpansionPerSource = defaultMaxExpansionPerSource
	}
	if o.MaxX <= 0 {
		o.MaxX = defaultMaxX
	}
	o.MaxX = min(o.MaxX, MaxAnnouncedX)
	return o
}

// EnumerateFor returns every move seat may make in g right now, in a
// stable order: pass first, then lands, casts, activations, mana
// abilities, combat declarations, pending choices, mulligan window.
// Nil when the seat is unknown or the game is not active.
func EnumerateFor(g *game.Game, seat uuid.UUID) []Move {
	if g == nil || seat == uuid.Nil {
		return nil
	}
	// #3615 (perf3): on a room's game the view has usually just
	// enumerated this seat at this very state (shared_enumeration.go).
	var out []Move
	g.ReadSnapshot(func() {
		out = enumerateDefaultLocked(g, seat, false).Moves
	})
	return out
}

// EnumerateForWithOptions is EnumerateFor with explicit caps.
func EnumerateForWithOptions(g *game.Game, seat uuid.UUID, opts Options) []Move {
	if g == nil || seat == uuid.Nil {
		return nil
	}
	var out []Move
	g.ReadSnapshot(func() {
		out = enumerateLocked(g, seat, opts.withDefaults())
	})
	return out
}

// EnumerateLocked is EnumerateFor for a caller that ALREADY holds
// g's read lock — protocol.ViewOfGame builds its whole snapshot
// inside one ReadSnapshot, and stamping the move list from in there
// is what keeps the moves and the frame describing the same instant.
//
// Calling EnumerateFor from that position instead would take the
// read lock a second time, which sync.RWMutex only tolerates while
// no writer is queued: one Apply arriving mid-projection turns it
// into a deadlock. Callers that do NOT hold the lock must use
// EnumerateFor.
func EnumerateLocked(g *game.Game, seat uuid.UUID, opts Options) []Move {
	if g == nil || seat == uuid.Nil {
		return nil
	}
	return enumerateLocked(g, seat, opts.withDefaults())
}

// enumerateLocked is the lock-held core. Every helper it calls reads
// through the game's *ForEffect surfaces and never takes g.mu.
func enumerateLocked(g *game.Game, seat uuid.UUID, opts Options) []Move {
	e := newEnumerator(g, seat, opts)
	if e == nil {
		return nil
	}
	e.run()
	e.controlledTurnMoves()
	return e.out
}

// newEnumerator is the enumerator for one seat, or nil when that seat
// has nothing to enumerate: the game is not active, or the seat is
// unknown or out of the game.
func newEnumerator(g *game.Game, seat uuid.UUID, opts Options) *enumerator {
	if g.State != game.StateActive {
		return nil
	}
	p := playerByID(g, seat)
	if p == nil || p.Eliminated {
		return nil
	}
	// ADR 0166, CR 723.5: a seat another player controls decides
	// nothing; its controller is offered its prompts instead
	// (controlledChoiceMoves).
	if g.ControllerOfPlayerLocked(seat) != seat {
		return nil
	}
	e := &enumerator{g: g, p: p, seat: seat, opts: opts}
	e.leave()
	return e
}

// run fills e.out (and e.cuts). Each phase below returns once it has
// answered the seat's decision.
func (e *enumerator) run() {
	g, seat := e.g, e.seat

	// ADR 0121 §1: the opening roll comes before the mulligan, and while
	// it is open nobody has a hand to keep. The roll's own moves (§4)
	// are the only ones on offer.
	if g.OpeningRoll != nil {
		e.openingRollMoves()
		return
	}

	// The mulligan window is its own world: the cursor is parked on
	// Untap, nobody holds priority, and the only verbs are keep and
	// mulligan. ADR 0168: a seat that kept and owes its London
	// mulligan's bottom cards answers those prompts first; they are its
	// only moves.
	if g.MulligansOpen {
		if e.choiceMoves() {
			return
		}
		e.mulliganMoves()
		return
	}

	// Pending choices come first and, when one is owed by this seat,
	// they are the ONLY moves: the engine refuses pass_priority while a
	// blocking choice is open (the client mirrors this in
	// canPassPriority), and a cast while a damage-assignment prompt is
	// up is not a decision anyone should be offered. A seat owing a
	// NON-blocking prompt — a Rhystic tax — is still asked it first:
	// the question is already in front of them, and answering it is one
	// dispatch, after which the next window offers everything else.
	if e.choiceMoves() {
		return
	}
	// ADR 0166: the prompts a player this seat controls owes.
	if e.controlledChoiceMoves() {
		return
	}
	// Somebody else's prompt. Only a blocking one empties this seat's
	// list, because only a blocking one stops the table (#794).
	if anyBlockingChoiceOpen(g) {
		return
	}
	// Cleanup-step discard (CR 514.1): the cursor parks at Cleanup with
	// no priority holder until the active player discards down to
	// their maximum hand size. Nothing else is legal meanwhile.
	if e.cleanupDiscardMoves() {
		return
	}

	holds := holdsPriority(g, seat)
	if holds {
		// #1571 / CR 508.1d: the active player's pass in
		// declare_attackers is the attack declaration's checkpoint,
		// and the engine refuses it while a free addition would obey
		// another requirement (a goaded creature at home, Zurgo not
		// yet declared). So it is not offered then — the same
		// function answers both sides (#544) — and the attack moves
		// that would answer the requirement are marked AlwaysLegal
		// in combatMoves, so a seat that declines has one to take.
		//
		// #1597 / CR 509.1c: the same for a defending player's pass in
		// declare_blockers, the block declaration's checkpoint — the
		// required blocks are offered as one AlwaysLegal move.
		// #4154: and the active player's pass in their half of a
		// declaration another player chose, which the engine refuses
		// while a chosen attacker could avoid its cost.
		if !attackRequirementOwed(g, seat) && !blockRequirementOwed(g, seat) && g.AttackTargetsPassRefusalForEffect() == nil {
			e.leave()
			e.add(Move{
				Type:        TypePassPriority,
				Player:      seat,
				Kind:        KindPass,
				Label:       "Pass priority",
				AlwaysLegal: true,
			})
		}
		e.castMoves()
		e.activatedMoves()
		e.specialActionMoves()
		e.manaMoves()
		// ADR 0193 §8: an agent seat's loop recording verbs.
		e.loopMoves()
	}
	// Combat declarations are not priority-gated in the engine
	// (declare_attacker / declare_blocker / finish_blocks only check the
	// step and the card's controller), and a defender declares while
	// nobody holds priority — it is parked until the declaration is
	// over (#1501) — see ADR 0033 §2. Attacks are the exception:
	// combatMoves offers them only while the active seat holds
	// priority, because its pass ends the declaration (#2462).
	e.combatMoves()
}

type enumerator struct {
	g    *game.Game
	p    *game.Player
	seat uuid.UUID
	opts Options
	out  []Move

	// scope is the card or prompt being expanded, and admitted whether
	// Options.Source / Choice wants its moves (cuts.go). Both are set
	// by enter and leave at every loop head that walks a card.
	scope    scope
	admitted bool
	// cuts is what the caps left out (ADR 0122 §6.2).
	cuts []Cut
	// folded is the players whose trigger_order prompt kept only its
	// first order (Options.foldTriggerOrdersOver), one entry each.
	folded []uuid.UUID
	// added counts the moves kept, for ExpandCeiling.
	added int
	// report is set by EnumerateReport: only then is any work spent
	// finding out what a cap cut. EnumerateFor — the bot — leaves it
	// off and pays nothing for the report it would throw away.
	report bool
	// permType is the card type the casts being expanded announce under
	// a per-type permission (#2167, CastSpellParams.PermissionType), set
	// by castMovesFromZone around each castMovesForCard and empty
	// everywhere else. A field rather than a parameter because the
	// expansion it rides is four calls deep and every one of them would
	// pass it on untouched.
	permType string
	// rowOrigin is the origin of the activated ability row being
	// expanded (ADR 0155 Decision 7), set by abilityMovesForSource for
	// each row and read by the spend context its payment probes build, so
	// a rider that covers only one borrow's lent rows is asked exactly as
	// the activation asks it. A field for permType's reason.
	rowOrigin game.AbilityOrigin
	// rowPowerUp is whether that row is a power-up ability, for the
	// spend context's ManaRestrictPowerUp (#4571).
	rowPowerUp bool
	// rowEquip is whether that row is an equip ability, for the spend
	// context's ManaRestrictEquip (#4600).
	rowEquip bool
	// rowClassLevel is whether that row is a Class level-up ability, for the
	// spend context's ManaRestrictClassLevel (CR 716.2a).
	rowClassLevel bool
	// rowCostHasX is whether that row's cost contains {X}, for the
	// spend context's ManaRestrictXCost (#4834).
	rowCostHasX bool
	// rowCostHasC is the same for a {C} symbol (#6259).
	rowCostHasC bool
	// castTaps is the convoke or improvise payment the cast being
	// expanded taps (#7706, cast_taps.go): nil outside castMovesTapping.
	// While set, every affordability probe keeps those permanents out of
	// the auto-tap, as CastAutoTapExclusions does for TapIDs.
	castTaps []uuid.UUID
	// window is the answer window the seat is in (answer_window.go,
	// #4734), read on first use by answerWindow: the moves of one
	// enumeration share it.
	window *answerWindow
	// sources is the pass's mana-source memo (#6736), made on first use
	// by canAutoTap: every payment probe of one enumeration shares one
	// gather of the seat's mana sources.
	sources *game.ManaSourceMemo
	// noCastMemo turns off keepLocks' per-cast source memo (#7005), for
	// the test and the benchmark that compare it with the probes it
	// replaced.
	noCastMemo bool
	// keepMemo is the pass's keepLocks answers by spell (#8398): every
	// announcement of one cast that pays the same way shares one. Off
	// with noKeepMemo, for the test that compares the two. keepAsked
	// counts the answers worked out rather than read back, for the test
	// that bounds them.
	keepMemo   map[uuid.UUID][]keepLockMemo
	noKeepMemo bool
	keepAsked  int
	// noKeepSwap turns off the swap of interchangeable sacrificed lands
	// (#8427, keepLocksBySwap), for the test that compares the two;
	// keepSwapped counts the lock lists it derived.
	noKeepSwap  bool
	keepSwapped int
	// noKeepInert turns off the reuse of a lock list across payments that
	// differ only in permanents the payment can't use (#9830,
	// keepLocksByInert), for the test that compares the two; keepInert
	// counts the lock lists it reused. othersMana caches, once per pass,
	// whether a mana ability of the seat taps or sacrifices another
	// permanent: 0 not asked yet, 1 yes, 2 no.
	noKeepInert bool
	keepInert   int
	othersMana  int8
	// cheapMana is the pass's answer to "can no plan for the seat spend a
	// dear source?" (#9916, game.ManaSourcesAllCheapForEffect), asked once
	// on first use by paymentDear: 0 not asked yet, 1 yes, 2 no.
	// noCheapMana turns the shortcut off, for the test that compares the
	// two.
	cheapMana   int8
	noCheapMana bool
	// dearSources are the seat's mana sources that aren't plain (#9915,
	// game.UnplainManaSourcesForEffect), read once per pass on first use by
	// paymentDear (dearAsked). noDearAside turns off paymentDear's probe
	// with all of them set aside, for the test that compares the two;
	// dearAsideTaken counts the plans it answered.
	dearSources    []uuid.UUID
	dearAsked      bool
	noDearAside    bool
	dearAsideTaken int
	// costBars is the pass's answer to the "players can't pay life or
	// sacrifice …" world rules (#6753), asked once on first use: the
	// enumeration asks it per activated ability, and each ask walked the
	// battlefield.
	costBars *game.WorldCostBars
	// imposed is the pass's answer to "does any permanent impose a
	// sacrifice?" (Drought, #6205), asked once on first use: the
	// enumeration asks it per activated and per mana ability, and each
	// ask walked the battlefield (game.ImposedSacrificeGate).
	imposed game.ImposedSacrificeGate
}

// canAutoTap is game.AutoTapTopUpForEffectExcluding through the pass's
// mana-source memo (#6736). The enumeration holds g's read lock from
// start to end and writes nothing, so a gather made for the first
// probe is the gather every later probe of the pass would make.
// worldBars is the pass's WorldCostBars, walked once.
func (e *enumerator) worldBars() game.WorldCostBars {
	if e.costBars == nil {
		b := e.g.WorldCostBarsForEffect()
		e.costBars = &b
	}
	return *e.costBars
}

func (e *enumerator) canAutoTap(cost game.ParsedCost, x int, spend game.ManaSpendContext, excluded map[uuid.UUID]bool) bool {
	if e.sources == nil {
		e.sources = game.NewManaSourceMemo(e.g)
	}
	return e.g.AutoTapTopUpForEffectExcludingMemo(e.sources, e.seat, cost, x, spend, excluded)
}

// abilitySpend is the spend context of the activated ability row being
// expanded: game.ManaSpendForAbilityRow with the row's origin.
func (e *enumerator) abilitySpend(source *game.Card) game.ManaSpendContext {
	spend := game.ManaSpendForAbilityRow(*source, e.rowOrigin)
	spend.PowerUp = e.rowPowerUp
	spend.Equip = e.rowEquip
	spend.ClassLevel = e.rowClassLevel
	spend.CostHasX = e.rowCostHasX
	spend.CostHasC = e.rowCostHasC
	return spend
}

// add keeps a move, unless a Source or Choice filter does not want the
// card or prompt it belongs to, or an expanded request is already at
// ExpandCeiling (which is reported, not hidden).
func (e *enumerator) add(m Move) {
	// #7842: a sweep of a class nothing is in removes nothing
	// (answer_window_empty_sweep.go).
	m.AnswersNow = e.emptySweepVerdict(&m)
	if !e.admitted || e.ceilingFull() {
		return
	}
	e.out = append(e.out, m)
	e.added++
}

// mustJSON marshals a params struct; the structs are ours, so a
// failure is a programming error, not a runtime condition.
func mustJSON(v any) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		panic(fmt.Sprintf("legal: marshal params: %v", err))
	}
	return b
}

func playerByID(g *game.Game, id uuid.UUID) *game.Player {
	for _, p := range g.Seats {
		if p != nil && p.ID == id {
			return p
		}
	}
	return nil
}

func holdsPriority(g *game.Game, seat uuid.UUID) bool {
	ph := g.Turn.PriorityHolder
	if ph < 0 || ph >= len(g.Seats) || g.Seats[ph] == nil {
		return false
	}
	return g.Seats[ph].ID == seat
}

// isActiveSeat reports whether seat is an active player: the active seat
// or, under shared team turns, its teammate (CR 805.4a, ADR 0248 §7).
func isActiveSeat(g *game.Game, seat uuid.UUID) bool {
	as := g.Turn.ActiveSeat
	if as < 0 || as >= len(g.Seats) || g.Seats[as] == nil {
		return false
	}
	return g.IsActiveTeamPlayerLocked(seat)
}

// targetsStackObject reports whether any of the chosen refs names an
// object currently on the stack — a spell or an activated / triggered
// ability (CR 115.4). It checks the two representations the engine's
// empty-stack test reads: a spell is a game.Card in g.Stack.Cards,
// and an ability has no card at all, only a synthetic id minted as a g.StackMeta entry
// (#1269, "targeting an activated or triggered ability on the
// stack"). There is no separate TargetRefKind for an ability — both
// halves resolve through TargetCard, exactly as specMatchLocked reads
// them in internal/game — so any non-card ref (player, self, none)
// is skipped outright.
// hasTargets reports whether an announcement chose any target at all:
// refs are the move's chosen targets, so an empty list is a move with
// no target clause.
func hasTargets(refs []game.TargetRef) bool {
	return len(refs) > 0
}

func targetsStackObject(g *game.Game, refs []game.TargetRef) bool {
	for _, r := range refs {
		if r.Kind != game.TargetCard {
			continue
		}
		if g.Stack != nil {
			for i := range g.Stack.Cards {
				if g.Stack.Cards[i].InstanceID == r.ID {
					return true
				}
			}
		}
		if item := g.StackMeta[r.ID]; item != nil {
			return true
		}
	}
	return false
}

// anyBlockingChoiceOpen reports whether a prompt that stops the whole
// table is outstanding — the enumerator's half of the engine's choice
// gate, asking the engine's own predicate rather than keeping a list.
//
// #794. This used to be `anyChoiceOpen`, true for ANY entry in the
// queue, and it was stricter than the engine it was mirroring:
// `blockingChoiceLocked` lets the table play on through a `pay_unless`
// (ADR 0018 §6 — a Rhystic tax is a different player's question, asked
// after the trigger has already resolved), and this said nobody may do
// anything. A bot seat therefore idled until a human answered the tax,
// which is the opposite of what the ADR decided and of what a human at
// the same table may do. Both sides now read game.ChoiceBlocksTable, so
// they cannot disagree again. (#5793 since made a pay_unless asked
// mid-resolution block, through the same predicate: a Rhystic tax now
// holds the table while it is asked, for bots and humans alike.)
func anyBlockingChoiceOpen(g *game.Game) bool {
	for _, c := range g.PendingChoices {
		if c != nil && g.ChoicePromptBlocksTable(c) {
			return true
		}
	}
	return false
}

func findBattlefield(g *game.Game, id uuid.UUID) *game.Card {
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].InstanceID == id {
			return &g.Battlefield.Cards[i]
		}
	}
	return nil
}

// findGraveyard returns the card with this instance ID from any seat's
// graveyard, or nil.
func findGraveyard(g *game.Game, id uuid.UUID) *game.Card {
	for _, p := range g.Seats {
		if p == nil || p.Graveyard == nil {
			continue
		}
		for i := range p.Graveyard.Cards {
			if p.Graveyard.Cards[i].InstanceID == id {
				return &p.Graveyard.Cards[i]
			}
		}
	}
	return nil
}

func cardName(g *game.Game, id uuid.UUID) string {
	if c := findBattlefield(g, id); c != nil {
		return c.Name
	}
	for _, p := range g.Seats {
		if p == nil {
			continue
		}
		for _, z := range []*game.Zone{p.Hand, p.Graveyard, p.Command, p.Library, p.Sideboard, p.Companion} {
			if z == nil {
				continue
			}
			for _, c := range z.Cards {
				if c.InstanceID == id {
					return c.Name
				}
			}
		}
	}
	for _, z := range []*game.Zone{g.Stack, g.Exile} {
		if z == nil {
			continue
		}
		for _, c := range z.Cards {
			if c.InstanceID == id {
				return c.Name
			}
		}
	}
	return id.String()[:8]
}

// unknownCardLabel is what a move label calls a card the seat is not
// entitled to recognise. Deliberately not the instance ID prefix
// cardName falls back to: a stable eight-hex handle for a card in
// somebody else's hand is exactly the correlation key ADR 0033 §3
// exists to withhold.
const unknownCardLabel = "a card"

// cardNameFor is cardName with the seat's own knowledge applied: a
// card the seat is not a knower of has no name this seat may be told.
//
// It exists for the branches that enumerate over a pool the seat does
// not own — the discard clause reads FromPlayer's hand, the search
// clause reads a library — where cardName would happily read the
// authoritative Card.Name and paste it into a Label that then travels
// to a Policy (ADR 0033 §3) and, since sub-PR 2, onto the wire as the
// viewer's own legal_moves.
//
// Today this changes nothing, and that is the point of having it
// rather than a comment saying "careful here". Both callers are safe
// by accident of their creators: QueueDiscardFromRevealedHand is the
// only path that makes a chooser != discarder choice and it reveals
// the hand to the whole table first (ADR 0116), and queueSearchChoiceLocked marks
// the searcher a knower of every match. Neither guarantee is stated
// anywhere the author of the NEXT coercive-discard card would read.
// This makes the enumerator hold the line itself.
func cardNameFor(g *game.Game, id, seat uuid.UUID) string {
	if c := findCardAnywhere(g, id); c != nil && !c.IsKnownTo(seat) {
		return unknownCardLabel
	}
	return cardName(g, id)
}

// faceDownUnseenLabel is what a move label calls a face-down card the
// seat may not look at (#7407): the public object the view shows, never
// the card under it (CR 708.2, CR 708.5).
func faceDownUnseenLabel(g *game.Game, c *game.Card) string {
	if findBattlefield(g, c.InstanceID) != nil {
		if c.IsCreature() {
			return "a face-down creature"
		}
		return "a face-down permanent"
	}
	return "a face-down card"
}

// visibleName is how a move label offered to seat names this card: its
// name, unless it is face down and the seat may not look at it (#7407).
// Being a knower of a face-down object is being allowed to look at it
// (ADR 0069 decision 6), so this agrees with the view's redaction: the
// controller keeps the name, every other seat gets the public object.
// A face-up card is named as before.
func visibleName(g *game.Game, c *game.Card, seat uuid.UUID) string {
	if c.FaceDown && !c.IsKnownTo(seat) {
		return faceDownUnseenLabel(g, c)
	}
	return c.Name
}

// visibleCardName is cardName with visibleName's rule applied.
func visibleCardName(g *game.Game, id, seat uuid.UUID) string {
	if c := findCardAnywhere(g, id); c != nil && c.FaceDown && !c.IsKnownTo(seat) {
		return faceDownUnseenLabel(g, c)
	}
	return cardName(g, id)
}

// findCardAnywhere returns the card with this instance ID from any
// zone, or nil. Same search order as cardName.
func findCardAnywhere(g *game.Game, id uuid.UUID) *game.Card {
	if c := findBattlefield(g, id); c != nil {
		return c
	}
	for _, p := range g.Seats {
		if p == nil {
			continue
		}
		for _, z := range []*game.Zone{p.Hand, p.Graveyard, p.Command, p.Library, p.Sideboard, p.Companion} {
			if z == nil {
				continue
			}
			for i := range z.Cards {
				if z.Cards[i].InstanceID == id {
					return &z.Cards[i]
				}
			}
		}
	}
	for _, z := range []*game.Zone{g.Stack, g.Exile} {
		if z == nil {
			continue
		}
		for i := range z.Cards {
			if z.Cards[i].InstanceID == id {
				return &z.Cards[i]
			}
		}
	}
	return nil
}

func playerName(g *game.Game, id uuid.UUID) string {
	if p := playerByID(g, id); p != nil {
		return p.Name
	}
	return id.String()[:8]
}

// targetWire is the {kind, id} shape cast_spell / activate_ability /
// resolve_choice all use for a target reference.
type targetWire struct {
	Kind string `json:"kind"`
	ID   string `json:"id,omitempty"`
	// Slot / Mode name the target CLAUSE this pick answers (#764),
	// so the engine validates a multi-clause or per-mode enumeration
	// against the clause the enumerator picked it for rather than
	// re-deriving it. Omitted at zero, which is every single-clause
	// non-modal move.
	Slot int `json:"slot,omitempty"`
	Mode int `json:"mode,omitempty"`
}

func wireTargets(refs []game.TargetRef) []targetWire {
	if len(refs) == 0 {
		return nil
	}
	out := make([]targetWire, 0, len(refs))
	for _, r := range refs {
		out = append(out, targetWire{Kind: string(r.Kind), ID: r.ID.String(), Slot: r.Slot, Mode: r.Mode})
	}
	return out
}

// modesLabel names the modes a modal announcement chose, in the order
// chosen: " (Target player draws two cards, then discards two cards;
// Target player creates a Treasure token)". Two moves with the same
// targets and different modes are otherwise the same line (#2681). A
// card that is not modal gets nothing.
func modesLabel(ms *game.ModeSpec, modes []int) string {
	if ms == nil {
		return ""
	}
	if len(modes) == 0 {
		return " (no mode)"
	}
	parts := make([]string, 0, len(modes))
	for _, m := range modes {
		label := ""
		if m >= 0 && m < len(ms.Options) {
			label = strings.TrimSuffix(strings.TrimSpace(ms.Options[m].Label), ".")
		}
		if label == "" {
			label = "mode " + strconv.Itoa(m+1)
		}
		parts = append(parts, label)
	}
	return " (" + strings.Join(parts, "; ") + ")"
}

// targetLabel names the move's targets as seat may see them: a
// face-down permanent it may not look at is named by visibleCardName
// (#7407).
func targetLabel(g *game.Game, refs []game.TargetRef, seat uuid.UUID) string {
	if len(refs) == 0 {
		return ""
	}
	s := " targeting "
	for i, r := range refs {
		if i > 0 {
			s += " and "
		}
		switch r.Kind {
		case game.TargetPlayer:
			s += playerName(g, r.ID)
		default:
			s += visibleCardName(g, r.ID, seat)
		}
	}
	return s
}

// sameNameOptionNote tells apart option-pick branches that read the
// same (#7591): on a vote over two Sol Rings, whose this one is and its
// instance ID, " (controlled by Alice (seat 2), [id])". Empty unless
// option i shares its label with another option and names exactly one
// card in a public zone. A graveyard card has no controller, so it gets
// the ID alone. Everything here is public for a face-down permanent
// too: its controller and its ID are on every seat's board, and the
// label itself is never looked behind.
func sameNameOptionNote(g *game.Game, opts []game.ChoiceOption, i int, seat uuid.UUID) string {
	if len(opts[i].Cards) != 1 {
		return ""
	}
	shared := false
	for j := range opts {
		if j != i && opts[j].Label == opts[i].Label {
			shared = true
			break
		}
	}
	if !shared {
		return ""
	}
	id := opts[i].Cards[0]
	if c := findBattlefield(g, id); c != nil {
		if c.Controller == seat {
			return " (yours, [" + id.String() + "])"
		}
		if p := playerByID(g, c.Controller); p != nil {
			return " (controlled by " + p.Name + " (seat " + strconv.Itoa(p.Seat) + "), [" + id.String() + "])"
		}
		return " ([" + id.String() + "])"
	}
	if z := g.FindCardZoneForEffect(id); z != nil && z.Kind == game.ZoneGraveyard {
		return " ([" + id.String() + "])"
	}
	return ""
}

func idStrings(ids []uuid.UUID) []string {
	if len(ids) == 0 {
		return nil
	}
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, id.String())
	}
	return out
}

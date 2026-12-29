package legal

import (
	"reflect"
	"strings"
	"sync"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// answer_window.go — ADR 0009's amendment of 2026-10-30 (#4734),
// accepted 2026-10-31 with the owner's answers Q1 to Q5 (a): a held
// answer stops smart auto-pass only when it can answer now.
//
// Every cast, activation and mana move whose declared answers (ADR
// 0142: an activated row's Purpose.Answers, a mana ability's Answers or
// its sacrifice cost, a cast's castAnswersOf) are something other than
// `value` alone carries Move.AnswersNow: true when one of those answers
// matches the window the seat holds priority in, false when none does.
// A move that declares several kinds matches when one of them does, the
// way a modal card declares the union (ADR 0142 sweep ruling 4). The
// server computes it once, for the seat being enumerated, so the browser
// and the MCP seat read one answer and keep no copy of the rule (Q3).
//
// A move it does not judge carries none, and every reader classes it as
// before (ADR 0009 §3, a stop over a missed window):
//
//   - a move that declares nothing: an undeclared cast (most of the
//     catalog's instant-speed cards, until ADR 0142's sweep declares
//     them), a row carried on a card instance that declares nothing, a
//     targeted row that declares nothing. A targeted row that declares (Q2, from slice 7) is judged
//     by its kind like any other, and one that only taps a creature by
//     the declaration it can still stop (answer_window_tap_creature.go,
//     #8258);
//   - a move whose only answer is `value`: #2877's value_only covers a
//     cast, and a value activation was never a response, but for an
//     untargeted {T} row at the end step just before the seat's turn
//     (last_tap.go, #7542), and an untargeted loyalty ability at any
//     opponent's empty end step (loyalty_window.go, #7751). A {T} row
//     whose every target is a player is false instead, declared `value`
//     or nothing, but at that same last end step (#7758), and a value
//     cast in the seat's own combat with an empty stack is false
//     (own_combat_value.go, #7816);
//   - a move that declares `remove`, which keeps today's windows (Q1),
//     but for one whose only answer is `remove` under an opponent's
//     ability that does nothing to the seat, which is false (#10010,
//     q1_narrow.go, the owner's option (b) of 2026-12-28), above an
//     opponent's spell too (#10092). There a move that declares `remove`
//     with other kinds is true when one of them matches and false when
//     none does (#10094), and one aimed at a permanent such an ability
//     equips or protects is true (#10095, removeTargetVerdict);
//   - a move that declares animate or combat_grant, at the seat's own
//     beginning of combat with no opponent's item on the stack, when none
//     of its answers matches (the owner's decision of 2026-10-31, below).
//
// The old flags (interacts, combat_interacts, combat_defender_only,
// value_only) are still computed as before, beside this, so a reader
// that does not know answers_now behaves as it did. In the viewer's own
// main phase with an empty stack every cast and activation is a play
// whatever this says (the client's sorcery window), so the verdict is
// set there too and read by nobody.
//
// What each kind matches, by window (the amendment's tables):
//
//   - protect, survive, pump, prevent, sac_outlet (savingAnswers): an
//     opponent's item on the stack that threatens you or yours, or a
//     combat that involves you. The threat is per kind (Q4): an item
//     that targets a permanent you control and does more to it than a
//     goad, a tap or "can't attack or block" (#7357,
//     harmlessToItsTarget), an instant or sorcery spell with no target
//     that its declaration does not say misses you (CR 115.10), or an ability that declares a sweep reaching you or an
//     edict (abilityReaches) threatens every one of them; an item that
//     targets you only protect, prevent and sac_outlet; an item that
//     targets a spell or ability you control only protect. A permanent
//     spell threatens nothing: its enters trigger is judged as an item of
//     its own (CR 603.3). Your own items never threaten you. An item that
//     targets a permanent you control matches survive only when it could
//     destroy it, and a survive row that declares Saves only when one
//     such target is in its class (#7396, survive_target.go). A threat
//     under an opponent's item that threatens nothing matches only once
//     that item has resolved (#7173, readStack);
//   - restrict: an opponent's upkeep (the first step anyone gets
//     priority in, CR 502.4 and 503.1), or an opponent's spell on the
//     stack, a copy included (CR 707.10). Never an opponent's ability.
//     A move whose only answer is a cast ban (Purpose.CastBan) matches
//     under an opponent's spell only on that opponent's own turn (#10011,
//     q1_narrow.go, the owner's option (b) of 2026-12-28);
//   - graveyard (Q5, split from restrict): an opponent's spell on the
//     stack, or an opponent's item, spell or ability, that targets a card
//     in a graveyard. A reanimation or regrowth trigger is such an item,
//     and exiling the card in response leaves it with an illegal target
//     (CR 608.2b). Not an opponent's upkeep, and not an opponent's
//     ability that targets nothing in a graveyard;
//   - a counter (targets_stack, read from the announcement, not a kind):
//     an opponent's item on the stack;
//   - combat_grant, animate, makes_blocker: a combat that involves you,
//     in the steps where they can still change it (Q1). A CAST that
//     declares makes_blocker (a flash creature, an instant-speed token
//     maker) also matches an opponent's end step with an empty stack
//     (#6860, ADR 0009's amendment of 2026-12-18), and so does a CAST
//     that draws its controller cards, whatever else it declares
//     (#6965). Not beginning of
//     combat, your own or anyone's. They matched your own beginning of
//     combat (CR 507.2: the last priority before attacks) until the owner
//     decided on 2026-10-31 (#4734) that a manland, a Crew row or a
//     keyword grant must not stop smart auto-pass there every turn. An
//     opponent's item on the stack still matches there, as in any step.
//     At your own beginning of combat, with no opponent's item on the
//     stack, an animate or combat_grant move that nothing else matches
//     carries no verdict rather than false: it keeps the class it had
//     before the amendment. So it is no stop at the default settings,
//     where the step is not ticked, and a player who ticks the step still
//     stops there through the stops grid, as the owner decided, even with
//     "only when I can do something" on, which a false verdict would end.
//     Animating in the first main phase is a play and unaffected.
//
// A combat that involves you (CR 506.3, 802.2: the rule asks whether
// you are attacked, not whether you are a defending player):
//
//   - declare attackers, after the declaration (CR 508.2): you or yours
//     is attacked, or you attacked, for the saving kinds and
//     combat_grant; only you or yours attacked for animate and
//     makes_blocker. Of the saving kinds the combat matches only pump
//     here (#7111, #7166 and #7229): sac_outlet, survive, protect and
//     prevent wait for declare blockers (beforeBlocksIdle). An opponent's
//     item on the stack still matches them through what it threatens, as
//     it does in any step;
//   - declare blockers (CR 509.2) and the first-strike damage step
//     (CR 510.4): a creature you control blocking or blocked (CR 509.1h)
//     for protect, survive and sac_outlet, and for protect also an
//     unblocked creature attacking you or yours, when the row could stop
//     its damage (#7702, playerProtectNarrow); a creature you control
//     blocking or attacking, blocked or not, for pump and combat_grant;
//     a creature you control blocking or blocked, or an unblocked
//     creature attacking you or yours, for prevent (#7261: your
//     unblocked attacker is dealt no combat damage, CR 510.1b);
//     never animate or makes_blocker, since blockers are declared
//     (CR 509.1).
//     In the first-strike damage step only creatures still to deal
//     regular combat damage can hurt anything (CR 510.4, #8347): a
//     creature of yours counts for the saving kinds only while one it
//     fights is still to deal damage, an unblocked attacker at you
//     counts only while it is, and pump and combat_grant need a
//     creature of yours still in danger or still to deal damage.
//     In both steps a creature of yours is in danger only while the
//     creatures it fights could deal it lethal damage (#8356,
//     Game.CombatCouldBeLethalForEffect), so a save, a sacrifice outlet
//     or a fog waits for one that could die. Owner answer 4 reads every
//     blocked or blocking creature, as before.
//
// An activated row whose pump raises only power (powerOnlyPump, #7077)
// matches `pump` only where power counts: a creature of yours attacking,
// or attacking or blocking once blockers are declared, or a creature of
// yours targeted by an opponent's item. Power saves nothing from a wipe,
// an edict or an attack before blockers (CR 704.5f, 704.5g). When the
// pump is of its own creature alone (firebreathing, selfCreaturePump,
// #7194), that creature has to be the one attacking, blocking or
// targeted (powerCounts). A Vehicle's rows of its own body count the same
// way (ownBody, #7395): uncrewed, it is no creature (CR 301.7) and fights
// in no combat. A self pump of its own creature that adds only
// power and keywords that change nothing but combat damage (selfFightPump,
// #7280: Fault Riders' "+2/+0 and first strike") matches the same way. A
// row whose only pump is +1/+1 counters on its
// own creature (selfCountersPump, #7227: adapt, monstrosity) matches the
// same way, or while an opponent's item could sweep that creature
// (sweepReach), since toughness keeps it alive through damage.
//
// An activated row whose only grant is "this creature can't be blocked"
// (evasionOnlyGrant, #7109) matches `combat_grant` only in the declare
// attackers step while its source is attacking. Evasion is checked as
// blockers are declared (CR 509.1b) and a blocked creature stays blocked
// (CR 509.1h), so it changes nothing after blocks or on a creature that
// isn't attacking.
//
// A cast or activation whose only purpose is "target creature can't be
// blocked this turn" (targetedEvasionOnly, #7391: Thassa, God of the
// Sea's row, Rogue's Passage, Infiltrate), declaring no kind or only
// combat_grant, matches only in the declare attackers step when it
// targets one of the seat's attackers, for the same reason; everywhere
// else it is false, except at the seat's own beginning of combat with no
// opponent's item on the stack, where it keeps no verdict as an animate
// or combat_grant move does there.
//
// A cast or activation with no verdict of its own (undeclared, or
// declaring remove) that targets a creature in a fight that involves you
// matches in the declare blockers and first-strike damage steps
// (combatTargetVerdict, #7132): Labyrinth of Skophos removing an attacker
// from combat before regular damage.
//
// An activated row declaring ForcesOpponentsAttack (Bident of Thassa's
// "creatures your opponents control attack this turn if able", #7164)
// matches `combat_grant` only at an opponent's beginning of combat while
// that player controls a creature that could attack: the one window where
// the requirement changes the declaration (CR 508.1d). Only the active
// player attacks, so on the row's controller's own turn it does nothing,
// and once attackers are declared it is too late.
//
// An activated row that also declares ExtraCombat (Najeela, the
// Blade-Blossom's "untap all attacking creatures ... additional combat
// phase", #7311) matches `combat_grant` only on the seat's own turn. Only
// the active player's creatures attack (CR 506.2), so in an opponent's
// combat it untaps that opponent's attackers and gives that opponent the
// extra combat. A cast declaring both (Take the Bait, #7705) is read the
// same way (ownCombatGrantsOnly).
//
// The regular combat damage step and end of combat match nothing for
// combat: the damage is dealt and state-based actions are checked before
// anyone gets priority (CR 117.5, 704.5g).
//
// Owner answer 4 is a match too, whatever the row declares: a
// "Sacrifice this creature: …" move matches while its creature is a
// target of an opponent's item on the stack, at any step, or is
// attacking or blocking in a step where combat counts (declare attackers,
// declare blockers, first-strike damage).
//
// The stack is read from g.StackMeta, where an activated or triggered
// ability lives with no card of its own (game/stack.go), and from the
// spell cards in g.Stack. A spell card that carries no metadata (a bare
// test fixture) reads as an untargeted spell. An opponent's legacy "goad
// — the goad ends" delayed trigger (game.StackItem.EndsOnlyExpiredGoads,
// #7228) is read as nothing: it ends no goad in this binary, and the
// cards it lists ride as Targets but are no target (CR 115.1).

// savingAnswers are the kinds that keep or trade away something of
// yours (ADR 0009 amendment #4734, Q1): the same five #3555 gated on a
// threat (threatGated).
const savingAnswers = threatGated

// beforeBlocksIdle are the saving kinds the combat does not match in the
// declare attackers step, whatever is on the stack (#7111, #7166 and
// #7229, ADR 0009's amendments of 2026-12-21 to 2026-12-23): what they
// save is a blocked or blocking creature, and blockers are not declared
// yet. Pump stays: power and toughness before blocks change the blocks.
// An opponent's item still matches them through what it threatens
// (readStack).
const beforeBlocksIdle = game.AnswerSacOutlet | game.AnswerSurvive | game.AnswerProtect | game.AnswerPrevent

// targetOnYou is what an item that targets you can threaten (Q4 (a)):
// protection or hexproof stops the targeting, damage can be prevented,
// and a sacrifice outlet trades away what an edict would take.
// Indestructible and a pump do nothing for a player. #7334 narrows it by
// what the item does (targetOnYouKinds); this is all three, kept when
// that cannot be read.
const targetOnYou = game.AnswerProtect | game.AnswerPrevent | game.AnswerSacOutlet

// answerWindow is what the window the seat holds priority in lets a
// declared answer do, read once per enumeration (enumerator.answerWindow).
type answerWindow struct {
	// matched is every declared kind that matches now.
	matched game.Answers
	// oppItem is set when an item an opponent controls is on the stack:
	// a move that targets the stack answers it.
	oppItem bool
	// oppTargetsYours holds the stack ids of the opponents' items that
	// target the seat, a permanent it controls, or a spell or ability it
	// controls (#7416): the only items a redirect onto something else
	// (Spellskite) changes anything for the seat by moving.
	oppTargetsYours map[uuid.UUID]bool
	// ownAims holds the stack ids the seat's own items on the stack
	// target (#7416): a second Spellskite activation at the spell the
	// first is already moving adds nothing.
	ownAims map[uuid.UUID]bool
	// ownItems holds the stack ids of the seat's own spells and abilities
	// (#7467): a counter aimed only at one of them answers nothing an
	// opponent put on the stack.
	ownItems map[uuid.UUID]bool
	// combatStep is set in declare attackers, declare blockers and the
	// first-strike damage step: where owner answer 4's blocking creature
	// can still be saved, and more power on a fighting creature counts.
	combatStep bool
	// ownBlocked holds the seat's blocked attackers in the declare
	// blockers and first-strike damage steps: owner answer 4's attacking
	// creature waits for the block (#7300).
	ownBlocked map[uuid.UUID]bool
	// targetedByOpp holds every card an opponent's item on the stack
	// targets, unless a harmless one sits above it (#7173): owner answer
	// 4's threatened creature.
	targetedByOpp map[uuid.UUID]bool
	// ownBeginCombat is set at the seat's own beginning of combat with no
	// opponent's item on the stack: where an unmatched animate or
	// combat_grant move carries no verdict (the owner's decision of
	// 2026-10-31, #4734) instead of false.
	ownBeginCombat bool
	// oppEndEmpty is set at an opponent's end step with nothing on the
	// stack: where a cast that declares makes_blocker (a flash creature,
	// an instant-speed token maker) matches (#6860, ADR 0009's amendment
	// of 2026-12-18). An activation does not, but for lastEndStep's and an
	// unused loyalty ability (loyaltyEndStepVerdict, #7751).
	oppEndEmpty bool
	// lastEndStep is oppEndEmpty when the next turn is the seat's, by turn
	// order, players who have left and queued extra turns
	// (NextTurnSeatForEffect): the last window before its untap step,
	// where an untargeted {T} activation it hasn't used is lost
	// (lastTapVerdict, #7542).
	lastEndStep bool
	// ownEndOverHand is set at the seat's own end step with nothing on
	// the stack while its hand holds more cards than its maximum hand
	// size (#7048): the cleanup step will make it discard down to the
	// maximum (CR 514.1), so a cast from that hand matches
	// (handSizeVerdict). It holds the IDs of the cards in that hand, and
	// is nil in every other window.
	ownEndOverHand map[uuid.UUID]bool
	// ownTopTrigger is the top item of the stack when it is a triggered
	// ability the seat controls (#6523), else uuid.Nil: the item a move
	// that targets it answers (ownTriggerVerdict).
	ownTopTrigger uuid.UUID
	// ownTopSource is that trigger's source card (#6999) when the trigger
	// sacrifices it (sourceThreateningKeywords, #7052): a move aimed at it
	// changes what the trigger does (Otawara bouncing your own Mystic
	// Remora in response to its cumulative upkeep). uuid.Nil for a trigger
	// that leaves its source alone, where a move aimed at the source is
	// the same play after the trigger resolves.
	ownTopSource uuid.UUID
	// ownTopCopiesAbilities is set when that trigger's row declares
	// CopiesOwnAbilities (#6999: Ulalek, Fused Atrocity): an activation
	// made in response is copied by it.
	ownTopCopiesAbilities bool
	// ownTopThreatens is set when that trigger targets a permanent the
	// seat controls under a clause not declared Beneficial (#7822), or, targeting no permanent, declares a sweep reaching
	// the seat or an edict (abilityReaches): a save is a play it would
	// lose (#7434).
	ownTopThreatens bool
	// ownTopInert is set when that trigger is the seat's own legacy "goad
	// — the goad ends" delayed trigger (game.StackItem.EndsOnlyExpiredGoads,
	// #7891): it ends nothing in this binary and its payload is no target
	// (CR 115.1), so no move aimed at it changes or loses anything, and it
	// threatens nothing (#7228 read an opponent's one the same way).
	ownTopInert bool
	// ownTopTargetsLegal is set when that trigger has no target
	// (#7373: a redirect aimed at it has nothing to move, CR 115.7, so
	// it changes nothing the trigger does) or, since #7812, when every
	// target it has is still legal: the seat
	// chose those targets itself as the trigger went on the stack (CR
	// 603.3d), so choosing new ones only picks again. Only a target
	// that is no longer legal (CR 608.2b) leaves a redirect a play the
	// trigger would lose.
	ownTopTargetsLegal bool
	// ownBelow holds every other item on the stack the seat controls
	// while its own trigger is on top (#6999): a move that copies one
	// (Stella Lee) is lost once the trigger resolves and the own-stack
	// carve-out passes the seat's spell.
	ownBelow map[uuid.UUID]bool
	// powerPump is where a row whose pump raises only power matches
	// (powerOnlyPump, #7077): a creature of the seat's attacking in
	// declare attackers, attacking or blocking in declare blockers and
	// the first-strike damage step, or a creature of the seat's targeted
	// by an opponent's item on the stack. Power saves nothing from a
	// wipe, an edict or an attack before blockers, so the pump kind's
	// other matches do not hold for it.
	powerPump bool
	// sweepReach is set when an opponent's item on the stack threatens
	// every permanent of the seat's of its class rather than a target: an
	// untargeted instant or sorcery that could be a wipe (CR 115.10), or
	// an ability that declares a sweep reaching the seat or an edict
	// (abilityReaches). A row that grows only its own creature still
	// matches `pump` under it (selfCountersPump): toughness keeps a
	// creature alive through damage (CR 704.5g).
	sweepReach bool
	// beforeBlocks is set in the declare attackers step (#7109): blockers
	// are not declared yet, so "can't be blocked" can still keep an
	// attacker unblocked. Once they are declared it changes nothing: a
	// restriction is checked as blockers are declared (CR 509.1b), and a
	// blocked creature stays blocked (CR 509.1h).
	beforeBlocks bool
	// ownAttackers holds the seat's attacking creatures in the declare
	// attackers step (#7391): the only creatures a "target creature can't
	// be blocked this turn" move can still keep unblocked
	// (targetedEvasionVerdict). Nil in every other window.
	ownAttackers map[uuid.UUID]bool
	// ownItem is set when an item the seat controls is on the stack
	// (#7391): with only its own items there, the seat gets priority again
	// in this step once they resolve (CR 117.3b), so a move that is only
	// worth making before the step ends can wait.
	ownItem bool
	// ownUnblocked is set in the declare blockers and first-strike damage
	// steps when the seat controls an unblocked attacker: the window a
	// ninjutsu activation exists for (ninjutsuVerdict, ADR 0009's
	// amendment of 2026-12-18, #6941).
	ownUnblocked bool
	// ownUnblockedAttackers is the seat's unblocked attackers in those
	// two steps: a removal aimed only at them answers nothing there
	// (combatTargetVerdict).
	ownUnblockedAttackers map[uuid.UUID]bool
	// seatFight is set in the declare blockers and first-strike damage
	// steps (#7132): every attacking or blocking creature in a fight
	// that involves the seat, which is a creature of the seat's attacking
	// or blocking, a creature attacking the seat or what it controls, and
	// every creature blocking or blocked by one of those. A targeted move
	// with no verdict of its own matches when it targets one
	// (combatTargetVerdict). Nil in every other window.
	seatFight map[uuid.UUID]bool
	// ownFight is the part of seatFight the seat controls, on its own turn
	// only (#7457): a clause that only deals damage, aimed at one of them,
	// answers nothing.
	ownFight map[uuid.UUID]bool
	// forcedAttack is set at an opponent's beginning of combat while that
	// player controls a creature that could attack (#7164): the last
	// priority before attackers are declared (CR 507.2, 508.1), where a
	// row declaring ForcesOpponentsAttack (Bident of Thassa) does
	// something (forcedAttackWindow).
	forcedAttack bool
	// combatPrevent is set when a combat that involves the seat makes
	// `prevent` match (readCombat), as opposed to an item on the stack
	// (#7251): the only place a prevention of combat damage alone
	// (Purpose.PreventsCombatDamageOnly: Fog, Spore Frog,
	// Arachnogenesis) does anything (CR 510.1). Never set before blockers
	// are declared (beforeBlocksIdle).
	combatPrevent bool
	// active is set when the seat is the active player (#7311): a row
	// declaring ExtraCombat matches `combat_grant` only then.
	active bool
	// oppSearchOnTop is set when the stack's top item is an opponent's
	// and searches its controller's library (#8236, oppSearchOnTop): a
	// cast of a permanent that pays out on that search matches
	// (searchPunisherVerdict).
	oppSearchOnTop bool
	// combatWaits is set when the combat waits for the stack (#7852,
	// #7924, combatWaitsForStack): readCombat matched nothing, and a
	// ninjutsu waits with it.
	combatWaits bool
	// surviveTargets holds the seat's permanents that an opponent's item
	// on the stack targets with something indestructible or regeneration
	// can stop (#7396, survivableTarget): a destroy, damage, a toughness
	// cut, or what the reading can't tell.
	surviveTargets []*game.Card
	// surviveWide is set when `survive` matches through something other
	// than a target (#7396): a sweep or an edict that could reach the
	// seat, or a combat that involves it. A row's Saves class is not read
	// against the targets then.
	surviveWide bool
	// protectWide is surviveWide for `protect` (#8243): it matches through
	// something other than an item aimed at a permanent of the seat's.
	protectWide bool
	// targetsYours holds the seat's permanents that an opponent's item on
	// the stack targets and could harm, with the cards sacTargets names
	// (#8243, savesItsSource).
	targetsYours []*game.Card
	// sacTargets holds the seat's permanents that an opponent's item on
	// the stack targets (#7925), and sacOnlyTargets is set when
	// `sac_outlet` matches only through them: no sweep, edict, target on
	// the seat itself or combat matches it too. A sacrifice outlet's move
	// answers then only if its payment gives up one of them
	// (sacPaymentNarrow).
	sacTargets     map[uuid.UUID]bool
	sacOnlyTargets bool
	// sacBeyond is set when an opponent's targeted item also hits
	// permanents of the seat's it doesn't target (hitsBeyondTargets), so
	// giving one up as a payment can answer it. Only a counter that would
	// do nothing reads it (paymentAnswers, #7787): `sac_outlet` itself
	// matches as before.
	sacBeyond bool
	// protectOnlyYou is set when `protect` matches only because an
	// opponent's item targets the seat itself and harms it (#7334's
	// targetOnYouKinds), and nothing else on the stack or in combat
	// matches it (#7540). A row that protects only permanents (Heroic
	// Intervention) does nothing for it (playerProtectNarrow).
	protectOnlyYou bool
	// protectOnlyStack is set when `protect` matches only because an
	// opponent's item targets one of the seat's own spells or abilities on
	// the stack (a Counterspell at its spell), and nothing else on the
	// stack or in combat matches it (#8126). Only a row that makes spells
	// uncounterable (Veil of Summer) does anything for it
	// (playerProtectNarrow).
	protectOnlyStack bool
	// protectUnblocked is set when the combat matches `protect` only
	// because of unblocked attackers at the seat, or at a permanent it
	// defends (#7702): only a row that could stop their damage does
	// anything about them (playerProtectNarrow). unblockedAtPlayer and
	// unblockedAtPermanent are which of the two is attacked.
	protectUnblocked, unblockedAtPlayer, unblockedAtPermanent bool
	// othersInCombat is set while a creature another player controls is
	// attacking or blocking: what a Sweep.CombatOnly row could hit
	// (playerTapVerdict).
	othersInCombat bool
	// manaIdle is set when mana the seat adds now is lost before its next
	// main phase (#7417): nothing is on the stack, it isn't the seat's own
	// main phase, and nothing keeps the seat's unspent mana (CR 106.4). A
	// spell that only adds mana (Purpose.ManaOnly) is no play there.
	manaIdle bool
	// ownCombatIdle is set in the seat's own combat with nothing on the
	// stack and a main phase still to come (#7816, own_combat_value.go): a
	// value cast can wait for it.
	ownCombatIdle bool
	// ownDeclareIdle is set in the seat's own declare attackers step, or
	// its declare blockers step (#8109), with nothing attacking, nothing on
	// the stack and a main phase still to come (#7991, own_declare_idle.go):
	// no move with no verdict answers anything there.
	ownDeclareIdle bool
	// drawPunishers holds, in the seat's own upkeep, the permanents its
	// opponents control with a triggered row declared to fire on each
	// card an opponent of theirs draws (#7590, drawPunisherVerdict):
	// Sheoldred, the Apocalypse, Smothering Tithe. Each one's value is
	// the damage that would remove it (drawPunisherHealth), 0 when damage
	// can't be read. Nil in every other window.
	drawPunishers map[uuid.UUID]int
	// youPrevent and youCombatPrevent are set where a threat, or a combat,
	// could deal damage to the seat itself (#7313, you_prevent.go).
	youPrevent, youCombatPrevent bool
	// threats are the stack items whose threat counts now (readStack,
	// #7173), for readYouThreat.
	threats []stackEntry
	// buriedTargets holds the opponents' items with only their harmless
	// items above them (#7906, buried_counter.go): a move aimed only at
	// them waits until one is on top.
	buriedTargets map[uuid.UUID]bool
	// oppAbilityIdle is set when an opponent's ability is on top of the
	// stack, no opponent's spell is on it, no opponent's item on it does
	// anything to the seat, and no combat involves the seat (#10010,
	// q1_narrow.go): a move whose only answer is `remove` is false there.
	oppAbilityIdle bool
	// castBanNow is set at an opponent's upkeep and while a spell the
	// active opponent controls is on the stack (#10011, q1_narrow.go): the
	// only windows a move whose only answer is a cast ban matches.
	castBanNow bool
	// contested is, under oppAbilityIdle, every permanent an opponent's
	// ability on the stack targets that the ability's controller
	// controls (#10095, q1_narrow.go): a removal aimed at one stops.
	contested map[uuid.UUID]bool
}

// answerWindow is the enumerator's window, read on first use.
func (e *enumerator) answerWindow() *answerWindow {
	if e.window == nil {
		w := readAnswerWindow(e.g, e.seat)
		e.window = &w
	}
	return e.window
}

// ownCombatGrantsOnly narrows the enumerator's window for one move whose
// combat grant adds a combat phase, until the returned func puts it back:
// on another player's turn the window no longer matches `combat_grant`,
// #7311's rule for an activated row (activationVerdict), extended to a
// cast by #7705.
func (e *enumerator) ownCombatGrantsOnly() (restore func()) {
	w := e.answerWindow()
	if w.active {
		return func() {}
	}
	narrowed := *w
	narrowed.matched &^= game.AnswerCombatGrant
	e.window = &narrowed
	return func() { e.window = w }
}

// readAnswerWindow reads the window `seat` is in.
func readAnswerWindow(g *game.Game, seat uuid.UUID) answerWindow {
	w := answerWindow{}
	active := isActiveSeat(g, seat)
	w.active = active
	w.readStack(g, seat)
	fromStack := w.matched
	w.matched = 0
	w.readCombat(g, seat)
	w.readQ1Narrow(g, seat)
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != seat && (c.AttackingTarget != uuid.Nil || c.BlockingTarget != uuid.Nil) {
			w.othersInCombat = true
			break
		}
	}
	if w.matched.Has(game.AnswerSurvive) {
		w.surviveWide = true
	}
	if w.matched.Has(game.AnswerProtect) {
		w.protectWide = true
	}
	if w.matched.Has(game.AnswerSacOutlet) {
		w.sacOnlyTargets = false
	}
	if fromStack.Has(game.AnswerProtect) && !w.protectOnlyYou && !w.protectOnlyStack {
		w.protectUnblocked = false
	}
	if w.matched.Has(game.AnswerProtect) && !w.protectUnblocked {
		w.protectOnlyYou = false
		w.protectOnlyStack = false
	}
	w.matched |= fromStack
	w.readYouThreat(g, seat)
	if g.Turn.Step == game.StepUpkeep && !active {
		w.matched |= game.AnswerRestrict
	}
	w.ownBeginCombat = active && g.Turn.Step == game.StepBeginCombat && !w.oppItem
	w.forcedAttack = !active && g.Turn.Step == game.StepBeginCombat && activeCanAttack(g)
	w.oppEndEmpty = !active && g.Turn.Step == game.StepEnd && len(stackEntries(g)) == 0
	if w.oppEndEmpty {
		next, ok := g.NextTurnSeatForEffect()
		w.lastEndStep = ok && g.Seats[next].ID == seat
	}
	if active && g.Turn.Step == game.StepEnd && len(stackEntries(g)) == 0 {
		w.ownEndOverHand = overSizeHand(g, seat)
	}
	mainPhase := g.Turn.Step == game.StepPrecombatMain || g.Turn.Step == game.StepPostcombatMain
	w.manaIdle = !(active && mainPhase) && len(stackEntries(g)) == 0 && !g.KeepsUnspentMana(seat)
	w.ownCombatIdle = ownCombatIdle(g, seat)
	w.ownDeclareIdle = ownDeclareIdle(g, seat)
	if active && g.Turn.Step == game.StepUpkeep {
		w.drawPunishers = opposingDrawPunishers(g, seat)
	}
	w.readOwnTop(g, seat)
	w.oppSearchOnTop = oppSearchOnTop(g, seat)
	return w
}

// readOwnTop reads the seat's own trigger on top of the stack, when it
// is there: its ID (#6523), its source, whether its row copies the
// seat's other abilities, and the seat's items below it (#6999).
func (w *answerWindow) readOwnTop(g *game.Game, seat uuid.UUID) {
	w.ownTopTrigger = ownTopTrigger(g, seat)
	if w.ownTopTrigger == uuid.Nil {
		return
	}
	top := g.StackMeta[w.ownTopTrigger]
	w.ownTopTargetsLegal = ownTargetsAllLegal(g, top)
	w.ownTopInert = top.EndsOnlyExpiredGoads()
	w.ownTopThreatens = !w.ownTopInert && ownTriggerThreatens(g, seat, top)
	// #8155: the seat's own untargeted trigger that sweeps or edicts
	// what the seat controls matches the saving kinds, as an opponent's
	// does (readStackEntries). Nobody chose to put a trigger on the stack
	// (#6523), and a save is a play it would lose (#7434): the planar
	// controller's own Astral Arena chaos or Planewide Disaster encounter
	// takes their creatures too. Without this, ownTopThreatens kept
	// verdicts that nothing had matched.
	if !w.ownTopInert && ownTriggerSweepsYou(g, seat, top) {
		kinds := sweepSavingKinds(abilitySweeps(g, top))
		w.matched |= kinds
		w.sweepReach = w.sweepReach || kinds.Has(game.AnswerPump)
		w.surviveWide = w.surviveWide || kinds.Has(game.AnswerSurvive)
		w.protectWide = w.protectWide || kinds.Has(game.AnswerProtect)
	}
	if src, ok := g.LookupCardForEffect(top.SourceCardID); ok {
		p, _ := game.TriggeredKeyPurpose(&src, top.Label)
		w.ownTopCopiesAbilities = p.CopiesOwnAbilities
		if sourceThreateningKeywords[game.TriggeredKeyKeyword(&src, top.Label)] {
			w.ownTopSource = top.SourceCardID
		}
	}
	for id, item := range g.StackMeta {
		if item == nil || id == w.ownTopTrigger || item.Controller != seat {
			continue
		}
		if w.ownBelow == nil {
			w.ownBelow = map[uuid.UUID]bool{}
		}
		w.ownBelow[id] = true
	}
}

// ownTargetsAllLegal reports whether every target of the seat's own
// trigger `top` is still legal (#7373 and #7812), true for a trigger
// with none. Then a redirect aimed at it changes nothing the seat did
// not just choose. A target that has left, or a player who has lost,
// would leave the trigger doing nothing for it (CR 608.2b), and moving
// it to a legal one saves that.
func ownTargetsAllLegal(g *game.Game, top *game.StackItem) bool {
	for _, r := range top.Targets {
		if !g.TargetStillLegalForEffect(top, r) {
			return false
		}
	}
	return true
}

// sourceThreateningKeywords are the keyword upkeep triggers that
// sacrifice their own source unless something is paid or done (#7052):
// cumulative upkeep (CR 702.24a), echo (CR 702.30), fading (CR 702.32a)
// and vanishing (CR 702.63a). Only under one of them is a move aimed at
// the trigger's source a play the trigger changes or loses (#6999's
// Otawara and Mystic Remora). Any other trigger (Niv-Mizzet's draw,
// Sheoldred's life gain) leaves a removal spell aimed at its source the
// same play after it resolves, and stopping for it stopped the seat on
// every trigger its own creatures made (1,187 idle stops in 216 games).
// The values are the effects package's TriggeredAbility.Keyword stamps.
var sourceThreateningKeywords = map[string]bool{
	game.KeywordCumulativeUpkeep: true,
	game.KeywordEcho:             true,
	"fading":                     true,
	"vanishing":                  true,
}

// ownTopTrigger is the ID of the stack's top item when it is a triggered
// ability `seat` controls (#6523), else uuid.Nil. The top is the item
// with the highest insertion Seq (CR 405.2, the order the view projects
// in). Two items sharing the top Seq (a legacy zero-Seq snapshot) name
// no top, and the window is judged as it was before #6523.
func ownTopTrigger(g *game.Game, seat uuid.UUID) uuid.UUID {
	var top *game.StackItem
	tied := false
	for _, item := range g.StackMeta {
		if item == nil {
			continue
		}
		switch {
		case top == nil || item.Seq > top.Seq:
			top, tied = item, false
		case item.Seq == top.Seq:
			tied = true
		}
	}
	if top == nil || tied || top.Kind != game.StackItemTriggered || top.Controller != seat {
		return uuid.Nil
	}
	return top.ID
}

// ninjutsuVerdict is ADR 0009's amendment of 2026-12-18 (#6941), laid
// over a move's verdict: a ninjutsu activation (CR 702.49a, commander
// ninjutsu included) matches in the declare blockers and first-strike
// damage steps while the seat controls an unblocked attacker. Its row
// declares `survive` (ADR 0142's retag: the return pulls an attacker out
// of reach), which matches only a blocked or blocking creature there, so
// before this the move carried false in the one window the keyword is
// for, and smart auto-pass passed the step and the ninjutsu with it. Any
// other move keeps `v`.
func (w *answerWindow) ninjutsuVerdict(ninjutsu bool, v *bool) *bool {
	if !ninjutsu || !w.ownUnblocked || w.combatWaits {
		return v
	}
	yes := true
	return &yes
}

// overSizeHand is the IDs of the cards in `seat`'s hand when it holds
// more of them than its maximum hand size (CR 402.2, folded by
// EffectiveMaxHandSizeLocked: a Reliquary Tower or Thought Vessel lifts
// it), else nil. No maximum is never over.
func overSizeHand(g *game.Game, seat uuid.UUID) map[uuid.UUID]bool {
	for _, p := range g.Seats {
		if p == nil || p.ID != seat || p.Hand == nil {
			continue
		}
		max := g.EffectiveMaxHandSizeLocked(p)
		if max == game.NoMaxHandSize || p.Hand.Size() <= max {
			return nil
		}
		ids := make(map[uuid.UUID]bool, p.Hand.Size())
		for i := range p.Hand.Cards {
			ids[p.Hand.Cards[i].InstanceID] = true
		}
		return ids
	}
	return nil
}

// handSizeVerdict is #7048's match, laid over a cast's verdict: at the
// seat's own end step with an empty stack, while its hand holds more
// cards than its maximum hand size, a cast from that hand matches,
// whatever it declares. The cleanup step makes the active player discard
// down to the maximum (CR 514.1), so an instant the seat would cast now
// is otherwise a card it discards, and smart auto-pass, which passes the
// seat's own end step at the default settings, would throw that play
// away. A cast from any other zone (another player's hand included), and
// every other window, keeps `v`.
func (w *answerWindow) handSizeVerdict(card uuid.UUID, v *bool) *bool {
	if !w.ownEndOverHand[card] {
		return v
	}
	yes := true
	return &yes
}

// handSizeSpecialActionVerdict is handSizeVerdict for a special action
// (#7547): foretelling or suspending a card exiles it from the hand to be
// cast later, so the cleanup step can't make the seat discard it. Only
// those two match. Plot is never legal at an end step (CR 702.170a), a
// CR 116.2e discard loses the card anyway, and every other special action
// leaves the hand as it is. Nil is "no verdict": the readers then class the
// move by its kind (#2861).
func (w *answerWindow) handSizeSpecialActionVerdict(kind game.SpecialActionKind, card uuid.UUID, zone game.ZoneKind) *bool {
	if zone != game.ZoneHand || (kind != game.SpecialActionForetell && kind != game.SpecialActionSuspend) {
		return nil
	}
	return w.handSizeVerdict(card, nil)
}

// handSizeActivationVerdict is handSizeVerdict for an activated ability
// (#7543): at the seat's own end step with an empty stack, while its hand
// holds more cards than its maximum hand size, an ability activated from
// that hand whose cost discards or exiles the card itself (cycling,
// typecycling, channel) matches, whatever it declares. The card would
// otherwise be one the cleanup step can make the seat discard (CR 514.1),
// and cycling it first turns it into a new card. An ability activated from
// any other zone, one whose card stays in the hand, and every other window
// keep `v`.
func (w *answerWindow) handSizeActivationVerdict(source *game.Card, zone game.ZoneKind, cost game.AbilityCost, v *bool) *bool {
	if source == nil || zone != game.ZoneHand || !(cost.DiscardSelf || cost.ExileSelf) {
		return v
	}
	return w.handSizeVerdict(source.InstanceID, v)
}

// ownTriggerVerdict is #6523's match, laid over a move's verdict, as
// widened by ADR 0009's amendment of 2026-12-19 (#6999): with the seat's
// own triggered ability on top of the stack, a cast or activation the
// trigger would change or lose answers it now, whatever its declared
// answers:
//
//   - one of its targets is the trigger itself (Strionic Resonator or
//     Lithoform Engine copying it, a Stifle of your own, #6523), unless
//     that target slot only redirects (Deflecting Swat's "choose new
//     targets") and the trigger has no target to move (CR 115.7,
//     #7373: Reckless Fireweaver's damage to each opponent is the
//     same after it) or every target it has is still legal (#7812:
//     the seat chose Falkenrath Noble's drained player a moment ago);
//   - one of its targets is the trigger's source, when the trigger
//     sacrifices that source (Otawara's channel bouncing your own Mystic
//     Remora in response to its cumulative upkeep; #7052 narrowed it to
//     sourceThreateningKeywords);
//   - a target slot it declares Copies names another of the seat's items
//     on the stack (Stella Lee copying your spell below her own
//     trigger), which the own-stack carve-out would let resolve;
//   - it is an activation and the trigger's row declares
//     CopiesOwnAbilities (Deepfathom Skulker under Ulalek, Fused
//     Atrocity's trigger).
//
// None of them holds when the trigger is the seat's own legacy goad-ends
// delayed trigger (ownTopInert, #7891), which does nothing to counter or
// copy.
//
// Nobody chose to put a trigger on the stack, so unlike the seat's own
// spell it is a window the seat may want: the client's own-stack
// auto-pass holds for it. Any other move keeps `v`.
func (w *answerWindow) ownTriggerVerdict(targets []game.TargetRef, purposes *game.TargetPurposes, activation bool, v *bool) *bool {
	if w.ownTopTrigger == uuid.Nil {
		return v
	}
	if w.ownTopInert {
		// #7891: countering or copying the seat's own goad-ends trigger
		// changes nothing, so only the window's own match is left, and
		// ownTopHold reads that as for any trigger that threatens nothing.
		return w.ownTopHold(v)
	}
	yes := true
	if activation && w.ownTopCopiesAbilities {
		return &yes
	}
	for _, r := range targets {
		if r.Kind != game.TargetCard {
			continue
		}
		if r.ID == w.ownTopTrigger && !(w.ownTopTargetsLegal && slotOnlyRedirects(purposes, r.Slot)) {
			return &yes
		}
		if w.ownTopSource != uuid.Nil && r.ID == w.ownTopSource {
			return &yes
		}
		if w.ownBelow[r.ID] && slotCopies(purposes, r.Slot) {
			return &yes
		}
	}
	return w.ownTopHold(v)
}

// ownTopHold is #7434: with the seat's own trigger on top, a move that
// matched only through the window, not through one of ownTriggerVerdict's
// clauses, is false. It is no play the trigger would change or lose (the
// owner's rule for that window, #6999): once the trigger resolves the
// seat gets priority again in the same step (CR 117.3b, 117.4), where the
// same combat or step still matches it. Since #7859 (the owner's decision
// of 2026-12-24) that holds with an opponent's item below too: it can't
// resolve until every player has passed with it on top (CR 608.1). A
// trigger that threatens what the seat controls (ownTopThreatens) keeps
// every verdict, since a save is lost once it resolves. Every other window
// is unchanged.
func (w *answerWindow) ownTopHold(v *bool) *bool {
	if v == nil || !*v || w.ownTopTrigger == uuid.Nil || w.ownTopThreatens {
		return v
	}
	no := false
	return &no
}

// ownTriggerThreatens reports whether the seat's own trigger `top` could
// take something of the seat's (#7434): it targets a permanent the seat
// controls, or it targets no permanent and declares a sweep that reaches
// the seat or an edict (abilityReaches). A target picked under a clause
// declared Beneficial (#7822: Satya, Aetherflux Genius's token copy,
// Sunfrill Imitator's copy of another Dinosaur) is no threat: the
// trigger takes nothing from it, so no save is lost once it resolves.
func ownTriggerThreatens(g *game.Game, seat uuid.UUID, top *game.StackItem) bool {
	targetsCard := false
	for _, r := range top.Targets {
		if r.Kind != game.TargetCard {
			continue
		}
		targetsCard = true
		if top.TargetClauseBeneficial(r) {
			continue
		}
		if c := battlefieldCardByID(g, r.ID); c != nil && c.Controller == seat {
			return true
		}
	}
	return !targetsCard && abilityReaches(g, seat, top)
}

// ownTriggerSweepsYou reports whether the seat's own trigger `top`,
// targeting no permanent or player, declares a sweep or an edict that
// reaches what the seat controls (abilityReaches). A sweep of only its
// controller's opponents' permanents (Sweep.OpponentsOnly: Prime
// Minister's Cabinet Room's vote exiles a creature "you don't control")
// never reaches its controller, as an EdictOpponents edict doesn't.
func ownTriggerSweepsYou(g *game.Game, seat uuid.UUID, top *game.StackItem) bool {
	if top == nil || top.Controller != seat || targetsPermanentOrPlayer(top) {
		return false
	}
	if p, ok := top.AbilityPurpose(battlefieldCardByID(g, top.SourceCardID)); ok && p.Sweep.OpponentsOnly {
		return false
	}
	return abilityReaches(g, seat, top)
}

// slotOnlyRedirects reports whether target slot `slot` is declared to
// change the targets of its pick and nothing else (TargetPurpose.Redirects
// with no copy): Deflecting Swat, Bolt Bend.
func slotOnlyRedirects(purposes *game.TargetPurposes, slot int) bool {
	for _, t := range purposes.List() {
		if t.Slot == slot && t.Redirects && !t.Copies {
			return true
		}
	}
	return false
}

// redirectVerdict is #7416's reading of a move whose every target on
// the stack only redirects its pick (TargetPurpose.Redirects, no copy:
// Spellskite's "change a target of target spell or ability to this
// creature"). Such a move is no counter, so it is not matched by any
// opponent's item being on the stack: moving the targets of an item
// with none changes nothing (CR 115.7), and moving them off something
// that isn't the seat's protects nothing of the seat's. It answers now
// only when one of its picks is an opponent's item that targets the
// seat, a permanent it controls, or a spell or ability it controls
// (oppTargetsYours) and that no item of the seat's on the stack already
// targets (ownAims: the redirect it would add is already on its way).
//
// A move that carries no verdict (one that declares `remove`, as
// Deflecting Swat and Misdirection do: the owner's Q1) keeps none while
// any item on the stack has a target. With none that does, it is false
// when changing targets is all it does (#8085, the owner's decision of
// 2026-12-25). Every other move keeps v.
func (w *answerWindow) redirectVerdict(g *game.Game, targets []game.TargetRef, purposes *game.TargetPurposes, v *bool) *bool {
	if v == nil {
		if !onlyRedirects(g, targets, purposes) || stackHasTarget(g) {
			return v
		}
		no := false
		return &no
	}
	onStack := false
	now := false
	for _, r := range targets {
		if r.Kind != game.TargetCard || !targetsStackObject(g, []game.TargetRef{r}) {
			continue
		}
		if !slotOnlyRedirects(purposes, r.Slot) {
			return v
		}
		onStack = true
		if w.oppTargetsYours[r.ID] && !w.ownAims[r.ID] {
			now = true
		}
	}
	if !onStack {
		return v
	}
	return &now
}

// onlyRedirects reports whether every target of a move is a spell or
// ability on the stack in a slot that only redirects it (#8085).
func onlyRedirects(g *game.Game, targets []game.TargetRef, purposes *game.TargetPurposes) bool {
	for _, r := range targets {
		if r.Kind != game.TargetCard || !targetsStackObject(g, []game.TargetRef{r}) || !slotOnlyRedirects(purposes, r.Slot) {
			return false
		}
	}
	return len(targets) > 0
}

// stackHasTarget reports whether any item on the stack, whoever controls
// it, has a target a redirect could change (CR 115.7).
func stackHasTarget(g *game.Game) bool {
	for _, e := range stackEntries(g) {
		if e.item != nil && len(e.item.Targets) > 0 {
			return true
		}
	}
	return false
}

// ownStackOnlyVerdict is #7467: with an opponent's item on the stack, a
// cast or activation whose every target is a spell or ability the seat
// controls answers nothing that opponent did. Negate's only legal target
// under an opponent's Consecrated Sphinx trigger is the seat's own
// Divination below it; countering it is no response to the trigger, and
// with the seat's own items alone on the stack the client already passes
// (#4186). It is false, whatever the move declares (a counter declares
// remove, which otherwise keeps no verdict, Q1), as #7299 made a removal
// aimed only at the seat's own unblocked attacker false.
//
// A target an opponent's item targets keeps `v`: Remand or a copy of the
// seat's spell under an opponent's Counterspell saves it. So does a slot
// that copies or redirects its pick (#6999's copy clause, #7416's
// redirects), and a move with any other target. #6523's own-trigger
// clauses are laid over this one, so Stifling the seat's own trigger on
// top keeps its match.
func (w *answerWindow) ownStackOnlyVerdict(targets []game.TargetRef, purposes *game.TargetPurposes, v *bool) *bool {
	if !w.oppItem || len(targets) == 0 {
		return v
	}
	for _, r := range targets {
		if r.Kind != game.TargetCard || !w.ownItems[r.ID] || w.targetedByOpp[r.ID] ||
			slotCopies(purposes, r.Slot) || slotRedirects(purposes, r.Slot) {
			return v
		}
	}
	no := false
	return &no
}

// slotRedirects reports whether target slot `slot` is declared to
// redirect its pick (TargetPurpose.Redirects).
func slotRedirects(purposes *game.TargetPurposes, slot int) bool {
	for _, t := range purposes.List() {
		if t.Slot == slot && t.Redirects {
			return true
		}
	}
	return false
}

// slotCopies reports whether target slot `slot` is declared to copy its
// pick (TargetPurpose.Copies).
func slotCopies(purposes *game.TargetPurposes, slot int) bool {
	for _, t := range purposes.List() {
		if t.Slot == slot && t.Copies {
			return true
		}
	}
	return false
}

// stackEntry is one item on the stack: its metadata, the spell card
// when it is a spell, and who controls it now.
type stackEntry struct {
	item       *game.StackItem
	card       *game.Card
	controller uuid.UUID
	// id is the item's stack id, the one a target names: the spell
	// card's instance id, or the ability's metadata key.
	id uuid.UUID
}

// spell reports whether the entry is a spell (a copy included).
func (s stackEntry) spell() bool {
	return s.item == nil || s.item.Kind == game.StackItemSpell
}

// stackEntries is every item on the stack, in no particular order: the
// spell cards in g.Stack with their metadata, and every ability, which
// has only metadata.
func stackEntries(g *game.Game) []stackEntry {
	var out []stackEntry
	onZone := map[uuid.UUID]bool{}
	if g.Stack != nil {
		for i := range g.Stack.Cards {
			c := &g.Stack.Cards[i]
			e := stackEntry{item: g.StackMeta[c.InstanceID], controller: c.Controller, id: c.InstanceID}
			if e.item != nil {
				e.controller = e.item.Controller
			}
			if e.spell() {
				e.card = c
			}
			out = append(out, e)
			onZone[c.InstanceID] = true
		}
	}
	for id, item := range g.StackMeta {
		if item == nil || onZone[id] {
			continue
		}
		out = append(out, stackEntry{item: item, controller: item.Controller, id: id})
	}
	return out
}

// readStack reads what the opponents' items on the stack let each kind
// answer.
//
// A threat under an opponent's item that threatens nothing is no threat
// yet (#7173, the owner's option 2 of 2026-12-22): a spell cast into a
// table of "whenever a player casts" triggers has them above it before
// anyone gets priority (CR 117.5, 603.3), and each resolves in turn with
// the same threat underneath. The seat stops once they have resolved and
// the threat is on top. A threatening item above it matches as its own
// item. The seat's own items bury nothing here: under the seat's own
// trigger on top every match of the window's waits, not only a threat's,
// and ownTopHold says so (#7859). Only what the item threatens waits:
// restrict, graveyard and oppItem read it wherever it sits. An item with
// no Seq (a snapshot older than the field) neither buries nor is buried.
func (w *answerWindow) readStack(g *game.Game, seat uuid.UUID) {
	entries := stackEntries(g)
	// topHarmless is the Seq of the highest opponent's item that threatens
	// nothing (CR 405.2).
	var topHarmless uint64
	harmless := map[uuid.UUID]bool{}
	for _, e := range entries {
		if e.item == nil || e.controller == seat {
			continue
		}
		if e.item.EndsOnlyExpiredGoads() {
			harmless[e.id] = true
			continue
		}
		var alone answerWindow
		alone.readStackEntries(g, seat, []stackEntry{e})
		if !alone.matched.HasAny(savingAnswers) {
			topHarmless = max(topHarmless, e.item.Seq)
			harmless[e.id] = true
		}
	}
	w.readBuriedTargets(seat, entries, harmless)
	read := entries[:0:0]
	for _, e := range entries {
		if e.controller != seat && e.item != nil && e.item.Seq != 0 && e.item.Seq < topHarmless {
			var buried answerWindow
			buried.readStackEntries(g, seat, []stackEntry{e})
			w.matched |= buried.matched &^ savingAnswers
			w.oppItem = w.oppItem || buried.oppItem
			continue
		}
		read = append(read, e)
	}
	w.threats = read
	w.readStackEntries(g, seat, read)
}

// readStackEntries is readStack for the items whose threat counts now.
func (w *answerWindow) readStackEntries(g *game.Game, seat uuid.UUID, entries []stackEntry) {
	// onYou is what the items aimed at the seat itself match, kept apart
	// so protectOnlyYou can tell it from every other match (#7540).
	var onYou game.Answers
	// onPerms is what the items aimed at the seat's permanents match,
	// kept apart so sacOnlyTargets can tell it from every other match
	// (#7925).
	var onPerms game.Answers
	// onStack is what the items aimed at the seat's own stack items match,
	// kept apart so protectOnlyStack can tell it from every other match
	// (#8126).
	var onStack game.Answers
	defer func() {
		// #8243: `protect` matched by a sweep, or by an item aimed at the
		// seat or at its stack items.
		w.protectWide = w.protectWide || (w.matched | onYou | onStack).Has(game.AnswerProtect)
		w.sacOnlyTargets = onPerms.Has(game.AnswerSacOutlet) && !w.matched.Has(game.AnswerSacOutlet) && !onYou.Has(game.AnswerSacOutlet)
		w.matched |= onPerms
		elsewhere := w.matched.Has(game.AnswerProtect)
		w.protectOnlyYou = onYou.Has(game.AnswerProtect) && !elsewhere && !onStack.Has(game.AnswerProtect)
		w.protectOnlyStack = onStack.Has(game.AnswerProtect) && !elsewhere && !onYou.Has(game.AnswerProtect)
		w.matched |= onYou | onStack
	}()
	for _, e := range entries {
		if e.controller == seat {
			w.ownItem = true
			if w.ownItems == nil {
				w.ownItems = map[uuid.UUID]bool{}
			}
			w.ownItems[e.id] = true
			if e.item != nil {
				for _, r := range e.item.Targets {
					if r.Kind == game.TargetCard {
						if w.ownAims == nil {
							w.ownAims = map[uuid.UUID]bool{}
						}
						w.ownAims[r.ID] = true
					}
				}
			}
			continue
		}
		// #7228: the legacy "the goad ends" trigger ends nothing, and the
		// cards it lists are no target (CR 115.1).
		if e.item.EndsOnlyExpiredGoads() {
			continue
		}
		w.oppItem = true
		if e.spell() {
			w.matched |= game.AnswerRestrict | game.AnswerGraveyard
		}
		var targets []game.TargetRef
		if e.item != nil {
			targets = e.item.Targets
		}
		targeted := false
		yours := false
		// #8254: a trigger that counters the seat's spell or ability with
		// no target (ward, CR 702.21a; Vexing Bauble's "counter that
		// spell") is aimed at it as a Counterspell is (#8126).
		if id, ok := g.CounteredItemForEffect(e.item); ok {
			if it := g.StackMeta[id]; it != nil && it.Controller == seat {
				onStack |= game.AnswerProtect
				yours = true
			}
		}
		// harmless is read once, and only for an item that targets a
		// permanent the seat controls (#7357, target_on_permanent.go).
		harmless := sync.OnceValue(func() bool { return harmlessToItsTarget(g, e) })
		for _, r := range targets {
			switch r.Kind {
			case game.TargetPlayer:
				targeted = true
				if r.ID == seat {
					k := targetOnYouKinds(g, e)
					if reachesPastYou(g, e) {
						w.matched |= k
					} else {
						onYou |= k
					}
					yours = true
				}
			case game.TargetCard:
				targeted = true
				c := battlefieldCardByID(g, r.ID)
				if c != nil && c.Controller == seat && harmless() {
					// A redirect still moves it off you (#7416).
					yours = true
					continue
				}
				if w.targetedByOpp == nil {
					w.targetedByOpp = map[uuid.UUID]bool{}
				}
				w.targetedByOpp[r.ID] = true
				if c != nil {
					if c.Controller == seat {
						onPerms |= w.targetSavingKinds(g, e, c)
						if w.sacTargets == nil {
							w.sacTargets = map[uuid.UUID]bool{}
						}
						w.sacTargets[c.InstanceID] = true
						w.targetsYours = append(w.targetsYours, c)
						yours = true
						if c.IsCreature() {
							w.powerPump = true
						}
					}
				} else if it := g.StackMeta[r.ID]; it != nil && it.Controller == seat {
					onStack |= game.AnswerProtect
					yours = true
				} else if inAGraveyard(g, r.ID) {
					w.matched |= game.AnswerGraveyard
				}
			case game.TargetSelf:
				targeted = true
			}
		}
		if yours {
			if w.oppTargetsYours == nil {
				w.oppTargetsYours = map[uuid.UUID]bool{}
			}
			w.oppTargetsYours[e.id] = true
		}
		// #7704: a sweep that only exiles, bounces, shrinks or
		// sacrifices leaves `survive` out (survive_sweep.go).
		if !targeted && e.spell() && untargetedSpellReaches(g, seat, e) {
			kinds := sweepSavingKinds(spellSweeps(e))
			w.matched |= kinds
			w.sweepReach = w.sweepReach || kinds.Has(game.AnswerPump)
			w.surviveWide = w.surviveWide || kinds.Has(game.AnswerSurvive)
		}
		// #8243: a targeted item that also hits what it doesn't target
		// (Star of Extinction) matches no more than it did, but a save is
		// not read against its targets alone.
		if targeted {
			kinds := hitsBeyondTargets(g, seat, e)
			w.surviveWide = w.surviveWide || kinds.Has(game.AnswerSurvive)
			w.protectWide = w.protectWide || kinds.Has(game.AnswerProtect)
			w.sacBeyond = w.sacBeyond || kinds.Has(game.AnswerSacOutlet)
		}
		if e.item != nil && abilityReaches(g, seat, e.item) {
			kinds := sweepSavingKinds(abilitySweeps(g, e.item))
			w.matched |= kinds
			w.sweepReach = w.sweepReach || kinds.Has(game.AnswerPump)
			w.surviveWide = w.surviveWide || kinds.Has(game.AnswerSurvive)
		}
	}
}

// inAGraveyard reports whether the card with this id is in any player's
// graveyard: the target of a reanimation or regrowth item that exiling
// graveyards answers (the graveyard kind, Q5).
func inAGraveyard(g *game.Game, id uuid.UUID) bool {
	if id == uuid.Nil {
		return false
	}
	for _, p := range g.Seats {
		if p == nil || p.Graveyard == nil {
			continue
		}
		for i := range p.Graveyard.Cards {
			if p.Graveyard.Cards[i].InstanceID == id {
				return true
			}
		}
	}
	return false
}

// untargetedSpellReaches reports whether an opponent's spell with no
// target could reach what `seat` has (CR 115.10). An instant or sorcery
// could be a wipe, an edict or a steal, unless its declaration says it
// is not: only `value` and kinds that help its own controller's things
// (ownSideAnswers, #7375) for the modes it chose, or a sweep whose class
// holds nothing the seat controls. One that declares nothing reaches
// (#3555). A permanent spell does nothing while it is on the stack.
func untargetedSpellReaches(g *game.Game, seat uuid.UUID, e stackEntry) bool {
	c := e.card
	if c == nil {
		return true
	}
	if !c.IsInstant() && !c.IsSorcery() {
		return false
	}
	p := game.CardPurposeOfPtr(c)
	answers := p.Answers
	if e.item != nil {
		answers = castAnswersOf(p.Answers, game.ModeSpecFor(game.CatalogKey(*c)), e.item.Modes, nil)
	}
	if answers == game.AnswerValue {
		return false
	}
	if !p.Sweep.IsZero() {
		return sweepReaches(g, seat, p.Sweep.Matches)
	}
	// #8171: a declared body with no answers, whose text names no harm,
	// is the value it declares (Demonic Tutor, Harmonize, Explore).
	if answers == 0 && bodyOnlySpell(g, e, p) {
		return false
	}
	return answers == 0 || answers&^ownSideAnswers != 0
}

// ownSideAnswers are the kinds an untargeted spell can declare without
// reaching another player's things (#7375, the owner's decision of
// 2026-12-23): Flawless Maneuver, Heroic Intervention and Akroma's Will
// save or strengthen their caster's own permanents. `prevent` is left
// out: Comeuppance deals the damage it prevents back. `makes_blocker`
// (#7944) only puts creature tokens onto the battlefield (Secure the
// Wastes, Raise the Alarm), which takes nothing of anyone's: an
// opponent's token instant read as a possible wipe stopped you for every
// saving row you held.
const ownSideAnswers = game.AnswerProtect | game.AnswerSurvive |
	game.AnswerPump | game.AnswerCombatGrant | game.AnswerValue |
	game.AnswerMakesBlocker

// readCombat reads what a combat that involves `seat` lets each kind
// answer, by step. Beginning of combat has no case: no combat exists
// yet, and animate and combat_grant no longer match it on the seat's own
// turn (the owner's decision of 2026-10-31, #4734).
func (w *answerWindow) readCombat(g *game.Game, seat uuid.UUID) {
	if g.Battlefield == nil {
		return
	}
	if w.combatWaitsForStack(g, seat) {
		w.combatWaits = true
		return
	}
	switch g.Turn.Step {
	case game.StepDeclareAttackers:
		w.combatStep = true
		w.beforeBlocks = true
		attacked, attacking := false, false
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			if c.AttackingTarget == uuid.Nil {
				continue
			}
			if c.Controller == seat {
				attacking = true
				if w.ownAttackers == nil {
					w.ownAttackers = map[uuid.UUID]bool{}
				}
				w.ownAttackers[c.InstanceID] = true
			}
			if g.DefendingPlayerForAttackForEffect(c.AttackingTarget) == seat {
				attacked = true
			}
		}
		if attacked || attacking {
			// #7111 (the owner's decision of 2026-12-21): nothing of the
			// seat's is in danger from the combat before blockers are
			// declared, so the kinds that only save or trade away a
			// creature (sac_outlet, survive, protect, prevent) wait for
			// declare blockers, which matches them once a creature is
			// blocked or blocking (CR 509.2). A pump and a combat grant
			// still change the blocks.
			//
			// That holds whatever is on the stack. The seat's own items
			// never threaten it (#7166), and an opponent's item matches
			// what it threatens through readStack, so one that threatens
			// nothing of the seat's is no more a danger than an empty
			// stack (#7229, the owner's decision of 2026-12-22).
			// combatPrevent stays unset with them: a fog answers the
			// combat alone (#7251), never the item beside it.
			w.matched |= (savingAnswers | game.AnswerCombatGrant) &^ beforeBlocksIdle
		}
		if attacking {
			w.powerPump = true
		}
		if attacked {
			w.matched |= game.AnswerAnimate | game.AnswerMakesBlocker
		}
	case game.StepDeclareBlockers, game.StepFirstStrikeDamage:
		w.combatStep = true
		// #8347: after first-strike damage, only a creature still to deal
		// regular damage can hurt anything (CR 510.4), so a creature of
		// the seat's counts below only while it is in danger or can still
		// deal damage itself. #8356: in either step, a creature is in
		// danger only while what it fights could deal it lethal damage
		// (Game.CombatCouldBeLethalForEffect).
		fs := g.Turn.Step == game.StepFirstStrikeDamage
		// fighting is set by a creature of the seat's a pump or a combat
		// grant still changes something for: every one blocking or
		// attacking in declare blockers, and after first-strike damage one
		// in danger or still to deal damage.
		var blocking, blocked, fighting, unblockedAtYou, atCreature bool
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			risk, live := true, true
			if c.Controller == seat && (c.BlockingTarget != uuid.Nil || c.AttackingTarget != uuid.Nil) {
				// #8356: in danger only while what it fights could deal it
				// lethal damage, in either step.
				risk = g.CombatCouldBeLethalForEffect(c.InstanceID)
				if fs {
					live = g.DealsRegularCombatDamageForEffect(c.InstanceID)
				}
			}
			if c.Controller == seat && (c.BlockingTarget != uuid.Nil || c.AttackingTarget != uuid.Nil) && (risk || live) {
				fighting = true
			}
			if c.Controller == seat && c.BlockingTarget != uuid.Nil && risk {
				blocking = true
			}
			if c.AttackingTarget == uuid.Nil {
				continue
			}
			if c.Controller == seat {
				if g.BlockedAttackerForEffect(c.InstanceID) {
					// ownBlocked is every blocked attacker of the seat's,
					// in danger or not: owner answer 4 and the Ballista
					// rule (outsideDamageVerdict) read it as before.
					blocked = blocked || risk
					if w.ownBlocked == nil {
						w.ownBlocked = map[uuid.UUID]bool{}
					}
					w.ownBlocked[c.InstanceID] = true
				} else if g.UnblockedAttackerForEffect(c.InstanceID) {
					w.ownUnblocked = true
					if w.ownUnblockedAttackers == nil {
						w.ownUnblockedAttackers = map[uuid.UUID]bool{}
					}
					w.ownUnblockedAttackers[c.InstanceID] = true
				}
			}
			if g.DefendingPlayerForAttackForEffect(c.AttackingTarget) == seat && g.UnblockedAttackerForEffect(c.InstanceID) &&
				(!fs || g.DealsRegularCombatDamageForEffect(c.InstanceID)) {
				unblockedAtYou = true
				if c.AttackingTarget == seat {
					w.unblockedAtPlayer = true
				} else if at := battlefieldCardByID(g, c.AttackingTarget); at == nil || at.IsCreature() {
					// A planeswalker that is a creature too is saved by
					// whatever saves a creature.
					atCreature = true
				} else {
					w.unblockedAtPermanent = true
				}
			}
		}
		// #7261: an unblocked attacker is dealt no combat damage (CR
		// 510.1b), so prevent waits for a creature of the seat's that is
		// blocking or blocked, as protect, survive and sac_outlet do. A
		// pump or a combat grant on it still adds damage.
		if blocking || blocked {
			w.matched |= game.AnswerProtect | game.AnswerSurvive | game.AnswerSacOutlet | game.AnswerPrevent
		}
		if fighting {
			w.matched |= game.AnswerPump | game.AnswerCombatGrant
			w.powerPump = true
		}
		if unblockedAtYou {
			w.matched |= game.AnswerProtect | game.AnswerPrevent
			w.protectUnblocked = !blocking && !blocked && !atCreature
		}
		// fog1-1 (#7251) and pass13-1 (#7261): a combat fog follows the
		// prevent match above, so it waits on your own unblocked attack too.
		w.combatPrevent = blocking || blocked || unblockedAtYou
		w.seatFight = seatFight(g, seat)
		for i := range g.Battlefield.Cards {
			if c := &g.Battlefield.Cards[i]; w.active && c.Controller == seat && w.seatFight[c.InstanceID] {
				if w.ownFight == nil {
					w.ownFight = map[uuid.UUID]bool{}
				}
				w.ownFight[c.InstanceID] = true
			}
		}
	}
}

// seatFight is answerWindow.seatFight for `seat`: the creatures in a
// fight that involves it, once blockers are declared (CR 509.1h). Nil
// when there are none.
func seatFight(g *game.Game, seat uuid.UUID) map[uuid.UUID]bool {
	var fight map[uuid.UUID]bool
	add := func(id uuid.UUID) {
		if fight == nil {
			fight = map[uuid.UUID]bool{}
		}
		fight[id] = true
	}
	// The seat's attackers, and every creature attacking the seat, a
	// planeswalker it controls or a battle it protects (CR 506.3).
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.AttackingTarget == uuid.Nil {
			continue
		}
		if c.Controller == seat || g.DefendingPlayerForAttackForEffect(c.AttackingTarget) == seat {
			add(c.InstanceID)
		}
	}
	// The seat's blockers and what they block, and every creature
	// blocking one of the attackers above.
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		for _, attacker := range c.BlockedAttackers() {
			if c.Controller == seat {
				add(c.InstanceID)
				add(attacker)
			} else if fight[attacker] {
				add(c.InstanceID)
			}
		}
	}
	return fight
}

// combatTargetVerdict is #7132: in the declare blockers and first-strike
// damage steps, a move that carries no verdict of its own (an undeclared
// row, or one that declares remove) matches when it targets a creature in
// a fight that involves the seat (seatFight). Labyrinth of Skophos
// removing an attacker from combat, a Righteous Blow or a Kjeldoran
// Javelineer on a blocker: the first-strike damage step is the last
// window before regular combat damage (CR 510.4), and nothing else there
// holds a move that carries no match. A move with a verdict keeps it: a
// row that declares its kinds is judged by them (Q2).
//
// A move that declares remove and targets only the seat's own unblocked
// attackers gets false (passaudit10): an unblocked attacker is dealt no
// combat damage (CR 510.1a), so there is nothing to save it from, and
// removing it only takes its damage away. A move that declares nothing
// keeps the match there, since it could be a pump, which is a play on an
// unblocked attacker (ADR 0009's #7261 amendment).
//
// On the seat's own turn, a target of its own in the fight that the row's
// declared clause only deals damage to (damageOnlyClause) doesn't match
// either, and a move with only such targets gets false (#7457): Walking
// Ballista's ping at the seat's own attacker only brings it closer to
// dying.
func (w *answerWindow) combatTargetVerdict(targets []game.TargetRef, slots *game.TargetPurposes, an pickedUnder, removes bool, v *bool) *bool {
	// #7590: the same reading of a move with no verdict, in the seat's
	// own upkeep, at an opponent's draw punisher.
	if pv := w.drawPunisherVerdict(targets, slots, an, v); pv != v {
		return pv
	}
	if v != nil || len(w.seatFight) == 0 {
		return v
	}
	ownOnly := false
	for _, r := range targets {
		if r.Kind != game.TargetCard || !w.seatFight[r.ID] {
			continue
		}
		if (removes && w.ownUnblockedAttackers[r.ID]) || (w.ownFight[r.ID] && damageOnlyClause(slots, r.Slot)) {
			ownOnly = true
			continue
		}
		yes := true
		return &yes
	}
	if ownOnly {
		no := false
		return &no
	}
	return v
}

// damageOnlyClause reports whether the declared purpose of target clause
// `slot` deals damage to its pick and does nothing else to it
// (effects.DamageToTarget and its X, per-tapped and cast-MV forms). An
// undeclared clause is not: it could be a pump.
func damageOnlyClause(slots *game.TargetPurposes, slot int) bool {
	for _, t := range slots.List() {
		if t.Slot != slot {
			continue
		}
		if t.Damage <= 0 && !t.DamageIsX && t.DamagePerTapped <= 0 && !t.DamageIsCastMV {
			return false
		}
		t.Slot, t.Damage, t.DamageIsX, t.DamagePerTapped, t.DamageIsCastMV = 0, 0, false, 0, false
		return reflect.DeepEqual(t, game.TargetPurpose{})
	}
	return false
}

// outsideDamageVerdict is #7457 (the owner's delegated decision of
// 2026-12-23): in the seat's own declare blockers and first-strike damage
// steps, an activated row that only deals damage and declares no answer
// kind (Walking Ballista's ping) is no response when it targets nothing in
// the fight. A ping at a player or at a creature outside the fight is as
// good in the second main phase. `v` is combatTargetVerdict's, which has
// already answered for a target in the fight. It keeps no verdict, and so
// the stop, where waiting could cost something:
//
//   - an opposing creature is in the fight. Killing a creature outside it
//     that pumps the blocker, or the player who controls it (CR 800.4a),
//     changes the combat, and the per-source cap can leave the ping at the
//     blocker itself off the list;
//   - the row's source has been blocked, and its counters could die with
//     it;
//   - an opponent's item is on the stack, which could take the source or
//     save what the ping would kill;
//   - the row sacrifices another permanent, which the fight could kill.
func (w *answerWindow) outsideDamageVerdict(p game.Purpose, source *game.Card, sacrifices bool, v *bool) *bool {
	if v != nil || !w.active || len(w.seatFight) == 0 || len(w.seatFight) != len(w.ownFight) ||
		w.oppItem || sacrifices || w.ownBlocked[source.InstanceID] || !damageOnlyRow(p) {
		return v
	}
	no := false
	return &no
}

// damageOnlyRow reports whether a row declares target clauses that only
// deal damage and nothing else, no answer kind included.
func damageOnlyRow(p game.Purpose) bool {
	list := p.Targets.List()
	for _, t := range list {
		if !damageOnlyClause(p.Targets, t.Slot) {
			return false
		}
	}
	// Damage to a player it doesn't target (#7313) is still only damage.
	p.Targets, p.DamagesUntargetedPlayer, p.HitsUntargetedPermanents = nil, false, false
	return len(list) > 0 && reflect.DeepEqual(p, game.Purpose{})
}

// verdict is Move.AnswersNow for a move whose announcement declares
// `answers`: nil for a move that keeps today's class, else whether one
// of its answers matches the window. targetsStack is the announcement's
// counter half; self is owner answer 4's creature, nil when the move
// does not sacrifice a creature on the battlefield as its own cost.
// gaveUp is the permanents the move's payment gives up, for
// sacPaymentNarrow (#7925).
//
// At the seat's own beginning of combat with no opponent's item on the
// stack, a move that declares animate or combat_grant and matches nothing
// else carries no verdict (ownBeginCombat), not false: false would end a
// ticked step's stop under "only when I can do something", which the
// owner kept (2026-10-31, #4734).
func (w *answerWindow) verdict(answers game.Answers, targetsStack bool, self *game.Card, gaveUp ...[]uuid.UUID) *bool {
	return w.verdictMatching(w.sacPaymentNarrow(w.matched, gaveUp...), answers, targetsStack, self)
}

// activationVerdict is verdict for an activated row, which narrows the
// pump kind for a row whose pump raises only power (powerOnlyPump,
// #7077): there `pump` matches only where w.powerPump holds. It narrows
// the combat_grant kind for a row whose grant is only "this creature
// can't be blocked" (evasionOnlyGrant, #7109): there `combat_grant`
// matches only in the declare attackers step while the row's source is
// attacking. A row declaring ForcesOpponentsAttack (Bident of Thassa,
// #7164) matches `combat_grant` only at an opponent's beginning of
// combat while that player has a creature that could attack
// (forcedAttack): on its controller's own turn, and once attackers are
// declared, the requirement does nothing. A row declaring ExtraCombat
// (Najeela, the Blade-Blossom, #7311) matches `combat_grant` only on the
// seat's own turn: in an opponent's combat only that opponent's
// creatures attack (CR 506.2), and the extra combat phase is theirs. A grant of fight keywords to
// its own creature (selfFightGrant, #7278) matches `combat_grant` only
// while that creature is attacking or blocking. A grant to its own creature of
// keywords that only change how blockers are declared (declarationOnlyGrant,
// passaudit12: flying, menace, vigilance) matches no `combat_grant`
// once blockers are declared. A power-only pump of its own creature (selfCreaturePump,
// #7194) matches only while that creature fights (powerCounts), and so
// does a self pump that adds only power and fight keywords
// (selfFightPump, #7280). A row
// whose only pump is +1/+1 counters on its own creature (selfCountersPump:
// adapt, monstrosity) matches only while that creature fights, or while
// an opponent's item could sweep it (sweepReach). Every other row is
// verdict's. source is the row's card, and printer the card whose text
// prints the row (rowPrinter), nil when that isn't known. gaveUp is the
// permanents the move's payment gives up (sacPaymentNarrow, #7925).
func (w *answerWindow) activationVerdict(p game.Purpose, targetsStack bool, source, printer, self *game.Card, gaveUp ...[]uuid.UUID) *bool {
	matched := w.sacPaymentNarrow(w.playerProtectNarrow(w.narrowPrevent(w.matched, p.PreventsCombatDamageOnly, p.PreventsOnlyDamageToYou), printer), gaveUp...)
	if p.Answers.Has(game.AnswerPump) && (powerOnlyPump(p) || selfFightPump(p, source)) {
		matched &^= game.AnswerPump
		if w.powerPump && (!selfCreaturePump(p, source) || w.powerCounts(source)) {
			matched |= game.AnswerPump
		}
	}
	if p.Answers.Has(game.AnswerPump) && selfCountersPump(p, source) {
		matched &^= game.AnswerPump
		if w.sweepReach || w.powerCounts(source) {
			matched |= game.AnswerPump
		}
	}
	if p.Answers.Has(game.AnswerCombatGrant) && evasionOnlyGrant(p) {
		matched &^= game.AnswerCombatGrant
		if w.beforeBlocks && source != nil && source.AttackingTarget != uuid.Nil {
			matched |= game.AnswerCombatGrant
		}
	}
	if p.Answers.Has(game.AnswerCombatGrant) && selfFightGrant(p, source) && !inFight(source) {
		matched &^= game.AnswerCombatGrant
	}
	if p.Answers.Has(game.AnswerCombatGrant) && w.combatStep && !w.beforeBlocks && declarationOnlyGrant(p, source) {
		matched &^= game.AnswerCombatGrant
	}
	if p.Answers.Has(game.AnswerCombatGrant) && p.ForcesOpponentsAttack {
		matched &^= game.AnswerCombatGrant
		if w.forcedAttack {
			matched |= game.AnswerCombatGrant
		}
	}
	if p.Answers.Has(game.AnswerCombatGrant) && p.ExtraCombat > 0 && !w.active {
		matched &^= game.AnswerCombatGrant
	}
	if p.Answers.Has(game.AnswerSurvive) && p.Saves != nil && !w.surviveWide && !w.savesATarget(p.Saves, source) {
		matched &^= game.AnswerSurvive
	}
	if p.SurvivesSourceOnly && !w.savesItsSource(source, gaveUp...) {
		if !w.surviveWide {
			matched &^= game.AnswerSurvive
		}
		if !w.protectWide {
			matched &^= game.AnswerProtect
		}
	}
	// #10011: a cast ban matches only where it can stop a spell to come.
	matched = w.castBanNarrow(matched, p.Answers, p.CastBan)
	return w.verdictMatching(matched, p.Answers, targetsStack, self)
}

// combatOnlyPrevent narrows `prevent` in matched for a move whose every
// prevention is of combat damage (#7251): it matches only where a combat
// that involves the seat makes `prevent` match (combatPrevent), never
// from an item on the stack. A fog answers no wipe, removal, edict or
// burn: combat damage is dealt only in the combat damage step (CR 510.1,
// 615). Every other kind in matched is left as it is.
func (w *answerWindow) combatOnlyPrevent(matched game.Answers, combatOnly bool) game.Answers {
	if !combatOnly {
		return matched
	}
	matched &^= game.AnswerPrevent
	if w.combatPrevent {
		matched |= game.AnswerPrevent
	}
	return matched
}

// activeCanAttack reports whether an active player controls a creature
// that could be declared as an attacker (#7164): untapped, without
// defender, and not summoning sick (CR 302.6, 508.1a). It reads no
// attack restriction or tax beyond those, so it can stop the seat for a
// creature that turns out unable to attack, never miss one that can.
func activeCanAttack(g *game.Game) bool {
	if g.Battlefield == nil {
		return false
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if isActiveSeat(g, c.Controller) && c.IsCreature() && !c.Tapped && !game.HasKeyword(c, "defender") && !game.HasSummoningSickness(c) {
			return true
		}
	}
	return false
}

// selfCreaturePump reports whether a row's declared pump is of its own
// creature alone (#7194): a self pump, with no team pump, on a source
// that is a creature or a Vehicle (ownBody). Firebreathing ("{R}: This
// creature gets +1/+0") is one, and so is Vibranium Mining Mech's "{2}:
// This Vehicle gets +1/+0" (#7395). A self pump on any other source that
// isn't a creature (an artifact row, an Equipment) is left alone: what
// it pumps isn't the source.
func selfCreaturePump(p game.Purpose, source *game.Card) bool {
	return p.Pump != nil && p.TeamPump == nil && ownBody(source)
}

// ownBody reports whether a row's source is the body its self pump
// fights with: a creature, or a Vehicle (#7395), which is no creature
// until it is crewed (CR 301.7) and can attack or block only then. Its
// own rows ("This Vehicle gains lifelink") change only a fight it is in,
// as a creature's do.
func ownBody(source *game.Card) bool {
	return source != nil && (source.IsCreature() || source.HasSubtype("Vehicle"))
}

// declarationOnlyGrant reports whether a row's declared grant is one or
// more keywords for its own creature that only matter as attackers or
// blockers are declared (declarationKeywords): Migloz, Maze Crusher's
// "gains vigilance and menace", Olivia's Dragoon's flying. A self grant
// (no team pump, no targeted pump) on a creature, with no power,
// toughness, counters or blocking clause. Blocks are checked as blockers
// are declared (CR 509.1b) and a blocked creature stays blocked (CR
// 509.1h), so in the declare blockers and first-strike damage steps such
// a grant changes nothing (passaudit12).
func declarationOnlyGrant(p game.Purpose, source *game.Card) bool {
	if !selfCreaturePump(p, source) || len(p.Pump.Keywords) == 0 {
		return false
	}
	if p.Pump.Power != 0 || p.Pump.Toughness != 0 || p.Pump.CantBlock {
		return false
	}
	if p.TeamCounters != 0 || p.SourceCounters != 0 || p.EnteringCounters != 0 {
		return false
	}
	for _, t := range p.Targets.List() {
		if t.Pump != nil || t.PumpPowerIsX || t.PumpToughnessIsX {
			return false
		}
	}
	for _, k := range p.Pump.Keywords {
		if !declarationKeywords[k] {
			return false
		}
	}
	return true
}

// declarationKeywords are the keywords declarationOnlyGrant reads as
// mattering only while attackers or blockers are declared: the evasion
// and blocking keywords, and vigilance, which only keeps an attacker
// untapped as it is declared. Haste is not one: it also lets a creature
// use a {T} ability.
var declarationKeywords = map[string]bool{
	"flying": true, "reach": true, "menace": true, "fear": true,
	"intimidate": true, "shadow": true, "horsemanship": true,
	"skulk": true, "vigilance": true,
}

// selfCountersPump reports whether a row's only pump is +1/+1 counters on
// its own creature (#7227): adapt ("{1}{U}: Adapt 1"), monstrosity, or
// "put a +1/+1 counter on this creature", declared as SourceCounters with
// no pump until end of turn, no team pump or team counters, and no
// targeted pump, on a source that is a creature or a Vehicle (ownBody,
// #7395: Dreadmobile). Counters on a creature
// at home change no combat: unlike a team pump, the row helps only the
// creature that carries them, and only while it attacks, blocks, is
// targeted, or could be swept.
func selfCountersPump(p game.Purpose, source *game.Card) bool {
	if p.SourceCounters <= 0 || p.Pump != nil || p.TeamPump != nil || p.TeamCounters != 0 {
		return false
	}
	if !ownBody(source) {
		return false
	}
	for _, t := range p.Targets.List() {
		if t.Pump != nil || t.PumpPowerIsX || t.PumpToughnessIsX {
			return false
		}
	}
	return true
}

// powerCounts reports whether more power on this one creature can change
// anything in the window (#7194): it is attacking or blocking in a step
// where combat counts (as powerPump reads for any of the seat's
// creatures), or an opponent's item on the stack targets it (a fight, or
// "target creature with power N or less", CR 608.2b). A +1/+0 on a
// creature at home changes no combat.
func (w *answerWindow) powerCounts(c *game.Card) bool {
	if w.targetedByOpp[c.InstanceID] {
		return true
	}
	return w.combatStep && (c.AttackingTarget != uuid.Nil || c.BlockingTarget != uuid.Nil)
}

// selfFightGrant reports whether a row's declared grant is one or more
// keywords for its own creature that change only a fight that creature
// is in (#7278): "{G}: This creature gains banding", trample, fear,
// first strike. A self grant (no team pump, no targeted pump) on a
// creature, with no power, toughness, counters or blocking clause, whose
// keywords are all outside fightGrantKeepers. Such a grant decides
// nothing for a creature that is neither attacking nor blocking: a
// potential blocker can take it once blockers are declared, and an
// evasion keyword is checked only against its own attack (CR 509.1b).
func selfFightGrant(p game.Purpose, source *game.Card) bool {
	if !selfCreaturePump(p, source) || len(p.Pump.Keywords) == 0 {
		return false
	}
	if p.Pump.Power != 0 || p.Pump.Toughness != 0 || p.Pump.CantBeBlocked || p.Pump.CantBlock {
		return false
	}
	if p.TeamCounters != 0 || p.SourceCounters != 0 || p.EnteringCounters != 0 {
		return false
	}
	for _, t := range p.Targets.List() {
		if t.Pump != nil || t.PumpPowerIsX || t.PumpToughnessIsX {
			return false
		}
	}
	for _, k := range p.Pump.Keywords {
		if fightGrantKeepers[k] || strings.HasPrefix(k, "protection") || strings.HasPrefix(k, "ward") {
			return false
		}
	}
	return true
}

// fightGrantKeepers are the keywords selfFightGrant leaves alone: flying
// and reach let a creature at home block an attacker it couldn't (CR
// 509.1b), and the protective ones save it from what isn't combat.
var fightGrantKeepers = map[string]bool{
	"flying": true, "reach": true, "protection": true, "hexproof": true,
	"shroud": true, "indestructible": true, "ward": true,
}

// inFight reports whether the creature is attacking or blocking.
func inFight(c *game.Card) bool {
	return c != nil && (c.AttackingTarget != uuid.Nil || c.BlockingTarget != uuid.Nil)
}

// evasionOnlyGrant reports whether a row's declared grant is "this
// creature can't be blocked" and nothing else (Ghostly Pilferer, #7109):
// a pump of its own source with CantBeBlocked and no power, toughness,
// keyword or counters, no team pump, and no targeted pump. Such a grant
// changes a fight only while its creature is attacking and blockers are
// not yet declared (CR 509.1b, 509.1h): not after blocks, and not on a
// creature that isn't attacking.
func evasionOnlyGrant(p game.Purpose) bool {
	if p.Pump == nil || !p.Pump.CantBeBlocked || p.TeamPump != nil {
		return false
	}
	if p.Pump.Power != 0 || p.Pump.Toughness != 0 || len(p.Pump.Keywords) > 0 || p.Pump.CantBlock {
		return false
	}
	if p.TeamCounters != 0 || p.SourceCounters != 0 || p.EnteringCounters != 0 {
		return false
	}
	for _, t := range p.Targets.List() {
		if t.Pump != nil || t.PumpPowerIsX || t.PumpToughnessIsX {
			return false
		}
	}
	return true
}

// targetedEvasionOnly reports whether a statement's purpose is "target
// creature can't be blocked this turn" and nothing else (#7391): it
// declares no kind or only combat_grant, at least one target clause,
// every target clause effects.CantBeBlockedUntilEOT(slot, 0, 0) (a
// benefit until end of turn whose pump is CantBeBlocked alone), and no
// other field. Thassa, God of the Sea's "{1}{U}: Target creature you
// control can't be blocked this turn", Rogue's Passage and Infiltrate are
// such. A clause with power, toughness or a keyword beside the evasion
// (Taigam's Strike) is a pump too and is left to its kinds.
func targetedEvasionOnly(p game.Purpose) bool {
	if p.Answers != 0 && p.Answers != game.AnswerCombatGrant {
		return false
	}
	list := p.Targets.List()
	if len(list) == 0 {
		return false
	}
	for _, t := range list {
		if t.Pump == nil || !reflect.DeepEqual(*t.Pump, game.Pump{CantBeBlocked: true}) {
			return false
		}
		rest := t
		rest.Pump = nil
		if !reflect.DeepEqual(rest, game.TargetPurpose{Slot: t.Slot, UntilEndOfTurn: game.TargetBenefit}) {
			return false
		}
	}
	rest := p
	rest.Answers, rest.Targets = 0, nil
	return reflect.DeepEqual(rest, game.Purpose{})
}

// targetedEvasionVerdict is #7391: v for a move whose purpose p is not
// targetedEvasionOnly, or that gives up a permanent as a cost
// (sacrifices, whose outlet keeps its own match). Otherwise whether it
// targets one of the seat's attackers in the declare attackers step:
// evasion is checked as blockers are declared (CR 509.1b) and a blocked
// creature stays blocked (CR 509.1h), so the grant changes nothing
// after blocks, on a creature that isn't attacking, in an attack on the
// seat, or under an opponent's item outside that step. With only the
// seat's own items on the stack it is false too: the seat gets priority
// again in the step once they resolve (CR 117.3b), and its own items
// never threaten it. At the seat's own
// beginning of combat with no opponent's item on the stack it keeps no
// verdict (ownBeginCombat, the owner's decision of 2026-10-31, #4734).
func (w *answerWindow) targetedEvasionVerdict(p game.Purpose, targets []game.TargetRef, sacrifices bool, v *bool) *bool {
	if sacrifices || !targetedEvasionOnly(p) {
		return v
	}
	if w.ownBeginCombat {
		return nil
	}
	now := false
	if w.ownItem && !w.oppItem {
		return &now
	}
	for _, r := range targets {
		if r.Kind == game.TargetCard && w.ownAttackers[r.ID] {
			now = true
		}
	}
	return &now
}

// selfFightPump reports whether a row's declared pump is of its own
// creature (selfCreaturePump) and adds only power and keywords that
// change nothing but combat damage (fightDamageKeywords, #7280): Fault
// Riders' "+2/+0 and gains first strike", Slaughter-Priest of Mogis'
// "gains first strike". No toughness, evasion, counters or targeted pump
// beside it. Such keywords on a creature at home change no combat and
// save it from no wipe or edict, as +N/+0 doesn't, so the row matches
// only while its creature fights or is targeted (powerCounts). A pump
// with any other keyword (flying, reach, haste, vigilance, protection,
// hexproof) keeps every window.
func selfFightPump(p game.Purpose, source *game.Card) bool {
	if !selfCreaturePump(p, source) || len(p.Pump.Keywords) == 0 {
		return false
	}
	if p.Pump.Toughness > 0 || p.Pump.CantBeBlocked || p.Pump.CantBlock {
		return false
	}
	if p.TeamCounters != 0 || p.SourceCounters != 0 || p.EnteringCounters != 0 {
		return false
	}
	for _, t := range p.Targets.List() {
		if t.Pump != nil || t.PumpPowerIsX || t.PumpToughnessIsX {
			return false
		}
	}
	for _, k := range p.Pump.Keywords {
		if !fightDamageKeywords[k] {
			return false
		}
	}
	return true
}

// fightDamageKeywords are the keywords selfFightPump reads as changing
// only combat damage or the damage of a fight: first strike and double
// strike (CR 702.7b, 702.4b), trample (CR 702.19b), menace (CR 702.111b),
// deathtouch (CR 702.2b) and lifelink (CR 702.15b).
var fightDamageKeywords = map[string]bool{
	"first strike": true, "double strike": true, "trample": true,
	"menace": true, "deathtouch": true, "lifelink": true,
}

// powerOnlyPump reports whether a row's declared pump raises power and
// nothing else: a self or team pump with no toughness, keyword or
// evasion, no +1/+1 counters, and no targeted pump beside it (a targeted
// row keeps its windows). Lethal damage and a toughness of 0 read
// toughness (CR 704.5f, 704.5g), and destroy, exile and sacrifice read
// neither, so such a pump saves nothing from a threat.
func powerOnlyPump(p game.Purpose) bool {
	if p.TeamCounters != 0 || p.SourceCounters != 0 || p.EnteringCounters != 0 {
		return false
	}
	for _, t := range p.Targets.List() {
		if t.Pump != nil || t.PumpPowerIsX || t.PumpToughnessIsX {
			return false
		}
	}
	power := false
	for _, pump := range []*game.Pump{p.Pump, p.TeamPump} {
		if pump == nil {
			continue
		}
		if pump.Toughness > 0 || len(pump.Keywords) > 0 || pump.CantBeBlocked {
			return false
		}
		if pump.Power > 0 {
			power = true
		}
	}
	return power
}

// verdictMatching is verdict against a given set of matched kinds.
func (w *answerWindow) verdictMatching(matched, answers game.Answers, targetsStack bool, self *game.Card) *bool {
	// #10010: under an opponent's ability that does nothing to the seat.
	if v, ok := w.removeOnlyVerdict(matched, answers, targetsStack, self); ok {
		return v
	}
	if answers == 0 || answers == game.AnswerValue || answers.HasAny(game.AnswerRemove) {
		return nil
	}
	now := answers.HasAny(matched) || (targetsStack && w.oppItem) || w.selfSacrificeMatches(self)
	if !now && w.ownBeginCombat && answers.HasAny(game.AnswerCombatGrant|game.AnswerAnimate) {
		return nil
	}
	return &now
}

// selfSacrificeMatches is owner answer 4 (ADR 0142): the creature a
// "Sacrifice this creature: …" move gives up is a target of an
// opponent's item, is blocking where combat counts, or is attacking and
// blocked. An attacker nobody has blocked is dealt no combat damage (CR
// 510.1b), so before blocks and once unblocked it has nothing to be saved
// from (#7300, the owner's decision of 2026-12-22), as #7111 and #7261
// read the saving kinds.
func (w *answerWindow) selfSacrificeMatches(self *game.Card) bool {
	if self == nil {
		return false
	}
	if w.targetedByOpp[self.InstanceID] {
		return true
	}
	return w.ownBlocked[self.InstanceID] || (w.combatStep && self.BlockingTarget != uuid.Nil)
}

// selfSacrificed is owner answer 4's creature for a move: its source,
// when the move sacrifices it as a cost and it is a creature on the
// battlefield. Nil otherwise.
func selfSacrificed(source *game.Card, zone game.ZoneKind, sacrificesSelf bool) *game.Card {
	if !sacrificesSelf || source == nil || zone != game.ZoneBattlefield || !source.IsCreature() {
		return nil
	}
	return source
}

// castAnswersNow is a cast announcement's AnswersNow. card is the
// spell's card (playerProtectNarrow reads its text). A cast whose costs
// give up a creature is a sacrifice outlet beside whatever it declares
// (castValueOnly's rule, ADR 0142 owner answer 4); one that declares
// nothing, or exactly `value`, keeps today's class.
//
// draws is whether the announcement draws its controller cards
// (castDraws): at an opponent's empty end step such a cast matches
// whatever else it declares (#6965).
//
// blockersFromCombat is whether every creature token the announcement
// declares is counted by a combat (castBlockersFromCombat, #8052): such
// a cast makes nothing at an empty end step, so #6860's match there is
// not its.
//
// combatOnly is whether every prevention the announcement declares is of
// combat damage alone (castPreventsCombatOnly, #7251), and youOnly
// whether every one is of damage to its caster (castPreventsYouOnly,
// #7313).
//
// manaOnly is whether the announcement does nothing but add mana
// (castManaOnly, #7417): false where that mana is lost unused (manaIdle).
// It and ownCombatValueVerdict are the only verdicts a `value` cast gets.
func (w *answerWindow) castAnswersNow(g *game.Game, card *game.Card, answers game.Answers, targetsStack, draws, blockersFromCombat, combatOnly, youOnly, manaOnly bool, costIDs ...[]uuid.UUID) *bool {
	if manaOnly && w.manaIdle && !givesUpCreature(g, costIDs...) {
		now := false
		return &now
	}
	if answers != 0 && answers != game.AnswerValue && givesUpCreature(g, costIDs...) {
		answers |= game.AnswerSacOutlet
	}
	// #6860: an opponent's empty end step is the window a flash creature
	// or an instant-speed token maker is held for, so its cast matches
	// there, as #2877 kept a value instant stopping you there.
	// #6965: and an instant that draws cards (Intellectual Offering),
	// whatever else it declares: the last window before your own turn,
	// where a careful player casts a draw spell they held up. A
	// value-only or undeclared cast already stops there (#2877), so this
	// only reaches a draw that also declares another kind.
	// #8052: not a token maker whose tokens are counted by a combat
	// (Arachnogenesis, Galadhrim Ambush): nothing attacks in an end step
	// and no combat damage is left in the turn (CR 511.1, 513.1), so it
	// makes none there, and its other kinds decide.
	if w.oppEndEmpty && ((answers.HasAny(game.AnswerMakesBlocker) && !blockersFromCombat) || (draws && answers != 0 && answers != game.AnswerValue)) {
		now := true
		return &now
	}
	matched := w.playerProtectNarrow(w.narrowPrevent(w.matched, combatOnly, youOnly), card)
	if card != nil {
		// #10011: a cast ban matches only where it can stop a spell to come.
		matched = w.castBanNarrow(matched, answers, game.CardPurposeOfPtr(card).CastBan)
	}
	return w.searchPunisherVerdict(card, w.verdictMatching(matched, answers, targetsStack, nil))
}

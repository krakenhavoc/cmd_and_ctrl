// #1307 — what smart autopass counts as "something to do", and which
// windows it asks in.
//
// Before this module the whole question was `legal_moves.some(m =>
// m.kind !== "pass")`. That counted a mana ability as a response, so
// any untapped land held the window and smart autopass almost never
// skipped anything. It was also only asked on ticked steps: an
// opponent's spell always stopped you, whether or not you could
// answer it, and an unticked step always passed, even with a
// counterspell in hand.
//
// Two questions now, over the same server-enumerated move list:
//
//   hasResponse — could the viewer answer what is happening? Counters,
//     instants, targeted abilities, untargeted abilities, turning a
//     face-down creature face up and the other special actions, each
//     one a category the player can switch off. Mana and land never
//     count, and untargeted abilities are off by default (#2853). So is
//     a value instant (Opt, Brainstorm) on an opponent's stack item
//     (#2877), and so are foretell, suspend, plot and unlock (#2861).
//   hasPlay — is there anything to do on a step the player ticked?
//     A response, or a land, a sorcery-speed cast, a declaration.
//
// Both read the combat window (#2871): crewing a Vehicle, animating a
// manland or granting flying is a response there and nowhere else.
//
// and one about the moment: keyWindow says whether the cursor is in a
// window where a response is worth stopping for even without a tick.
// ADR 0009, amendment #1307.
//
// #4734 (ADR 0009's amendment of 2026-10-30): a held answer counts only
// when it can answer what is happening. The server says so on each cast,
// activation and mana move that declares what it answers (ADR 0142) as
// `answers_now`, and classifyMove reads that first: true is a response,
// false is neither a response nor a play outside the sorcery window,
// absent is classed exactly as before. Neither this module nor the
// decision works out a threat, a combat or a window from the view.
//
// Pure functions over the frame. The decision lives in
// autopassDecision.ts; this module only answers questions.

import type { GameView, LegalMoveView } from "./protocol";
import { attackersDefendedBy } from "./attackTargets";
import {
  attackSettled,
  combatWindowHeld,
  hasDeclaredAttackers,
  owesBlockDecision,
} from "./priority";
import { ownsEveryStackItem } from "./holdPriority";
import { hasPriority, isMainPhase, stackEmpty } from "./timing";
import { isActivePlayer } from "./turnSeats";

// MoveClass is what a move means to autopass.
//   none        — pass, mana (but see ability), and an activation of a
//                 permanent another player controls (ADR 0106 §1):
//                 never a reason to hold.
//   play        — a land, or a cast / activation in the viewer's own
//                 sorcery window. Only ever counts on a ticked step.
//   counter     — a cast or activation that targets the stack.
//   instant     — any other cast (instant, flash, split second's
//                 exceptions — whatever the enumerator offered).
//   valueInstant — a cast the server marks `value_only` (#2877, ADR
//                 0142's amendment of 2026-10-30: Opt, Brainstorm, Fact
//                 or Fiction), while the stack holds something: it has
//                 nothing to answer there. Its own class so it does
//                 not count by default; with the stack empty (combat,
//                 an opponent's end step, a ticked step) it is an
//                 `instant`.
//   ability     — any other activated ability that targets or protects
//                 (#2853: `has_targets`, or `interacts`: a sacrifice
//                 outlet, regeneration, a pump, a blink, a shield; a
//                 mana ability only when it is a sacrifice outlet), or
//                 one that changes a fight, in a combat window only
//                 (#2871: `combat_interacts`: crew, a manland, a
//                 granted keyword, an extra block; a creature token
//                 only while the viewer defends, `combat_defender_only`).
//   untargeted  — any other non-mana activated ability: pure value
//                 like Mind Stone, a fetch land, a Clue, cycling. Its
//                 own class so it does not count as a response by
//                 default.
//   faceUp      — #2861: turning a face-down permanent face up (the
//                 special action of CR 116.2b; params.kind
//                 "turn_face_up"), outside the sorcery window. It can
//                 answer a spell, so it counts by default.
//   special     — any other CR 116.2 special action outside the sorcery
//                 window: foretell, suspend, plot, unlock, a Damping
//                 Engine's ignore, and a kind this client does not
//                 know. Off by default (#2861, owner decision
//                 2026-10-30): taking one answers nothing. In the
//                 viewer's own sorcery window every special action is
//                 a `play`, like a cast there.
//   matchedSpecial — #7547: a special action the server marks
//                 `answers_now: true` outside the sorcery window (a
//                 foretell or suspend from a hand over its maximum at
//                 the viewer's own empty end step). The mark replaces
//                 `special`: it counts with abilities on, or with the
//                 other special actions on.
//   declaration — an attack or a block.
//   other       — a choice answer, a mulligan, a kind this client
//                 does not know. Counts as a play, never a response.
export type MoveClass =
  | "none"
  | "play"
  | "counter"
  | "instant"
  | "valueInstant"
  | "ability"
  | "untargeted"
  | "faceUp"
  | "special"
  | "matchedSpecial"
  | "declaration"
  | "other";

// ResponseCategories are the seven gameplay.respond* toggles.
export interface ResponseCategories {
  counter: boolean;
  instant: boolean;
  // #2877: a value instant on an opponent's stack item. A narrowing of
  // `instant`, so it counts only when both are on.
  valueInstant: boolean;
  ability: boolean;
  untargeted: boolean;
  // #2861: turning a face-down creature face up
  // (gameplay.respondTurnFaceUp, on by default).
  faceUp: boolean;
  // #2861: every other special action
  // (gameplay.respondOtherSpecialActions, off by default).
  special: boolean;
}

export const ALL_RESPONSES: ResponseCategories = {
  counter: true,
  instant: true,
  valueInstant: true,
  ability: true,
  untargeted: true,
  faceUp: true,
  special: true,
};

// DEFAULT_RESPONSES is what a player who never touched "Stop for"
// gets (#2853, owner decision 1): an opponent's stack item stops you
// for an instant, a counter, or an ability that targets or protects
// (owner answer 2). A pure value ability is not interaction, and nor
// is a value instant on the stack (#2877, owner decision 2026-10-30:
// option (a)). Of the special actions only turning a face-down creature
// face up stops you (#2861, owner decision 2026-10-30).
export const DEFAULT_RESPONSES: ResponseCategories = {
  ...ALL_RESPONSES,
  valueInstant: false,
  untargeted: false,
  special: false,
};

// TURN_FACE_UP is the special_action move's params.kind for turning a
// face-down permanent face up (game.SpecialActionTurnFaceUp).
const TURN_FACE_UP = "turn_face_up";

// classifyMove sorts one enumerated move. `sorceryWindow` is "the
// viewer's own main phase with an empty stack" — the one window where
// a cast or activation is a play the viewer came to make rather than
// an answer to something.
//
// An older server sends no `targets_stack`, so a counterspell there
// reads as `instant`. With both categories on (the default) that
// changes nothing; it only matters to a player who turned instants
// off and kept counters on. Nor does it send `has_targets`, so every
// non-counter activation there reads as `untargeted`.
//
// `combat` is inCombatWindow: there, an activation the server marks
// `combat_interacts` is an `ability`; elsewhere it is `untargeted`.
// `onStack` is "the stack holds something": there, a cast the server
// marks `value_only` is a `valueInstant` (#2877). The caller reaches
// that question only with an opponent's item on it (a stack of the
// viewer's own is #323's), and the item is what a value instant has no
// answer to. With an empty stack it is an `instant`: an opponent's end
// step and combat are where Opt and Brainstorm are cast.
// `defending` is isDefending: an activation also marked
// `combat_defender_only` (a creature-token maker) is an `ability` only
// when the viewer is being attacked as well (owner answer, #2871).
//
// ADR 0106 §1 decision 7 (owner decision 1, #1793): `controllers` maps
// a battlefield permanent's instance ID to its controller, and `me` is
// the viewer. An activate move whose source is a permanent somebody
// else controls is an "Any player may activate this ability" row
// (CR 602.2), and that is a legal move for every seat at every
// priority window while the permanent is on the table. Counting it
// would stop smart autopass on every window for the rest of the game,
// so it is `none`: neither a response nor a play. A source the map
// does not know (a card in hand, a caller with no map) keeps the
// ordinary classification.
//
// #4734: `answers_now` is read before the flags above, which it
// replaces on a move that carries it (ADR 0009's amendment of
// 2026-10-30). The viewer's own sorcery window still comes first: a
// cast or activation there is a play whatever it matches.
//   true  — the move can answer what is happening: a counter when it
//           targets the stack (the category a player may have kept on
//           while turning instants off), else an `instant` for a cast
//           and an `ability` for an activation or a mana move. It
//           still needs that category switched on to count.
//   false — neither a response nor a play: `none`.
//   absent — the move declares nothing, exactly `value`, or `remove`,
//           or the server is older: classified as before.
export function classifyMove(
  m: LegalMoveView,
  sorceryWindow: boolean,
  controllers?: ReadonlyMap<string, string>,
  me?: string | null,
  combat = false,
  defending = false,
  onStack = false,
): MoveClass {
  return classifyWith(m, true, sorceryWindow, controllers, me, combat, defending, onStack);
}

// answersNow is the server's verdict on a move (#4734), or undefined when
// it sent none (an older server, or a move that keeps today's class).
function answersNow(m: LegalMoveView): boolean | undefined {
  return typeof m.answers_now === "boolean" ? m.answers_now : undefined;
}

// classifyWith is classifyMove, with the verdict optional: hasUnmatchedAnswer
// asks what an unmatched move would have been without it.
function classifyWith(
  m: LegalMoveView,
  readVerdict: boolean,
  sorceryWindow: boolean,
  controllers: ReadonlyMap<string, string> | undefined,
  me: string | null | undefined,
  combat: boolean,
  defending: boolean,
  onStack: boolean,
): MoveClass {
  if (m.kind === "activate" && controllers && me && activatesAcross(m, controllers, me)) {
    return "none";
  }
  const verdict = readVerdict ? answersNow(m) : undefined;
  switch (m.kind) {
    case "pass":
      return "none";
    case "mana":
      // #2853: a sacrifice outlet that makes mana (Ashnod's Altar)
      // still answers removal. Never a play: it is not why the viewer
      // stopped on their own main phase.
      if (verdict !== undefined) return verdict && !sorceryWindow ? "ability" : "none";
      return m.interacts && !sorceryWindow ? "ability" : "none";
    case "land":
      return "play";
    case "cast":
    case "activate":
      if (sorceryWindow) return "play";
      // #4734: the server's match for the window the viewer is in.
      if (verdict === false) return "none";
      if (verdict === true) {
        if (m.targets_stack) return "counter";
        return m.kind === "cast" ? "instant" : "ability";
      }
      if (m.targets_stack) return "counter";
      if (m.kind === "cast") return m.value_only && onStack ? "valueInstant" : "instant";
      if (m.has_targets || m.interacts) return "ability";
      if (combat && m.combat_interacts && (!m.combat_defender_only || defending)) {
        return "ability";
      }
      return "untargeted";
    case "special_action":
      // #2861: in the viewer's own sorcery window a special action is a
      // play they came to make (foretell, plot, a companion, the planar
      // die), as a cast is there, whatever the categories say.
      if (sorceryWindow) return "play";
      // #7547: the server's match replaces the category, as #4734's does.
      if (verdict === true) return "matchedSpecial";
      // #8108: and so does a false one: turning face up in the viewer's
      // own declare step with nothing attacking answers nothing (#7991).
      if (verdict === false) return "none";
      return m.params?.kind === TURN_FACE_UP ? "faceUp" : "special";
    // #1501: finishing a block declaration is part of the declaration.
    case "attack":
    case "block":
    case "finish_blocks":
      return "declaration";
    default:
      return "other";
  }
}

// activatesAcross: the move's source is on the battlefield under a
// controller other than `me`.
function activatesAcross(
  m: LegalMoveView,
  controllers: ReadonlyMap<string, string>,
  me: string,
): boolean {
  if (!m.source) return false;
  const controller = controllers.get(m.source);
  return !!controller && controller !== me;
}

// battlefieldControllers is classifyMove's `controllers` for a frame:
// the controller of every permanent on the battlefield, by instance ID.
export function battlefieldControllers(
  view: GameView | null | undefined,
): ReadonlyMap<string, string> {
  const out = new Map<string, string>();
  for (const c of view?.battlefield?.cards ?? []) {
    if (c.controller) out.set(c.instance_id, c.controller);
  }
  return out;
}

// COMBAT_STEPS are the steps where a combat ability is a response
// (#2871): the last moment to make a blocker or an attacker, and the
// two declarations. Combat damage and end of combat are too late.
const COMBAT_STEPS: ReadonlySet<string> = new Set([
  "begin_combat",
  "declare_attackers",
  "declare_blockers",
]);

// ATTACK_OR_BLOCK names a stack item about an attack or a block: an
// attack trigger, a "whenever this blocks" trigger.
const ATTACK_OR_BLOCK = /\b(attack|attacks|attacking|attacked|block|blocks|blocking|blocked)\b/i;

// inCombatWindow reports whether a combat ability counts as a response
// now (#2871): beginning of combat, declare attackers or declare
// blockers, or an attack or block trigger on the stack. Elsewhere a
// board of them would stop the viewer on every spell.
export function inCombatWindow(view: GameView | null | undefined): boolean {
  if (!view) return false;
  if (COMBAT_STEPS.has(view.turn?.step ?? "")) return true;
  return (view.stack_items ?? []).some(
    (it) => it.kind !== "spell" && ATTACK_OR_BLOCK.test(it.label ?? ""),
  );
}

// isDefending reports whether the viewer is a defending player in this
// combat (#2871): a creature is attacking them, or a planeswalker or
// battle they defend, or their teammate's where teams share turns (CR
// 805.10d). A creature token is a blocker, so a token maker
// counts as a response only then.
export function isDefending(view: GameView | null | undefined, me: string | null): boolean {
  if (!view || !me) return false;
  return attackersDefendedBy(view, me).length > 0;
}

// inSorceryWindow: the viewer's own main phase, stack empty.
export function inSorceryWindow(view: GameView | null | undefined, me: string | null): boolean {
  return isActivePlayer(view, me) && isMainPhase(view) && stackEmpty(view);
}

function isEnabledResponse(c: MoveClass, cats: ResponseCategories): boolean {
  switch (c) {
    case "counter":
      return cats.counter;
    case "instant":
      return cats.instant;
    case "valueInstant":
      return cats.instant && cats.valueInstant;
    case "ability":
      return cats.ability;
    case "untargeted":
      return cats.untargeted;
    case "faceUp":
      return cats.faceUp;
    case "special":
      return cats.special;
    case "matchedSpecial":
      return cats.ability || cats.special;
    default:
      return false;
  }
}

// WindowFacts is everything classifyMove reads about the frame, read
// once per question.
interface WindowFacts {
  sorcery: boolean;
  combat: boolean;
  defending: boolean;
  onStack: boolean;
  controllers: ReadonlyMap<string, string>;
}

function windowFacts(view: GameView, me: string): WindowFacts {
  return {
    sorcery: inSorceryWindow(view, me),
    combat: inCombatWindow(view),
    defending: isDefending(view, me),
    onStack: !stackEmpty(view),
    controllers: battlefieldControllers(view),
  };
}

function classifyIn(m: LegalMoveView, w: WindowFacts, me: string, readVerdict = true): MoveClass {
  return classifyWith(
    m,
    readVerdict,
    w.sorcery,
    w.controllers,
    me,
    w.combat,
    w.defending,
    w.onStack,
  );
}

// hasResponse reports whether the viewer holds priority and has a move
// in one of the enabled response categories.
//
// No move list while holding priority → true. That is a pre-S31 server
// or a dropped field, and ADR 0009 §3 says to stop rather than guess.
export function hasResponse(
  view: GameView | null | undefined,
  me: string | null,
  cats: ResponseCategories,
): boolean {
  if (!view || !me) return false;
  if (!hasPriority(view, me)) return false;
  const moves = view.legal_moves;
  if (!moves) return true;
  const w = windowFacts(view, me);
  return moves.some((m) => isEnabledResponse(classifyIn(m, w, me), cats));
}

// hasMatchedResponse is hasResponse over the moves the server marked
// `answers_now: true` alone (#4734). It is what rule 7's new clause
// asks: a window with no key window of its own (an opponent's upkeep,
// the first-strike damage step) holds only for an answer the server
// says fits it. A move that carries no verdict is classed as before,
// which in an ordinary empty-stack window means a pass, so it cannot
// hold here. No move list is false: there is no verdict to read.
export function hasMatchedResponse(
  view: GameView | null | undefined,
  me: string | null,
  cats: ResponseCategories,
): boolean {
  if (!view || !me) return false;
  if (!hasPriority(view, me)) return false;
  const moves = view.legal_moves;
  if (!moves) return false;
  const w = windowFacts(view, me);
  return moves.some((m) => answersNow(m) === true && isEnabledResponse(classifyIn(m, w, me), cats));
}

// hasUnmatchedAnswer reports whether the viewer holds a move that would
// count as a response in an enabled category if the server had sent no
// verdict, and that the server says answers nothing now (#4734). It is
// only what passReason.ts says about a pass, "nothing you hold answers
// this"; the decision never reads it. The caller ANDs it with
// `!hasResponse`, so a pass is only blamed on a held answer when no
// other move held the window.
export function hasUnmatchedAnswer(
  view: GameView | null | undefined,
  me: string | null,
  cats: ResponseCategories,
): boolean {
  if (!view || !me) return false;
  if (!hasPriority(view, me)) return false;
  const w = windowFacts(view, me);
  return (view.legal_moves ?? []).some(
    (m) =>
      answersNow(m) === false &&
      isEnabledResponse(classifyIn(m, w, me, /* readVerdict */ false), cats),
  );
}

// hasPlay reports whether a ticked step has anything in it for the
// viewer. Everything hasResponse counts, plus lands, sorcery-speed
// casts, declarations and choice answers, plus the two windows the
// engine has no move for: an owed block (#328) and the attack the
// viewer just declared (#599).
//
// Lands count here and only here, so a hand holding nothing but a land
// still stops on the viewer's own main phase — and never holds an
// opponent's spell.
//
// #4734: it reads the verdict through classifyMove, so an answer the
// server says does not fit the window is no reason to hold a ticked step
// (ADR 0009's amendment, call 6). The viewer's own sorcery window is
// untouched: a cast or activation there is a play whatever it matches.
export function hasPlay(
  view: GameView | null | undefined,
  me: string | null,
  cats: ResponseCategories,
): boolean {
  if (!view || !me) return false;
  if (owesBlockDecision(view, me)) return true;
  if (!hasPriority(view, me)) return false;
  if (hasDeclaredAttackers(view, me)) return true;
  // #672: a creature just taken out of combat in this window.
  if (combatWindowHeld(view) && !attackSettled(view, me)) return true;
  const moves = view.legal_moves;
  if (!moves) return true;
  const w = windowFacts(view, me);
  return moves.some((m) => {
    const c = classifyIn(m, w, me);
    if (c === "play" || c === "declaration" || c === "other") return true;
    return isEnabledResponse(c, cats);
  });
}

// KeyWindow names the windows where a response is worth a stop even
// on a step the player did not tick.
//   stackOpp — something on the stack the viewer did not put there
//              (or a trigger still queuing, which could be anyone's).
//   combat   — declare attackers / blockers with an attack declared.
//   oppEnd   — an opponent's end step, the classic flash window.
export interface KeyWindow {
  stackOpp: boolean;
  combat: boolean;
  oppEnd: boolean;
}

export function keyWindow(view: GameView | null | undefined, me: string | null): KeyWindow {
  const none: KeyWindow = { stackOpp: false, combat: false, oppEnd: false };
  if (!view || !me) return none;
  const step = view.turn?.step;
  return {
    stackOpp: !stackEmpty(view) && !ownsEveryStackItem(view, me),
    combat:
      (step === "declare_attackers" || step === "declare_blockers") &&
      (view.battlefield?.cards ?? []).some((c) => !!c.attacking_target),
    oppEnd: step === "end" && !isActivePlayer(view, me),
  };
}

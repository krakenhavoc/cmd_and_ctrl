// The auto-pass decision's inputs for a frame, for the tests that ask what
// the browser would do with it.

import { stepStopFor, type AutopassGates } from "../autopassDecision";
import { engineMayMissMana } from "../engineMayMissMana";
import { ownsEveryStackItem, topIsOwnTrigger } from "../holdPriority";
import {
  owesAttackRequirement,
  owesBlockDecision,
  owesChosenDeclaration,
  owesFreeCast,
  owesMiracleCast,
} from "../priority";
import type { GameView } from "../protocol";
import {
  hasMatchedResponse,
  hasPlay,
  hasResponse,
  hasUnmatchedAnswer,
  keyWindow,
  type ResponseCategories,
} from "../responseWindow";
import { defaultSettings } from "../settings";
import { hasPriority, stackEmpty } from "../timing";
import { isActivePlayer } from "../turnSeats";

// gatesFor builds the decision's inputs for a frame at the default
// settings, as Game.svelte's autopassGates does for the viewer's own seat:
// no pin, no Skip to my turn, no hold, no bluff armed, nothing owed that
// the frame does not show. When Game.svelte reads a new input, read it here.
export function gatesFor(v: GameView, me: string): AutopassGates {
  const gp = defaultSettings().gameplay;
  const cats: ResponseCategories = {
    counter: gp.respondCounterspells,
    instant: gp.respondInstants,
    valueInstant: gp.respondValueInstants,
    ability: gp.respondAbilities,
    untargeted: gp.respondUntargetedAbilities,
    // #2861: turning a creature face up, and the other special actions.
    faceUp: gp.respondTurnFaceUp,
    special: gp.respondOtherSpecialActions,
  };
  const step = v.turn?.step;
  const viewerIsActive = isActivePlayer(v, me);
  const kw = keyWindow(v, me);
  const respond = hasResponse(v, me, cats);
  return {
    viewerHasPriority: hasPriority(v, me),
    tableBusy: v.mulligans_open || v.state !== "active",
    hasPendingChoice: !!v.pending_choices?.some((c) => c.chooser === me),
    owesBlockDecision: owesBlockDecision(v, me),
    owesAttackRequirement: owesAttackRequirement(v, me) || owesChosenDeclaration(v, me),
    owesFreeCast: owesFreeCast(v, me),
    owesMiracleCast: owesMiracleCast(v, me),
    loopSuspended: false,
    step,
    autopassToggle: false,
    viewerIsActive,
    manualStop: false,
    passMode: gp.passMode,
    stackEmpty: stackEmpty(v),
    holdPriority: false,
    autoPassOwnStack: gp.autoPassOwnStack,
    ownsEveryStackItem: ownsEveryStackItem(v, me),
    topIsOwnTrigger: topIsOwnTrigger(v, me),
    stepStop: stepStopFor(gp, step, viewerIsActive),
    stepStopsOnlyWhenCanAct: gp.stepStopsOnlyWhenCanAct,
    hasResponse: respond,
    hasPlay: hasPlay(v, me, cats),
    matchedResponse: hasMatchedResponse(v, me, cats),
    heldUnmatchedAnswer: !respond && hasUnmatchedAnswer(v, me, cats),
    engineMayMissMana: engineMayMissMana(v, me),
    combatWindow: kw.combat,
    oppEndWindow: kw.oppEnd,
    bluffCounter: false,
    bluffInstant: false,
    bluffManual: false,
  };
}

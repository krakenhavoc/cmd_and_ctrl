// combatDock.ts — combat's requests for the action dock (ADR 0111
// Delivery PR 3). Pure builders: Game.svelte owns the state and the
// handlers, and these turn them into the DockRequest the dock draws.
// They replace the attention strip's attack, block and combat-hint
// clusters and the attack-tax / attack-limit refusal toasts.
//
// What each one is (ADR 0111 §1, "Steps"):
//
//   - The attack row (rank `step`): "N ready" and Attack all, one
//     button per opponent at a wider table, Choose attackers… where a
//     tax or a limit applies. It does not take the action bar: in this
//     engine you keep declaring while you hold priority, and `next` is
//     what ends the declaration. The declaration's Undo is not here any
//     more; it is the dock's one Undo, in the toggles row.
//   - The block request (rank `blocks`): "No blocks" or "Done blocking"
//     as the action bar's primary.
//   - The combat selection (rank `flow`): the hint as the question line
//     and Cancel as the secondary. No primary: the click on the board
//     commits.
//
// The names are the strip's (ADR 0111 §10): "declare attackers" and
// "declare blockers" groups, "Attack <name> with all N creatures",
// "Choose attackers…", "No blocks", "Done blocking", "Cancel".

import {
  attackAllLabel,
  attackAllTaxLabel,
  attackLimitOn,
  attackTaxOn,
  attackTaxText,
  eligibleAt,
  offersAttackPicker,
  seatLabel,
  type AttackAllPlan,
  type BulkAttackRefusal,
} from "./attackAll";
import { defendingPlayerOf } from "./attackTargets";
import type { DockAction, DockRefusal, DockRequest } from "./dock";
import { L } from "./labels";
import { ENLIST_NOTE, enlistOptionLabel, type EnlistOption } from "./enlist";
import { nameList } from "./openingRoll";
import type { CardView, GameView, PlayerView } from "./protocol";

export interface AttackRowInput {
  view: GameView;
  plan: AttackAllPlan;
  // canDeclareAttackers && something eligible && someone to attack.
  ready: boolean;
  // blockedSummary(plan.blocked).
  blockedHint: string;
  // #3266: how many creatures the player has staged to attack.
  staged?: number;
  // The bound attack-all chord (offered on the duel button only: the
  // shortcut refuses to guess between opponents).
  attackAllChord?: string;
  seatColor: (seat: number) => string;
  onAttackAll: (defenderSeatID: string) => void;
  onChooseAttackers: (defenderSeatID: string) => void;
  // The bulk refusal the dock answers, with its server error.
  refusal?: {
    kind: BulkAttackRefusal["kind"];
    message: string;
    reason?: string;
    missing?: string[];
    // attackLimitOn for the refused seat: null unknown, 0 used up.
    limitRoom: number | null;
    onChoose: () => void;
    onDismiss: () => void;
  } | null;
  // #9650: cantAttackRefusal, when the last creature clicked can't attack.
  cantAttack?: DockRefusal | null;
}

// cantAttackRefusal is #9650's answer to a click on a creature that can't
// attack: nothing is selected, and the dock says why. It goes on whichever
// attack request is open.
export function cantAttackRefusal(text: string, onDismiss: () => void): DockRefusal {
  return { tag: "attack", text, actions: [], onDismiss };
}

// ADR 0080 (#1063): the button's tooltip names the CR 508.1h price as
// well as the count, so the cost of a wide swing under Propaganda is
// legible before the click rather than arriving as a refusal. The price
// is the server's; nothing here derives it (#429).
function attackAllTitle(view: GameView, plan: AttackAllPlan, opp: PlayerView): string {
  return [attackAllLabel(plan, opp), attackAllTaxLabel(view, plan, opp.id)]
    .filter(Boolean)
    .join(" · ");
}

function attackQuestion(input: AttackRowInput): { question: string; detail: string } {
  const { plan, ready, blockedHint } = input;
  // #3266: creatures are staged by clicking them; the primary sends them.
  const staged = input.staged ?? 0;
  if (ready && staged > 0) {
    return {
      question: `${staged} attacking`,
      detail: "click a creature to add or remove it",
    };
  }
  // Some of the reasons say "can't attack" themselves.
  const cant =
    blockedHint && !blockedHint.includes("can't attack") ? `can't: ${blockedHint}` : blockedHint;
  if (ready) {
    const detail = [
      plan.declared.length > 0 ? `${plan.declared.length} already declared` : "",
      cant,
    ]
      .filter(Boolean)
      .join(" · ");
    return { question: `${plan.eligible.length} ready to attack`, detail };
  }
  return {
    question:
      plan.declared.length > 0 ? `${plan.declared.length} declared` : "nothing ready to attack",
    detail: cant,
  };
}

function attackRow(input: AttackRowInput): { lead?: string; row: DockAction[] } {
  const { view, plan } = input;
  if (!input.ready) return { row: [] };
  if (plan.defenders.length === 1) {
    const opp = plan.defenders[0]!;
    const row: DockAction[] = [
      {
        id: `attack-all:${opp.id}`,
        label: attackAllLabel(plan, opp),
        // The registered name (L.attackAll), without the tax note beside
        // it, so the tutorial can find the button.
        ariaLabel: attackAllLabel(plan, opp),
        note: attackAllTaxLabel(view, plan, opp.id) || undefined,
        title: attackAllTitle(view, plan, opp),
        chord: input.attackAllChord,
        disabled: eligibleAt(plan, opp.id).length === 0,
        emphasis: true,
        onPress: () => input.onAttackAll(opp.id),
      },
    ];
    if (offersAttackPicker(view, plan, opp.id)) {
      // #1162 / #1533: the seat can afford, or may send, only SOME of a
      // wide swing — offered up front, not only after a refusal.
      row.push({
        id: `choose:${opp.id}`,
        label: "Choose attackers…",
        title: attackTaxOn(view, opp.id)
          ? "pick which attackers to send, and lock a land against the auto-tapper"
          : attackLimitOn(view, opp.id) !== null
            ? "pick which attackers to send — an effect limits how many can attack"
            : "pick which attackers to send, then confirm",
        onPress: () => input.onChooseAttackers(opp.id),
      });
    }
    return { row };
  }
  // Several opponents: one button per seat rather than a bare "attack
  // all", so the control always says who gets hit. Nothing spreads an
  // attack.
  const row: DockAction[] = [];
  for (const opp of plan.defenders) {
    row.push({
      id: `attack-all:${opp.id}`,
      label: seatLabel(opp),
      note: attackTaxText(view, opp.id) || undefined,
      seatColor: input.seatColor(opp.seat),
      title: attackAllTitle(view, plan, opp),
      disabled: eligibleAt(plan, opp.id).length === 0,
      onPress: () => input.onAttackAll(opp.id),
    });
    if (offersAttackPicker(view, plan, opp.id)) {
      row.push({
        id: `choose:${opp.id}`,
        label: "",
        icon: "more",
        ariaLabel: `Choose attackers against ${seatLabel(opp)}`,
        title: attackTaxOn(view, opp.id)
          ? `pick which attackers to send at ${seatLabel(opp)}, and lock a land against the auto-tapper`
          : attackLimitOn(view, opp.id) !== null
            ? `pick which attackers to send at ${seatLabel(opp)} — an effect limits how many can attack`
            : `pick which attackers to send at ${seatLabel(opp)}, then confirm`,
        onPress: () => input.onChooseAttackers(opp.id),
      });
    }
  }
  return { lead: "Attack all →", row };
}

// attackRefusal is the attack-tax (#1162) or attack-limit (#1533)
// refusal of the last "attack with all", with the picker it offers.
function attackRefusal(r: NonNullable<AttackRowInput["refusal"]>): DockRefusal {
  if (r.kind === "tax") {
    return {
      tag: "attack tax",
      text: r.reason
        ? `Attacking with all of them costs ${r.reason} and you can't pay it`
        : "You can't pay to attack with all of them",
      detail: r.missing && r.missing.length > 0 ? `missing ${r.missing.join(" ")}` : undefined,
      actions: [{ id: "refusal-choose", label: "Choose attackers…", onPress: r.onChoose }],
      onDismiss: r.onDismiss,
    };
  }
  return {
    tag: "attack limit",
    text: r.message,
    detail: r.limitRoom === 0 ? "no more creatures can attack this combat" : undefined,
    actions:
      r.limitRoom === 0
        ? []
        : [
            {
              id: "refusal-choose",
              label: r.limitRoom === null ? "Choose attackers…" : `Choose up to ${r.limitRoom}…`,
              onPress: r.onChoose,
            },
          ],
    onDismiss: r.onDismiss,
  };
}

export function attackRowRequest(input: AttackRowInput): DockRequest {
  const { question, detail } = attackQuestion(input);
  const { lead, row } = attackRow(input);
  return {
    rank: "step",
    label: L.declareAttackers,
    group: L.declareAttackers,
    tag: "attack",
    tone: "danger",
    question,
    detail: detail || undefined,
    rowLead: lead,
    row,
    refusal: input.cantAttack ?? (input.refusal ? attackRefusal(input.refusal) : null),
  };
}

// ---- who attacks you (#9268) ---------------------------------------------

// How many different names one list of attackers spells out.
const ATTACKER_NAMES_MAX = 3;

// countedName is "Raging Goblin" or "2 Raging Goblins". A name that takes
// no plain plural ("Knight of Grace", "Krenko, Mob Boss", "Merfolk") is
// left as it is printed after the number.
export function countedName(name: string, n: number): string {
  if (n === 1) return name;
  if (/ (of|the|from) |,|\/|(s|folk|man)$/i.test(name) && !/(hu|sha)man$/i.test(name)) {
    return `${n} ${name}`;
  }
  if (/lf$/.test(name)) return `${n} ${name.slice(0, -1)}ves`;
  if (/[^aeiou]y$/.test(name)) return `${n} ${name.slice(0, -1)}ies`;
  return `${n} ${name}${/(x|z|ch|sh)$/.test(name) ? "es" : "s"}`;
}

// attackerList is "2 Raging Goblins and Goblin Guide", cut off after
// ATTACKER_NAMES_MAX names: "…, Hill Giant and 4 more".
function attackerList(cards: readonly CardView[]): string {
  const counts = new Map<string, number>();
  for (const c of cards) {
    // A face-down creature has no name.
    const name = c.name || "face-down creature";
    counts.set(name, (counts.get(name) ?? 0) + 1);
  }
  const shown = [...counts].slice(0, ATTACKER_NAMES_MAX);
  const rest = cards.length - shown.reduce((sum, [, n]) => sum + n, 0);
  const names = shown.map(([name, n]) => countedName(name, n));
  return nameList(rest > 0 ? [...names, `${rest} more`] : names);
}

/**
 * incomingAttackLine is who attacks `seatID` with what: "Mara attacks you
 * with 2 Raging Goblins", or "" when nothing does. A planeswalker or battle
 * attacked is named beside the player; from three targets on, the line gives
 * the number of attackers and no names. In Two-Headed Giant either
 * player may block for the team (ADR 0248 §7), so the line covers the
 * teammate too, and says "your team" when both players are attacked.
 */
export function incomingAttackLine(view: GameView, seatID: string): string {
  const seatOf = (id: string | undefined) => view.seats.find((s) => s.id === id);
  const nameOf = (s: PlayerView | undefined) => s?.display_name || s?.name || "another player";
  const me = seatOf(seatID);
  const team =
    view.turn.active_team !== undefined && me?.team !== undefined
      ? view.seats.filter((s) => s.team === me.team).map((s) => s.id)
      : [seatID];
  const cards = view.battlefield?.cards ?? [];
  const attackers = cards.filter((c) => team.includes(defendingPlayerOf(c) ?? ""));
  if (attackers.length === 0) return "";

  const players = attackers.filter((c) => seatOf(c.attacking_target));
  const attacked = view.seats.filter((s) => players.some((c) => c.attacking_target === s.id));
  const groups = new Map<string, CardView[]>();
  if (attacked.length > 0) {
    const you = attacked.length > 1 ? "your team" : attacked[0]!.id === seatID ? "you" : "";
    groups.set(you || nameOf(attacked[0]), players);
  }
  for (const c of attackers) {
    if (players.includes(c)) continue;
    const at = cards.find((x) => x.instance_id === c.attacking_target);
    const what = !at
      ? "a permanent that has left combat"
      : c.attacking_target_kind === "battle"
        ? at.name
        : at.controller === seatID
          ? `your ${at.name}`
          : `${nameOf(seatOf(at.controller))}'s ${at.name}`;
    groups.set(what, [...(groups.get(what) ?? []), c]);
  }

  const who = view.seats.filter((s) => attackers.some((c) => c.controller === s.id)).map(nameOf);
  const verb = who.length > 1 ? "attack" : "attacks";
  const subject = `${nameList(who) || "Another player"} ${verb}`;
  if (groups.size > 2) {
    return `${subject} ${nameList([...groups.keys()])} with ${attackers.length} creatures`;
  }
  const parts = [...groups].map(([what, list]) => `${what} with ${attackerList(list)}`);
  return `${subject} ${parts.join(", and ")}`;
}

// #1279: the viewer is a defender whose declaration is still open.
// Whatever is staged is the declaration; nothing staged is "no blocks".
//
// Enter (ADR 0111 PR 4) presses Done blocking, which commits blocks the
// player already put down. It does not press No blocks: that declines a
// window that cannot be got back (#328), and since the owner's
// 2026-10-02 decision it also passes priority, so it takes a click (or
// Enter on the button itself once it has focus), never a stray Enter.
// #8912: so when the request opens, the dialog takes focus and not the
// button: the Space or Enter that passed into this step is often pressed
// again. It stays the dialog's with blocks staged, so taking a creature
// never moves it.
//
// #3898: blocks are made on the board (click your creature, then the
// attacker), so the question says how, and "Show as list" opens the same
// declaration as a list: the keyboard path, and the fallback.
//
// #5375 (ADR 0221): under a block tax (Archangel of Tithes attacking)
// `taxNote` is blockTaxNote's sentence, shown in the detail, so the
// price is on the staging dock before Done blocking pays it.
//
// #9268: `attack` is incomingAttackLine's sentence. The question starts with
// it, so the player who has only heard "declare blockers" knows what for.
export function blockRequest(
  staged: number,
  onFinish: () => void,
  onShowList?: () => void,
  taxNote = "",
  attack = "",
  // #9652: releasedNote, when the last click took other blocks out too.
  released = "",
  onDismissReleased?: () => void,
): DockRequest {
  const done = staged > 0;
  const how = "click your creature, then the attacker it blocks";
  return {
    rank: "blocks",
    label: L.declareBlockers,
    group: L.declareBlockers,
    tag: "block",
    tone: "plain",
    question:
      staged > 0
        ? `${staged} ${staged === 1 ? "blocker" : "blockers"} declared`
        : attack
          ? `${attack}. Declare blockers`
          : "Choose blockers, or declare none",
    detail: taxNote ? `${how} — ${taxNote}` : how,
    refusal: released
      ? { tag: "block", text: released, actions: [], onDismiss: onDismissReleased }
      : null,
    focus: "dialog",
    secondary: onShowList
      ? [
          {
            id: "blocks-list",
            label: L.showAsList,
            title: "choose blockers from a list instead of on the board",
            onPress: onShowList,
          },
        ]
      : undefined,
    primary: {
      id: "finish-blocks",
      label: done ? "Done blocking" : "No blocks",
      title: done
        ? "finish declaring blockers — the attacking player gets priority once every defender is done"
        : "declare no blockers — and pass priority, if you hold it",
      keyShortcuts: done ? "Enter" : undefined,
      cap: done ? "⏎" : undefined,
      onPress: onFinish,
    },
  };
}

// blockSelectionRequest is #3898's selected blocker: the hint, Cancel,
// and "Remove block" when the creature already blocks something. The
// next click on an attacker commits, so there is no primary.
export function blockSelectionRequest(
  cardName: string,
  blocking: boolean,
  onCancel: () => void,
  onRemove: () => void,
  // The server's reason the last attacker clicked can't be blocked by
  // it, if that click was refused.
  refused = "",
): DockRequest {
  const secondary: DockAction[] = [
    {
      id: "cancel",
      label: "Cancel",
      cap: "Esc",
      keyShortcuts: "Escape",
      title: "cancel the selection",
      onPress: onCancel,
    },
  ];
  if (blocking) {
    secondary.unshift({
      id: "remove-block",
      label: L.removeBlock,
      title: `take ${cardName}'s block back`,
      onPress: onRemove,
    });
  }
  return {
    rank: "flow",
    label: `blocking with ${cardName}`,
    tag: "block",
    tone: "danger",
    live: true,
    question: blocking
      ? `${cardName} is blocking — click another attacker to change it, or its attacker to take it back.`
      : `Blocking with ${cardName} — click the attacker it blocks, or the creature again to cancel.`,
    detail: refused
      ? `can't block that one: ${refused}`
      : "greyed attackers can't be blocked by it: hover or tap one to see why",
    primary: null,
    secondary,
  };
}

// blockGroupRequest is #3898's group for an attacker that takes more
// than one blocker (menace): how many more to click, and Cancel.
export function blockGroupRequest(
  attackerName: string,
  have: number,
  need: number,
  onCancel: () => void,
): DockRequest {
  const more = need - have;
  return {
    rank: "flow",
    label: `blocking ${attackerName}`,
    tag: "block",
    tone: "danger",
    live: true,
    question: `${attackerName} needs ${need} blockers — click ${more} more of your creatures.`,
    detail: "nothing is declared until the group is complete",
    primary: null,
    secondary: [
      {
        id: "cancel",
        label: "Cancel",
        cap: "Esc",
        keyShortcuts: "Escape",
        title: "drop this group",
        onPress: onCancel,
      },
    ],
  };
}

// ExertChoice is the selected attacker's exert question (ADR 0130 §7,
// owner decision 1): present only for a creature the server says may be
// exerted as it attacks. `chosen` is null until the player answers; the
// seat click commits nothing before then, so no click chooses for them
// (CR 508.1g).
export interface ExertChoice {
  chosen: boolean | null;
  onChoose: (exert: boolean) => void;
}

// EXERT_NOTE is the reminder the exert question carries: CR 701.43a in
// the card's own reminder-text words.
export const EXERT_NOTE = "An exerted creature won't untap during your next untap step.";

const SEAT_ONLY = "an opponent's seat";

// attackPlaces is what the attack prompt says to click: an opponent's seat,
// and a planeswalker or a battle when one of `targets` is one (#9286).
export function attackPlaces(
  targets: readonly string[],
  view: GameView | null | undefined,
): string {
  const kinds = new Set(
    (view?.turn?.attack_targets ?? []).filter((t) => targets.includes(t.id)).map((t) => t.kind),
  );
  const walker = kinds.has("planeswalker") ? " or planeswalker" : "";
  const battle = kinds.has("battle") ? `${walker ? "," : ""} or a battle` : "";
  return `${SEAT_ONLY}${walker}${battle}`;
}

function exertQuestion(cardName: string, exert: ExertChoice, places: string): string {
  if (exert.chosen === null) return `Attack with ${cardName}: exert it as it attacks?`;
  const how = exert.chosen ? "Attacking and exerting" : "Attacking";
  return `${how} with ${cardName} — click ${places} to commit, or the creature again to cancel.`;
}

function exertRow(exert: ExertChoice): DockAction[] {
  return [
    {
      id: "attack-plain",
      label: L.attackPlain,
      title: "attack without exerting it",
      pressed: exert.chosen === false,
      emphasis: exert.chosen === null,
      onPress: () => exert.onChoose(false),
    },
    {
      id: "attack-exert",
      label: L.attackAndExert,
      title: `attack and exert it — ${EXERT_NOTE.toLowerCase()}`,
      pressed: exert.chosen === true,
      onPress: () => exert.onChoose(true),
    },
  ];
}

// EnlistChoice is the selected attacker's enlist question (#5658, CR
// 702.154a): present only for a creature the server says may enlist one
// of `options`. `chosen` is null until the player answers, "" for
// attacking without enlisting, and the enlisted creature's id otherwise.
// The seat click commits nothing before the answer (CR 508.1g).
export interface EnlistChoice {
  chosen: string | null;
  options: readonly EnlistOption[];
  onChoose: (enlistID: string) => void;
}

function enlistQuestion(cardName: string, enlist: EnlistChoice, places: string): string {
  if (enlist.chosen === null) return `Attack with ${cardName}: enlist a creature as it attacks?`;
  const picked = enlist.options.find((o) => o.id === enlist.chosen);
  const how = picked ? `Attacking and enlisting ${picked.name}` : "Attacking";
  return `${how} with ${cardName} — click ${places} to commit, or the creature again to cancel.`;
}

function enlistRow(enlist: EnlistChoice): DockAction[] {
  return [
    {
      id: "attack-plain",
      label: L.attackPlain,
      title: "attack without enlisting a creature",
      pressed: enlist.chosen === "",
      emphasis: enlist.chosen === null,
      onPress: () => enlist.onChoose(""),
    },
    ...enlist.options.map((o) => ({
      id: `attack-enlist-${o.id}`,
      label: L.attackAndEnlist(enlistOptionLabel(o)),
      title: `attack and tap ${o.name} to add its power until end of turn`,
      pressed: enlist.chosen === o.id,
      onPress: () => enlist.onChoose(o.id),
    })),
  ];
}

export function combatSelectionRequest(
  kind: "attacker" | "blocker",
  cardName: string,
  onCancel: () => void,
  // ADR 0130 §7: the exert question, for an attacker that may be exerted.
  exert: ExertChoice | null = null,
  // #4326: another creature clicked now joins the selection.
  adds = false,
  // #5658: the enlist question, for an attacker with a creature to enlist.
  enlist: EnlistChoice | null = null,
  // #9286: attackPlaces' "an opponent's seat or planeswalker".
  places = SEAT_ONLY,
): DockRequest {
  const attacking = kind === "attacker";
  if (attacking && exert === null && enlist !== null) {
    return {
      rank: "flow",
      label: `attacking with ${cardName}`,
      tag: "attack",
      tone: "danger",
      live: true,
      question: enlistQuestion(cardName, enlist, places),
      detail: ENLIST_NOTE,
      row: enlistRow(enlist),
      primary: null,
      secondary: [
        {
          id: "cancel",
          label: "Cancel",
          cap: "Esc",
          keyShortcuts: "Escape",
          title: "cancel the selection",
          onPress: onCancel,
        },
      ],
    };
  }
  const asking = attacking && exert !== null;
  return {
    rank: "flow",
    label: `${attacking ? "attacking" : "blocking"} with ${cardName}`,
    tag: attacking ? "attack" : "block",
    tone: "danger",
    live: true,
    question: asking
      ? exertQuestion(cardName, exert, places)
      : attacking && adds
        ? `Attacking with ${cardName} — click ${places} to commit, another creature to add it, or a selected one again to drop it.`
        : attacking
          ? `Attacking with ${cardName} — click ${places} to commit, or the creature again to cancel.`
          : `Blocking with ${cardName} — click an incoming attacker to commit, or the creature again to cancel.`,
    detail: asking ? EXERT_NOTE : undefined,
    row: asking ? exertRow(exert) : undefined,
    primary: null,
    secondary: [
      {
        id: "cancel",
        label: "Cancel",
        cap: "Esc",
        keyShortcuts: "Escape",
        title: "cancel the selection",
        onPress: onCancel,
      },
    ],
  };
}

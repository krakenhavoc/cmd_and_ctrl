// attackAll — the "attack with everything" planner behind the
// declare-attackers cluster (#318).
//
// Declaring a wide Commander board one creature at a time is the
// single most tedious thing in the client: click creature, click
// seat, repeat eleven times. This module works out, for one viewer,
// which of their creatures can actually attack right now, why the
// rest can't, and who they're allowed to swing at — so the UI can
// offer a per-opponent "attack with all N" button whose count is
// honest before the click, not a hopeful guess that produces a wall
// of server rejections.
//
// MULTI-OPPONENT: Commander is 2–4 players, so "attack all" has no
// single meaning. This module deliberately refuses to guess. It
// enumerates the attackable opponents and the caller names ONE of
// them per invocation; every eligible creature is pointed at that
// seat. Spreading an attack across several opponents is a strategic
// decision with no defensible default, so it stays a manual, per-
// creature act (the existing two-click flow and the card context
// menu both still do it). The UI renders one labelled button per
// opponent rather than a bare "attack all", so the target is always
// stated on the control the player presses.
//
// ELIGIBILITY IS THE SERVER'S (ADR 0105 §1, sub-PR 5). Which creatures
// can attack comes from the legal-action lookup (legalActions.ts
// `canAttack`): the enumerator's own answer, which runs the engine's
// AttackerEligible plus the CR 508.1 tax, limit and requirement
// checks. This module used to re-derive it from the row fields
// (`attackBlocker` below), which is the drift class ADR 0033 §1 exists
// to remove. The row fields now supply only the REASON sentence for a
// creature the server leaves out, the way canCastFromHand builds its
// tooltip. They decide eligibility only on a frame that carries no list
// at all (an older server, or a seat that owes nothing), where the
// lookup has no information and the plan keeps exactly the answer it
// gave before.
//
// The server still re-checks every entry in game.DeclareAttackers and
// silently skips whatever it disagrees with, so the worst a stale frame
// can do is a count that is off by one, never a failed action.

import { L } from "./labels";
import { isCreature } from "./cardTypes";
import { withBand } from "./banding";
import { NO_LEGAL_ACTIONS, type LegalActions } from "./legalActions";
import { ErrorCode } from "./protocol";
import type { CardView, GameView, PlayerView } from "./protocol";

// AttackBlocker is why a creature the viewer controls can't be added
// to an attack-with-all. "declared" is tracked separately in the plan
// because it isn't a problem — that creature is already attacking.
// "unavailable" is the server leaving a creature out for a reason the
// row fields don't show: an attack tax it can't pay (CR 508.1h), a
// count limit already reached (CR 508.1c), a requirement it would break
// (CR 508.1d).
export type AttackBlocker = "restricted" | "tapped" | "summoning-sick" | "defender" | "unavailable";

export const BLOCKER_LABELS: Record<AttackBlocker, string> = {
  restricted: "can't attack",
  tapped: "tapped",
  "summoning-sick": "summoning sick",
  defender: "defender",
  unavailable: "can't attack right now",
};

// cantAttackSentence is the same reason for one creature: "Wall of Omens
// can't attack: defender". A label that already says "can't attack" is
// the whole of it.
export function cantAttackSentence(name: string, reason: AttackBlocker): string {
  const label = BLOCKER_LABELS[reason];
  return label.startsWith("can't attack") ? `${name} ${label}` : `${name} can't attack: ${label}`;
}

export interface BlockedAttacker {
  card: CardView;
  reason: AttackBlocker;
}

export interface AttackAllPlan {
  // Creatures that would be declared by an attack-with-all right now.
  eligible: CardView[];
  // Creatures already declared this combat. Left alone — re-pointing
  // an existing attacker is a correction, and the bulk verb refuses
  // to second-guess a choice the player already made.
  declared: CardView[];
  // Creatures that can't attack, with the reason to show in the hint.
  blocked: BlockedAttacker[];
  // Opponents who may legally be attacked (seated, not the viewer,
  // not eliminated), in seat order.
  defenders: PlayerView[];
  // ADR 0106 §2 (#1794): for each eligible creature, the targets the
  // server lists for it (the digest's attack_targets). A creature that
  // "can't attack its owner" lists every opponent but one, so who an
  // "attack with all" at one seat sends is per seat (eligibleAt).
  // Absent for a creature on a frame that carries no list, which then
  // counts at every seat, as it always did.
  targets: Record<string, readonly string[]>;
  // ADR 0130 §5, §7: the eligible creatures the server says may be
  // exerted as they attack (the digest's exert_on_attack). An attack
  // with all at a seat one of them can attack is never sent blind: it
  // opens the picker, whose Exert toggle asks (owner decision 1).
  exertable: string[];
  // #5658: for each eligible creature with enlist, the creatures the
  // server says it may enlist as it attacks (the digest's
  // enlist_on_attack). Like exert, an attack with all that includes one
  // opens the picker, whose row asks.
  enlistable: Record<string, readonly string[]>;
}

// attackBlocker names, from the row fields, why a creature can't
// attack: the sentence for the hint. Precedence runs from the most
// permanent reason to the most transient so the hint names the thing
// the player would have to fix first. null means the row fields show
// no reason, which is not the same as "it can attack": that is
// attackRefusal's question, and the server's.
//
// Not a gate on its own: attackRefusal reads it for the words, and for
// the verdict only when the frame carries no list.
export function attackBlocker(card: CardView): AttackBlocker | null {
  // S24: a "can't attack" restriction (Pacifism, Arrest, Faith's
  // Fetters) is the most permanent reason of the four and goes
  // first. The flag is READ off the wire, not derived — the server
  // computes the restriction set and this renders it, so a card the
  // bulk verb would silently skip is never counted in the button.
  if ((card.restrictions ?? []).includes("cant_attack")) return "restricted";
  if ((card.abilities ?? []).includes("defender")) return "defender";
  if (card.summoning_sick) return "summoning-sick";
  if (card.tapped) return "tapped";
  return null;
}

// attackRefusal is the eligibility verdict: why `card` can't be swept
// into an attack-with-all right now, or null when it can.
//
// `gate` is the frame's FULL legal-action lookup (Game.svelte's
// `legalActions`), never `visibleHighlights`: this withholds a creature
// from a button, and the highlight setting must not change that. With a
// list on the frame the server decides (`canAttack`), and the row
// fields only name the reason, falling back to "unavailable" when they
// show none. Without one there is no information, and the row fields
// give the answer they always gave, so nothing is newly withheld.
//
// The lookup must be the plan's viewer's own: the digest is per seat,
// and another seat's creatures have no entry in it. A caller planning
// for a seat other than the frame's viewer (an admin's override menu)
// passes nothing.
export function attackRefusal(
  card: CardView,
  gate: LegalActions = NO_LEGAL_ACTIONS,
): AttackBlocker | null {
  if (!gate.known) return attackBlocker(card);
  if (gate.canAttack(card.instance_id)) return null;
  return attackBlocker(card) ?? "unavailable";
}

// planAttackAll buckets every creature the viewer controls on the
// battlefield and lists the seats they may attack. Step gating is the
// caller's job — both call sites already know whether the cursor is
// in declare_attackers. `gate` is attackRefusal's: the frame's full
// lookup, when `viewerID` is the frame's viewer.
export function planAttackAll(
  view: GameView | null | undefined,
  viewerID: string | null | undefined,
  gate: LegalActions = NO_LEGAL_ACTIONS,
): AttackAllPlan {
  const plan: AttackAllPlan = {
    eligible: [],
    declared: [],
    blocked: [],
    defenders: [],
    targets: {},
    exertable: [],
    enlistable: {},
  };
  if (!view || !viewerID) return plan;

  for (const seat of view.seats ?? []) {
    if (seat.id === viewerID || seat.eliminated) continue;
    plan.defenders.push(seat);
  }

  for (const card of view.battlefield?.cards ?? []) {
    if (card.controller !== viewerID || !isCreature(card)) continue;
    if (card.attacking_target) {
      plan.declared.push(card);
      continue;
    }
    const reason = attackRefusal(card, gate);
    if (reason) {
      plan.blocked.push({ card, reason });
      continue;
    }
    plan.eligible.push(card);
    if (gate.known) plan.targets[card.instance_id] = gate.attackTargets(card.instance_id);
    if (gate.canExertOnAttack(card.instance_id)) plan.exertable.push(card.instance_id);
    const enlist = gate.enlistOnAttack(card.instance_id);
    if (enlist.length > 0) plan.enlistable[card.instance_id] = enlist;
  }
  return plan;
}

// eligibleAt is the part of the plan an "attack with all" at ONE seat
// would send: every eligible creature the server lets attack that seat
// (ADR 0106 §2). Xantcha is eligible, and is left out at its owner's
// button only. A creature the frame lists no targets for counts at
// every seat; the server's bulk verb still skips one it disagrees with.
export function eligibleAt(plan: AttackAllPlan, defenderSeatID: string): CardView[] {
  return plan.eligible.filter((c) => {
    const t = plan.targets[c.instance_id];
    return !t || t.includes(defenderSeatID);
  });
}

// exertChoiceAt reports whether an attack with all at ONE seat would
// include a creature that may be exerted as it attacks (ADR 0130 §7,
// owner decision 1). Then the player is asked, in the picker, rather
// than the bulk verb choosing "no" for them (CR 508.1g).
export function exertChoiceAt(plan: AttackAllPlan, defenderSeatID: string): boolean {
  if (plan.exertable.length === 0) return false;
  return eligibleAt(plan, defenderSeatID).some((c) => plan.exertable.includes(c.instance_id));
}

// enlistChoiceAt reports whether an attack with all at ONE seat would
// include a creature that may enlist another (#5658). Then the player is
// asked, in the picker: sending everything would both answer "no" for
// them and take away every creature it could have enlisted.
export function enlistChoiceAt(plan: AttackAllPlan, defenderSeatID: string): boolean {
  return eligibleAt(plan, defenderSeatID).some((c) => c.instance_id in plan.enlistable);
}

// AttackAllParams is the wire shape of the bulk declare_attackers
// action. Mirrors the params struct in
// server/internal/actions/actions.go.
// Declared as a type alias rather than an interface so it carries an
// implicit index signature and drops straight into the context menu's
// `Record<string, unknown>` params slot without a cast.
export type AttackAllParams = {
  // `exert`: ADR 0130 §5, the choice to exert that attacker as it
  // attacks. Sent only as true; absent means no.
  // `enlist`: #5658, the creature that attacker enlists. Absent for none.
  // `band`: ADR 0224, the band that attacker is in (CR 702.22c); the
  // entries sharing a number are one band. Absent for none.
  attackers: { attacker: string; target: string; exert?: true; enlist?: string; band?: number }[];
  // ADR 0080 (#1063): let the server tap lands for the CR 508.1h
  // attack tax when the mana pool alone cannot cover it. Always sent,
  // for the reason the cast chain sends it after its preview — a
  // declaration the player has confirmed at a price they were shown
  // should not then fail because the mana is in lands rather than in
  // the pool. It is inert at a table with no attack tax on it.
  auto_tap: true;
  // #1162: permanents the auto-tapper must not reach for when paying
  // the tax — the attack-tax picker's lock-a-land toggle
  // (AttackDeclarationModal.svelte), the declaration-shaped sibling
  // of the cast modal's `locked_sources`. Omitted rather than sent
  // empty, matching every other caller of this field on the wire.
  locked_sources?: string[];
  // #4198: how many of the tax's Phyrexian symbols are paid with 2 life
  // each (CR 107.4f), the attack dock's answer. Omitted at zero.
  phyrexian_life?: number;
};

// AttackAllOptions narrows a declaration built from an AttackAllPlan.
// Both fields are additive over the "attack with everything" default:
// omitting `only` keeps every eligible creature, and omitting
// `lockedSources` keeps the auto-tapper unrestricted.
export interface AttackAllOptions {
  // ADR 0224: the attackers the player put in one band (the picker's
  // Band toggles). Fewer than two is no band; the server judges the
  // band (CR 702.22c) and refuses the declaration whole if it is not.
  band?: readonly string[];
  // #1162: restrict the declaration to exactly these instance IDs
  // rather than every eligible creature — the attack-tax picker's
  // chosen subset, offered when "attack with all" is refused for want
  // of the CR 508.1h tax (ADR 0080) and the player has to choose which
  // attacks to pay for instead. An ID the plan no longer considers
  // eligible (a stale selection after a snapshot changed the board) is
  // dropped rather than sent, the same silent-skip posture
  // declare_attackers itself takes on the server.
  only?: readonly string[];
  // #1162: locked sources for the same declaration, carried straight
  // through to AttackAllParams.locked_sources.
  lockedSources?: readonly string[];
  // ADR 0130 §7: the attackers the player chose to exert as they attack
  // (the picker's Exert toggles). An ID the plan does not list as
  // exertable is dropped: the server refuses the whole declaration for
  // an exert it can't honour.
  exert?: readonly string[];
  // #5658: attacker id to the creature it enlists (the picker's row
  // choices). A pair the plan does not list, a creature that is itself
  // sent to attack, and a second attacker naming the same creature are
  // dropped: the server refuses the whole declaration for any of them.
  enlist?: Readonly<Record<string, string>>;
  // #4198: the Phyrexian symbols of the tax to pay with life, sent as
  // `phyrexian_life`. Zero or absent pays them all with mana.
  phyrexianLife?: number;
}

// attackAllParams builds the action payload aiming every eligible
// creature — or, with `opts.only`, an explicit subset of them — at one
// named seat. Returns null when there is nothing to send, so callers
// never fire an empty batch the server would reject.
export function attackAllParams(
  plan: AttackAllPlan,
  defenderSeatID: string,
  opts: AttackAllOptions = {},
): AttackAllParams | null {
  if (!plan.defenders.some((s) => s.id === defenderSeatID)) return null;
  const here = eligibleAt(plan, defenderSeatID);
  const attackers = opts.only ? here.filter((c) => opts.only!.includes(c.instance_id)) : here;
  if (attackers.length === 0) return null;
  const sent = new Set(attackers.map((c) => c.instance_id));
  const enlisted = new Set<string>();
  const params: AttackAllParams = {
    attackers: attackers.map((c) => {
      const entry: AttackAllParams["attackers"][number] =
        opts.exert?.includes(c.instance_id) && plan.exertable.includes(c.instance_id)
          ? { attacker: c.instance_id, target: defenderSeatID, exert: true as const }
          : { attacker: c.instance_id, target: defenderSeatID };
      const pick = opts.enlist?.[c.instance_id];
      if (
        pick &&
        plan.enlistable[c.instance_id]?.includes(pick) &&
        !sent.has(pick) &&
        !enlisted.has(pick)
      ) {
        enlisted.add(pick);
        entry.enlist = pick;
      }
      return entry;
    }),
    auto_tap: true,
  };
  // ADR 0224: the picker's Band toggles, one band at this defender.
  if (opts.band && opts.band.length > 0) {
    params.attackers = withBand(params.attackers, opts.band);
  }
  if (opts.lockedSources && opts.lockedSources.length > 0) {
    params.locked_sources = [...opts.lockedSources];
  }
  if (opts.phyrexianLife && opts.phyrexianLife > 0) {
    params.phyrexian_life = opts.phyrexianLife;
  }
  return params;
}

// attackTaxOn is the CR 508.1h price of attacking one seat, read off
// the turn's server-priced attack_targets (ADR 0080, #1063). "" when
// attacking it is free, or when the field is absent — an older server,
// or a step that is not declare_attackers.
//
// PER CREATURE. The wire field is a per-target flat rate because every
// printed attack tax charges the same for every creature; a whole
// declaration pays it once per attacker, which is what
// attackAllTaxLabel spells out.
export function attackTaxOn(view: GameView | null | undefined, defenderSeatID: string): string {
  const row = view?.turn?.attack_targets?.find(
    (t) => t.kind === "player" && t.id === defenderSeatID,
  );
  return row?.tax ?? "";
}

// attackTaxLifeOn is the life one creature pays to attack a seat
// (#5869, `attack_targets[].tax_life`), 0 when none.
export function attackTaxLifeOn(view: GameView | null | undefined, defenderSeatID: string): number {
  const row = view?.turn?.attack_targets?.find(
    (t) => t.kind === "player" && t.id === defenderSeatID,
  );
  return row?.tax_life ?? 0;
}

// attackPriceText renders a mana string and a life amount as one price,
// the way the server's AttackTaxPrice.Describe does: "{2}", "2 life",
// "{2} and 2 life". "" when both are empty.
export function attackPriceText(mana: string, life: number): string {
  if (life <= 0) return mana;
  return mana ? `${mana} and ${life} life` : `${life} life`;
}

// attackTaxText is the per-creature price of attacking a seat, mana and
// life together, for a control's hint. "" when attacking it is free.
export function attackTaxText(view: GameView | null | undefined, defenderSeatID: string): string {
  return attackPriceText(attackTaxOn(view, defenderSeatID), attackTaxLifeOn(view, defenderSeatID));
}

// attackTaxLabelForCount is attackAllTaxLabel's arithmetic,
// parameterised by an arbitrary attacker count rather than
// `plan.eligible.length` — factored out for #1162's subset picker,
// whose running total changes as the player checks attackers on and
// off rather than always naming the whole eligible set.
//
// The TOTAL is not re-derived from the per-creature string — it is
// that string repeated, which is exactly what the server charges and
// concatenates (three attackers into Propaganda is "{2}{2}{2}"). No
// arithmetic here means no way for the client to disagree with the
// price it is about to commit the player to.
//
// `life` (#5869) is the life one creature pays; the total is it times n.
export function attackTaxLabelForCount(each: string, n: number, life = 0): string {
  if ((!each && life <= 0) || n <= 0) return "";
  const one = attackPriceText(each, life);
  if (n === 1) return `costs ${one}`;
  return `costs ${one} each, ${attackPriceText(each.repeat(n), life * n)} for all ${n}`;
}

// attackAllTaxLabel is the clause the attack-all control appends when
// the target taxes attacks: "costs {2} each, {2}{2}{2} for all 3".
// Empty when the attack is free, so the caller drops the clause rather
// than printing a stray separator.
export function attackAllTaxLabel(
  view: GameView | null | undefined,
  plan: AttackAllPlan,
  defenderSeatID: string,
): string {
  return attackTaxLabelForCount(
    attackTaxOn(view, defenderSeatID),
    eligibleAt(plan, defenderSeatID).length,
    attackTaxLifeOn(view, defenderSeatID),
  );
}

// blockedSummary renders the "why not everything" hint: counts by
// reason, most-common first, e.g. "3 tapped, 1 defender". Empty
// string when nothing is blocked, so the caller can drop the clause
// entirely rather than printing a stray separator.
export function blockedSummary(blocked: readonly BlockedAttacker[]): string {
  if (blocked.length === 0) return "";
  const counts = new Map<AttackBlocker, number>();
  for (const b of blocked) counts.set(b.reason, (counts.get(b.reason) ?? 0) + 1);
  return [...counts.entries()]
    .sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0]))
    .map(([reason, n]) => `${n} ${BLOCKER_LABELS[reason]}`)
    .join(", ");
}

// seatLabel is the name to put on an attack-all button. Prefers the
// Discord display name the way the seat headers do.
export function seatLabel(seat: PlayerView): string {
  return seat.display_name || seat.name;
}

// attackAllLabel is the full button copy. It always names the target,
// because "attack all" on its own is ambiguous at a four-player
// table — the control the player presses has to say who gets hit.
export function attackAllLabel(plan: AttackAllPlan, seat: PlayerView): string {
  const n = eligibleAt(plan, seat.id).length;
  return L.attackAll(seatLabel(seat), n);
}

// ---- #1533: attack-with-all under a CR 508.1c count limit ----------
//
// Silent Arbiter ("no more than one creature can attack each combat")
// and Crawlspace ("no more than two creatures can attack you each
// combat") make the bulk verb refuse an over-full swing WHOLE, with
// `illegal_attack` / `attack_limit`: which creatures stay home is the
// attacking player's choice (ADR 0045 Decision 44). The answer is the
// attack-tax picker (AttackDeclarationModal.svelte), capped at the
// room the server publishes per target. Nothing here derives a limit.
// Who a limit protects and how many are already attacking are the
// engine's to count (ADR 0045 §6), and `attack_targets[].attack_limit`
// is that count.

// attackLimitOn is how many MORE creatures may be declared attacking
// one seat this combat, read off the turn's attack_targets (ADR 0045
// Decision 46). null when no limit counts that seat, or when the field
// is absent (an older server, or a step that is not declare_attackers).
// 0 is a real answer (the limit is used up), so callers test for
// null, never for truthiness.
export function attackLimitOn(
  view: GameView | null | undefined,
  defenderSeatID: string,
): number | null {
  const row = view?.turn?.attack_targets?.find(
    (t) => t.kind === "player" && t.id === defenderSeatID,
  );
  return row?.attack_limit ?? null;
}

// attackLimitBinds reports whether a limit keeps "attack with all"
// from sending every eligible creature at one seat: the room is
// smaller than the eligible set.
export function attackLimitBinds(
  view: GameView | null | undefined,
  plan: AttackAllPlan,
  defenderSeatID: string,
): boolean {
  const room = attackLimitOn(view, defenderSeatID);
  return room !== null && room < eligibleAt(plan, defenderSeatID).length;
}

// offersAttackPicker is whether the attack-all cluster shows the
// "choose attackers…" control beside a seat: when attacking it is
// taxed (#1162, the seat may afford only some of the swing), when a
// limit binds and still has room (#1533, only some of it may attack at
// all), and (#2441) whenever more than one creature can attack that
// seat, so a subset is one pick away with no tax or limit in play. A
// used-up limit (room 0) leaves nothing to choose, and a single
// attacker is what the per-creature click is for.
export function offersAttackPicker(
  view: GameView | null | undefined,
  plan: AttackAllPlan,
  defenderSeatID: string,
): boolean {
  if (attackTaxText(view, defenderSeatID)) return true;
  if (attackLimitOn(view, defenderSeatID) === 0) return false;
  // ADR 0130 §7: a creature that may be exerted is a choice to make,
  // even when it is the only attacker.
  if (exertChoiceAt(plan, defenderSeatID)) return true;
  // #5658: so is a creature that may enlist another.
  if (enlistChoiceAt(plan, defenderSeatID)) return true;
  return eligibleAt(plan, defenderSeatID).length > 1;
}

// seedAttackSelection is what the picker checks when it opens: every
// eligible creature or, under a limit, the first `cap` of them, so the
// confirm button is live at once and sends a declaration the server
// accepts. Board order, the order the rows are listed in.
export function seedAttackSelection(eligible: readonly CardView[], cap: number | null): string[] {
  const ids = eligible.map((c) => c.instance_id);
  return cap === null ? ids : ids.slice(0, Math.max(0, cap));
}

// toggleAttackSelection checks or unchecks one attacker, refusing to
// check one more than `cap` allows. The picker disables those rows as
// well; this is the rule it disables them by, kept in one place.
export function toggleAttackSelection(
  selected: readonly string[],
  id: string,
  cap: number | null,
): string[] {
  if (selected.includes(id)) return selected.filter((x) => x !== id);
  if (cap !== null && selected.length >= cap) return [...selected];
  return [...selected, id];
}

// attackLimitSentence is the picker's explanation when it opens without
// the server's refusal sentence (from the proactive "choose attackers…"
// control): the number and the seat, both read off the view.
export function attackLimitSentence(room: number, seatName: string): string {
  if (room <= 0) return `No more creatures can attack ${seatName} this combat.`;
  return `Only ${room} more creature${room === 1 ? "" : "s"} can attack ${seatName} this combat.`;
}

// BulkAttackAttempt is the one "attack with all" declaration that can
// be in flight: the seat it aimed at, and the action frame id
// sendAction returned for it.
export interface BulkAttackAttempt {
  defenderSeatID: string;
  frameID: string;
}

// BulkAttackRefusal is a refusal of that declaration the client can
// answer with the attackers picker: an unpaid tax (#1162) or a count
// limit (#1533).
export interface BulkAttackRefusal {
  kind: "tax" | "limit";
  defenderSeatID: string;
}

// bulkAttackRefusal claims the current error for the last "attack with
// all" only when it is the server's answer to THAT frame (an error
// frame echoes the refused action's id). Anything else stays with the
// generic toast. Under Silent Arbiter the usual refusal is a single
// click-declared attacker, and offering a picker for a bulk swing sent
// earlier would answer the wrong action.
export function bulkAttackRefusal(
  err: { code: string; reason?: string; replyTo?: string } | null | undefined,
  attempt: BulkAttackAttempt | null | undefined,
): BulkAttackRefusal | null {
  if (!err || !attempt || !err.replyTo || err.replyTo !== attempt.frameID) return null;
  if (err.code === ErrorCode.AttackTaxUnpaid) {
    return { kind: "tax", defenderSeatID: attempt.defenderSeatID };
  }
  if (err.code === ErrorCode.IllegalAttack && err.reason === "attack_limit") {
    return { kind: "limit", defenderSeatID: attempt.defenderSeatID };
  }
  return null;
}

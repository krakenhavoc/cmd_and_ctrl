// tokenGroups — identical tokens share one card on the board (#1724).
//
// A token-heavy board (twenty 1/1 Soldiers, a pile of Treasures) used
// to draw every token as its own full card and push the rest of the
// table off the screen. The rows now fold tokens that LOOK the same
// into a group and draw at most two cards for it: one for the
// untapped members and one for the tapped ones, each with a count.
// Clicking a group opens a list of every member (TokenGroupModal),
// which is where one, N or all of them are picked for an action.
//
// The rules below are the whole contract, and each is here for a
// reason the board would otherwise get wrong:
//
//   - Tokens group by the looser rules below. Nontoken permanents
//     (#3046) group too, but only when they are identical in
//     everything the wire says about them (cardGroupKey): counters,
//     damage, summoning sickness, combat, goad, chosen names, art.
//     Anything that differs splits the pile. A token never groups
//     with a card, even a card it is a copy of. The land strip keeps
//     its own name piles, so a row drawn as a strip passes
//     `nontoken: false` and only its tokens group.
//   - The key is what the table SEES: controller, name, type line,
//     colours, the token's printed text, and power / toughness with
//     the P/T counters taken back off. Counters stay in the group (the
//     issue's resolved open question: the compact visual wins) and
//     show as a badge on the member's row in the list.
//   - Combat is visible state, so an attacker only groups with tokens
//     attacking the same thing, and a blocker with tokens blocking the
//     same attackers. That keeps every combat arrow's endpoint on a
//     card that really is in that fight.
//   - A token wearing an Equipment or an Aura keeps its group even
//     when the attachment changed its P/T: it joins the group of an
//     unadorned token that otherwise matches. The attachment itself is
//     still drawn behind the group's card, so it never leaves the
//     board, and its name is a badge on the row.
//     A nontoken permanent with anything attached never groups.
//   - Commanders never group, nor does a card the viewer can't see.
//   - Face-down and phased-out objects never group: the first shows a
//     card back that must not be merged with anything, the second is
//     "treated as though it does not exist" and is drawn inert. Nor
//     does a Ring-bearer (ADR 0114): its marker belongs on one card.
//   - A group needs two members. A lone token draws as itself.
//
// Nothing here hides a choice: every member is still reachable through
// the list, and every hidden member keeps an anchor with its instance
// ID on the group's card (BattlefieldRow), so an arrow or a picker that
// looks a card up by `[data-instance-id]` still finds where it is.

import { blockedAttackersOf } from "./attackTargets";
import type { CardView } from "./protocol";

// isToken is the test the engine makes (game.Card.IsToken): "Token" is
// a supertype on the type line, and the view's type line is the
// effective one, which keeps the supertype.
//
// ADR 0078 puts the same answer on the wire directly (`is_token`), so
// a server that has it wins outright — no reason to keep re-deriving
// from a string once the field exists. The type-line test survives as
// the fallback for a view (or a fixture) that predates the field, so
// nothing here needed to change the day it shipped.
export function isToken(c: Pick<CardView, "type_line" | "is_token">): boolean {
  if (c.is_token !== undefined) return c.is_token;
  return !!c.type_line && /\btoken\b/i.test(c.type_line);
}

// ptCounterDelta is what the P/T counters on a permanent add, for every
// "+N/+M" kind (CR 122.1a) — the client's copy of game.PTCounterDelta,
// so a group key can take counters back off the wire's P/T.
export function ptCounterDelta(counters: Record<string, number> | undefined): {
  power: number;
  toughness: number;
} {
  let power = 0;
  let toughness = 0;
  for (const [name, n] of Object.entries(counters ?? {})) {
    if (!(n > 0)) continue;
    const m = /^([+-])(\d{1,3})\/([+-])(\d{1,3})$/.exec(name);
    if (!m) continue;
    power += (m[1] === "-" ? -1 : 1) * Number(m[2]) * n;
    toughness += (m[3] === "-" ? -1 : 1) * Number(m[4]) * n;
  }
  return { power, toughness };
}

// basePT is the P/T a token shows with its P/T counters taken off:
// the wire's power is clamped at zero, so the signed value comes from
// negative_power when there is one.
function basePT(c: CardView): string {
  if (c.power === undefined && c.toughness === undefined) return "";
  const d = ptCounterDelta(c.counters);
  const signedPower = (c.negative_power ?? 0) < 0 ? c.negative_power! : (c.power ?? 0);
  return `${signedPower - d.power}/${(c.toughness ?? 0) - d.toughness}`;
}

// canGroup reports whether a token may be folded into a group at all.
export function canGroup(c: CardView): boolean {
  if (!isToken(c)) return false;
  return canPile(c);
}

// canPile is what rules a permanent out of any pile, token or not.
function canPile(c: CardView): boolean {
  if (c.is_commander || c.is_companion || c.face_down || c.phased_out || c.known_by_you === false)
    return false;
  // ADR 0114: a Ring-bearer is one of a kind (one per player), and its
  // marker must stay on a card of its own rather than behind a count.
  if (c.ring_bearer) return false;
  return true;
}

// looseKey is every part of the group key except P/T — the part an
// attachment cannot change.
function looseKey(c: CardView): string {
  const combat = c.attacking_target
    ? `atk:${c.attacking_target_kind ?? "player"}:${c.attacking_target}`
    : blockedAttackersOf(c).length > 0
      ? `blk:${blockedAttackersOf(c).sort().join(",")}`
      : "";
  return [
    c.controller,
    c.name,
    c.type_line ?? "",
    [...(c.colors ?? [])].sort().join(""),
    c.token_text ?? "",
    combat,
  ].join("\u0001");
}

// tokenGroupKey is the key two tokens must share to group, or null for
// a card that never groups. Exported for tests; the board goes through
// groupTokens, which also folds in the attachment rule.
export function tokenGroupKey(c: CardView): string | null {
  if (!canGroup(c)) return null;
  return `${looseKey(c)}\u0001${basePT(c)}`;
}

// The parts of a card view that are about WHERE or WHICH it is, not
// what it looks like: they never split a pile. `tapped` is handled by
// the pile's two halves (rowEntries).
const PER_INSTANCE = new Set(["instance_id", "battle_x", "battle_y", "tapped"]);

// The ability lists carry per-instance detail that is not on the card
// face: legal targets and cost options name other permanents (two
// copies of "tap another untapped creature" each offer the other), and
// availability flags follow the moment. A pile keeps only what marks
// the copies apart for good: which abilities each has, from where,
// and whether one is spent (an exhaust ability).
const ABILITY_LISTS = new Set([
  "activated_abilities",
  "zone_abilities",
  "mana_abilities",
  "zone_mana_abilities",
]);
function abilityShape(a: Record<string, unknown>): unknown {
  return [
    a.ref ?? a.index,
    a.label ?? "",
    a.granted_by ?? null,
    a.borrowed_from ?? null,
    !!a.exhausted,
  ];
}

// canonical serialises a value with its object keys sorted, so two
// views built in different field orders give the same string.
function canonical(v: unknown): string {
  if (Array.isArray(v)) return `[${v.map(canonical).join(",")}]`;
  if (v && typeof v === "object") {
    const o = v as Record<string, unknown>;
    return `{${Object.keys(o)
      .filter((k) => o[k] !== undefined)
      .sort()
      .map((k) => `${JSON.stringify(k)}:${canonical(o[k])}`)
      .join(",")}}`;
  }
  return JSON.stringify(v) ?? "null";
}

// cardGroupKey is the key two NONTOKEN permanents must share to pile
// (#3046), or null for a card that never piles. It is the whole view
// minus PER_INSTANCE, with the ability lists cut down to abilityShape.
// Strict on purpose: a printed card the player may want to tell apart
// is never hidden behind a count. Exported for tests.
export function cardGroupKey(c: CardView): string | null {
  if (isToken(c) || !canPile(c)) return null;
  const view: Record<string, unknown> = {};
  for (const [k, v] of Object.entries(c)) {
    if (PER_INSTANCE.has(k)) continue;
    view[k] =
      ABILITY_LISTS.has(k) && Array.isArray(v)
        ? v.map((a) => abilityShape(a as Record<string, unknown>))
        : v;
  }
  return `${CARD_KEY}${canonical(view)}`;
}
const CARD_KEY = "card\u0001";

// GroupOptions:
//   - nontoken: identical nontoken permanents pile (#3046). On by
//     default; the land strip turns it off to keep its name piles.
//   - highlight: what the board is lighting on a card right now (its
//     ready pips, combat rings, a targeting or choice ring, a combat
//     selection), as a string. A nontoken pile draws one card per
//     distinct highlight, so a ring on the pile always means "every
//     copy drawn here", never "one of them, somewhere". The group (and
//     so its member list) stays whole. Token groups keep #1724's rule:
//     the card lights when any member does.
export interface GroupOptions {
  nontoken?: boolean;
  highlight?: (c: CardView) => string;
}

export interface TokenGroup {
  key: string;
  // Every member, in the order the row was given them (battle_x).
  members: CardView[];
}

// groupTokens assigns each card of a row to its group key. Cards that
// do not group, and groups of one, are absent from the result. The
// attachment rule: a token carrying an Equipment or an Aura takes the
// key of the first unadorned token with the same loose key when its
// own full key has no unadorned member (the attachment changed its
// P/T, which the client cannot subtract).
export function groupTokens(
  cards: readonly CardView[],
  attachmentsByHost: Record<string, readonly CardView[]> = {},
  opts: GroupOptions = {},
): Map<string, TokenGroup> {
  const nontoken = opts.nontoken ?? true;
  const adorned = (c: CardView) => (attachmentsByHost[c.instance_id] ?? []).length > 0;
  const plainKeys = new Set<string>();
  const plainByLoose = new Map<string, string>();
  for (const c of cards) {
    const k = tokenGroupKey(c);
    if (k === null || adorned(c)) continue;
    plainKeys.add(k);
    const lk = looseKey(c);
    if (!plainByLoose.has(lk)) plainByLoose.set(lk, k);
  }
  const groups = new Map<string, TokenGroup>();
  for (const c of cards) {
    let k = tokenGroupKey(c);
    if (k === null) {
      // A nontoken pile is exact: nothing attached, nothing folded in.
      k = nontoken && !adorned(c) ? cardGroupKey(c) : null;
      if (k === null) continue;
    }
    if (adorned(c) && !plainKeys.has(k)) k = plainByLoose.get(looseKey(c)) ?? k;
    const g = groups.get(k);
    if (g) g.members.push(c);
    else groups.set(k, { key: k, members: [c] });
  }
  for (const [k, g] of groups) if (g.members.length < 2) groups.delete(k);
  return groups;
}

// RowEntry is one thing a battlefield row draws: a card on its own, or
// one half (untapped or tapped) of a token group.
export type RowEntry =
  | { kind: "card"; key: string; card: CardView }
  | {
      kind: "group";
      // Unique per half: the group key plus the half.
      key: string;
      groupKey: string;
      tapped: boolean;
      // The member drawn on the board — the plainest one of this half.
      rep: CardView;
      // This half's members, rep included, in row order.
      members: CardView[];
    };

// plainest picks the member drawn on the group's card: the first with
// no counters, no damage and nothing attached, so the card on the
// board shows what the group has in common rather than one member's
// extras. Falls back to the first member.
function plainest(
  members: readonly CardView[],
  attachmentsByHost: Record<string, readonly CardView[]>,
): CardView {
  return (
    members.find(
      (c) =>
        Object.values(c.counters ?? {}).every((n) => !(n > 0)) &&
        !(c.damage_marked && c.damage_marked > 0) &&
        (attachmentsByHost[c.instance_id] ?? []).length === 0,
    ) ?? members[0]
  );
}

// rowEntries folds a row's cards (already in display order) into what
// the row draws. A group is placed where its first member stood, and
// its two halves sit side by side there — untapped, then tapped — so
// the group does not move when one of its tokens taps or untaps. A
// half with a single member draws as a plain card (it is clicked
// directly, and a "×1" badge would say nothing); a half with two or
// more is a group card.
export function rowEntries(
  cards: readonly CardView[],
  attachmentsByHost: Record<string, readonly CardView[]> = {},
  opts: GroupOptions = {},
): RowEntry[] {
  const groups = groupTokens(cards, attachmentsByHost, opts);
  const groupOf = new Map<string, TokenGroup>();
  for (const g of groups.values()) for (const m of g.members) groupOf.set(m.instance_id, g);
  const out: RowEntry[] = [];
  const placed = new Set<string>();
  for (const c of cards) {
    const g = groupOf.get(c.instance_id);
    if (!g) {
      out.push({ kind: "card", key: c.instance_id, card: c });
      continue;
    }
    if (placed.has(g.key)) continue;
    placed.add(g.key);
    const lit = g.key.startsWith(CARD_KEY) ? opts.highlight : undefined;
    for (const tapped of [false, true]) {
      // Each half splits further by highlight, in row order (#3046).
      const parts = new Map<string, CardView[]>();
      for (const m of g.members) {
        if (!!m.tapped !== tapped) continue;
        const sig = lit ? lit(m) : "";
        const part = parts.get(sig);
        if (part) part.push(m);
        else parts.set(sig, [m]);
      }
      for (const [sig, half] of parts) {
        if (half.length === 1) {
          out.push({ kind: "card", key: half[0].instance_id, card: half[0] });
          continue;
        }
        out.push({
          kind: "group",
          key: `group:${tapped ? "t" : "u"}:${sig ? `${sig}:` : ""}${g.key}`,
          groupKey: g.key,
          tapped,
          rep: plainest(half, attachmentsByHost),
          members: half,
        });
      }
    }
  }
  return out;
}

// groupMembersOf resolves a group key back to its live members, for
// the list modal: it is opened from a snapshot and must follow the
// board as tokens arrive, leave or change.
export function groupMembersOf(
  cards: readonly CardView[],
  attachmentsByHost: Record<string, readonly CardView[]>,
  groupKey: string,
): CardView[] {
  return groupTokens(cards, attachmentsByHost).get(groupKey)?.members ?? [];
}

// ---- The list's selection (TokenGroupModal) ----

// GroupListMode is what a selection in the list is FOR, which decides
// the action buttons and which members "select N" and "all" reach for.
//   - target: a targeting prompt is live and some member is legal.
//   - attack: the viewer is declaring attackers with their own group.
//   - block:  the viewer is declaring blockers with their own group.
//   - tap:    no prompt; the viewer may tap and untap these.
//   - look:   none of the above (an opponent's group, a spectator).
export type GroupListMode = "target" | "attack" | "block" | "tap" | "look";

export interface GroupListContext {
  // Whether the targeting prompt accepts this member.
  isLegalTarget?: (c: CardView) => boolean;
  // Why a member can't attack right now, or null when it can.
  attackBlocker?: (c: CardView) => string | null;
  // #9651: whether a member is already staged to attack.
  isStaged?: (c: CardView) => boolean;
}

// bulkCandidates is what "select N" and "all" pick from, in the order
// they pick it. For an attack it is exactly the members that can
// attack now — untapped, not summoning sick, not already attacking or
// staged to (#9651) — so "attack with 5" never spends a slot on a token
// the server would skip, and a second batch never re-aims the first. A
// block reaches for the untapped members; a target prompt for
// the legal ones. Tapping takes untapped first, so "select 3, tap"
// taps three that were untapped.
export function bulkCandidates(
  members: readonly CardView[],
  mode: GroupListMode,
  ctx: GroupListContext = {},
): CardView[] {
  switch (mode) {
    case "target":
      return members.filter((c) => ctx.isLegalTarget?.(c) ?? false);
    case "attack":
      return members.filter(
        (c) =>
          !c.attacking_target &&
          !(ctx.isStaged?.(c) ?? false) &&
          (ctx.attackBlocker?.(c) ?? null) === null,
      );
    case "block":
      return members.filter((c) => !c.tapped);
    case "tap":
      return [...members.filter((c) => !c.tapped), ...members.filter((c) => !!c.tapped)];
    default:
      return [...members];
  }
}

// selectFirstN is "select N": the first n candidates' IDs, clamped to
// what there is.
export function selectFirstN(candidates: readonly CardView[], n: number): string[] {
  const k = Math.max(0, Math.min(Math.floor(n), candidates.length));
  return candidates.slice(0, k).map((c) => c.instance_id);
}

// toggleSelection flips one ID in or out.
export function toggleSelection(selected: readonly string[], id: string): string[] {
  return selected.includes(id) ? selected.filter((x) => x !== id) : [...selected, id];
}

// liveSelection drops IDs that are no longer members (a token died or
// left the group while the list was open), so an action never sends a
// stale one. Returns the same array when nothing changed.
export function liveSelection(selected: string[], members: readonly CardView[]): string[] {
  const ids = new Set(members.map((c) => c.instance_id));
  const kept = selected.filter((id) => ids.has(id));
  return kept.length === selected.length ? selected : kept;
}

// RowBadge is one small label on a member's row: what makes this token
// different from the card drawn on the board.
export interface RowBadge {
  kind: "counter" | "attachment" | "damage" | "sick" | "tapped" | "combat" | "reason";
  text: string;
}

// rowBadges lists a member's differences, in a fixed order: counters,
// attachments, damage, summoning sickness, tapped, combat, and last
// the reason the current action can't use it.
export function rowBadges(
  c: CardView,
  attachments: readonly CardView[] = [],
  reason: string | null = null,
): RowBadge[] {
  const out: RowBadge[] = [];
  for (const [name, n] of Object.entries(c.counters ?? {})) {
    if (!(n > 0)) continue;
    out.push({ kind: "counter", text: n === 1 ? name : `${name} ×${n}` });
  }
  for (const a of attachments) out.push({ kind: "attachment", text: a.name || "attachment" });
  if (c.damage_marked && c.damage_marked > 0) {
    out.push({ kind: "damage", text: `${c.damage_marked} damage` });
  }
  if (c.summoning_sick) out.push({ kind: "sick", text: "summoning sick" });
  if (c.tapped) out.push({ kind: "tapped", text: "tapped" });
  if (c.attacking_target) out.push({ kind: "combat", text: "attacking" });
  else if (blockedAttackersOf(c).length > 0) out.push({ kind: "combat", text: "blocking" });
  if (reason) out.push({ kind: "reason", text: reason });
  return out;
}

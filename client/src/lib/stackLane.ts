// stackLane — the one model of "what is on the stack, and what does it
// mean", shared by every way the board draws the stack (#1467).
//
// ADR 0119 §1 added a fifth design, the pile (large cards on the
// left of the table), and made it the default.
//
// #1467 asked for the stack to move from a small docked card to the
// centre of the table, in three competing designs (a fan of cards with
// target arrows, a spotlight on the next item, a compact numbered
// ribbon) that a player picks between in Settings. Three designs over
// one set of rules is exactly the case client/README.md's "pull the
// decision into lib and test it" is for: if each design derived its
// own names, targets and ordering from the wire, the three would drift
// apart the first time one was fixed. So every derivation lives here,
// the docked StackOverlay reads it too, and a design is presentation
// only.
//
// What the model answers, per item:
//
//   - the name, verbatim (an ability's label is never reworded), and
//     the text to draw: an ability's printed Oracle text when the
//     server sends it (#3830), else the name;
//   - which card to draw and which card the hover preview may zoom
//     (for an ability, its source permanent — `previewableCard` is the
//     rule for whether the viewer may see it at all, #697);
//   - who controls it, and their seat colour;
//   - a short effect summary, when one can be stated honestly;
//   - each target resolved to a name and to WHERE it lives — a
//     permanent, a player, another stack item, or a card in some other
//     zone — plus a viewer-relative phrase ("your Lightning Bolt");
//   - the chips the compact overlay has always shown.
//
// And for the whole stack: resolution order (top first), the pending
// triggers after it, the plain-words line for the top item, and who
// holds priority.
//
// HONESTY. The effect summary never invents rules text. It has three
// sources and nothing else:
//
//   1. an ability's own label, which the server writes as
//      "<card> — <what happens>" (docs/adding-cards.md); the part after the
//      dash is the summary;
//   2. a modal spell's chosen mode labels (#764), which are oracle
//      bullets;
//   3. the card's own oracle text, when the host can supply it and it
//      is one of two shapes read strictly — a lone "Counter target
//      <spell>." sentence, or a lone "<Name> deals N damage to <…>."
//      sentence. "Counter target spell unless its controller pays
//      {3}." does NOT count, because "counters your Lightning Bolt"
//      would be a claim the card does not make.
//
// Anything else summarises to null, and the top-item line falls back
// to "<name> resolves next". A wrong summary on the stack is worse than
// none: the player is deciding whether to respond to it.

import type {
  ActivatedAbilityView,
  CardView,
  PendingChoiceView,
  PlayerView,
  StackItemView,
  ZoneView,
} from "./protocol";
import { seatColor } from "./colors";
import { withAboutPlayer } from "./triggerAbout";
import { doubledTriggerLabel } from "./triggerDoubling";
import { previewableCard } from "./stackPreview";
import { waitingLine, waitingTriggers, type WaitingTriggers } from "./triggerBatch";

/** The five ways the board can draw the stack (settings.display.stackStyle). */
export type StackStyle = "pile" | "compact" | "fan" | "spotlight" | "ribbon";

/** Every style, in the order the settings panel lists them. */
export const STACK_STYLES: readonly StackStyle[] = [
  "pile",
  "compact",
  "fan",
  "spotlight",
  "ribbon",
];

/**
 * ADR 0119 §1: the pile of large cards on the left is the default, and
 * the style an unknown stored value falls back to.
 */
export const DEFAULT_STACK_STYLE: StackStyle = "pile";

/** The floating styles — every style but the docked "compact" panel. */
export type StackLaneStyle = Exclude<StackStyle, "compact">;

export function isStackStyle(v: unknown): v is StackStyle {
  return typeof v === "string" && (STACK_STYLES as readonly string[]).includes(v);
}

/** Where an item is: on the stack, or a trigger still waiting to go on it. */
export type StackLaneItemKind = "spell" | "triggered" | "activated" | "pending";

/**
 * Where a target lives. The issue names the first three; "card" is a
 * card in another zone — a graveyard card Eternal Witness returns, an
 * exiled card — which is none of them and must not be passed off as a
 * permanent.
 */
export type StackLaneTargetKind = "permanent" | "player" | "stack" | "card";

export interface StackLaneTarget {
  kind: StackLaneTargetKind;
  /** Card instance id, player id, or stack item id. */
  id: string;
  /** The bare name: "Birds of Paradise", "Bot 2", "Lightning Bolt". */
  name: string;
  /**
   * Whose it is: a permanent's or stack item's CONTROLLER, a card's
   * OWNER, or for a player target the player themself. Null when the
   * target could not be resolved against the snapshot.
   */
  ownerSeat: string | null;
  /** That seat's colour (seatColor), or the spectator grey. */
  ownerColor: string;
  /** True when the target is the viewer, or belongs to them. */
  isViewers: boolean;
  /** For a stack target: its 1-based position, top = 1. */
  stackPosition: number | null;
  /**
   * Viewer-relative words for the target: "your Lightning Bolt",
   * "Bot 2's Birds of Paradise", "you", "Bot 2". For a target of a
   * divided effect the share is part of it: "Llanowar Elves (2
   * counters)" (#4114).
   */
  phrase: string;
  /**
   * #4114: how much of a divided or distributed effect this target
   * gets (Armament Dragon's +1/+1 counters, Fireball's damage), from
   * the item's `distribution`. Null when the item divides nothing.
   */
  share: number | null;
  /** The share in words, as the phrase has it: "2 counters", "3 damage", "2". Null with no share. */
  shareText: string | null;
  /** The share said short for a badge on the target: "+2", "3 dmg", "2". Null with no share. */
  shareBadge: string | null;
}

/** What a divided amount counts, read off the text that divides it. */
export type ShareUnit = "damage" | "counters" | "none";

/**
 * Damage, counters, or neither (a bare number). Only an item that
 * divides something reaches this, so the unit is read from the text
 * that divides it: the word damage, or a counter with a kind in front
 * of it ("+1/+1 counters", "time counters").
 */
export function shareUnit(text: string): ShareUnit {
  if (/\bdamage\b/i.test(text)) return "damage";
  if (/\b[\w+/-]+ counters?\b/i.test(text)) return "counters";
  return "none";
}

/** "2 damage", "1 counter", "3": the share said in full. */
export function shareWords(n: number, unit: ShareUnit): string {
  if (unit === "damage") return `${n} damage`;
  if (unit === "counters") return `${n} ${n === 1 ? "counter" : "counters"}`;
  return String(n);
}

/** The share said short, for a badge on the board. */
export function shareShort(n: number, unit: ShareUnit): string {
  if (unit === "damage") return `${n} dmg`;
  if (unit === "counters") return `+${n}`;
  return String(n);
}

export type StackLaneChipTone = "plain" | "flag" | "manual";

export interface StackLaneChip {
  label: string;
  tone: StackLaneChipTone;
  title?: string;
}

/**
 * An effect summary, and which of the honest sources it came from.
 * `counter` and `damage` come from the oracle text; `text` from an
 * ability label or a mode label.
 */
export type StackLaneEffect =
  | { kind: "counter"; text: string }
  | { kind: "damage"; text: string; amount: string; recipients: string }
  | { kind: "text"; text: string };

export interface StackLaneItem {
  id: string;
  kind: StackLaneItemKind;
  /** The display name, verbatim — the spell's card name or the ability's label. */
  name: string;
  /**
   * #3830: what the item says where it is drawn. An ability's printed
   * Oracle text (the server's `ability_text`: "Whenever another creature
   * you control enters, Purphoros deals 2 damage to each opponent."),
   * else `name`. The one-line summary keeps the short label's effect,
   * and accessible names ("Counter …") keep `name`.
   */
  text: string;
  /**
   * The name of the card behind an ability (its source), or the
   * spell's own name. Null when the source cannot be named.
   */
  sourceName: string | null;
  /** The card whose art represents the item (the spell, or an ability's source). */
  artCard: CardView | null;
  /** The card the hover preview may zoom, or null when the viewer may not see it (#697). */
  previewCard: CardView | null;
  /**
   * ADR 0119 §1: the oracle text of `previewCard`, from the /cards
   * cache, for the pile's image `alt`. Null when the viewer may not see
   * the card, or the host has no text for it yet.
   */
  cardText: string | null;
  casterSeat: string;
  casterName: string;
  casterSeatNum: number;
  casterColor: string;
  casterIsViewer: boolean;
  /** A short effect summary, or null when none can be stated honestly. */
  effect: StackLaneEffect | null;
  targets: StackLaneTarget[];
  /** The compact overlay's target line, "→ a / b", exactly as it always read. "" with no targets. */
  targetText: string;
  /** True for the stack item that resolves next. Never true for a pending trigger. */
  isTop: boolean;
  /** 1-based position on the stack, top = 1. Null for a pending trigger. */
  position: number | null;
  /** The CR 603.2d doubled-trigger chip text, or null. */
  doubledLabel: string | null;
  /** Ids of the other stack items that target this one. */
  targetedBy: string[];
  /** The overlay's chips, in the order it has always drawn them. */
  chips: StackLaneChip[];
  /**
   * #1865 (ADR 0106 §1 amendment 2026-10-16): the activated abilities
   * this spell offers the VIEWER while it is on the stack — Lightning
   * Storm's "Discard a land card: …", which any player may activate. The
   * stack card's `zone_abilities`, which the server sends only to a seat
   * that may activate them. Empty for every other item.
   */
  abilities: ActivatedAbilityView[];
  /** The wire item, for handlers that send it back (counter, target). */
  raw: StackItemView;
}

export interface StackLanePriority {
  /** True when the viewer holds priority. */
  viewerHolds: boolean;
  /** Seat id of the holder, or null. */
  holderSeat: string | null;
  /** Name of the holder, or null. */
  holderName: string | null;
  /** #1307: Board's public-timing "considering a response" read, passed through. */
  considering: boolean;
}

export interface StackLaneModel {
  /** Every item: the stack top-first, then the pending triggers. */
  items: StackLaneItem[];
  /** Just the stack, top-first. */
  stackItems: StackLaneItem[];
  /** Just the pending triggers, in the order the server sent them. */
  pendingTriggers: StackLaneItem[];
  /** The item that resolves next, or null. */
  top: StackLaneItem | null;
  /** The plain-words line for the top item, from the viewer's side. "" when nothing is live. */
  summary: string;
  /**
   * #9269: the same line for the announcer, which also says whose the item
   * is unless it is the viewer's: a listener has no card, no seat colour
   * and no header to tell it by.
   */
  spoken: string;
  /**
   * #9269: what `spoken` is about. It changes with the top item, its place
   * in a run of the same item and its targets, and not when the item's own
   * effect text arrives, so the announcer reads each item once.
   */
  spokenKey: string;
  /**
   * #3817: the triggers waiting to go on the stack, by player and source
   * name, counting the ones still asking for a target. Empty unless the
   * input carried the pending choices.
   */
  waiting: WaitingTriggers[];
  /**
   * #3817: the batches in `waiting` (more than one trigger) as one
   * sentence ("Blood Artist ×40 waiting …"), or "".
   */
  waitingLine: string;
  priority: StackLanePriority;
  splitSecond: boolean;
  /** True iff there are stack items, pending triggers or triggers asking for a target. */
  live: boolean;
}

export interface StackLaneInput {
  stack: ZoneView;
  stackItems: StackItemView[] | undefined;
  pendingTriggers: StackItemView[] | undefined;
  /**
   * #3817: the pending choices, so the triggers still asking for a
   * target count as waiting. Optional: without them only the answered
   * triggers (`pendingTriggers`) do.
   */
  pendingChoices?: PendingChoiceView[];
  seats: PlayerView[];
  battlefield?: ZoneView;
  exile?: ZoneView;
  /** The face-up planes (ADR 0216): their abilities' sources, in no zone of the view (#8818). */
  planes?: CardView[];
  /** The viewer's seat id; null for a spectator (no "your"). */
  viewerID: string | null;
  /** The priority holder's seat id, or null. */
  priorityHolder: string | null;
  splitSecondActive: boolean;
  considering?: boolean;
  /**
   * The card's oracle text, when the host has it (the /cards cache).
   * Optional: without it spells summarise only from their mode labels.
   */
  oracleTextFor?: (card: CardView) => string | null | undefined;
}

/** The actions a lane style wires to its buttons. Every style gets the same set. */
export interface StackLaneControls {
  /** Counter an item (counter_spell / counter_ability). Absent for a spectator (#8825). */
  counter?(item: StackLaneItem): void;
  /**
   * #1865: activate one of the item's `abilities` (by its wire index)
   * through Board's announce chain. Absent where nothing can announce
   * (a spectator's lane).
   */
  activate?(item: StackLaneItem, abilityIndex: number): void;
  /** True when an in-progress targeting prompt may point at this item. */
  targetable(item: StackLaneItem): boolean;
  /** Complete that prompt on this item. */
  target(item: StackLaneItem): void;
  /** #322 hover preview: call on pointerenter / focusin and pointerleave / focusout. */
  hoverEnter(item: StackLaneItem): void;
  hoverLeave(item: StackLaneItem): void;
  /**
   * #10138: toggle the viewer's Stop here mark on a stack item, by id.
   * Absent where there are no marks (a spectator's lane).
   */
  stopHere?(id: string): void;
  /** #10138: the viewer's Stop here mark stands on this item. */
  stopMarked?(id: string): boolean;
}

/**
 * ADR 0119 §1: what the host measured for the pile. The other styles
 * ignore it.
 */
export interface StackPileSizing {
  /** The top card's width in px. */
  cardWidth: number;
  /** True while the viewer chooses a target: top card only, small. */
  shrunk: boolean;
  /**
   * Lower cards the cascade shows (lib/stackPile.ts pileFit): fewer
   * than four on a short band. Unset: as many as pileDepth allows.
   */
  lowerShown?: number;
  /** Which way the cascade steps, toward the board's centre. Unset: right. */
  inward?: "right" | "left";
}

/** Props every floating lane style component takes. */
export interface StackLaneStyleProps {
  model: StackLaneModel;
  controls: StackLaneControls;
  pile?: StackPileSizing;
}

/** Whether the lane has anything to show — cheap enough for Board to ask every frame. */
export function stackLaneLive(
  stackItems: StackItemView[] | undefined,
  pendingTriggers: StackItemView[] | undefined,
): boolean {
  return (stackItems?.length ?? 0) > 0 || (pendingTriggers?.length ?? 0) > 0;
}

// ---------------------------------------------------------------- //

const EM_DASH = " — ";

/**
 * The effect half of a label written "<card> — <what happens>", or
 * null when the label has no dash (a cost-colon label, a bare name).
 */
export function labelEffect(label: string | undefined): string | null {
  if (!label) return null;
  const at = label.indexOf(EM_DASH);
  if (at < 0) return null;
  const tail = label.slice(at + EM_DASH.length).trim();
  return tail === "" ? null : tail;
}

/** The source half of such a label, or null. */
function labelSource(label: string | undefined): string | null {
  if (!label) return null;
  const at = label.indexOf(EM_DASH);
  if (at <= 0) return null;
  return label.slice(0, at).trim() || null;
}

function escapeRegExp(s: string): string {
  return s.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
}

/**
 * oracleEffect reads the two shapes the summary may state from a
 * card's oracle text, and nothing else. Each must be a whole
 * paragraph of one sentence, so a rider in the same paragraph ("…
 * unless its controller pays {3}", "… and you gain 3 life") rejects
 * the read rather than being silently dropped.
 */
export function oracleEffect(
  text: string | null | undefined,
  cardName: string,
  xValue?: number,
): StackLaneEffect | null {
  if (!text) return null;
  const paragraphs = text
    .split("\n")
    .map((p) => p.trim())
    .filter((p) => p !== "");
  const name = escapeRegExp(cardName);
  const damage = new RegExp(`^(?:${name}|This spell) deals (\\d+|X) damage to ([^.]+)\\.$`);
  for (const p of paragraphs) {
    const counter = /^Counter target ([^.]+)\.$/.exec(p);
    if (counter) {
      if (/\bunless\b|\binstead\b/i.test(counter[1])) return null;
      return { kind: "counter", text: `counter target ${counter[1]}` };
    }
    const dmg = damage.exec(p);
    if (dmg) {
      const recipients = dmg[2].trim();
      // "any target and you gain 3 life" is two effects; stating one of
      // them would read as the whole spell. "each creature and each
      // player" is one recipient list and is fine.
      if (/ and /.test(recipients) && !/^each [a-z ]+ and each [a-z ]+$/.test(recipients)) {
        return null;
      }
      const amount = dmg[1] === "X" && typeof xValue === "number" ? String(xValue) : dmg[1];
      return {
        kind: "damage",
        text: `${amount} damage to ${recipients}`,
        amount,
        recipients,
      };
    }
  }
  return null;
}

/** "a", "a and b", "a, b and c". */
export function joinPhrases(parts: string[]): string {
  if (parts.length <= 1) return parts[0] ?? "";
  return `${parts.slice(0, -1).join(", ")} and ${parts[parts.length - 1]}`;
}

export function possessive(name: string): string {
  return name.endsWith("s") ? `${name}'` : `${name}'s`;
}

// ---------------------------------------------------------------- //

/**
 * A card that is always face up and public: a face-up plane, a vanguard,
 * a Rank card. The server stamps no `known_by_you` on one, and an absent
 * stamp reads as "not known", which drew the card back.
 */
function publicCard(c: CardView): CardView {
  return c.known_by_you ? c : { ...c, known_by_you: true };
}

/** The cards of a seat's command zone the view holds outside a battlefield, hand or pile. */
function commandZoneCards(s: PlayerView): CardView[] {
  return [
    ...(s.command?.cards ?? []),
    ...(s.conspiracies ?? []),
    ...(s.vanguard ? [publicCard(s.vanguard.card)] : []),
    ...(s.rank ? [publicCard(s.rank)] : []),
  ];
}

const NIL_ID = "00000000-0000-0000-0000-000000000000";

/**
 * True for an ability the game itself makes, which has no source card:
 * the monarch's, the initiative's, rad counters', the planeswalking
 * ability (CR 901.8). The server sends the nil id for it.
 */
function isGameAbility(item: Pick<StackItemView, "kind" | "source_card_id">): boolean {
  return item.kind !== "spell" && (!item.source_card_id || item.source_card_id === NIL_ID);
}

/**
 * CR 901.8's planeswalking ability, by the label the server gives it
 * (queuePlaneswalkingAbilityLocked): "planeswalking ability — Bot 2
 * planeswalks".
 */
function isPlaneswalkingAbility(item: StackItemView): boolean {
  return isGameAbility(item) && labelSource(item.label) === "planeswalking ability";
}

export function buildStackLane(input: StackLaneInput): StackLaneModel {
  const {
    stack,
    seats,
    battlefield,
    exile,
    viewerID,
    priorityHolder,
    splitSecondActive,
    considering = false,
    oracleTextFor,
  } = input;
  const wireStack = input.stackItems ?? [];
  const wirePending = input.pendingTriggers ?? [];

  // The spell cards on the stack, by instance id — a spell item's id
  // IS its card's instance id.
  const stackCards = new Map<string, CardView>();
  for (const c of stack.cards) stackCards.set(c.instance_id, c);

  // Every card an item might need to name or draw: stack (spells),
  // battlefield (ability sources, most targets), exile and graveyards
  // (dies-trigger sources, exiled / graveyard targets), and the command
  // zone (a commander's ability that works from there: eminence, Derevi,
  // commander ninjutsu; a conspiracy; and #8970 a vanguard or Rank card,
  // CR 902.7). The zone is
  // kept so a target can say where it lives.
  const anyCard = new Map<string, { card: CardView; zone: "stack" | "battlefield" | "other" }>();
  for (const c of stack.cards) anyCard.set(c.instance_id, { card: c, zone: "stack" });
  const planes = (input.planes ?? []).map(publicCard);
  for (const c of planes) anyCard.set(c.instance_id, { card: c, zone: "other" });
  for (const s of seats) {
    for (const c of commandZoneCards(s)) anyCard.set(c.instance_id, { card: c, zone: "other" });
  }
  for (const c of battlefield?.cards ?? []) {
    anyCard.set(c.instance_id, { card: c, zone: "battlefield" });
  }
  for (const c of exile?.cards ?? []) anyCard.set(c.instance_id, { card: c, zone: "other" });
  for (const s of seats) {
    for (const c of s.graveyard?.cards ?? []) {
      anyCard.set(c.instance_id, { card: c, zone: "other" });
    }
  }

  const seatByID = new Map<string, PlayerView>();
  for (const s of seats) seatByID.set(s.id, s);

  // The wire sends stack_items bottom..top; the user-facing order is
  // "top resolves first", so reverse.
  const topFirst = [...wireStack].reverse();
  const positionByID = new Map<string, number>();
  topFirst.forEach((it, i) => positionByID.set(it.id, i + 1));

  const seatNum = (id: string | null | undefined): number =>
    id ? (seatByID.get(id)?.seat ?? -1) : -1;

  function artCardFor(item: StackItemView): CardView | undefined {
    if (item.kind === "spell") return stackCards.get(item.id);
    // #8976: the planeswalking ability has no source (CR 901.8). The
    // plane being left is what it is about, so it wears that.
    if (isPlaneswalkingAbility(item)) return planes[0];
    return anyCard.get(item.source_card_id)?.card;
  }

  function titleFor(item: StackItemView): string {
    if (item.kind === "spell") {
      const c = stackCards.get(item.id);
      if (c?.name) return c.name;
    }
    if (item.label) return item.label;
    const src = anyCard.get(item.source_card_id)?.card;
    if (src?.name) return src.name;
    return item.kind === "triggered" ? "trigger" : "ability";
  }

  // The overlay's old target line, kept byte-for-byte.
  function targetText(item: StackItemView, text: string): string {
    if (!item.targets || item.targets.length === 0) return "";
    const unit = shareUnit(text);
    const parts = item.targets
      .map((t) => {
        if (t.kind === "self") return "self";
        if (t.kind === "none") return "—";
        const name =
          t.kind === "player"
            ? (seatByID.get(t.id ?? "")?.name ?? "player")
            : (anyCard.get(t.id ?? "")?.card.name ?? "card");
        // #4114: a divided effect says what each target gets.
        const n = item.distribution?.[t.id ?? ""];
        return typeof n === "number" && n > 0 ? `${name} (${shareWords(n, unit)})` : name;
      })
      .join(" / ");
    return `→ ${parts}`;
  }

  function whose(seatID: string | null, thing: string): string {
    if (seatID !== null && viewerID !== null && seatID === viewerID) return `your ${thing}`;
    const owner = seatID ? seatByID.get(seatID)?.name : undefined;
    return owner ? `${possessive(owner)} ${thing}` : thing;
  }

  function resolveTargets(item: StackItemView, text: string): StackLaneTarget[] {
    const out: StackLaneTarget[] = [];
    const unit = shareUnit(text);
    const dist = item.distribution;
    const push = (t: Omit<StackLaneTarget, "share" | "shareText" | "shareBadge">): void => {
      const n = dist?.[t.id];
      if (typeof n === "number" && n > 0) {
        const words = shareWords(n, unit);
        out.push({
          ...t,
          phrase: `${t.phrase} (${words})`,
          share: n,
          shareText: words,
          shareBadge: shareShort(n, unit),
        });
        return;
      }
      out.push({ ...t, share: null, shareText: null, shareBadge: null });
    };
    for (const t of item.targets ?? []) {
      if (!t.id || t.kind === "self" || t.kind === "none") continue;
      if (t.kind === "player") {
        const p = seatByID.get(t.id);
        const name = p?.name ?? "player";
        const mine = viewerID !== null && t.id === viewerID;
        push({
          kind: "player",
          id: t.id,
          name,
          ownerSeat: p ? t.id : null,
          ownerColor: seatColor(p?.seat ?? -1),
          isViewers: mine,
          stackPosition: null,
          phrase: mine ? "you" : name,
        });
        continue;
      }
      // A card slot: another stack item, a permanent, or a card
      // somewhere else.
      const onStack = wireStack.find((s) => s.id === t.id);
      if (onStack) {
        const owner = onStack.controller;
        const name = titleFor(onStack);
        push({
          kind: "stack",
          id: t.id,
          name,
          ownerSeat: owner,
          ownerColor: seatColor(seatNum(owner)),
          isViewers: viewerID !== null && owner === viewerID,
          stackPosition: positionByID.get(t.id) ?? null,
          phrase: whose(owner, name),
        });
        continue;
      }
      const found = anyCard.get(t.id);
      const card = found?.card;
      const name = card?.name || "card";
      const owner = card
        ? found.zone === "battlefield"
          ? card.controller || card.owner
          : card.owner || card.controller
        : null;
      push({
        // Unresolvable counts as "card": it makes no claim that the
        // target is on the battlefield.
        kind: found?.zone === "battlefield" ? "permanent" : "card",
        id: t.id,
        name,
        ownerSeat: owner ?? null,
        ownerColor: seatColor(seatNum(owner)),
        isViewers: viewerID !== null && owner === viewerID,
        stackPosition: null,
        phrase: whose(owner ?? null, name),
      });
    }
    return out;
  }

  function effectFor(item: StackItemView, card: CardView | undefined): StackLaneEffect | null {
    if (item.kind === "spell") {
      if (item.mode_labels && item.mode_labels.length > 0) {
        return { kind: "text", text: item.mode_labels.join("; ") };
      }
      if (card && oracleTextFor) {
        return oracleEffect(oracleTextFor(card), card.name, item.x_value);
      }
      return null;
    }
    const tail = labelEffect(item.label);
    return tail ? { kind: "text", text: tail } : null;
  }

  function chipsFor(item: StackItemView, kind: StackLaneItemKind): StackLaneChip[] {
    const chips: StackLaneChip[] = [];
    if (kind === "pending") return chips;
    const card = item.kind === "spell" ? stackCards.get(item.id) : undefined;
    if (item.kind !== "spell") chips.push({ label: item.kind, tone: "plain" });
    const doubled = doubledTriggerLabel(item.doubled_by, item.doubled_by_name);
    if (doubled) chips.push({ label: doubled, tone: "flag" });
    // ADR 0104: a spell another player took on the stack. The lane is
    // coloured for its new controller; the chip says who it was taken
    // from, which nothing else on the item does.
    if (item.default_controller && item.default_controller !== item.controller) {
      const from = seatByID.get(item.default_controller)?.name ?? "another player";
      chips.push({
        label: `taken from ${from}`,
        tone: "flag",
        title: `${from} cast this spell; it now resolves for ${seatByID.get(item.controller)?.name ?? "its new controller"}`,
      });
    }
    if (card?.auto) {
      chips.push({
        label: "auto",
        tone: "flag",
        title: "this card auto-resolves — effect fires when priority passes to empty stack",
      });
    }
    // "manual": the moment the expectation forms. The spell is on the
    // stack, everyone is looking at it, and in a second it will
    // resolve and appear to do nothing. Saying so here is what reports
    // #321 / #324 / #325 / #332 / #333 each needed and none of them
    // got. Transient by construction — the chip leaves with the stack
    // item, so it never becomes board furniture.
    if (card?.unimplemented) {
      chips.push({
        label: "manual",
        tone: "manual",
        title:
          "this card's rules aren't implemented yet — it resolves with no effect, so resolve it by hand",
      });
    }
    if (item.x_value) chips.push({ label: `X = ${item.x_value}`, tone: "plain" });
    // #1865: counters on a spell (Lightning Storm's charge counters) are
    // part of what it will do, and public.
    for (const [counter, n] of Object.entries(card?.counters ?? {})) {
      if (n > 0) {
        chips.push({
          label: `${n} ${counter}`,
          tone: "plain",
          title: `${n} ${counter} ${n === 1 ? "counter" : "counters"} on this spell`,
        });
      }
    }
    // S22: an overloaded Rift wipes and a hard-cast one bounces one thing.
    // tap99: in the card's words ("Overload {6}{U}") where the server sent
    // them, never a wire key like "granted-cost"; the key for an older item.
    if (item.alt_cost) {
      chips.push({
        label: item.alt_cost_label || item.alt_cost,
        tone: "flag",
        title: `cast for an alternative cost: ${item.alt_cost_label || item.alt_cost}`,
      });
    }
    // #1267 (CR 702.174): a promised gift changes what the spell does,
    // and who gets it is public.
    if (item.gift_to) {
      const to = seatByID.get(item.gift_to)?.name;
      chips.push({
        label: `Gift → ${to ?? "opponent"}`,
        tone: "flag",
        title: `the gift was promised to ${to ?? "an opponent"} — they get it before the spell's other effects`,
      });
    }
    // #764: the chosen bullets, in announce order (CR 608.2c) and with
    // repeats (CR 700.2d). Raw indexes ("modes: 0, 2") are the fallback
    // only: nobody at the table can read them, because the caster's
    // hand card is gone once the spell is on the stack.
    if (item.mode_labels && item.mode_labels.length > 0) {
      for (const m of item.mode_labels) chips.push({ label: m, tone: "plain" });
    } else if (item.modes && item.modes.length > 0) {
      chips.push({ label: `modes: ${item.modes.join(", ")}`, tone: "plain" });
    }
    // ADR 0202 (CR 702.47): the text spliced onto it, revealed as it was
    // cast and part of what it will do, in the order that text happens.
    for (const name of item.spliced ?? []) {
      chips.push({
        label: `+ ${name}`,
        tone: "flag",
        title: `${name} is spliced onto this spell — its text happens after the spell's own`,
      });
    }
    if (item.split_second) chips.push({ label: "split-second", tone: "flag" });
    // #1553: tell the table before a Counterspell finds out the hard way.
    if (item.cant_be_countered) {
      chips.push({
        label: "can't be countered",
        tone: "flag",
        title:
          item.kind === "spell"
            ? "this spell can't be countered — a counterspell aimed at it does nothing"
            : "this ability can't be countered — a Stifle aimed at it does nothing",
      });
    }
    // ADR 0107 §5: a Fog, a shield or protection will not stop this one.
    if (item.damage_cant_be_prevented) {
      chips.push({
        label: "damage can't be prevented",
        tone: "flag",
        title: "this spell's damage can't be prevented — shields and protection don't stop it",
      });
    }
    if (item.hold_priority) chips.push({ label: "held priority", tone: "flag" });
    return chips;
  }

  function build(item: StackItemView, kind: StackLaneItemKind, index: number): StackLaneItem {
    const art = artCardFor(item);
    const caster = seatByID.get(item.controller);
    const sourceName =
      item.kind === "spell"
        ? (stackCards.get(item.id)?.name ?? null)
        : (anyCard.get(item.source_card_id)?.card.name ?? labelSource(item.label));
    const isStack = kind !== "pending";
    const preview = previewableCard(art);
    const name = withAboutPlayer(
      kind === "pending" ? item.label || "trigger" : titleFor(item),
      item.about_player,
      seats,
    );
    const cardText = (preview && oracleTextFor?.(preview)) || null;
    // #4114: the text that divides the item, for the unit of a share.
    const divideText = (item.kind !== "spell" && item.ability_text) || cardText || name;
    return {
      id: item.id,
      kind,
      name,
      // Never a spell's: its card is on the stack to be read. The server
      // sends none for a source the viewer may not see.
      text: (item.kind !== "spell" && item.ability_text) || name,
      sourceName: sourceName || null,
      artCard: art ?? null,
      previewCard: preview,
      cardText,
      casterSeat: item.controller,
      casterName: caster?.name ?? "?",
      casterSeatNum: caster?.seat ?? 0,
      casterColor: seatColor(caster?.seat ?? 0),
      casterIsViewer: viewerID !== null && item.controller === viewerID,
      effect: effectFor(item, item.kind === "spell" ? stackCards.get(item.id) : undefined),
      targets: resolveTargets(item, divideText),
      targetText: targetText(item, divideText),
      isTop: isStack && index === 0,
      position: isStack ? index + 1 : null,
      doubledLabel: doubledTriggerLabel(item.doubled_by, item.doubled_by_name),
      targetedBy: [],
      chips: chipsFor(item, kind),
      abilities:
        isStack && item.kind === "spell" ? (stackCards.get(item.id)?.zone_abilities ?? []) : [],
      raw: item,
    };
  }

  const stackOut = topFirst.map((it, i) => build(it, it.kind, i));
  const pendingOut = wirePending.map((it, i) => build(it, "pending", i));

  // targetedBy: the reverse edge, so a design can say "targeted by
  // Counterspell" on the item under threat.
  const byID = new Map(stackOut.map((it) => [it.id, it] as const));
  for (const it of [...stackOut, ...pendingOut]) {
    for (const t of it.targets) {
      if (t.kind !== "stack") continue;
      const hit = byID.get(t.id);
      if (hit && hit.id !== it.id) hit.targetedBy.push(it.id);
    }
  }

  const holder = priorityHolder ? (seatByID.get(priorityHolder) ?? null) : null;
  const priority: StackLanePriority = {
    viewerHolds: viewerID !== null && priorityHolder === viewerID,
    holderSeat: holder?.id ?? null,
    holderName: holder?.name ?? null,
    considering,
  };

  const top = stackOut[0] ?? null;
  // #3817: forty Blood Artist triggers on the stack resolve one by one;
  // the line says how many of the same one are in a row from the top.
  let run = top ? 1 : 0;
  while (
    top &&
    run < stackOut.length &&
    stackOut[run].name === top.name &&
    stackOut[run].sourceName === top.sourceName &&
    stackOut[run].casterSeat === top.casterSeat
  ) {
    run++;
  }
  const names = new Map<string, string>();
  for (const [id, v] of anyCard) if (v.card.name) names.set(id, v.card.name);
  const waiting = input.pendingChoices
    ? waitingTriggers(input.pendingChoices, wirePending, names)
    : [];
  // Only a batch is worth a line: a lone trigger is already said by the
  // pending rows, or asked for by the dock.
  const waitLine = waitingLine(
    waiting.filter((w) => w.count > 1),
    viewerID,
    (id) => seatByID.get(id)?.name,
  );
  const spoken = !top && waitLine ? waitLine : summarize(top, pendingOut, run, true);
  return {
    items: [...stackOut, ...pendingOut],
    stackItems: stackOut,
    pendingTriggers: pendingOut,
    top,
    summary: !top && waitLine ? waitLine : summarize(top, pendingOut, run),
    spoken,
    spokenKey: top ? JSON.stringify([top.id, run, top.targets.map((t) => t.id)]) : spoken,
    waiting,
    waitingLine: waitLine,
    priority,
    splitSecond: splitSecondActive,
    // A lone trigger asking for its target opens no panel of its own (the
    // dock asks); a batch of them does, to say how many there are.
    live: stackOut.length > 0 || pendingOut.length > 0 || waitLine !== "",
  };
}

/**
 * stackSubject is how a stack item is named in a sentence: the spell's
 * name, or "<source>'s trigger / ability" for an ability whose source
 * can be named. An ability's label alone is no name: a trigger's is
 * "<source> — <effect>", but an activated ability's is its cost and
 * effect ("Equip {1}", "Sacrifice a creature: Scry 1."), which says
 * nothing of whose it is (#7539). With no nameable source (a face-down
 * or hidden card, the monarch) the label is all there is. `whose`
 * ("Mara's ", #9269) goes in front: "Mara's Blood Artist trigger".
 */
export function stackSubject(
  item: Pick<StackLaneItem, "kind" | "name" | "sourceName">,
  whose = "",
): string {
  if (item.kind === "spell" || !item.sourceName) return whose + item.name;
  const source = whose ? whose + item.sourceName : possessive(item.sourceName);
  return `${source} ${item.kind === "triggered" ? "trigger" : "ability"}`;
}

/**
 * summarize is the plain-words line for the top item. The subject is
 * the spell's name, or "<source>'s trigger / ability" for an ability
 * (its label is already "<source> — <effect>", so repeating it whole
 * would say the effect twice). `run` is how many of the same item sit
 * in a row from the top, said as "(1 of N)" when more than one (#3817).
 * `named` also says whose the item is when it isn't the viewer's (#9269).
 */
export function summarize(
  top: StackLaneItem | null,
  pending: StackLaneItem[] = [],
  run = 1,
  named = false,
): string {
  const whose = (it: StackLaneItem): string =>
    named && !it.casterIsViewer ? `${possessive(it.casterName)} ` : "";
  if (!top) {
    if (pending.length === 1) {
      return `${whose(pending[0])}${pending[0].name} is waiting to go on the stack`;
    }
    if (pending.length > 1) return `${pending.length} triggers are waiting to go on the stack`;
    return "";
  }
  const subject = stackSubject(top, whose(top));
  const head = run > 1 ? `${subject} resolves next (1 of ${run})` : `${subject} resolves next`;
  const targets = joinPhrases(top.targets.map((t) => t.phrase));
  const eff = top.effect;

  if (eff?.kind === "counter") {
    const countered = top.targets.filter((t) => t.kind === "stack");
    if (countered.length > 0) {
      return `${head} and counters ${joinPhrases(countered.map((t) => t.phrase))}`;
    }
    return targets ? `${head}, targeting ${targets}` : head;
  }
  if (eff?.kind === "damage") {
    if (targets) return `${head} — ${eff.amount} damage to ${targets}`;
    // No announced target: the recipients are a quantifier the card
    // prints ("each creature"), quoted as printed. A "target" clause
    // with no target resolved says only the amount.
    if (!/\btarget\b/.test(eff.recipients)) return `${head} — ${eff.text}`;
    return `${head} — ${eff.amount} damage`;
  }
  if (eff?.kind === "text") {
    return targets ? `${head} — ${eff.text}, targeting ${targets}` : `${head} — ${eff.text}`;
  }
  return targets ? `${head}, targeting ${targets}` : head;
}

// counterTitle is the Counter button's description, in every stack style
// (#9267): it is the manual counter, not a card's, and pays for nothing.
export function counterTitle(viewerHoldsPriority: boolean): string {
  return viewerHoldsPriority
    ? "counter this item by hand: a manual action that costs nothing"
    : "you don't hold priority";
}

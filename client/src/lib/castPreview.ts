// castPreview.ts — #696. The announce-time half of a cast, in the
// shape `/games/:id/auto-tap-preview` prices it.
//
// The preview endpoint answers "can I pay for this cast, and which
// permanents would tap", and before this it was only ever told the
// card. Everything the caster has already chosen by then changes the
// price: which zone the cast comes out of (the commander tax, the
// cost modifiers, the granted permission that opens it), which CR
// 118.9 alternative cost is being claimed, which optional additional
// costs are being paid (ADR 0073), which permanents are convoked, and
// which printed face is being cast (ADR 0034). A preview that skips
// them prices a different cast from the one the confirm button sends,
// and the modal then disables a cast the server would have allowed —
// or plans taps for one it will refuse.
//
// Two builders because the choices reach the two callers in two
// shapes, and both must produce the same query:
//
//   - castPreviewParams reads the in-flight CastChoices bundle, which
//     is what the X picker and the Phyrexian stepper hold while the
//     cast is still being assembled;
//   - castPreviewParamsFromPayload reads a dispatched cast_spell
//     payload back off Game.svelte's per-card stash, which is what
//     the auto-tap retry has after the server rejected the cast.

import {
  loyaltyPaymentsWire,
  splicePaymentNames,
  type CastChoices,
  type LoyaltyPaymentChoice,
  type SplicePaymentChoice,
} from "./targeting";

// AutoTapCastParams is the preview's cast-shaped options, in the
// camelCase the api.ts fetchers take. api.ts turns them into the
// snake_case query the server reads.
export interface AutoTapCastParams {
  fromZone?: string;
  alternativeCost?: string;
  optionalCosts?: number[];
  // ADR 0202: the cards spliced onto the spell. Each one's splice cost
  // joins the total (CR 601.2f).
  splices?: string[];
  // #4159: what each spliced card's non-mana cost spends, entry k for
  // `splices[k]`. They change what the auto-tapper may spend, not the price.
  splicePayments?: SplicePaymentChoice[];
  tapIDs?: string[];
  face?: number;
  // tap53: a FUSED cast of a split card (ADR 0103) pays both halves'
  // costs (CR 702.102c). Sent as `fuse=1`; the face stays 0.
  fuse?: boolean;
  // #1242: the cards and permanents named to the additional cost.
  // They change what the auto-tapper may spend on it — the server will
  // not crack the Eldrazi Spawn a cast offers to Village Rites, so the
  // preview must not either. ADR 0100 §3: and the sacrifice count can
  // change the PRICE — Torgaar's "{2} less for each creature sacrificed
  // this way" — which the server reads off this list.
  sacrificeIDs?: string[];
  discardIDs?: string[];
  // #1703: the creatures tapped for teamwork and the one blighted. A
  // creature tapped for teamwork cannot also tap for mana.
  teamworkIDs?: string[];
  blightIDs?: string[];
  // #5688: the two creatures tapped for conspire, for the same reason.
  conspireIDs?: string[];
  exilePermanentIDs?: string[];
  // S9-12: the colour a chosen-colour reduction (Lona) takes off, which
  // changes the price.
  reductionColor?: string;
  // #5247: the permanent a return-a-permanent cost returns. A land named
  // there may still tap for mana first; a Treasure may not be sacrificed.
  returnIDs?: string[];
  // #3175: the hand cards a March exiles. Their count changes the PRICE —
  // "{2} less for each card exiled this way".
  exileFromHandIDs?: string[];
  // ADR 0100: the graveyard cards named to delve. They DO change the
  // price — each pays {1} of the generic.
  delveIDs?: string[];
  // S82 GAP12: the loyalty spent as mana of any colour. It DOES change
  // the price — each point pays one mana.
  loyaltyPayments?: LoyaltyPaymentChoice[];
  // ADR 0100 §2: the either/or branch being paid. Its mana ("pay {5}")
  // joins the total, so the preview has to know which.
  costBranch?: number;
  // ADR 0135 §4: the alternative cost's named payment. An emerge
  // creature changes the PRICE (its mana value comes off the generic),
  // and a creature named to a sacrifice may still tap for mana first.
  altCostIDs?: string[];
  // tap50 (#8213): the modes and targets of a cast already announced,
  // which only the "Auto-tap & cast" retry has. Escalate's and Spree's
  // mana is per mode and strive's per target, so they change the PRICE,
  // and a targeted mana creature is tapped last (#7926). Only card and
  // player refs are sent. The mid-announce pickers open before modes
  // and targeting, so castPreviewParams never sets them.
  modes?: number[];
  targets?: { kind: "card" | "player"; id: string }[];
}

// castPreviewParams projects the choices announced so far onto the
// preview's query. Undefined and empty are dropped rather than sent:
// the server reads a missing `from_zone` as the hand and a missing
// `face` as the front, exactly as the cast path does, so an omitted
// field and its default are the same request.
export function castPreviewParams(choices: CastChoices | null | undefined): AutoTapCastParams {
  const out: AutoTapCastParams = {};
  if (!choices) return out;
  if (choices.fromZone) out.fromZone = choices.fromZone;
  if (choices.altCost) out.alternativeCost = choices.altCost;
  if (choices.optionalCosts && choices.optionalCosts.length > 0) {
    out.optionalCosts = [...choices.optionalCosts];
  }
  if (choices.splices && choices.splices.length > 0) out.splices = [...choices.splices];
  if (choices.splicePayments && choices.splicePayments.some(splicePaymentNames)) {
    out.splicePayments = choices.splicePayments.map((p) => ({ ...p }));
  }
  if (choices.tapIDs && choices.tapIDs.length > 0) out.tapIDs = [...choices.tapIDs];
  if (choices.face) out.face = choices.face;
  if (choices.fuse) out.fuse = true;
  if (choices.sacrificeIDs && choices.sacrificeIDs.length > 0) {
    out.sacrificeIDs = [...choices.sacrificeIDs];
  }
  if (choices.discardIDs && choices.discardIDs.length > 0) out.discardIDs = [...choices.discardIDs];
  if (choices.teamworkIDs && choices.teamworkIDs.length > 0) {
    out.teamworkIDs = [...choices.teamworkIDs];
  }
  if (choices.blightIDs && choices.blightIDs.length > 0) out.blightIDs = [...choices.blightIDs];
  if (choices.conspireIDs && choices.conspireIDs.length > 0) {
    out.conspireIDs = [...choices.conspireIDs];
  }
  if (choices.exilePermanentIDs && choices.exilePermanentIDs.length > 0) {
    out.exilePermanentIDs = [...choices.exilePermanentIDs];
  }
  if (choices.reductionColor) out.reductionColor = choices.reductionColor;
  if (choices.returnIDs && choices.returnIDs.length > 0) out.returnIDs = [...choices.returnIDs];
  if (choices.exileFromHandIDs && choices.exileFromHandIDs.length > 0) {
    out.exileFromHandIDs = [...choices.exileFromHandIDs];
  }
  if (choices.delveIDs && choices.delveIDs.length > 0) out.delveIDs = [...choices.delveIDs];
  if (choices.loyaltyPayments && loyaltyPaymentsWire(choices.loyaltyPayments).length > 0) {
    out.loyaltyPayments = choices.loyaltyPayments.map((p) => ({ ...p }));
  }
  if (choices.costBranch !== undefined) out.costBranch = choices.costBranch;
  if (choices.altCostIDs && choices.altCostIDs.length > 0) out.altCostIDs = [...choices.altCostIDs];
  return out;
}

// loyaltyPaymentsFromPayload reads the wire's loyalty_payments back into
// choices, dropping any entry that pays nothing.
function loyaltyPaymentsFromPayload(v: unknown): LoyaltyPaymentChoice[] {
  if (!Array.isArray(v)) return [];
  const out: LoyaltyPaymentChoice[] = [];
  for (const e of v) {
    const w = (e && typeof e === "object" ? e : {}) as Record<string, unknown>;
    if (typeof w.permanent_id !== "string" || w.permanent_id === "") continue;
    if (typeof w.amount !== "number" || !Number.isInteger(w.amount) || w.amount <= 0) continue;
    out.push({ permanentID: w.permanent_id, amount: w.amount });
  }
  return out;
}

function stringIDs(v: unknown): string[] {
  if (!Array.isArray(v)) return [];
  return v.filter((s): s is string => typeof s === "string" && s !== "");
}

// splicePaymentsFromPayload reads the wire's splice_payments entries back
// into choices; undefined when none names anything.
function splicePaymentsFromPayload(v: unknown): SplicePaymentChoice[] | undefined {
  if (!Array.isArray(v)) return undefined;
  const out = v.map((e): SplicePaymentChoice => {
    const w = (e && typeof e === "object" ? e : {}) as Record<string, unknown>;
    const p: SplicePaymentChoice = {};
    const sac = stringIDs(w.sacrifice_ids);
    if (sac.length > 0) p.sacrificeIDs = sac;
    const exile = stringIDs(w.exile_ids);
    if (exile.length > 0) p.exileIDs = exile;
    const tap = stringIDs(w.tap_ids);
    if (tap.length > 0) p.tapIDs = tap;
    const ret = stringIDs(w.return_ids);
    if (ret.length > 0) p.returnIDs = ret;
    if (typeof w.opponent === "string" && w.opponent !== "") p.opponent = w.opponent;
    return p;
  });
  return out.some(splicePaymentNames) ? out : undefined;
}

// castPreviewParamsFromPayload reads the same fields back off a
// dispatched `cast_spell` payload — the wire object Game.svelte
// stashes per instance ID so a retry can replay it.
//
// Defensive about types because the stash is a
// Record<string, unknown>: a field of the wrong shape is dropped
// rather than sent, since a 400 from the preview would leave the
// player with no readout at all, and the cast itself is validated by
// the server either way.
export function castPreviewParamsFromPayload(
  payload: Record<string, unknown> | null | undefined,
): AutoTapCastParams {
  const out: AutoTapCastParams = {};
  if (!payload) return out;
  if (typeof payload.from_zone === "string" && payload.from_zone !== "") {
    out.fromZone = payload.from_zone;
  }
  if (typeof payload.alternative_cost === "string" && payload.alternative_cost !== "") {
    out.alternativeCost = payload.alternative_cost;
  }
  if (Array.isArray(payload.optional_costs)) {
    const costs = payload.optional_costs.filter(
      (n): n is number => typeof n === "number" && Number.isInteger(n) && n >= 0,
    );
    if (costs.length > 0) out.optionalCosts = costs;
  }
  const splices = stringIDs(payload.splices);
  if (splices.length > 0) out.splices = splices;
  const splicePayments = splicePaymentsFromPayload(payload.splice_payments);
  if (splicePayments) out.splicePayments = splicePayments;
  if (Array.isArray(payload.tap_ids)) {
    const ids = payload.tap_ids.filter((s): s is string => typeof s === "string" && s !== "");
    if (ids.length > 0) out.tapIDs = ids;
  }
  if (typeof payload.face === "number" && Number.isInteger(payload.face) && payload.face > 0) {
    out.face = payload.face;
  }
  if (payload.fuse === true) out.fuse = true;
  const sacs = stringIDs(payload.sacrifice_ids);
  if (sacs.length > 0) out.sacrificeIDs = sacs;
  const discards = stringIDs(payload.discard_ids);
  if (discards.length > 0) out.discardIDs = discards;
  const team = stringIDs(payload.teamwork_ids);
  if (team.length > 0) out.teamworkIDs = team;
  const blight = stringIDs(payload.blight_ids);
  if (blight.length > 0) out.blightIDs = blight;
  const conspire = stringIDs(payload.conspire_ids);
  if (conspire.length > 0) out.conspireIDs = conspire;
  const exiled = stringIDs(payload.exile_permanent_ids);
  if (exiled.length > 0) out.exilePermanentIDs = exiled;
  if (typeof payload.reduction_color === "string" && payload.reduction_color !== "") {
    out.reductionColor = payload.reduction_color;
  }
  const returned = stringIDs(payload.return_ids);
  if (returned.length > 0) out.returnIDs = returned;
  const fromHand = stringIDs(payload.exile_from_hand_ids);
  if (fromHand.length > 0) out.exileFromHandIDs = fromHand;
  const delve = stringIDs(payload.delve_ids);
  if (delve.length > 0) out.delveIDs = delve;
  const loyalty = loyaltyPaymentsFromPayload(payload.loyalty_payments);
  if (loyalty.length > 0) out.loyaltyPayments = loyalty;
  const alt = stringIDs(payload.alt_cost_ids);
  if (alt.length > 0) out.altCostIDs = alt;
  if (
    typeof payload.cost_branch === "number" &&
    Number.isInteger(payload.cost_branch) &&
    payload.cost_branch >= 0
  ) {
    out.costBranch = payload.cost_branch;
  }
  if (Array.isArray(payload.modes)) {
    const modes = payload.modes.filter(
      (n): n is number => typeof n === "number" && Number.isInteger(n) && n >= 0,
    );
    if (modes.length > 0) out.modes = modes;
  }
  const targets = targetsFromPayload(payload.targets);
  if (targets.length > 0) out.targets = targets;
  return out;
}

// targetsFromPayload reads the card and player refs of a cast_spell
// payload's `targets`, the two kinds a target-reading cost can see.
function targetsFromPayload(v: unknown): { kind: "card" | "player"; id: string }[] {
  if (!Array.isArray(v)) return [];
  const out: { kind: "card" | "player"; id: string }[] = [];
  for (const e of v) {
    const w = (e && typeof e === "object" ? e : {}) as Record<string, unknown>;
    if ((w.kind === "card" || w.kind === "player") && typeof w.id === "string" && w.id !== "") {
      out.push({ kind: w.kind, id: w.id });
    }
  }
  return out;
}

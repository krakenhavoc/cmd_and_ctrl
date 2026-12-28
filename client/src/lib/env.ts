// Deployment identity and dev-only feature flags, fetched once from
// GET /config at app start.
//
// This module decides what the UI *draws*. It is deliberately not a
// security boundary: every dev-only route and action is independently
// refused by the server when it isn't a dev deployment (see
// server/internal/lobby/devconfig.go requireDev). Flipping a flag in
// devtools reveals a button that 404s.
//
// Failure posture is fail-closed: a missing endpoint, a 500, a
// network error, or a malformed body all resolve to production with
// no features. That matters for rollout order — production can serve
// the new client before its reverse proxy learns to route /config,
// and the only consequence is that the (correct) prod defaults apply.

import { type Readable } from "svelte/store";

import { guardedDerived, guardedWritable } from "./guardedStore";
import { parseShops, type Shop } from "./shopLinks";
import { NO_SUPPORT, parseSupport, type Support } from "./supportLinks";

export type EnvName = "prod" | "dev";

// DevFeatures mirrors appenv.Features in the Go server. Keys are the
// JSON tags, not the Go field names.
export interface DevFeatures {
  card_spawn: boolean;
  seat_swap: boolean;
  frame_inspector: boolean;
  replay_scrubber: boolean;
  // Planechase is not here: ADR 0216 owner answer 3, amended 2026-12-24
  // (#8042), offers it on every deployment. The server still sends
  // "planechase": true in /config for older clients; this one ignores it.
}

export interface AppConfig {
  env: EnvName;
  features: DevFeatures;
  // ADR 0179: the operator's shop link templates, on any deployment.
  // Empty (the default, and every failure path) renders no shop link.
  shops: Shop[];
  // #3558: the optional Ko-fi and Patreon links. Empty (the default, and
  // every failure path) shows none.
  support: Support;
  // #8521 (ADR 0248): whether this server offers the Two-Headed Giant
  // option, on any deployment ("features.two_headed_giant"). False on
  // every failure path, which hides the option.
  twoHeadedGiant: boolean;
  // #8523 (ADR 0250 §7): whether this server offers the Emperor option
  // ("features.emperor"). False on every failure path.
  emperor: boolean;
  // #9491 (ADR 0250 §12): whether a Casual Emperor table may pick larger
  // or more teams ("features.emperor_layout"). False on every failure
  // path, which draws only two teams of three.
  emperorLayout: boolean;
  // #8524 (ADR 0252): whether this server offers the Star option
  // ("features.star"). False on every failure path.
  star: boolean;
}

export const NO_FEATURES: DevFeatures = {
  card_spawn: false,
  seat_swap: false,
  frame_inspector: false,
  replay_scrubber: false,
};

// PROD_CONFIG is both the initial value and the value every failure
// path resolves to.
export const PROD_CONFIG: AppConfig = {
  env: "prod",
  features: NO_FEATURES,
  shops: [],
  support: NO_SUPPORT,
  twoHeadedGiant: false,
  emperor: false,
  emperorLayout: false,
  star: false,
};

const store = guardedWritable<AppConfig>(PROD_CONFIG, "appConfig");

// appConfig is the live deployment config. Read-only to consumers —
// only loadAppConfig writes it.
export const appConfig: Readable<AppConfig> = { subscribe: store.subscribe };

// isDev is true only on a dev deployment. Drives the env banner.
// The `false` fallback is the same promise PROD_CONFIG makes: every
// failure path here resolves to production, which is the answer that
// hides dev-only surfaces rather than exposing them.
export const isDev: Readable<boolean> = guardedDerived(
  store,
  ($c) => $c.env === "dev",
  "isDev",
  false,
);

// devFeature returns a store for one flag. Components should prefer
// this over reading appConfig directly so the call site names the
// feature it depends on:
//
//   const showInspector = devFeature("frame_inspector");
//   {#if $showInspector} <FrameInspector /> {/if}
export function devFeature(name: keyof DevFeatures): Readable<boolean> {
  return guardedDerived(store, ($c) => $c.features[name] === true, `devFeature:${name}`, false);
}

// twoHeadedGiantOffered is whether the create form and the table
// settings draw the Two-Headed Giant option (#8521).
export const twoHeadedGiantOffered: Readable<boolean> = guardedDerived(
  store,
  ($c) => $c.twoHeadedGiant,
  "twoHeadedGiantOffered",
  false,
);

// emperorOffered is whether the create form and the table settings draw
// the Emperor option (#8523).
export const emperorOffered: Readable<boolean> = guardedDerived(
  store,
  ($c) => $c.emperor,
  "emperorOffered",
  false,
);

// emperorLayoutOffered is whether the create form and the table settings
// draw the Emperor team size and team count, which they do only while
// Casual is ticked (#9491).
export const emperorLayoutOffered: Readable<boolean> = guardedDerived(
  store,
  ($c) => $c.emperor && $c.emperorLayout,
  "emperorLayoutOffered",
  false,
);

// starOffered is whether the create form and the table settings draw
// the Star option (#8524).
export const starOffered: Readable<boolean> = guardedDerived(
  store,
  ($c) => $c.star,
  "starOffered",
  false,
);

// parseConfig narrows an untrusted JSON body onto AppConfig. Anything
// unexpected degrades to the production default rather than throwing,
// so a server that grows a new field (or an older one that lacks a
// feature this client knows about) never breaks the boot path.
export function parseConfig(body: unknown): AppConfig {
  if (typeof body !== "object" || body === null) return PROD_CONFIG;
  const b = body as { env?: unknown; features?: unknown; shops?: unknown; support?: unknown };
  // Shop links are not a dev surface: production serves them too.
  const shops = parseShops(b.shops);
  const support = parseSupport(b.support);
  const hasSupport = Object.keys(support).length > 0;
  const raw = (typeof b.features === "object" && b.features !== null ? b.features : {}) as Record<
    string,
    unknown
  >;
  // Not a dev surface: the server says whether it offers the option.
  const twoHeadedGiant = raw.two_headed_giant === true;
  const emperor = raw.emperor === true;
  const emperorLayout = emperor && raw.emperor_layout === true;
  const star = raw.star === true;
  // Only the exact string "dev" opts in. Unknown env names are prod.
  if (b.env !== "dev") {
    return shops.length > 0 || hasSupport || twoHeadedGiant || emperor || star
      ? { ...PROD_CONFIG, shops, support, twoHeadedGiant, emperor, emperorLayout, star }
      : PROD_CONFIG;
  }
  return {
    env: "dev",
    features: {
      card_spawn: raw.card_spawn === true,
      seat_swap: raw.seat_swap === true,
      frame_inspector: raw.frame_inspector === true,
      replay_scrubber: raw.replay_scrubber === true,
    },
    shops,
    support,
    twoHeadedGiant,
    emperor,
    emperorLayout,
    star,
  };
}

let inflight: Promise<AppConfig> | null = null;

// loadAppConfig fetches /config once per page load. Concurrent calls
// share the same request; a settled result is not re-fetched, because
// the deployment cannot change identity under a running tab.
export async function loadAppConfig(): Promise<AppConfig> {
  if (inflight) return inflight;
  inflight = (async () => {
    try {
      const res = await fetch("/config", { method: "GET", credentials: "same-origin" });
      if (!res.ok) return PROD_CONFIG;
      return parseConfig(await res.json());
    } catch {
      return PROD_CONFIG;
    }
  })();
  const cfg = await inflight;
  store.set(cfg);
  return cfg;
}

// resetAppConfigForTests clears the memoised fetch and the store.
// Exported for unit tests only.
export function resetAppConfigForTests(): void {
  inflight = null;
  store.set(PROD_CONFIG);
}

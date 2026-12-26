import { describe, it, expect, beforeEach, afterEach, vi } from "vitest";
import { get } from "svelte/store";
import {
  parseConfig,
  loadAppConfig,
  resetAppConfigForTests,
  appConfig,
  isDev,
  devFeature,
  PROD_CONFIG,
} from "./env";

describe("parseConfig", () => {
  it("treats anything that isn't env:'dev' as production", () => {
    expect(parseConfig({ env: "prod", features: { card_spawn: true } })).toEqual(PROD_CONFIG);
    expect(parseConfig({ env: "staging", features: { card_spawn: true } })).toEqual(PROD_CONFIG);
    expect(parseConfig({ features: { card_spawn: true } })).toEqual(PROD_CONFIG);
    expect(parseConfig(null)).toEqual(PROD_CONFIG);
    expect(parseConfig("dev")).toEqual(PROD_CONFIG);
  });

  it("reads dev features, defaulting unknown/missing ones to false", () => {
    const got = parseConfig({ env: "dev", features: { card_spawn: true, seat_swap: "yes" } });
    expect(got.env).toBe("dev");
    expect(got.features.card_spawn).toBe(true);
    // Non-boolean truthy values do not enable a feature.
    expect(got.features.seat_swap).toBe(false);
    expect(got.features.frame_inspector).toBe(false);
  });

  // ADR 0216 owner answer 3, amended 2026-12-24 (#8042): Planechase is
  // offered everywhere, so it is no dev feature; the server's
  // compatibility key is read as nothing.
  it("does not read Planechase as a dev feature", () => {
    expect(parseConfig({ env: "dev", features: { planechase: true } }).features).not.toHaveProperty(
      "planechase",
    );
  });

  // #8521 (ADR 0248): the Two-Headed Giant offer is not a dev feature:
  // any deployment may send it, and only an exact true turns it on.
  it("reads the Two-Headed Giant offer on any deployment", () => {
    expect(parseConfig({ env: "prod", features: { two_headed_giant: true } }).twoHeadedGiant).toBe(
      true,
    );
    expect(parseConfig({ env: "dev", features: { two_headed_giant: true } }).twoHeadedGiant).toBe(
      true,
    );
    expect(parseConfig({ env: "prod", features: { two_headed_giant: "yes" } })).toEqual(
      PROD_CONFIG,
    );
    expect(PROD_CONFIG.twoHeadedGiant).toBe(false);
  });

  it("survives a dev response with no features object", () => {
    expect(parseConfig({ env: "dev" }).features.card_spawn).toBe(false);
  });

  // ADR 0179: shop links are not a dev surface.
  it("reads shops on production and dev alike, and drops bad ones", () => {
    const shops = [
      { id: "tcgplayer", name: "ignored", template: "{url}&partner=c2" },
      { id: "cardkingdom", name: "Card Kingdom", template: "http://not-https.example/?u={url}" },
      { id: "nowhere", name: "Nowhere", template: "{url}" },
    ];
    const want = [{ id: "tcgplayer", name: "TCGplayer", template: "{url}&partner=c2" }];
    expect(parseConfig({ env: "prod", shops }).shops).toEqual(want);
    expect(parseConfig({ env: "prod", shops }).env).toBe("prod");
    expect(parseConfig({ env: "dev", shops }).shops).toEqual(want);
    expect(parseConfig({ env: "prod", shops: "nope" })).toEqual(PROD_CONFIG);
  });
});

describe("loadAppConfig", () => {
  beforeEach(() => resetAppConfigForTests());
  afterEach(() => vi.unstubAllGlobals());

  it("defaults to production before any fetch resolves", () => {
    expect(get(appConfig)).toEqual(PROD_CONFIG);
    expect(get(isDev)).toBe(false);
  });

  it("populates the store from a dev response", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({
        ok: true,
        json: async () => ({ env: "dev", features: { frame_inspector: true } }),
      }),
    );
    await loadAppConfig();
    expect(get(isDev)).toBe(true);
    expect(get(devFeature("frame_inspector"))).toBe(true);
    expect(get(devFeature("card_spawn"))).toBe(false);
  });

  // The rollout-order case: prod can serve this client before the
  // reverse proxy routes /config. A 404 must not surface dev UI.
  it("falls back to production on a non-ok response", async () => {
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue({ ok: false, status: 404 }));
    await loadAppConfig();
    expect(get(appConfig)).toEqual(PROD_CONFIG);
  });

  it("falls back to production when fetch throws", async () => {
    vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new Error("offline")));
    await loadAppConfig();
    expect(get(appConfig)).toEqual(PROD_CONFIG);
  });

  it("fetches once even when called concurrently", async () => {
    const spy = vi.fn().mockResolvedValue({ ok: true, json: async () => ({ env: "dev" }) });
    vi.stubGlobal("fetch", spy);
    await Promise.all([loadAppConfig(), loadAppConfig(), loadAppConfig()]);
    expect(spy).toHaveBeenCalledTimes(1);
  });
});

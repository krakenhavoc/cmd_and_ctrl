import { existsSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { SoundName } from "./sounds";

// sounds.ts keeps module-level state (gains, the missing set, the burst
// memory), so each test loads a fresh copy of it. The suite runs in Node:
// window is a bare EventTarget and Audio is a fake.
class FakeAudio {
  static instances: FakeAudio[] = [];
  static broken = new Set<string>();
  src: string;
  volume = 1;
  playbackRate = 1;
  preload = "";
  private listeners = new Map<string, (() => void)[]>();
  play = vi.fn(() => {
    if (FakeAudio.broken.has(this.src)) {
      const err = new Error("The element has no supported sources.");
      err.name = "NotSupportedError";
      return Promise.reject(err);
    }
    return Promise.resolve();
  });
  load = vi.fn();
  pause = vi.fn();
  constructor(src: string) {
    this.src = src;
    FakeAudio.instances.push(this);
  }
  addEventListener(type: string, fn: () => void) {
    this.listeners.set(type, [...(this.listeners.get(type) ?? []), fn]);
  }
  fire(type: string) {
    for (const fn of this.listeners.get(type) ?? []) fn();
  }
  cloneNode() {
    return new FakeAudio(this.src);
  }
}

async function load() {
  vi.resetModules();
  return import("./sounds");
}

// Time moves on 100 ms between plays, past the 40 ms same-name rate limit.
function tick() {
  vi.advanceTimersByTime(100);
}

// Let a rejected play() promise run its catch handler.
async function settle() {
  await Promise.resolve();
  await Promise.resolve();
}

function played(): FakeAudio[] {
  return FakeAudio.instances.filter((a) => a.play.mock.calls.length > 0);
}

describe("sounds", () => {
  beforeEach(() => {
    vi.useFakeTimers();
    FakeAudio.instances = [];
    FakeAudio.broken = new Set();
    vi.stubGlobal("window", new EventTarget());
    vi.stubGlobal("Audio", FakeAudio);
    vi.spyOn(Math, "random").mockReturnValue(0);
  });
  afterEach(() => {
    vi.useRealTimers();
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  describe("categories", () => {
    it("names a category for every sound, and a manifest entry for it", async () => {
      const m = await load();
      for (const name of Object.keys(m.SOUND_MANIFEST) as (keyof typeof m.SOUND_MANIFEST)[]) {
        expect(m.SOUND_CATEGORIES).toContain(m.SOUND_CATEGORY[name]);
      }
      expect(Object.keys(m.SOUND_CATEGORY).sort()).toEqual(Object.keys(m.SOUND_MANIFEST).sort());
    });

    it("puts the new cues on the interface bus and the old ones where they belong", async () => {
      const m = await load();
      for (const n of ["your_turn", "priority", "prompt", "timer_warning"] as const) {
        expect(m.SOUND_CATEGORY[n]).toBe("interface");
      }
      expect(m.SOUND_CATEGORY.draw).toBe("cards");
      expect(m.SOUND_CATEGORY.attack).toBe("combat");
      expect(m.SOUND_CATEGORY.combat_resolve).toBe("combat");
    });

    it("plays at master x category x the caller's hint", async () => {
      const m = await load();
      m.setMasterVolume(0.8);
      m.setCategoryVolume("cards", 0.5);
      m.setCategoryVolume("combat", 1);
      expect(m.soundGain("draw")).toBeCloseTo(0.4);
      expect(m.soundGain("attack")).toBeCloseTo(0.8);

      m.play("draw", { volume: 0.5 });
      m.play("attack");
      const [draw, attack] = played();
      expect(draw.volume).toBeCloseTo(0.2);
      expect(attack.volume).toBeCloseTo(0.8);
    });

    it("silences one category without touching the others", async () => {
      const m = await load();
      m.setCategoryVolume("combat", 0);
      m.play("attack");
      m.play("draw");
      const [attack, draw] = played();
      expect(attack.volume).toBe(0);
      expect(draw.volume).toBe(1);
    });

    it("clamps gains to 0..1", async () => {
      const m = await load();
      m.setMasterVolume(3);
      m.setCategoryVolume("cards", -1);
      expect(m.soundGain("draw")).toBe(0);
      m.setCategoryVolume("cards", 5);
      expect(m.soundGain("draw")).toBe(1);
    });
  });

  describe("burst cap", () => {
    it("plays a logical sound once per batch", async () => {
      const m = await load();
      for (let i = 0; i < 12; i++) {
        m.play("combat_resolve", { batch: "g1:7" });
        tick();
      }
      expect(played()).toHaveLength(1);
    });

    it("lets a different sound, and the same sound in the next batch, through", async () => {
      const m = await load();
      m.play("damage", { batch: "g1:7" });
      tick();
      m.play("attack", { batch: "g1:7" });
      tick();
      m.play("damage", { batch: "g1:8" });
      expect(played()).toHaveLength(3);
    });

    it("does not cap a play that names no batch", async () => {
      const m = await load();
      m.play("draw");
      tick();
      m.play("draw");
      expect(played()).toHaveLength(2);
    });

    it("forgets a batch on reset, and its oldest ones past the memory", async () => {
      const m = await load();
      m.play("draw", { batch: 1 });
      tick();
      m.resetBurstCap();
      m.play("draw", { batch: 1 });
      expect(played()).toHaveLength(2);

      m.resetBurstCap();
      m.play("draw", { batch: 0 });
      tick();
      for (let b = 1; b <= 70; b++) m.play("tap", { batch: b });
      tick();
      m.play("draw", { batch: 0 });
      expect(played().filter((a) => a.src.includes("draw"))).toHaveLength(3);
    });

    it("does not burn the rate limit on a capped call", async () => {
      const m = await load();
      m.play("draw", { batch: "a" });
      tick();
      m.play("draw", { batch: "a" });
      m.play("draw", { batch: "b" });
      expect(played()).toHaveLength(2);
    });
  });

  describe("missing files", () => {
    // Every take the manifest names must be a file in public/sounds, or the
    // client logs a 404 for it at start (#4539). A cue whose files are not
    // made yet lists no takes and relies on SOUND_FALLBACK.
    it("lists only takes that exist in public/sounds", async () => {
      const m = await load();
      const exists = (u: string) =>
        existsSync(fileURLToPath(new URL(`../../public${u}`, import.meta.url)));
      const absent = Object.values(m.SOUND_MANIFEST)
        .flat()
        .filter((u) => !exists(u));
      expect(absent).toEqual([]);
    });

    // The cues whose files are not made yet (client/public/sounds/README.md,
    // "Files not made yet"): each lists no takes, so nothing is fetched, and
    // plays its fallback, or nothing when it has none. The PR that adds a
    // cue's files lists its takes in the manifest and removes it here.
    const NOT_MADE_YET: readonly SoundName[] = [
      "extort", // #4544, falls back to damage
      "token_create", // #4441, silent
      "counter_add", // #4442, silent
      "counter_remove", // #4442, silent
      "commander_cast", // #4443, silent
      "commander_return", // #4443, silent
      "attach_equip", // #4444, silent
      "attach_aura", // #4444, silent
      "mill", // #4445, silent
      "discard", // #4445, silent
      "reanimate", // #4446, silent
      "library_search", // #4447, silent
      "transform", // #4448, silent
      "day_night", // #4448, silent
      "fetch_crack", // #4427, silent
      "treasure_crack", // #4427, silent
      "clue_crack", // #4427, silent
      "food_crack", // #4427, silent
      "fizzle", // #4450, silent
      "drain_table", // #4450, silent
      "monarch", // #4450, silent
      "initiative", // #4450, silent
      "dice_roll", // #4450, silent
      "coin_flip", // #4450, silent
    ];

    it("lists no takes exactly for the cues in NOT_MADE_YET", async () => {
      const m = await load();
      const empty = (Object.keys(m.SOUND_MANIFEST) as SoundName[]).filter(
        (n) => m.SOUND_MANIFEST[n].length === 0,
      );
      expect(empty.sort()).toEqual([...NOT_MADE_YET].sort());
    });

    it("plays nothing for token_create until its file lands, and itself once a take is listed (#4441)", async () => {
      const m = await load();
      expect(m.SOUND_CATEGORY.token_create).toBe("effects");
      expect(m.SOUND_FALLBACK.token_create).toBeUndefined();
      m.play("token_create");
      await settle();
      expect(played()).toHaveLength(0);

      tick();
      m.SOUND_MANIFEST.token_create = ["/sounds/token_create-1.mp3"];
      m.play("token_create");
      await settle();
      expect(played().at(-1)?.src).toBe("/sounds/token_create-1.mp3");
    });

    it("plays nothing for counter_add and counter_remove until their files land, and each itself once a take is listed (#4442)", async () => {
      const m = await load();
      for (const name of ["counter_add", "counter_remove"] as const) {
        expect(m.SOUND_CATEGORY[name]).toBe("effects");
        expect(m.SOUND_FALLBACK[name]).toBeUndefined();
        m.play(name);
        await settle();
        expect(played()).toHaveLength(0);
      }
      for (const name of ["counter_add", "counter_remove"] as const) {
        tick();
        m.SOUND_MANIFEST[name] = [`/sounds/${name}-1.mp3`];
        m.play(name);
        await settle();
        expect(played().at(-1)?.src).toBe(`/sounds/${name}-1.mp3`);
      }
    });

    it("plays nothing for commander_cast and commander_return until their files land, and each itself once a take is listed (#4443)", async () => {
      const m = await load();
      for (const name of ["commander_cast", "commander_return"] as const) {
        expect(m.SOUND_CATEGORY[name]).toBe("effects");
        expect(m.SOUND_FALLBACK[name]).toBeUndefined();
        m.play(name);
        await settle();
        expect(played()).toHaveLength(0);
      }
      for (const name of ["commander_cast", "commander_return"] as const) {
        tick();
        m.SOUND_MANIFEST[name] = [`/sounds/${name}-1.mp3`];
        m.play(name);
        await settle();
        expect(played().at(-1)?.src).toBe(`/sounds/${name}-1.mp3`);
      }
    });

    it("plays nothing for attach_equip and attach_aura until their files land, and each itself once a take is listed (#4444)", async () => {
      const m = await load();
      for (const name of ["attach_equip", "attach_aura"] as const) {
        expect(m.SOUND_CATEGORY[name]).toBe("effects");
        expect(m.SOUND_FALLBACK[name]).toBeUndefined();
        m.play(name);
        await settle();
        expect(played()).toHaveLength(0);
      }
      for (const name of ["attach_equip", "attach_aura"] as const) {
        tick();
        m.SOUND_MANIFEST[name] = [`/sounds/${name}-1.mp3`];
        m.play(name);
        await settle();
        expect(played().at(-1)?.src).toBe(`/sounds/${name}-1.mp3`);
      }
    });

    it("plays nothing for mill and discard until their files land, and each itself once a take is listed (#4445)", async () => {
      const m = await load();
      for (const name of ["mill", "discard"] as const) {
        expect(m.SOUND_CATEGORY[name]).toBe("effects");
        expect(m.SOUND_FALLBACK[name]).toBeUndefined();
        m.play(name);
        await settle();
        expect(played()).toHaveLength(0);
      }
      for (const name of ["mill", "discard"] as const) {
        tick();
        m.SOUND_MANIFEST[name] = [`/sounds/${name}-1.mp3`];
        m.play(name);
        await settle();
        expect(played().at(-1)?.src).toBe(`/sounds/${name}-1.mp3`);
      }
    });

    it("plays nothing for fizzle, dice_roll and coin_flip until their files land, and each itself once a take is listed (#4450)", async () => {
      const m = await load();
      for (const name of [
        "fizzle",
        "dice_roll",
        "coin_flip",
        "drain_table",
        "monarch",
        "initiative",
      ] as const) {
        expect(m.SOUND_CATEGORY[name]).toBe("effects");
        expect(m.SOUND_FALLBACK[name]).toBeUndefined();
        m.play(name);
        await settle();
        expect(played()).toHaveLength(0);
      }
      for (const name of [
        "fizzle",
        "dice_roll",
        "coin_flip",
        "drain_table",
        "monarch",
        "initiative",
      ] as const) {
        tick();
        m.SOUND_MANIFEST[name] = [`/sounds/${name}-1.mp3`];
        m.play(name);
        await settle();
        expect(played().at(-1)?.src).toBe(`/sounds/${name}-1.mp3`);
      }
    });

    it("plays nothing for reanimate until its files land, and itself once a take is listed (#4446)", async () => {
      const m = await load();
      expect(m.SOUND_CATEGORY.reanimate).toBe("effects");
      expect(m.SOUND_FALLBACK.reanimate).toBeUndefined();
      m.play("reanimate");
      await settle();
      expect(played()).toHaveLength(0);
      tick();
      m.SOUND_MANIFEST.reanimate = ["/sounds/reanimate-1.mp3"];
      m.play("reanimate", { volume: 0.6 });
      await settle();
      expect(played().at(-1)?.src).toBe("/sounds/reanimate-1.mp3");
    });

    it("plays nothing for library_search until its files land, and itself once a take is listed (#4447)", async () => {
      const m = await load();
      expect(m.SOUND_CATEGORY.library_search).toBe("effects");
      expect(m.SOUND_FALLBACK.library_search).toBeUndefined();
      m.play("library_search");
      await settle();
      expect(played()).toHaveLength(0);
      tick();
      m.SOUND_MANIFEST.library_search = ["/sounds/library_search-1.mp3"];
      m.play("library_search");
      await settle();
      expect(played().at(-1)?.src).toBe("/sounds/library_search-1.mp3");
    });

    it("plays nothing for transform until its files land, and itself once a take is listed (#4448)", async () => {
      const m = await load();
      expect(m.SOUND_CATEGORY.transform).toBe("effects");
      expect(m.SOUND_FALLBACK.transform).toBeUndefined();
      m.play("transform");
      await settle();
      expect(played()).toHaveLength(0);
      tick();
      m.SOUND_MANIFEST.transform = ["/sounds/transform-1.mp3"];
      m.play("transform");
      await settle();
      expect(played().at(-1)?.src).toBe("/sounds/transform-1.mp3");
    });

    it("plays nothing for a self-sacrifice's crack until its files land, and itself once a take is listed (#4427)", async () => {
      const m = await load();
      for (const name of ["fetch_crack", "treasure_crack", "clue_crack", "food_crack"] as const) {
        expect(m.SOUND_CATEGORY[name]).toBe("effects");
        expect(m.SOUND_FALLBACK[name]).toBeUndefined();
        m.play(name);
        await settle();
        expect(played()).toHaveLength(0);
      }
      for (const name of ["fetch_crack", "treasure_crack", "clue_crack", "food_crack"] as const) {
        tick();
        m.SOUND_MANIFEST[name] = [`/sounds/${name}-1.mp3`];
        m.play(name);
        await settle();
        expect(played().at(-1)?.src).toBe(`/sounds/${name}-1.mp3`);
      }
    });

    it("plays nothing for day_night until its files land, and itself once a take is listed (#4448)", async () => {
      const m = await load();
      expect(m.SOUND_CATEGORY.day_night).toBe("effects");
      expect(m.SOUND_FALLBACK.day_night).toBeUndefined();
      m.play("day_night");
      await settle();
      expect(played()).toHaveLength(0);
      tick();
      m.SOUND_MANIFEST.day_night = ["/sounds/day_night-1.mp3"];
      m.play("day_night");
      await settle();
      expect(played().at(-1)?.src).toBe("/sounds/day_night-1.mp3");
    });

    // #4543: three hit sounds by how much combat damage lands, each its
    // own cue with one take, each in the combat category, each falling back
    // to damage.
    const TIERS = ["face_hit_light", "face_hit_medium", "face_hit_heavy"] as const;

    it.each(TIERS)("gives %s one take, in the combat category", async (tier) => {
      const m = await load();
      expect(m.SOUND_MANIFEST[tier]).toEqual([`/sounds/${tier}-1.mp3`]);
      expect(m.SOUND_CATEGORY[tier]).toBe("combat");
      m.play(tier);
      await settle();
      expect(played().at(-1)?.src).toBe(`/sounds/${tier}-1.mp3`);
    });

    it.each(TIERS)("plays damage when the file for %s is missing", async (tier) => {
      const m = await load();
      expect(m.SOUND_FALLBACK[tier]).toBe("damage");
      FakeAudio.broken.add(m.SOUND_MANIFEST[tier][0]);
      m.play(tier);
      await settle();
      // The first try hit the missing file; the retry plays damage.
      expect(played().at(0)?.src).toMatch(new RegExp(`${tier}-1`));
      expect(played().at(-1)?.src).toMatch(/damage-/);
      // Learned: the next fire goes straight to damage.
      tick();
      m.play(tier);
      await settle();
      expect(played().at(-1)?.src).toMatch(/damage-/);
    });

    it("has one take for player_eliminated, in the effects category (#4449)", async () => {
      const m = await load();
      expect(m.SOUND_MANIFEST.player_eliminated).toEqual(["/sounds/player_eliminated-1.mp3"]);
      expect(m.SOUND_CATEGORY.player_eliminated).toBe("effects");
      // No fallback: a missing file is silent, not a different sound.
      expect(m.SOUND_FALLBACK.player_eliminated).toBeUndefined();
    });

    it("keeps no untiered face_hit cue", async () => {
      const m = await load();
      expect(Object.keys(m.SOUND_MANIFEST)).not.toContain("face_hit");
    });

    // #4544: extort has no file yet. It plays damage until extort-1.mp3 is
    // added to the manifest, and then plays itself, with no other change.
    it("plays damage when extort has no file, and itself once a take is listed", async () => {
      const m = await load();
      expect(m.SOUND_MANIFEST.extort).toEqual([]);
      expect(m.SOUND_CATEGORY.extort).toBe("effects");
      expect(m.SOUND_FALLBACK.extort).toBe("damage");
      m.play("extort");
      await settle();
      expect(played().at(-1)?.src).toMatch(/damage-/);

      tick();
      m.SOUND_MANIFEST.extort = ["/sounds/extort-1.mp3"];
      m.play("extort");
      await settle();
      expect(played().at(-1)?.src).toBe("/sounds/extort-1.mp3");
    });

    it("falls back to an existing sound when every take of a cue is missing", async () => {
      const m = await load();
      for (const u of m.SOUND_MANIFEST.your_turn) FakeAudio.broken.add(u);
      m.play("your_turn");
      await settle();
      const sources = played().map((a) => a.src);
      // The first try hit the missing file; the retry plays turn_change.
      expect(sources[0]).toMatch(/your_turn-/);
      expect(sources.at(-1)).toMatch(/turn_change-/);
      expect(m.isMissing(m.SOUND_MANIFEST.your_turn[0])).toBe(true);
    });

    it("stays silent and does not throw when there is no fallback", async () => {
      const m = await load();
      for (const u of m.SOUND_MANIFEST.priority) FakeAudio.broken.add(u);
      expect(() => m.play("priority")).not.toThrow();
      await settle();
      tick();
      const before = played().length;
      // Learned: the next fire does not even try.
      m.play("priority");
      await settle();
      expect(played().length).toBe(before);
    });

    it("keeps playing the takes that exist", async () => {
      const m = await load();
      FakeAudio.broken.add(m.SOUND_MANIFEST.prompt[0]);
      m.play("prompt");
      await settle();
      tick();
      m.play("prompt");
      await settle();
      expect(played().at(-1)?.src).toBe(m.SOUND_MANIFEST.prompt[1]);
    });

    it("learns a missing file from a load error before the first play", async () => {
      const m = await load();
      m.armAudioOnFirstGesture();
      (window as unknown as EventTarget).dispatchEvent(new Event("pointerdown"));
      const url = m.SOUND_MANIFEST.timer_warning[0];
      FakeAudio.instances.find((a) => a.src === url)?.fire("error");
      expect(m.isMissing(url)).toBe(true);
      expect(m.isMissing(m.SOUND_MANIFEST.timer_warning[1])).toBe(false);
    });

    it("leaves signature sounds out of the first-gesture preload, for preloadSound to fetch", async () => {
      const m = await load();
      m.armAudioOnFirstGesture();
      (window as unknown as EventTarget).dispatchEvent(new Event("pointerdown"));
      const fetched = () => new Set(FakeAudio.instances.map((a) => a.src));
      expect(fetched().has(m.SOUND_MANIFEST.destroy[0])).toBe(true);
      expect(fetched().has(m.SOUND_MANIFEST.sig_toxic_deluge[0])).toBe(false);
      m.preloadSound("sig_toxic_deluge");
      expect(fetched().has(m.SOUND_MANIFEST.sig_toxic_deluge[0])).toBe(true);
      expect(fetched().has(m.SOUND_MANIFEST.sig_nicol_bolas[0])).toBe(false);
    });

    it("plays the generic cue a signature replaces until the signature's files land", async () => {
      const m = await load();
      for (const u of m.SOUND_MANIFEST.sig_blasphemous_act) FakeAudio.broken.add(u);
      m.play("sig_blasphemous_act");
      await settle();
      await settle();
      expect(played().at(-1)?.src).toBe(m.SOUND_MANIFEST.board_wipe[0]);
    });

    it("never resolves a fallback loop", async () => {
      const m = await load();
      for (const urls of Object.values(m.SOUND_MANIFEST))
        for (const u of urls) FakeAudio.broken.add(u);
      for (const name of Object.keys(m.SOUND_MANIFEST) as (keyof typeof m.SOUND_MANIFEST)[]) {
        expect(() => m.play(name)).not.toThrow();
        tick();
        await settle();
      }
    });
  });

  describe("ducking", () => {
    it("lowers the other buses by about 6 dB while an interface cue plays", async () => {
      const m = await load();
      const factors: number[] = [];
      m.onDuck((f) => factors.push(f));
      m.play("attack");
      const attack = played()[0];
      expect(attack.volume).toBe(1);

      m.play("priority");
      const cue = played()[1];
      expect(cue.volume).toBe(1);
      expect(attack.volume).toBeCloseTo(m.DUCK_FACTOR);
      expect(m.DUCK_FACTOR).toBeCloseTo(0.5, 1);
      expect(factors.at(-1)).toBeCloseTo(m.DUCK_FACTOR);

      // A sound that starts mid-cue starts ducked.
      m.play("draw");
      expect(played()[2].volume).toBeCloseTo(m.DUCK_FACTOR);

      cue.fire("ended");
      expect(attack.volume).toBe(1);
      expect(factors.at(-1)).toBe(1);
      m.play("tap");
      expect(played()[3].volume).toBe(1);
    });

    it("releases after a timeout when the cue never ends", async () => {
      const m = await load();
      m.play("priority");
      m.play("attack");
      expect(played()[1].volume).toBeCloseTo(m.DUCK_FACTOR);
      vi.advanceTimersByTime(2500);
      expect(played()[1].volume).toBe(1);
    });

    it("releases when the cue's file is missing", async () => {
      const m = await load();
      for (const u of m.SOUND_MANIFEST.priority) FakeAudio.broken.add(u);
      const factors: number[] = [];
      m.onDuck((f) => factors.push(f));
      m.play("priority");
      await settle();
      expect(factors.at(-1)).toBe(1);
    });

    it("does not duck for a non-interface sound, and stacks cues", async () => {
      const m = await load();
      m.play("attack");
      m.play("draw");
      expect(played().every((a) => a.volume === 1)).toBe(true);

      m.play("priority");
      tick();
      m.play("prompt");
      const [priority, prompt] = played().slice(2);
      priority.fire("ended");
      // One cue still playing: the table stays ducked.
      expect(played()[0].volume).toBeCloseTo(m.DUCK_FACTOR);
      prompt.fire("ended");
      expect(played()[0].volume).toBe(1);
    });

    it("does not duck for an interface cue whose volume is 0", async () => {
      const m = await load();
      const duck: number[] = [];
      m.onDuck((f) => duck.push(f));
      m.setCategoryVolume("interface", 0);
      m.play("attack");
      m.play("your_turn");
      expect(played()[0].volume).toBe(1);
      expect(duck).toEqual([1]);
    });

    it("ducks a voice line as well (#4410)", async () => {
      const m = await load();
      const { VoiceBus } = await import("./fx/voices");
      const line = "/voices/w-enter-1.mp3";
      const bus = new VoiceBus({ manifest: { w: { enter: [line] } } });
      m.setCategoryVolume("voice", 0.8);
      expect(bus.speak("w", "enter")).toBe(true);
      const voice = FakeAudio.instances.find((a) => a.src === line)!;
      expect(voice.volume).toBeCloseTo(0.8);

      m.play("priority");
      const cue = played().find((a) => a.src !== line)!;
      expect(voice.volume).toBeCloseTo(0.8 * m.DUCK_FACTOR);
      cue.fire("ended");
      expect(voice.volume).toBeCloseTo(0.8);
    });

    it("ducks on top of the category volume", async () => {
      const m = await load();
      m.setCategoryVolume("combat", 0.5);
      m.play("attack");
      m.play("prompt");
      expect(played()[0].volume).toBeCloseTo(0.5 * m.DUCK_FACTOR);
    });
  });

  it("no-ops while muted", async () => {
    const m = await load();
    m.setMuted(true);
    m.play("draw");
    expect(played()).toHaveLength(0);
  });

  it("stops the sounds already playing when muted, and lets the music back up", async () => {
    const m = await load();
    const duck: number[] = [];
    m.onDuck((f) => duck.push(f));
    m.play("damage");
    m.play("win");
    const [damage, win] = played();
    expect(duck.at(-1)).toBe(m.DUCK_FACTOR);
    m.setMuted(true);
    expect(damage.pause).toHaveBeenCalledTimes(1);
    expect(win.pause).toHaveBeenCalledTimes(1);
    expect(duck.at(-1)).toBe(1);
  });

  it("stays silent when a file turns out to be missing after a mute", async () => {
    const m = await load();
    for (const u of m.SOUND_MANIFEST.your_turn) FakeAudio.broken.add(u);
    m.play("your_turn");
    m.setMuted(true);
    await settle();
    expect(played()).toHaveLength(1);
  });

  describe("length cap (#4567)", () => {
    it("caps the war cry at 2 s and fades the last 300 ms", async () => {
      const m = await load();
      expect(m.SOUND_MAX_MS.combat_resolve).toBe(2000);
      expect(m.SOUND_FADE_MS).toBe(300);
      m.play("combat_resolve");
      const [a] = played();
      vi.advanceTimersByTime(2000 - m.SOUND_FADE_MS - 1);
      expect(a.volume).toBe(1);
      vi.advanceTimersByTime(1 + 25);
      expect(a.volume).toBeLessThan(1);
      expect(a.volume).toBeGreaterThan(0);
      expect(a.pause).not.toHaveBeenCalled();
      vi.advanceTimersByTime(300);
      expect(a.volume).toBe(0);
      expect(a.pause).toHaveBeenCalledTimes(1);
    });

    it("caps the turn change at 1.5 s", async () => {
      const m = await load();
      m.play("turn_change");
      const [a] = played();
      expect(a.pause).not.toHaveBeenCalled();
      vi.advanceTimersByTime(1500);
      expect(a.pause).toHaveBeenCalledTimes(1);
    });

    it("leaves a sound with no cap alone", async () => {
      const m = await load();
      m.play("attack");
      const [a] = played();
      vi.advanceTimersByTime(10_000);
      expect(a.volume).toBe(1);
      expect(a.pause).not.toHaveBeenCalled();
    });

    it("starts the fade from the caller's hint", async () => {
      const m = await load();
      m.play("combat_resolve", { volume: 0.6 });
      const [a] = played();
      expect(a.volume).toBeCloseTo(0.6);
      vi.advanceTimersByTime(1850);
      expect(a.volume).toBeLessThan(0.6);
      expect(a.volume).toBeGreaterThan(0);
    });

    it("caps each overlapping play on its own clock", async () => {
      const m = await load();
      m.play("combat_resolve");
      vi.advanceTimersByTime(1000);
      m.play("combat_resolve");
      const [a, b] = played();
      vi.advanceTimersByTime(1000);
      expect(a.pause).toHaveBeenCalledTimes(1);
      expect(b.pause).not.toHaveBeenCalled();
      vi.advanceTimersByTime(1000);
      expect(b.pause).toHaveBeenCalledTimes(1);
    });

    it("clears its timers when the take ends before the cap", async () => {
      const m = await load();
      m.play("combat_resolve");
      const [a] = played();
      a.fire("ended");
      expect(vi.getTimerCount()).toBe(0);
      vi.advanceTimersByTime(5000);
      expect(a.pause).not.toHaveBeenCalled();
      expect(a.volume).toBe(1);
    });
  });
});

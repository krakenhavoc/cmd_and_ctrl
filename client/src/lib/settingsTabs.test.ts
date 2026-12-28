// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { get } from "svelte/store";
import {
  SETTINGS_VERSION,
  defaultSettings,
  importSettings,
  settings,
  updateSettings,
  type Settings,
} from "./settings";
import { isMuted } from "./sounds";

// Settings are one per browser. Every tab reads the stored copy at load, so
// a change in another tab has to be taken up as it happens: a muted tab
// beside one that plays on is not muted, and the next save here, which
// writes this tab's whole copy, would put the old values back.

const KEY = "cmdctrl.settings.v1";
const stored = (): Settings => JSON.parse(localStorage.getItem(KEY)!) as Settings;

/** What another tab does: writes the shared copy, which this tab is told of. */
function otherTabStores(blob: unknown): void {
  const raw = JSON.stringify(blob);
  localStorage.setItem(KEY, raw);
  window.dispatchEvent(new StorageEvent("storage", { key: KEY, newValue: raw }));
}

function withAudio(audio: Partial<Settings["audio"]>): Settings {
  const s = structuredClone(get(settings));
  return { ...s, audio: { ...s.audio, ...audio } };
}

describe("settings changed in another tab", () => {
  beforeEach(() => settings.set(defaultSettings()));
  afterEach(() => settings.set(defaultSettings()));

  it("mutes this tab too, and unmutes it", () => {
    otherTabStores(withAudio({ muted: true }));
    expect(get(settings).audio.muted).toBe(true);
    expect(isMuted()).toBe(true);
    otherTabStores(withAudio({ muted: false }));
    expect(isMuted()).toBe(false);
  });

  it("is not undone by this tab's next change", () => {
    otherTabStores(withAudio({ muted: true, masterVolume: 20 }));
    updateSettings("audio", "cardsVolume", 50);
    expect(stored().audio).toMatchObject({ muted: true, masterVolume: 20, cardsVolume: 50 });
  });

  it("keeps the other tab's choices of every kind through a change made here", () => {
    const theirs = withAudio({});
    theirs.gameplay.passMode = "manual";
    theirs.display.cardSize = "large";
    otherTabStores(theirs);
    expect(get(settings).gameplay.passMode).toBe("manual");
    updateSettings("audio", "cardsVolume", 50);
    expect(stored().gameplay.passMode).toBe("manual");
    expect(stored().display.cardSize).toBe("large");
  });

  it("writes nothing when it takes a change up", () => {
    const write = vi.spyOn(Storage.prototype, "setItem");
    const newValue = JSON.stringify(withAudio({ masterVolume: 20 }));
    window.dispatchEvent(new StorageEvent("storage", { key: KEY, newValue }));
    expect(get(settings).audio.masterVolume).toBe(20);
    expect(write).not.toHaveBeenCalled();
    write.mockRestore();
  });

  it("ignores a copy it cannot read, and one of another version", () => {
    const before = get(settings);
    otherTabStores({ ...withAudio({ muted: true }), __version: SETTINGS_VERSION + 1 });
    window.dispatchEvent(new StorageEvent("storage", { key: KEY, newValue: "{" }));
    otherTabStores(withAudio({ masterVolume: "loud" as unknown as number }));
    expect(get(settings)).toEqual(before);
  });

  it("an imported copy that is not muted unmutes", () => {
    updateSettings("audio", "muted", true);
    importSettings(JSON.stringify(withAudio({ muted: false })));
    expect(get(settings).audio.muted).toBe(false);
  });
});

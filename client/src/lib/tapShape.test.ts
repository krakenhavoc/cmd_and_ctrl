import { describe, it, expect } from "vitest";

import { tapsAllPay } from "./tapShape";

const body = (...colors: string[]) => ({ colors });

describe("tapsAllPay", () => {
  // Stoke the Flames, {2}{R}{R}.
  const stoke = { max: 4, generic: 2, symbols: [["R"], ["R"]] };

  it("lets any creature pay generic mana, up to what there is", () => {
    expect(tapsAllPay(stoke, [body("W"), body()])).toBe(true);
    expect(tapsAllPay(stoke, [body("W"), body("W"), body("W")])).toBe(false);
  });

  it("lets a creature beyond that pay a symbol of its colour", () => {
    expect(tapsAllPay(stoke, [body("W"), body("W"), body("R")])).toBe(true);
    expect(tapsAllPay(stoke, [body("R"), body("R"), body("R"), body("W")])).toBe(true);
    expect(tapsAllPay(stoke, [body("R"), body("W"), body("W"), body("W")])).toBe(false);
  });

  it("moves a two-coloured creature to the symbol only it can pay", () => {
    const shape = { max: 2, generic: 0, symbols: [["W"], ["U"]] };
    expect(tapsAllPay(shape, [body("W", "U"), body("W")])).toBe(true);
    expect(tapsAllPay(shape, [body("W"), body("W")])).toBe(false);
  });

  it("holds improvise, which pays generic mana alone, to the cap", () => {
    const shape = { max: 2, generic: 2 };
    expect(tapsAllPay(shape, [{}, {}])).toBe(true);
    expect(tapsAllPay(shape, [{}, {}, {}])).toBe(false);
  });
});

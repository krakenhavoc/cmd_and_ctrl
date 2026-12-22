# ADR 0242 — What a lord's anthem reaches

**Status:** Accepted · 2026-12-22 · S75 — Agents at the table: a current seat, quieter turns, sharper bots (#7214).
**Numbering:** checked on 2026-12-22 after fetching every remote branch (2,335 refs) and listing `docs/decisions/` on each, as [README.md](README.md#picking-a-number) says. The highest number on any branch was 0241, so this is **0242**.
**Builds on:** ADR 0033 §3 (a policy reads the view), ADR 0126 §6 (catalog data the engine never reads), ADR 0109 §1 (a battlefield chip stamped from the engine's own answer).

## Context

A lord's static anthem was a label on the wire ("Gives +1/+1."). A seat pricing removal could not tell what removing the lord undoes, so it priced the lord as its body and each creature it pumps at its pumped size. In the `removal2` lane's audit (#7214, 54 four-seat games) 11 removal picks went at a creature beside a "Gives +…" lord: Lightning Bolt at a 2/2 flying Thopter token beside Chief of the Foundry, whose removal would have shrunk every Thopter.

A `Purpose` on the static row could say what the anthem gives, but not which creatures it reaches: that is the static's `AppliesTo`, a function of the board (other, artifact, a creature type, a chosen colour, a life total), which only the engine can answer.

## Decisions

1. **The anthem constructors declare the pump.** `game.StaticAbility.Anthem` (`*game.AnthemPump`: power, toughness) is printed metadata, like `DevotionGateColors`: set by `effects.AnthemOf` in the shared layer-7c constructors (`B16Anthem`, `TribalAnthem`, `LifeGatedPump`, `ChosenColorAnthem`), nil for a static that takes power or toughness away or gives nothing. The engine never reads it: `AppliesTo` and `Apply` are what run.
2. **The view lists what each declared anthem reaches.** `CardView.Anthems` (`anthems` on the wire, battlefield only, omitted when empty) is one entry per declared anthem: `power`, `toughness` and `creatures`, the instance IDs of the battlefield creatures its `AppliesTo` accepts now (`Game.AnthemsForEffect`, `protocol.stampAnthems`). A permanent that lost all its abilities (CR 613.1f) lists none, and a designation-gated static only while its gate holds. The board is public, so is this.
3. **The heuristic prices it as removal.** `Config.PriceLordAnthems` (`aiseat/heuristic/lord_anthem.go`) adds to removal at an opposing permanent what each creature its anthems reach, other than itself, loses: its value less its value without the pump, or all of it when the pump is what keeps it alive, in the removal price (`cardTargetValue`) and in a declared damage pick that kills (`damageCardValue`, Lightning Bolt). A creature of the bot's own that the anthem reaches counts against. The combat damage division's label-read `lordBonus` stands down for a permanent that declares anthems. The arena seats it off as `heuristic-nolordanthems`.
4. **Nothing here is game state.** `SnapshotSchemaVersion` does not move and no fixture changes. The strength suite's frozen views do not carry the field, additively, as before it existed.

## Consequences

- A lord built with one of the four constructors needs no per-card declaration: 435 catalog uses, Chief of the Foundry, Lyra Dawnbringer, Mist Dancer and Righteous Valkyrie among them.
- A hand-written layer-7c anthem declares nothing until it sets `Anthem` (or moves to a constructor). The curated decks' nine did so with this ADR (Master of Etherium, Stridehangar Automaton, Glorious Anthem, Intangible Virtue, Spear of Heliod, Elesh Norn, Grand Cenobite, Caretaker's Talent, Flowering of the White Tree, Thunderfoot Baloth), and `TestCuratedLordsDeclareTheirAnthem` (`internal/decks`) fails on a curated deck's flat "+N/+N" static without one. A "for each" anthem (`TribalScalingAnthem`) and a pump that is not a flat +N/+N are left out: one number per creature cannot say what they give.
- A seat could also read `anthems` to see why a creature is the size it is; the client draws nothing for it today.

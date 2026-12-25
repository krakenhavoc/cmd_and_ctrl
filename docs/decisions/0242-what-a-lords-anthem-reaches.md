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

## Amendment of 2026-12-23: keyword grants (#7498)

A static that gives keywords ("each creature you control with a +1/+1 counter on it has first strike", Ainok Bond-Kin) had the same gap: a seat told to sacrifice a creature could not see that giving up the Bond-Kin takes first strike from its best creature.

1. `game.StaticAbility.GrantsKeywords` lists the canonical tokens a layer-6 static gives. The shared constructors (`KeywordGrant` and what is built on it, `B16GrantKeywords`) set it, as do 28 hand-written statics that reach a player's creatures or permanents. The engine never reads it.
2. `CardView.KeywordGrants` (`keyword_grants`, battlefield only, omitted when empty) is one entry per keyword: `keyword` and `creatures`, the other creatures that have it from the static now. A creature with the keyword of its own, from its text or a counter, is left out, since it keeps it. It is a field beside `anthems` and not an entry in it, so a reader of `anthems` sees no new entries.
3. `Config.SacrificeKeepsGrants` (`aiseat/heuristic/sacrifice_grant.go`) charges a sacrifice pick for them. Removal at an opposing granter does not read them yet.

A hand-written keyword static that declares nothing prices as before. Nothing here is game state.

## Amendment of 2026-12-25: an anthem in hand (#8173)

A lord or anthem in hand was priced flat: Glorious Anthem at +0.80 beside no creature and beside eight, Legion Lieutenant at +1.86 beside ten Vampire tokens.

1. `Game.HandAnthems` is a hand card's declared anthems with the creatures each would reach now if its owner controlled it on the battlefield (the copy asked about takes its owner as controller; a card in hand has none, CR 108.4a). Its own body is not counted, since it is not on the battlefield.
2. `CardView.Anthems` is now also stamped on hand cards (`protocol.stampHandAnthems`). A hand card's anthem is its text, so it reaches only a seat that knows the card: `redactCardForViewer` already clears `anthems` on a card the viewer can't see. On the battlefield nothing changes.
3. `Config.PriceHandAnthems` (`aiseat/heuristic/hand_anthem.go`) adds to the cast of such a card what it pumps, as `class_level_board.go` prices a Class level's anthem: each creature's value pumped less its value now, the bot's own up and an opponent's down. The arena seats it off as `heuristic-without:PriceHandAnthems`.

Nothing here is game state.


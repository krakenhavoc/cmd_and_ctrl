# ADR 0243 — What an opponent's draw pays

**Status:** Accepted · 2026-12-23 · S75 — Agents at the table: a current seat, quieter turns, sharper bots (#7204).
**Numbering:** checked on 2026-12-23 after fetching every remote branch (2,576 refs) and listing `docs/decisions/` on each, as [README.md](README.md#picking-a-number) says. The highest number on any branch was 0242, so this is **0243**.
**Builds on:** ADR 0241 (how often a trigger fires; its `opponent_draw` frequency and its amendment on draw punishers), ADR 0126 §6 (a declared `Purpose`, catalog data the engine never reads), ADR 0033 §3 (a policy reads the view).

## Context

Consecrated Sphinx's "Whenever an opponent draws a card, you may draw two cards" declared no purpose, so the bot read the card as a 4/6 flier. In 170015 A, turn 5, an opponent's Doom Blade took the bot's just-cast Sphinx with a free Force of Negation in hand: the pitch spends two cards, and a 4/6 flier is worth less than the two-card bar (`KeepCounterThreat` × 2).

The owner decided on 2026-12-23 that "whenever an opponent draws" payoffs get their own declared purpose. Two things were missing, and only one of them is a declaration:

- **The frequency exists.** ADR 0241 decision 1 has `fires: opponent_draw`, "each card an opponent draws", priced at one draw a turn for each live opponent. Smothering Tithe and Sheoldred, the Apocalypse declare it. The Sphinx did not.
- **The counter price reads no yield.** `engineYieldValue` reads the declared rows for the bot's own cast and `opposingYield` for removal at an opponent's permanent. `counterThreatOf` read the board value alone, for the bot's permanent a removal spell is aimed at and for the permanent an opponent is casting.

## Decisions

1. **The seam is `fires: opponent_draw`, not a new payoff type.** An `OpponentDrawPayoff` beside `LandfallPayoff` would say the same thing twice, and ADR 0241 decision 2 would then refuse the two together. The row's other amounts are what ONE card drawn by an opponent pays, as printed: `draws` and `tokens` for the controller, `drawer_loses_life` for the player who drew.
2. **A row declares it only when it fires on every card any opponent draws.** Consecrated Sphinx is `{fires: opponent_draw, draws: 2}` ("you may" is the controller's choice, and the amount is what it is offered). Ob Nixilis, the Hate-Twisted and Razorkin Needlehead are `{fires: opponent_draw, drawer_loses_life: 1}`, as Fate Unraveler is. They join Smothering Tithe, Sheoldred, Nekusar, Underworld Dreams, Fate Unraveler and Scrawling Crawler.
3. **A narrower or dearer trigger stays undeclared**, because the declaration would say more than the card does:
   - an opponent's second card each turn (Faerie Mastermind, The Unagi of Kyoshi Island, Gleaming Splendor, Black Widow, Princess Irulan, Defacing Duskmage) or a card outside the draw step (Xyris, Leela): the one draw a turn the price expects is the draw they do not see. Orcish Bowmasters keeps ADR 0241's own amendment;
   - one opponent, or some turns (Psychic Possession, Curse of Fool's Wisdom, Troi, Tataru Taru, Zurzoth);
   - a payment or a condition of its controller's (Mind's Eye's {1}, Kederekt Parasite's red permanent);
   - every player's draw (Spiteful Visions, Phyrexian Tyranny);
   - an effect with no field, or one the opponent chooses (the playtest Consecrated Sphinx and Smothering Tithe).
4. **The counter price reads the yield.** With `Config.CounterReadsYield` (`aiseat/heuristic/counter_threat.go`) a spell aimed at the bot's permanent is worth stopping for the permanent's board value plus what its declared rows will yield, and an opponent's permanent spell for its body plus its yield. The yield is the removal price's own (`yieldFor` in `opposing_yield.go`): the firings expected over the next two turns, times `opposingYieldShare`. It reads every frequency that function prices, not `opponent_draw` alone, so a counter and a removal spell agree about what an engine is worth. The arena seats it off as `heuristic-counterbodyonly`.
5. **Nothing here is game state.** `SnapshotSchemaVersion` does not move and no fixture changes, as ADR 0241 decision 7 has it.

## Consequences

- With three opponents the Sphinx's row is twelve cards over the window, halved for the counter and removal prices. The bot casts it sooner, spends removal on an opponent's, and pitches two cards to keep its own.
- "An opponent's second card each turn" would need a frequency of its own and an estimate of how often a seat draws twice. Nothing reads one today, so none is added.

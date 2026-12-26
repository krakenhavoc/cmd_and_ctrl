# A spare Blood is paid before the last rock (#8354, S75)

This measures `Config.PriceSpareUtilityTokens` (`spare_utility_token.go`). With the
switch off, the seat is `heuristic-without:PriceSpareUtilityTokens`. A utility token
(Blood, Clue, Food, Map) given up to a cost costs 0.30 when the bot keeps at least
three others of its name
([entry](../bot/8354-a-spare-blood-is-paid-before-the-last-rock.md)).

## The window

This is data99's seed 9999100, round 14 (`heuristic/testdata/data99-fixer-then-goad.json.gz`).
Laurine, the Diversion's goad at Walking Ballista is offered twelve payments.

| payment | switch off | switch on |
|---|---:|---:|
| Thought Vessel (spare rock) | 0.50 | 0.50 |
| a Blood (one of eleven) | 1.60 | 0.30 |
| the cheaper payment | Thought Vessel (as logged) | a Blood |

Since roll-up 101, `ActivationWaitsForOwnPermanent` (#8350) passes this window
under Graywater's Fixer, so the test compares the two payments' prices directly
(`heuristic/spare_utility_token_internal_test.go`). It also pins the count: with
three Bloods kept the paid one is spare, with two it isn't. A creature token or a
token with a mana ability is never read as a utility token.

## Games

All-heuristic four-seat precon tables that make Clues, Food and Blood, with two
seats on and two off. Each deal was played in both seatings (the same seeds with
the contestants swapped), with `--rotate --lockstep --block-grace 0 --turn-budget
40 --oracle-text` and `GOMAXPROCS=1`, on develop `f517d34bb` (roll-up 102), using
the flattened `work/s82-cards` dump. The rule was set before the first game: drop
the switch if a changed decision is a clear mistake, or if the on side's interval
lies wholly below 50%.

| table | seeds | games | on side wins | Wilson 95% |
|---|---|---:|---:|---|
| `mkc-deep-clue-sea, blc-squirreled-away, mkc-revenant-recon, otc-most-wanted` | 8354000–015 | 32 | 16 | 33.6–66.4% |
| `lcc-blood-rites, mkc-deep-clue-sea, blc-animated-army, blc-squirreled-away` | 8354100–115 | 32 | 17 | 36.4–69.1% |
| **both** | | **64** | **33 (51.6%)** | **39.6–63.4%** |

29 of the 32 deals were the same game in both seatings. Of the three that changed,
the on side won both seatings in one (8354104), and the other two split. 0 stalls.
I replayed them with decision logs, and each deal changed at the switch's own
decision:

- **8354009, round 15, upkeep:** `mkc-deep-clue-sea` activated Lonis,
  Cryptozoologist for X=1, sacrificing a spare Clue, at an opponent's library.
  With the switch off, it waited for its main phase.
- **8354104, round 5:** Lonis for X=3, sacrificing three spare Clues, in place of
  casting Den Protector.
- **8354108, round 7, upkeep:** Chitterspitter's "sacrifice a token" fed it a
  spare Food for an acorn counter. With the switch off, it chose nothing.

None of these is a mistake: Lonis and Chitterspitter are the cards that eat spare
Clues and Food. With 3 changed deals out of 32, the games can't show a strength
difference either way.

## Strength against the pin

`boteval strength --seeds 4 --parallel 1` against `heuristic-pinned` (`7f9090ce8b6f`):

| | develop `f517d34bb` | branch |
|---|---|---|
| games | 15 / 24, 62.5% (42.7–78.8), Elo +89, pairs 5 (4/1) / 7 split | identical game by game (24 of 24) |
| suite | 2688 / 2893 | 2688 / 2893, the same misses (0 new) |

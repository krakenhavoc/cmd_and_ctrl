# Filter artifacts are cast for what else they do (#9555)

Switch: `Config.FilterRowsPriced` (`filter_rows.go`). What it does is in
[docs/bot](../bot/9555-filter-artifacts-are-cast-for-what-else-they-do.md).

Both runs seat today's heuristic against `without:FilterRowsPriced`. They were
played with a throwaway test, before the change was rebased onto #9551's merge.

## Drafted decks

Two players, 40 cards, 20 life. Bots drafted nine sets (bro, eld, mom, one,
snc, tdm, tla, war, woe), seeds 52000–52079. Only pairings where at least one
deck holds a card the rule covers were played, each twice with the switch
swapped between the decks. So this is the gain where the rule can matter, not
across all drafts.

| | switch on | switch off |
|---|---|---|
| wins, 2,236 games | 1,173 (52.5%, ±2.1) | 1,063 |

## Commander tables

The curated decks hold almost none of these cards: only m3c-creative-energy
has one. So five were put into each deck in place of random nonland cards:
Prophetic Prism, Golden Egg, Mimic, Giant's Boulder and Energy Refractor. Four
players, two seats with the switch and two without, each deal played twice
with the seats swapped, seeds 9555100–9555199, on two tables:
selesnya-tokens, azorius-counters, golgari-reanimator, mardu-vampires; and
mono-blue-artifacts, esper-control, simic-ramp, boros-voltron.

| | switch on | switch off |
|---|---|---|
| wins, 400 games | 208 (52.0%, ±4.9) | 192 |

That shows no loss, and is too close to call a gain.

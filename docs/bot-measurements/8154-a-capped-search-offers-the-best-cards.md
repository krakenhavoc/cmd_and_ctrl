# A capped search offers the best cards (#8154, bot108)

bot108 (#3615) audited graveyard recursion and reanimation in 48 four-seat
heuristic games. The games ran on develop `49b0a01a8`, lockstep, rotated,
`--block-grace 0`, turn budget 40, `GOMAXPROCS=1`, with the flattened
`work/s82-cards` dump. Tables T4–T6 seat a local Karador reanimator list, not
committed, because no checked-in deck holds Entomb or Buried Alive. **Every
nonland library search was cut to 12 or 13 picks, in library order. In 15 of
18 of them the card the bot prices highest over the whole list was not
offered.** For example, Razaketh fetched Woodland Cemetery with Ghalta, Grave
Titan and Archon of Cruelty in the library (seed 10810302, round 12).

**The change.** `legal.Options.OrderSearch` (a `SearchOrder`,
`legal/search_order.go`) orders a search's candidate pool before
`MaxExpansionPerSource` cuts it. `aiseat.SearchOrderer` hands it to the
enumerator, beside `UntapPricer`. `Config.SearchOrderByPick`
(`heuristic/search_order.go`) ranks each candidate by the price of one `take`
of it (`choiceValue`). Off is `heuristic-without:SearchOrderByPick`. A policy
without the hook, the pinned heuristic included, keeps the library's order.

| measurement | result |
|---|---|
| unit tests | `legal/search_order_test.go`: a 30-card search offers the card ranked highest past the cap, and the same number of picks. `heuristic/search_order_test.go`: an Entomb ranks Massacre Wurm over a land and a sorcery, the switch off gives no hook, and another seat's search or a choose_cards prompt gets none. `tiers/capability_test.go`: every tier forwards the hook |
| the 24 T4–T6 games replayed on the branch (seeds 10810300+, 10810400+, 10810500+) | 20 nonland searches over 12 cards. The bot's own best of the whole list was offered in all 20, and taken in 18. The other two are Buried Alive's three-card sets. On develop it was not offered in 15 of 18 |
| head to head, on vs off, both seatings, rotation, lockstep, turn budget 60, on the three T4–T6 lineups, seeds 10820000–015 (96 games) | 49 / 96, 51.0% (Wilson 41.2–60.8), Elo +7. Same policy won both seatings in 3 deals (on 2, off 1), 45 split, 0 draws, 0 stalls. The Karador seat won 10 of its 48 games on, 9 off. Noise: one seat's tutors |
| `boteval strength --seeds 4` against the pin, on develop `11d2682b6` | branch 15 / 24, 62.5% (42.7–78.8), Elo +89, pairs 5 (4/1) / 7 split. Develop 14 / 24, 58.3% (38.8–75.5), Elo +58. One game differs (seed 1003, table 0, swapped) |
| suite | 2618 / 2835 (pin 857), the same as develop. Frozen positions keep their move lists, so the hook can't change them |

Kept because it removes a clearly wrong decision, with no regression in games
or the suite: a search choosing from a random twelfth of the library. The
games can't show the gain on the checked-in tables, whose nonland searches are
rare. Which card the search should want is #8158's question.

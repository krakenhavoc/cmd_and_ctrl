# Judged positions, round 10 (#3615, S75)

The round-9 method (above) repeated on develop `98c3df32e` over every
decision kind, now with the wide and precon tables as well as the curated
ones: 64 all-heuristic four-seat games, 8 on each of curated tables A–C,
wide tables D–E and the precon tables blc, lcc and mkc (seeds
21000–21007, 21100–21107, … 21700–21707, `--rotate --lockstep
--block-grace 0`, turn budget 60, no stalls), with decks dealt from the
`work/s82-cards` dump (its 35 `reversible_card` printings flattened). The
same eleven kinds were sampled, 44 each, at most one per game per kind
where it could, spread evenly over the eight tables, with attacks and
blocks taken at the first declaration of a step: 484 windows. Six were
Layer A `value-only` windows, whose render carries no board, and were
dropped. Ten blind passes judged the other 478 (the sheet adds the
recent game log and the attackers' targets to round 9's), then every
window either policy got wrong (86) was re-derived by a second reviewer
with the chosen moves shown: 74 kept, 4 extended, 2 corrected, 6
dropped. That left **298 judged** windows (85 trivial, 95 arguable).

| area | judged | heuristic | heuristic-pinned | round 9 heuristic |
|---|---:|---|---|---|
| mulligan | 34 | 30 (88%, 73–95) | 30 (88%, 73–95) | 25/28 (89%) |
| land | 32 | **25 (78%, 61–89)** | 21 (66%, 48–80) | 24/27 (89%) |
| cast | 31 | 25 (81%, 64–91) | 23 (74%, 57–86) | 25/28 (89%) |
| tapping | 30 | 27 (90%, 74–97) | 25 (83%, 66–93) | 20/22 (91%) |
| trigger order | 4 (40 of 44 trivial) | **1** | 1 | — |
| attack | 33 | 30 (91%, 76–97) | 22 (67%, 50–80) | 21/21 (100%) |
| block | 35 | 33 (94%, 81–98) | 33 (94%, 81–98) | 15/19 (79%) |
| target | 29 | **18 (62%, 44–77)** | 17 (59%, 41–74) | 17/26 (65%) |
| pass / hold | 29 | 26 (90%, 74–96) | 25 (86%, 69–95) | 18/24 (75%) |
| politics | 23 | 21 (91%, 73–98) | 19 (83%, 63–93) | 23/25 (92%) |
| choice | 18 | **11 (61%, 39–80)** | 11 (61%, 39–80) | 26/28 (93%) |
| **all** | **298** | **247 (83%, 78–87)** | **227 (76%, 71–81)** | 214/248 (86%) |

Each column is a new sample, not a before-and-after. Blocks and
pass/hold, round 9's weak areas after targeting, are now 94% and 90%;
targeting is still the weakest. Four kinds are under 80%, each filed with
its windows: targeting (#6763: fights and 1-damage pings that kill
nothing, Terastodon on an opponent's land; four more are #6699 and
#6715), choices (#6764: "may" prompts that decline free value, explore
and Brainstorm orders, fetch picks with landfall out), land drops (#6765:
a tapped land on a turn whose spells needed the untapped one, the other
side of #6625) and trigger order (#6766: a token or a filter resolved
after the trigger that uses it; 3 of 4, a small sample). Of the 51
misses, 46 are shared with the pin; the pin misses 25 that today's
heuristic gets right, 8 of them attacks and 6 land drops.

**In the suite.** 87 more `judged` positions, their second tag the kind
(`pass-hold`, `trigger-order` for those two) and the third the judge's
mistake class: the 51 disagreements, with the bot's move as a reject and
a line in `known-misses.txt` naming the issue, the 25 windows only the pin
misses, and one agreement per kind. The judged area is 531 positions;
today's heuristic passes 362 and the pin 204.

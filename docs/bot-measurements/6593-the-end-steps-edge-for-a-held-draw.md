# The end step's edge for a held draw (#6593, last slice, S75)

`Config.EndStepDrawEdge`
([bot.md](../bot.md#draw-instants-in-the-end-step-before-the-bots-turn-6593-s75)),
off in `heuristic-noeotedge`. Decks from the `work/s82-cards` dump with
its 35 `reversible_card` printings flattened, `--rotate --lockstep
--block-grace 0`, turn budget 60, 2026-12-18 UTC, no stalls. Intervals
are Wilson 95%. Two samples: the first on develop `e668d7687` plus the
change, the second rebased on `ed1fd14ef` (after #6987's draw ladder).

**Casts.** All-heuristic arena games, 12 on curated table A and 12 on
table C per sample, every seat today's heuristic or every seat
`heuristic-noeotedge`, from the Cards section (games the card was offered
in, games it was cast in):

| card (deck) | sample | with the edge | without |
|---|---|---|---|
| Fact or Fiction (esper-control, mono-blue-artifacts) | A 9100–9111, C 9300–9311 | 5 of 6 | 3 of 5 |
| Fact or Fiction | A 9112–9123, C 9312–9323 | 3 of 8 | 3 of 8 |
| **Fact or Fiction, both** | | **8 of 14** | **6 of 13** |
| Pull from Tomorrow (esper-control, simic-ramp) | first | 1 of 6 | 2 of 5 |
| Pull from Tomorrow | second | 3 of 9 | 2 of 7 |
| **Pull from Tomorrow, both** | | **4 of 15** | **4 of 12** |

Fact or Fiction now reaches #6593's bar of half its games. Pull from
Tomorrow does not: simic-ramp's copy is offered with a full hand, where
the cards past the hand-size room are worth a quarter of a card
(`PriceDrawRoom`), and the ladder (#6987) already develops beside it.

**Games.**

| run | tables | seeds | games | result | deals won both seatings (this / other), split |
|---|---|---|---:|---|---|
| head to head, `--baseline heuristic-noeotedge` | A and C | 9100–9111 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0 | — |
| head to head, rebased | A and C | 9112–9123 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0 | 1 / 1, 22 split |
| against the pin, this change | mixed M1–M8 | 1000–1003 | 64 | 34 / 29, 1 draw, 54.0% (41.8–65.7), Elo +28 | 4 / 2, 25 split |
| against the pin, develop `e668d7687`, same deals | mixed M1–M8 | 1000–1003 | 64 | 35 / 28, 1 draw, 55.6% (43.3–67.2), Elo +39 | 5 / 2, 24 split |

The mixed tables are #3615 round 12's M1–M8. Against the pin the change
moved three games (two on M4, one on M8) and flipped one. The games are
noise. **Suite:** 873 of 1022 rebased (870 of 1022 before), no new
misses.

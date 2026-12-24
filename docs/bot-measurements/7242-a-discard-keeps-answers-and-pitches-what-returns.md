# A discard keeps answers and pitches what returns (#7242)

`Config.DiscardKeepsAnswers` (`discard_answers.go`) charges 0.5 more for
discarding a card that declares the `remove` answer. `Config.DiscardSeesReturn`
(`discard_return.go`, [bot.md](../bot.md)) credits a discard with `FuelRecast`
of the card's keep value when the card declares that it returns itself
(`self_return`) for a price the bot can pay.

Each switch was played against `heuristic-without:<Switch>` in both seatings
of the same seeds, two seats a side, on jund-landfall,
m3c-graveyard-overdrive, mkc-revenant-recon and dimir-ninjas.

| measurement | seeds | games | result |
|---|---|---:|---|
| `DiscardKeepsAnswers`, on jund-landfall and mkc-revenant-recon | 7242000–7242047 | 48 | 17 / 48 |
| the same, seats swapped | 7242000–7242047 | 48 | 32 / 48 |
| both seatings | | 96 | 49 / 96, 95% Wilson 41.2%–60.8%; 3 pairs won, 2 lost, 43 split |
| `DiscardSeesReturn`, on jund-landfall and mkc-revenant-recon | 7242000–7242023 | 24 | 8 / 24 |
| the same, seats swapped | 7242000–7242023 | 24 | 16 / 24 |
| both seatings | | 48 | 24 / 48, 95% Wilson 36.4%–63.6%; every pair split |
| strength suite | | | five known misses fewer, no new miss |

One seating alone measures the decks: dimir-ninjas won most, whoever held it.
No stalls. The games are a smoke test: they show neither switch changing the
win rate, and are too few to show a small effect either way. The changes are
kept for the positions they fix: `judged-d085e272-341-s2`,
`judged-0ee102d6-911-s2`, `judged-7cfe592e-755-s0`, `judged-acea2fa5-832-s0`
and `judged-3f9daae6-1343-s3`. The last three pass on views that now carry the
card's declaration; only that field was added to them.

# Rows that cheat a card out, steals, combat picks and precon rows (#6665, #7022, #7041, #7061, #7081, #7099, S75)

Five switches, described in [bot.md](../bot.md). Unit tests show each
difference with its switch off: `unused_rows_test.go`,
`combat_picks_test.go`, `owner_leaves_test.go`, `precon_rows_test.go` and
`own_cast_life_test.go`.

Measured 2026-12-22 on the precon tables, lockstep, both seatings, seeds
7300–7301 (24 games). The head to heads ran on develop `a6a5d431e` plus the
five switches, the pinned run and the suite on `4c0cc390d` with #7139 and
#7140 too:

| run | games | result |
|---|---:|---|
| `heuristic-unusedrows` | 24 | 12 / 12, every deal split |
| `heuristic-blindpicks` | 24 | 12 / 12, every deal split |
| `heuristic-stealsdoomed` | 24 | 12 / 12, every deal split |
| `heuristic-preconrowsflat` | 24 | 12 / 12 † |
| `heuristic-owncastlifefree` | 24 | 12 / 12 † |
| `heuristic-pinned`, seeds 7200–7202 | 36 | 20 / 16, 55.6% (39.6–70.5), Elo +39 |

† Measured on the change before it was merged onto `a6a5d431e`.

The rows are used. 64 all-heuristic games with decision logs, 16 on each of
the otc, m3c, mkc and blc tables (seeds 17000, 27000, 37000 and 47000 on, no
stalls), count the games where each was used of those where it was offered:

| row | games used / offered |
|---|---|
| Bident of Thassa's forced attack | 6 / 8 |
| Cayth, Famed Mechanist's populate (proliferate: 0 / 3) | 2 / 3 |
| Chitterspitter's Squirrel | 6 / 6 |
| Growth Spiral | 4 / 4 |
| Grist, the Hunger Tide's -2 | 2 / 2 |
| Lobelia, Defender of Bag End's play | 2 / 2 |
| Perception Bobblehead's top-card play | 0 / 0, never out with its mana |
| Redemption Arc's exile (the Arc itself: 2 / 2) | 0 / 1 |
| Jace, the Mind Sculptor's 0 | 0 / 5: it took the -1 or the +2 |

No arena table holds Dauthi Voidwalker or Eladamri, Korvecdal, so those two
have unit tests only.

No stalls. The head to heads say only that nothing broke: these cards are
seldom drawn, and 24 games can't show a small gain. What the change is kept
for is in the strength suite, where four known misses pass:
`judged-11908ba4-1450-s3` (a rock under the bot's own Teval at 8 life),
`judged-190a01a9-1374-s0` (Raging Regisaur's ping beside a lethal swing),
`judged-92088670-2244-s1` (Grapeshot copies still to be aimed) and
`judged-9f2bab54-1650-s1` (Persistent Constrictor's -1/-1 counter).

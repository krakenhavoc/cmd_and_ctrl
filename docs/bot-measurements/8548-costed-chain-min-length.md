# #8548: the Signet-chain search skips chain lengths that can't pay (judged97)

**Change.** `searchCostedChains` (`game/autotap_costed.go`) tries chains of
costed mana sources (Signets, filter lands) shortest first, and all of them
share `AutoTapBudget`. `minCostedChain` is now the first length it tries. That
is the shortest chain whose mana could cover the cost: every ordinary
permanent's most productive candidate, the floating mana, and the largest net
gains (mana made less mana owed) among the costed sources. The bound can count
too much mana, but never too little, so no length that could pay is skipped. A
plan the search found before is found again, in the same order. This is an
engine change, so it has no `Config` switch, and both sides of a game get it.

**The window.** 9700301 round 8 (`orzhov-aristocrats, izzet-spellslinger,
mono-red-aggro, wubrg-dragons`). The Ur-Dragon was at `{6}{W}{U}{B}{R}{G}`,
beside six lands, four Signets and Talisman of Curiosity. That's 11 mana from
11 sources, so the chain needs all four Signets. The search spent its 10,000
nodes on the chains of one to three Signets, which make at most 10, and the
cast was dropped from the move list. With the change, the cast is offered, and
the bot casts the Ur-Dragon at seq 1437 that turn.

| measurement | result |
|---|---|
| tests | `TestAutoTapReachesTheFourSignetChainForTheUrDragon` (fails on develop), `TestAutoTapRefusesTheUrDragonOneManaShort` (the board without the Talisman still can't pay 11), `TestMinCostedChainCountsTheManaAChainMakes` |
| T3 deals 9700300–315, all heuristic, `--lockstep --block-grace 0 --turn-budget 40 --oracle-text`, develop `2c55579e7` against the branch | 14 of 16 games identical. 9700301: the Ur-Dragon is cast in round 8, and the game ends a round earlier with the same winner. 9700302: the winner changes (izzet-spellslinger → mono-red-aggro). Wins on develop: orzhov 6, izzet 5, red 3, wubrg 2. On the branch: orzhov 6, izzet 4, red 4, wubrg 2 |
| `boteval strength --seeds 4` against the pin `7f9090ce8b6f` | identical to develop game for game (24 of 24): 13 / 24, 54.2% (Wilson 35.1–72.1%), Elo +29, 0 stalls. Suite 2731 / 2928 on both |
| `go test` | `internal/game/...`, `internal/legal/...`, `aiseat/...`, `botarena/...`, `cmd/boteval`, `docsguard`: pass. `go vet` clean, golangci-lint 0 issues on `internal/game` |

The games can't show how often the bound saves a search. It only matters when
the costed planner runs, and only on a board with several costed sources and a
cost that needs most of them.

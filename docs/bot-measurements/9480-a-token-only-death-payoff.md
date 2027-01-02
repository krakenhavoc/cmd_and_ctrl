# #9480: a token-only death payoff is counted for tokens alone (bot399, S75)

Rebuilt on develop `bf29be910` (roll-up 216) as `feat/bot-r13-bot399-1`, after
trig124-1 and stale2-4 (never merged). Those branches added a
`Config.DeathPayoffTokensOnly` switch in `config_permanents.go` and
`heuristic.go`, which are heuristic pricing files another lane holds. This one
adds no switch. Each reader changes behind the switch it already had.

## What changed

- **The card fact.** `game.Purpose.DeathPayoffTokensOnly` is on the wire as
  `PurposeView.death_payoff_tokens_only`. It is additive and computed, so there
  is no snapshot change, and it is refused without `DeathPayoff`. Nadier's
  Nightblade and Mirkwood Bats declare it, beside #10411's
  `TokenDeathLoseLifeEachOpponent`. The catalog grep the issue asked for
  (`IsToken` in a death trigger with `DeathPayoff`) finds only those two. The
  other hits (Midnight Reaper, Sekkuar Deathkeeper, Death's Oasis and others)
  are nontoken-only rows, the opposite filter.
- **The readers** (`death_payoff_tokens.go`):

| reader | switch it is behind | a token-only row now counts |
|---|---|---|
| `sacrificeCost` | `Config.DeathPayoff` (0 in the baseline) | a sacrificed token's death only |
| `sacrificePickPayoffs` (#7241) | `SacrificePickPayoffs` | a picked token's death only |
| `edictPayoffCost` (#9296) | `EdictKeepsDeathPayoff` | the tokens that stay, whatever outlet stays |

The drain counts (`death_drain.go`) need no filter. What such a row drains is
`token_death_lose_life_each_opponent`, which `deathDrainRows` doesn't read.

## Measurement

Local Go 1.27.5. Card data is the `work/s82-cards` dump, with its 35
`reversible_card` printings flattened to the front face. The head to head ran
on a local build with a temporary `DeathPayoffTokensOnly` switch. That switch
isn't committed; it gates the two checks above, so `heuristic-without:` could
seat the old reading.

| run | result |
|---|---|
| head to head, `heuristic` ×2 against `heuristic-without:DeathPayoffTokensOnly` ×2, both seatings (`a,a,b,b` and `b,b,a,a`, same seeds), `--rotate --lockstep --block-grace 0 --turn-budget 40 --oracle-text`. T3 `dsc-death-toll, orzhov-aristocrats, mono-black-aristocrats, blc-peace-offering`, seeds 94800500–511. T1 `mono-black-aristocrats, orzhov-aristocrats, mardu-vampires, lcc-blood-rites`, seeds 94800600–611 | **24 / 48, 50.0% (Wilson 36.4–63.6%)**. T3 12 / 24, T1 12 / 24. The same policy won both seatings on 0 deals (on) and 0 (off); all 24 were split. Every game had the same turn count in both seatings. 0 stalls |
| `boteval strength --seeds 4` against pin `7f9090ce8b6f`, on curated 1, curated 3 and wide 2 (curated 2 can't be dealt from the dump, which has no Anointed Procession) | **17 / 24, 70.8% (Wilson 50.8–85.1%), Elo +154**, pairs 5 / 0 / 7 split. These are the figures other lanes report for develop on these tables |
| strength suite | **2913 / 3097**, judged 2482 / 2666, the 184 known misses, **0 new misses** |
| unit | `TestAnEdictGivesUpATokenOnlyPayoffWithNoToken9480`: seed 26296304 round 10's board (Teysa Karlov, Woe Strider, the Nightblade, no token, plus two Serra Angels). The edict now gives up the Nightblade. With the row unmarked it gave up Woe Strider. `TestATokenOnlyPayoffCountsATokensDeathAlone9480` checks the per-death count and an edict's credit |

Every deal was split, so the change moved no game result at these tables. For
a fact on two cards, that is what you'd expect. The kept decision is the
edict's pick on boards like bot262's.

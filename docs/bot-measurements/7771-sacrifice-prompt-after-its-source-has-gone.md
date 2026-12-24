# #7771: the sacrifice prompt after its source has gone

`Config.SacrificePayoffReadsLeftSource` (`left_source_payoff.go`; off =
`heuristic-without:SacrificePayoffReadsLeftSource`), data63, round 11.

## What changed

Grist, the Hunger Tide's −2 from 2 loyalty puts Grist into the graveyard
(CR 704.5i) before the ability resolves. `sacrificePayoffValue` read the
payoff from the prompt's source on the battlefield, so the prompt scored
"unrecognised choice" and "choose nothing" won. In seed 7950500, round 13,
the bot paid the −2 to destroy Gisela, Blade of Goldnight with Zulaport
Cutthroat (+7.96) and then sacrificed nothing. The prompt is now read from the
bot's graveyard or exile view of the source while its ability from that card
is on the stack.

## Found in

64 all-heuristic four-seat games on develop `8a3b27767` (roll-up 61), lockstep,
rotation, `--block-grace 0`, `GOMAXPROCS=1`, decision log `all`, eight mixed
precon tables (one precon from each of four sets), seeds 7950000 + 100·t + 0…7.
Grist's −2 was taken three times. Twice Grist stayed on the battlefield and the
prompt was answered. Once (7950500) Grist died to the cost and the prompt was
declined.

## Head to head

`boteval strength --current heuristic --baseline
heuristic-without:SacrificePayoffReadsLeftSource --seeds 16 --seed 7952000
--no-suite`, both seatings, lockstep, rotation, on the two tables holding
dsc-death-toll (Grist's deck):

| table | games | with | without | share | 95% CI |
|---|---:|---:|---:|---:|---|
| m3c-eldrazi-incursion, dsc-death-toll, otc-grand-larceny, mkc-blame-game | 32 | 16 | 16 | 50.0% | 33.6–66.4% |
| otc-quick-draw, dsc-death-toll, lcc-veloci-ramp-tor, mkc-revenant-recon | 32 | 16 | 16 | 50.0% | 33.6–66.4% |
| **all** | 64 | 32 | 32 | 50.0% | 38.1–61.9% |

Deal pairs: same policy won both 0, split 32. The switch changed no game: a −2
from exactly 2 loyalty with a creature to give up and a target is rare.

## Against the pin

`boteval strength --seeds 8` (curated), develop `8a3b27767` vs the branch:
identical. 32 / 48, 66.7% (52.5–78.3%), Elo +120, pairs 12 / 4 / 8, every game
the same winner on the same turn. Suite 2342 / 2751 on both, no new misses.

## Kept because

It removes a clearly wrong decision (a planeswalker spent for nothing) with no
change in games or the suite. The games can't show it: the board is too rare to
come up in 64 games.

# A clamp charges a body by its size (#7146)

`Config.ClampBodyBySize` ([bot.md](../bot.md), `clamp_loss.go`). Two judged
windows still named #7146 after #7619:

| window | before | after |
|---|---|---|
| `judged-7b5279b7-1257-s0` | pass | Skullclamp on Cloud of Faeries |
| `judged-8a0076f9-1085-s3` | pass | Skullclamp on a 1/1 flier |

**Games.** None are of this switch alone. The first version of the change also
chose the host and priced Bloodghast's return, which #7619 has since done in its
own way. That version, all its switches against none, on develop `639a9ca08`,
`boteval strength --tables wide --seeds 12 --seed 7146000`, lockstep,
2026-12-24: 48 games, 20 won with the switches, 23 without, 5 stalled, 46.5% of
decided games (95% CI 32.5–61.1). No difference is detectable. The stalls came
with Liliana, Dreadhorde General's −9 keep prompt, not with the clamp.

The rule is kept for the two plays it corrects.

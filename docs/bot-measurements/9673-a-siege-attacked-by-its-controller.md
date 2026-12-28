# #9673: a Siege attacked by its controller

`Config.AttackOwnBattles` (`attack_battle.go`) against
`heuristic-without:AttackOwnBattles`, judged119, develop `50506e476` and the
branch, 2026-12-28 UTC.

No curated or precon deck has a battle, so the games use two scratch decks that
were not committed: `atraxa-superfriends` (WUBG) and `mardu-vampires` (WBR), each
with 12 Sieges swapped in. All runs: `boteval arena --oracle-text`, lockstep,
rotation, `--block-grace 0`, turn budget 40, the `work/s82-cards` dump with its
35 `reversible_card` printings flattened. Each deal was played twice, two chairs
of each policy, with the chairs swapped (`heuristic,heuristic-without:…,…` and
the reverse).

| measure | result |
|---|---|
| head to head, `scratch-battles-atraxa, scratch-battles-mardu, blc-family-matters, esper-control`, seeds 11910400–415 | switch on 15 of 32, 46.9% (30.9–63.6%); deals won by the same policy in both seatings: on 3, off 4, split 9 |
| head to head, `scratch-battles-mardu, scratch-battles-atraxa, selesnya-tokens, orzhov-aristocrats`, seeds 11910500–515 | switch on 21 of 32, 65.6% (48.3–79.6%); on 5, off 0, split 11 |
| both tables | switch on **36 of 64, 56.2% (44.1–67.7%)**; 0 draws; on 8, off 4, split 20 |
| replay of judged119's second table (`atraxa-superfriends, scratch-battles-mardu, selesnya-tokens, blc-squirreled-away`, seeds 11910120–127), decision logs on | attacks at the bot's own battle 0 → 14, Sieges defeated and cast transformed 0 → 9. The same winning deck in 7 of 8 games |
| `boteval strength --seeds 4` against the pin `7f9090ce8b6f` (curated, no battles, so the switch never fires) | 14 of 24 (58.3%, 38.8–75.5%), Elo +58: **identical game by game** to develop `50506e476` |
| strength suite | 2787 / 2975 on both, 0 new misses |

The head to head leans to the switch but is within noise. It is kept because it
removes a clearly wrong decision: a Siege its controller never attacks is a card
spent for its enters trigger alone. Before, 61 Sieges were cast and 0 attacked in
judged119's 24 games. `attack_battle_test.go` covers four cases. An unblocked 5/5
defeats the bot's own Siege on 3, when the alternative is a player on 40. An
opponent's Siege is never attacked. A second attacker isn't sent once the first
defeats it. No attack goes into the protector's free kill.

What the games can't show: the attrition and race plans in `decideAttack` run
before the per-attacker loop that prices a battle, so a turn that takes one of
those plans still sends nothing at a battle.

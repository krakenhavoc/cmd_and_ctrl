# #8103: a forced removal pick prices a rock's mana over the rounds left

`Config.RemovalPricesRockTurns` (`rock_removal_turns.go`, read in `moves.go`'s
`cardTargetValue`; off is `heuristic-without:RemovalPricesRockTurns`). A removal
pick priced an opposing mana rock at about one turn's mana (ADR 0126 §2's
`ManaSource` arm). On round 4, Summon: Yojimbo's chapter I exiled a tapped 2/2
(+4.15) over Sol Ring (+1.85). In a choice window, where every answer is a pick,
the rock is now worth at least its repeatable mana × `SpellPerMana` (0.60) for
each round before round 8: Sol Ring on round 4 is 4.80, a Signet 2.40. A pick also
loses the value of each Aura the bot controls on it.

**The window.** `judged-d4271053-510-s3` (added by `feat/bot-r11-judged72-1`,
which this branch is stacked on) now picks Sol Ring, so its known-miss entry is
deleted. `TestChapterExilesSolRing` pins it both ways.

**Casts are not read.** A first version raised the rock's price in every window.
That cost two passing positions where the pick is weighed against holding the
removal: Seal of Cleansing fired at a Talisman on round 2
(`judged-c5463711-258-s0`), and Assassin's Trophy at Sol Ring
(`judged-d133e5f0-309-s2`). The floor now applies only in `decideChoice`.

All runs: the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened. Develop is `8c583e70d` (roll-up 81), and the branch is that plus
`judged72-1` plus this change.

| measure | result |
|---|---|
| head to head, `boteval strength --seeds 12 --baseline heuristic-without:RemovalPricesRockTurns` (curated, 72 games) | 36 / 72, 50.0% (38.7–61.3), every one of 36 pairs split, 0 stalls |
| head to head on the six precon tables, `--tables precon --seeds 4 --baseline heuristic-without:RemovalPricesRockTurns` (48 games, with `feat/bot-r11-bot94-1` merged) | 25 / 48, 52.1% (38.3–65.5), Elo +14; 1 pair won by the switch in both seatings (the dsc table, seed 1001, turns 13 and 14), 23 split, 0 stalls. The same run with both switches off gives the same result, and #7711's switch alone gives an exact mirror (24 / 48, every pair split). |
| `boteval strength --seeds 4` against the pin | 16 / 24 (66.7%, 46.7–82.0%), Elo +120: the same as develop, game for game |
| strength suite | 2607 / 2826 (pin 852), no new misses; targeting 108 / 108 |

The games can't separate a small effect: a chapter's forced pick at a rock comes
up rarely. The switch is kept because it removes a clearly wrong pick, and
nothing regressed.

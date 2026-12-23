# Which sources pay for a cast (#6677, #6678, S75)

`Config.KeepManaSources` and `legal.Options.KeepManaSources` are described in
[bot.md](../bot.md#which-sources-pay-for-a-cast-6677-6678-s75). The arena's
`heuristic-nokeepmana` turns them off, which is develop's payment. All runs
are on develop `c39d70fa7` with the branch on top, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
lockstep, rotation and no stalls, on 2026-12-16/17 UTC.

**What the auto-tapper spends.** 18 four-seat games, all seats one
policy, on tables A, B and C (seeds 11000–11005, 11100–11105 and
11200–11205), `--block-grace 0`, with decision logs. A script compared
the bot's untapped sources before and after each auto-tapped cast or
activation. A tap is avoidable when the same cost was payable without
that kind of source.

| build | casts | utility land or rock tapped, avoidably | mana creature tapped, avoidably | held instant left unpayable when a different payment kept it | sorcery-speed card left unpayable the same way |
|---|---:|---:|---:|---:|---:|
| `heuristic-nokeepmana` | 910 | 59 (6.5%) | 19 (2.1%) | 2 | 0 |
| `heuristic` | 831 | 9 (1.1%) | 6 (0.7%) | 1 (Force of Negation, cast free) | 9 |

The utility sources were Strip Mine 16, Kessig Wolf Run 12, Mind Stone 11,
Rogue's Passage 5 and 15 others. The creatures were Elvish Mystic 9 and 10
others. The nine sorcery-speed cards are trade-offs: the held answer's
mana was kept, and both did not fit (Pongify's Island over Delighted
Halfling's Forest; Lightning Bolt's Mountain over Knight of the White
Orchid). No locked cast was refused.

Two guards came from these logs. A lock is kept only when the engine's
plan spends no more Treasures, energy, cards out of hand or once-a-turn
abilities than without it. Life is allowed: refusing it left Pongify's
Island tapped for Uro with Yavimaya Coast beside it. A held card with a
manaless alternative cost (Flawless Maneuver with a commander out)
reserves nothing.

| measure | games | result |
|---|---:|---|
| head to head, `boteval strength --baseline heuristic-nokeepmana --seeds 64` | 384 | 192 / 192, 50.0% (45.0–55.0), Elo +0 (−35 to +35); deals won both ways 11 / 11, 170 split |
| against the pin `7f9090ce8`, `boteval strength --seeds 32` | 192 | 109 / 83, 56.8% (49.7–63.6), Elo +47 (−2 to +97); deals won both ways 28 / 15 |
| develop `c39d70fa7` against the pin, the same deals | 192 | 108 / 84, 56.2% (49.2–63.1), Elo +44 (−6 to +93); deals won both ways 27 / 15 |

By table, the head to head is +0 on A, −27 on B (59 / 69) and +27 on C (69 /
59). All three intervals include 50%. The change removes clearly wrong
taps and does not move the win rate. A Strip Mine or a blocker kept
untapped decides a game only when its turn comes.

**Strength suite.** A position can now label a cast's payment
(`expected.keep`, [bot.md](../bot.md#position-suite)). Eleven `mana` positions
were added from the first logs: `tap-reserve-*` (4), `tap-creature-*` (3)
and `tap-utility-*` (4). Four of them are gated. Rebased on develop
`8dba8d3d2`, today's heuristic passes 512 of 561 and the pin 352, up from
501 of 550 and 352 on develop. Today passes all 11 new positions and the
pin none, since it has no hook.

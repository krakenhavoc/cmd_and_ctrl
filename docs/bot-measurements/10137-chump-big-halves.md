# #10137: chump a halving attacker when its hit takes 40% of the bot's life

**Switch:** `Config.BlockChumpsHalvers`, with `Config.BlockHalverChumpShare`
at 0.4 (`block_halving_chump.go`, `config_block.go`). It was built off by
`feat/bot-r11-bot329-2`. The owner chose it on 2026-12-29 (#10137, option (b),
"chump big halves"), so it is now on in `DefaultConfig`. It stays off in
`BaselineConfig`. Turn it off with `heuristic-without:BlockChumpsHalvers`.

**The rule.** Above `BlockChumpLife`, a block prices the life it saves at
`MarginalLife`, 0.12 a point. A Shredder, Shadow Master copy's hit makes the
player lose half their life, rounded up, so at a four-seat table 16 to 26 life
was priced below a 1/2 and a card. With the switch on, a block that stops a
halving attacker's hit outright and saves at least 0.4 of the bot's life is
priced at the desperate rate, at any life. A block that adds the bot's commander
is never priced this way. A trampler that still connects isn't either.

**Strength positions.** judged138's three windows were recaptured by replaying
T4 (`dimir-ninjas, orzhov-aristocrats, mono-green-stompy, blc-animated-army`)
with seeds 13810400–402 on develop `6a22a272c` with the switch off, with the same
flags as judged138 (`--rotate --lockstep --block-grace 0 --turn-budget 40
--oracle-text --pressure --decision-log`). The windows came back at the same
seqs. Seat names were set back to `heuristicN`.

| position | window | accept | with the switch | without |
|---|---|---|---|---|
| `judged-a7904dc1-780-s0` | blc-animated-army on 37, a 6/6 copy (22 of 37) | a chump with Thopter Engineer, Bloodroot Apothecary or Rose Room Treasurer, not Bello (commander) | Thopter Engineer | No blocks (miss) |
| `judged-bb35dab4-804-s3` | orzhov-aristocrats on 28, Shredder 5/5 (17 of 28) and Yuriko | Cruel Celebrant on Shredder | Cruel Celebrant on Shredder | Celebrant on Yuriko (miss) |
| `judged-a7904dc1-783-s3` | mono-green-stompy on 46, a 6/6 copy (26 of 46), only Goreclaw (commander) | No blocks | No blocks | No blocks |

### Measurements

| measurement | develop `6a22a272c` | branch |
|---|---|---|
| strength suite (`boteval strength --no-games`) | 2842 / 3031 with the three positions, 2 new misses (the first two above) | **2844 / 3031, 0 new misses** (187 known) |
| head to head, `heuristic` vs `heuristic-without:BlockChumpsHalvers`, 3 tables with dimir-ninjas × 16 deals × 2 seatings | | **48 / 96, 50.0% (Wilson 40.2–59.8%)**, Elo +0: 0 deals won by the switch in both seatings, 0 by off, 48 split |
| `boteval strength --tables curated --seeds 4` against pin `7f9090ce8b6f` | 16 / 24, 66.7% (46.7–82.0%), Elo +120, pairs 4 / 0 / 8 | 16 / 24, 66.7% (46.7–82.0%), Elo +120: all 24 games the same |
| judged138's T4 seeds 13810400–402 replayed, all four seats | 13810401: orzhov-aristocrats wins, turn 9. 13810402: dimir-ninjas wins, turn 12 | the seat chumps Shredder in both windows. 13810401: dimir-ninjas wins, turn 12. 13810402: mono-green-stompy wins, turn 13. 13810400: same winner, one turn later |

The head to head's tables are T4 above,
`dimir-ninjas, golgari-reanimator, jund-landfall, selesnya-tokens` and
`dimir-ninjas, mardu-vampires, group-hug, atraxa-superfriends` (seeds
13370000–015, lockstep, turn budget 40, 0 stalls). dimir-ninjas is the only
arena deck with a halving attacker. Each table split 16 / 16. Some games changed
(atraxa-superfriends won 10 with the switch and 9 without; mardu-vampires 5 and 6).

**Kept** because the owner chose the rule, it removes two clearly wrong blocks in
the suite, and nothing measured got worse.

**Seen in the replay, not changed.** In 13810401, round 5, after Thopter Engineer
chumps the 6/6 copy, the existing gang pricing adds Bloodroot Apothecary
("gang block to kill", +6.22), Bello and Rose Room Treasurer to kill the token.
That is the gang code's price on a now-blocked attacker, not this rule's.

Every arena and strength run used `--no-tally`.

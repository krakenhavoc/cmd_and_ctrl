# Judged positions, judged90 (#3615, S75)

24 all-heuristic four-seat games on develop `ed5de6668` (roll-up 110),
judged on the middle game (rounds 4–8). There were 3 lineups, each with a
deck that holds Mother of Runes. Table *t* (1–3) played 8 games at seeds
8990000 + 100·*t* + *g*, *g* = 0–7 (`--rotate --lockstep --block-grace 0
--decision-log --decision-log-mode all --oracle-text`, turn budget 40,
`GOMAXPROCS=1`). Decks came from the `work/s82-cards` dump. Its
`reversible_card` printings were flattened to their front face, its
art-series rows dropped and its doubled `X // X` names cut. There were 0
stalls and 0 draws, and games ran 8 to 18 rounds. Two decision logs hit
the 256 MiB cap late in the game, after round 8 (T1 seed 8990101 and one
T3 game).

| table | decks |
|---|---|
| T1 | boros-voltron, mkc-deadly-disguise, otc-grand-larceny, lcc-explorers-of-the-deep |
| T2 | mono-white-weenie, dsc-endless-punishment, m3c-eldrazi-incursion, blc-animated-army |
| T3 | orzhov-aristocrats, m3c-graveyard-overdrive, otc-most-wanted, dsc-death-toll |

**The pool.** Rounds 4–8 held 5,687 windows with two or more distinct
non-mana moves that weren't all passes: 2,371 target, 1,100 cast, 783
activate, 683 attack, 629 choice and 111 block. The judging was by area,
as the prompt asked: protection held back, tutor picks, removal targets,
who to attack and blocks. Each window was read with the board, the hand,
the last log lines, every move with its price, and the Oracle text of
every card in view. Each disagreement was then checked against the rest
of the game.

- **Protection (Mother of Runes), every window:** Mother was offered an
  attack in 9 windows and attacked once, as a manifested face-down 2/2,
  which has no abilities (8990102 round 6). That's correct, so #7538
  holds. She was activated 7 times. 6 of those were on the bot's own turn
  and did nothing, which is **#8454**, below. The seventh came on an
  opponent's turn, in its declare-blockers step (+6.60), and was a real
  save.
- **Tutor picks, all 26 search choices:** no miss. Cloud, Midgar
  Mercenary took Embercleave with Kaldra Compleat and Loxodon Warhammer
  in hand (8990101 round 5). Later it took Kaldra Compleat with the mana
  to cast it (8990102 round 8). Basic-land searches fixed the colour the
  hand lacked.
- **Removal targets, 22 casts:** no clear miss. Two were arguable:
  - Beast Within on an attacking Whiptongue Hydra rather than the
    equipped 8/10 Reckless Fireweaver, at 17 life facing 11 damage
    (8990103 round 7).
  - Unexplained Absence on the bot's own Mind Stone as well as two
    opposing creatures. That trades a mana rock for a 2/2 cloak with
    ward 2 (8990107 round 4).
- **Attack targets, 14 windows (one per seat and round):** no miss. The
  bot hit open seats, the runaway leader at 44 life, and the kill.
- **Blocks:** I read the 68 block windows. Two looked odd, and neither was
  a miss. Yawgmoth, a 2/4, blocked a 3/3 and survived it. The Lord of
  Pain, a 5/5, ate a 2/2 token for free.

| window | kind | seed, table, round | issue |
|---|---|---|---|
| `judged-eef68fab-849-s1` | activate | 8990101, T1, round 5 (boros-voltron), precombat main | #8454 (fixed) |
| `judged-eef68fab-642-s1` | activate | 8990101, T1, round 4, declare attackers | #8454 (fixed) |
| `judged-b85c5f4b-596-s0` | activate | 8990100, T1, round 4, declare attackers | #8454 (fixed) |

- **#8454:** the bot tapped Mother of Runes on its own turn for
  protection that shut out no blocker. 5 of those were in the
  declare-attackers step, at #4302's +0.20 "spare mana in combat" bar. One
  was in the main phase at +0.60. Protection from blue would have shut
  out Gonti in Winged Boots there, but Aurelia then attacked another seat.
  A tapped Mother untaps only in the bot's next untap step. In seed
  8990101 she was still tapped when the next seat cast Blasphemous Act,
  and Aurelia died. Behind `Config.SaverHoldsIdleTap`
  (`saver_idle_tap.go`), a saver's {T} grant on the bot's own permanent
  is priced at `emptyActivation`, unless it saves its pick from the stack
  or from combat damage (`grantSave`), or it is protection on an attacker,
  after attacks and before blocks, that shuts out every blocker its
  defender could use. `protectionOpensKill` is unchanged.

**Measured** (branch `feat/bot-r11-judged90-1`, #8454). On and off are the
same build with the switch on (`heuristic`) and off
(`heuristic-without:SaverHoldsIdleTap`), with all four seats on each side
and the same seeded deals (`--rotate --lockstep --block-grace 0`, turn
budget 40, `GOMAXPROCS=1`, `--oracle-text`). boros-voltron is the precon
holding Mother of Runes.

| measurement | on | off |
|---|---|---|
| table A (boros-voltron, mkc-deadly-disguise, otc-grand-larceny, lcc-explorers-of-the-deep), seeds 8454000–015, four seats each side: the holder's wins | 8 / 16, 50.0% (Wilson 28.0–72.0) | 8 / 16 (28.0–72.0). All 16 deals played the same game |
| table B (boros-voltron, dsc-death-toll, m3c-creative-energy, blc-family-matters), seeds 8454100–115: the holder's wins | 8 / 16 (28.0–72.0) | 7 / 16 (23.1–66.8). 12 of 16 deals played the same game, and 14 kept their winner |
| head to head, two chairs on against two off, both seatings (`boteval strength --current heuristic --baseline heuristic-without:SaverHoldsIdleTap`), seeds 8454200–215 on mono-green-stompy, mono-white-weenie, boros-voltron, wubrg-dragons and on table A | on won 32 / 64, 50.0% (38.1–61.9), Elo +0. All 32 deals were split: the same deck won both seatings | |
| `boteval strength --seeds 4` against the pin `7f9090ce8b6f` | 14 / 24, 58.3% (38.8–75.5), Elo +58, 0 stalls | develop: 15 / 24, 62.5% (42.7–78.8), Elo +89. 23 of 24 games are the same; table 1 (mono-white-weenie, boros-voltron), seed 1000 swapped, went to the pin on turn 9 instead of to current on turn 11 |
| strength suite | 2714 / 2911, 0 new misses | develop: 2711 / 2911, the 3 new positions missed |

The game results are noise. The head to head gave each side every deal
once, and the same deck won both seatings on all 32 deals. The one
strength game that changed sits inside the same noise. The fix removes a
clearly wrong decision, the miss that cost Aurelia in seed 8990101, and
the suite has no regression.

**Files.** The three windows join the suite's `judged` area, where they
pass. `issue8454_test.go` checks that each one takes Mother's activation
again with the switch off.

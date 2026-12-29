# Judged positions, judged136 (#3615, S75)

judged136 played 20 all-heuristic **four-seat** Commander games (free for all) on
develop `86fd214c9` (roll-up 162). Every table ran `--seats
heuristic,heuristic,heuristic,heuristic --rotate --lockstep --block-grace 0
--turn-budget 40 --oracle-text --pressure --decision-log
--decision-log-mode all --no-tally` with `GOMAXPROCS=1`. The decks came from the
`work/s82-cards` dump, with its 35 `reversible_card` printings flattened to their
front face and the art-series rows dropped. No earlier round used seeds 1361xxxx.
No four-seat round from judged130 to judged135 used the Lost Caverns precons or
the wide table, and T3 and T4 mix decks no other round put together.

There were 0 stalls, 0 rejected moves and 0 fallbacks, and every game ended with
one seat left. Four games hit the decision log's 256 MiB cap and dropped their
last records: 13610102 lost 75, 13610200 lost 771, 13610401 lost 1558 and
13610402 lost 449. The eliminations in the dropped records weren't read.

| table | seeds | decks (games won) | rounds |
|---|---|---|---|
| T1 (Lost Caverns precons) | 13610100–104 | lcc-veloci-ramp-tor 2, lcc-blood-rites 1, lcc-explorers-of-the-deep 1, lcc-ahoy-mateys 1 | 12–14 |
| T2 (wide table 1) | 13610200–204 | mardu-vampires 3, selesnya-tokens 1, golgari-reanimator 1, azorius-counters 0 | 8–17 |
| T3 (mixed) | 13610300–304 | esper-control 3, dsc-endless-punishment 1, mono-red-aggro 1, atraxa-superfriends 0 | 8–10 |
| T4 (mixed precons) | 13610400–404 | otc-most-wanted 3, m3c-creative-energy 1, mkc-revenant-recon 1, dsc-miracle-worker 0 | 13–24 |

## The random sample: 60 decisions, 0 clear misses

A sampler seeded 136 drew 3 windows per game from rounds 5–9 where the deciding
seat had at least one priced move other than passing, mana or a yes/no. Each
window was judged against the board, the hand and the candidates the heuristic
priced.

| tables | windows | clear misses | marginal |
|---|---|---|---|
| T1 | 15 | 0 | 0 |
| T2 | 15 | 0 | 0 |
| T3 | 15 | 0 | 0 |
| T4 | 15 | 0 | 1 (seed 13610400, round 6, seq 875: Anguished Unmaking at Demon of Fate's Design was priced 13.31, the top move, and Hellkite Tyrant (9.55) was cast instead, tapping the seat out. The Demon stayed until a later turn. That seat won the game) |
| **all** | **60** | **0 (Wilson 0–6.0%)** | 1 |

The windows covered:

- held instants: Path to Exile, Swords to Plowshares, Pile On, Generous Gift, Terminate, Infernal Grasp, Stroke of Midnight and Anguished Unmaking
- Discover, Elspeth's +1 over her −3, proliferate picks, drain targets, Walking Ballista pings, Viscera Seer and Carrion Feeder sacrifices, scry and search choices, and land drops.

## The scans

- **Stalls and refused moves.** None.
- **Passes at a priced move.** In the last two rounds of each eliminated seat
  (36 seats), 84 distinct passes left a move priced at 1.0 or more:
  - 58 held an instant or flash card for an opponent's turn (Stroke of
    Midnight, Baleful Mastery, Infernal Grasp, Beast Within, Path to Exile and
    others).
  - 4 kept mana up for one.
  - 11 waited for the main phase, the end step or the stack.
  - 11 plain passes came at an upkeep or with a spell on the stack, such as
    Arch of Orazca's draw.

  None was wrong. When the killing swing came, the held removal was cast at an
  attacker wherever it had the mana.
- **Every elimination's killing blow** (36 seats), with the seat's hand and open
  mana at the time. Most were wide or lifelink boards that couldn't be answered.
  - **Not a miss.** At seed 13610201, round 6, heuristic2 (azorius-counters)
    held Reality Shift through a 28-damage swing at 27 life. It had one Island
    open.
  - **Not a miss.** At seed 13610301, round 7, heuristic0 at 4 life pinged
    heuristic3 out with Walking Ballista, then died to Consecrated Sphinx. It held
    Infernal Grasp, which costs 2 life, against a seat on 61.
- **The last attacks and blocks of each eliminated seat**, and every two-turn
  race the games committed to (38, one line per seat and round). That's where this round's miss is.
  - **#10112** (new, fixed, below): at seed 13610400, round 7, seqs 1289–1291,
    heuristic0 (dsc-miracle-worker) on 30 raced heuristic3 on 23 with Demon of
    Fate's Design, Archetype of Imagination and Aminatou: "two-turn race — 11
    now + 15 next turn ≥ their 23 life; crack-back 27 < my 30". All three
    opponents swung at it for 26. In round 8 it killed heuristic3 as planned,
    from 4 life and tapped out. heuristic1's Satya and Aetherstorm Rocs then
    **eliminated heuristic0**.
  - All five races committed at a table of three or more with 7 or less life to
    spare after the crack-back ended with the racing seat eliminated: 13610400
    (27 of 30), 13610304 (10 of 13), 13610301 (10 of 15), 13610104 (3 of 10)
    and 13610404 (4 of 11). In the last four the second crack-back is only part
    of the story. Every race that won its seat the game had 13 or more to spare.
  - Chump blocks before eliminations bought a turn or nothing against
    overwhelming boards. None was wrong.

## Against judged130–135

| | judged130 | judged131 | judged132 | judged133 | judged134 | judged135 | judged136 |
|---|---|---|---|---|---|---|---|
| games | 20 four-seat + 8 2HG | 20 heads-up | 20 four-seat | 20 four-seat | 20 four-seat | 20 heads-up | 20 four-seat |
| random sample | 47 windows, 0 clear (0–7.6%) | 80 windows, 2 clear (0.7–8.7%) | 60 windows, 0 clear (0–6.0%) | 60 windows, 0 clear (0–6.0%) | 60 windows, 0 clear (0–6.0%) | 80 windows, 1 clear (0.2–6.7%) | **60 windows, 0 clear (0–6.0%)**, 1 marginal |
| targeted scans | 1 wrong window, 1 cause, 0.04 a game | 6 wrong windows, 6 causes, 0.30 a game | 2 wrong windows, 2 causes, 0.10 a game | 2 wrong windows, 2 causes, 0.10 a game | 1 wrong window, 1 cause, 0.05 a game | 2 wrong windows, 2 causes, 0.10 a game | **1 wrong window, 1 cause, 0.05 a game** |

The four-seat miss rate is the same as judged132–134, on new tables. All the
intervals overlap.

## #10112: a two-turn race counts one crack-back at a four-seat table

The two-turn race (`race.go`, #1409) commits when this turn's damage and next
turn's kill the defender, and the crack-back is less than the bot's life. The
crack-back is every opponent swinging at the bot once, into what it keeps home.
Against the last opponent that is the whole risk. With another opponent left,
the kill comes on the bot's next turn, its swing taps again for it, and every
other opponent has one more turn before the bot untaps.

`Config.RaceSurvivesSecondCrack` (`race_second_crack.go`) applies to a race
that is not a kill this turn. It counts the crack-back of every opponent except
the defender a second time, into the same creatures kept home. The race is no
race unless both crack-backs together leave the bot alive. The rule only
refuses when keeping the swing home makes the bot safe from those opponents:
they can't crack back twice through what it keeps home, and none of their
creatures kills it in one hit. Otherwise the bot is dead to them whatever it
does, and the race at least ends a seat. That second condition keeps
`judged-6574b032-1382-s1` passing (on 5 life beside Adeline, Resplendent Cathar
6/4, The Ur-Dragon and Jegantha race a seat on 12). The switch is on in
DefaultConfig and off in BaselineConfig.

At seed 13610400 the race is still taken with a smaller swing. Demon and
Archetype go ("9 now + 15 next turn; crack-back 17 < my 30"), and the second
crack-back of 10 fits in the 13 left. Aminatou stays home.

Tests: `race_second_crack_test.go`. The bot is on 12 with two Drakes, against
a seat on 10 with no creatures:

- With a Wurm and an Ogre at the third seat (9 twice), the race is refused. With
  the switch off, it's taken.
- With a Bear at the third seat (2 twice), it's taken.
- Against the last opponent, it's unchanged.

`TestRaceSendsAFreeAttackerThatCantBlock` (judged40's `judged-3062907e-1217-s3`)
compares `RaceSendsFreeExtras` on and off. Its off case now turns the new switch
off too. In that window the new rule refuses the attrition plan that kept
Phoenix of Ash home, and the plain attack price sends Phoenix anyway. The
default config's pick is unchanged.

The strength position is `judged-8d5595cc-1291-s0`: with Demon and Archetype
declared, keep Aminatou home. The pin misses it too.

### Measurements

| measurement | develop `86fd214c9` | branch |
|---|---|---|
| strength suite | 2825 / 3012, 0 new misses (187 known). With this round's position, 2825 / 3013 and 1 new miss (`judged-8d5595cc-1291-s0`) | **2826 / 3013, 0 new misses** |
| head to head, `heuristic` vs `heuristic-without:RaceSurvivesSecondCrack` | | **32 / 64, 50.0% (Wilson 38.1–61.9%)**, Elo +0: 0 deals won by the switch in both seatings, 0 by off, 32 split. 31 of 32 deals played the same in both seatings (winning deck and rounds). At seed 13620007 on T4 the same deck won a round later |
| `boteval strength --tables curated --seeds 4` against pin `7f9090ce8b6f` | 16 / 24, 66.7% (46.7–82.0%), Elo +120, pairs 4 / 0 / 8 | 16 / 24, 66.7% (46.7–82.0%), Elo +120: 23 of the 24 games the same. In the other (curated table 2, seed 1000, swapped) current still won, with mono-white-weenie in round 9 instead of wubrg-dragons in round 11 |
| seed 13610400 replayed | heuristic0 is on 4 after round 8 and eliminated in round 9; otc-most-wanted wins in round 13 | heuristic0 keeps Aminatou home, is on 14 after round 8 and is still alive in round 10; m3c-creative-energy wins in round 13 |

The head to head used T4's decks and T3's (`dsc-miracle-worker,
m3c-creative-energy, otc-most-wanted, mkc-revenant-recon` and `mono-red-aggro,
esper-control, atraxa-superfriends, dsc-endless-punishment`) on seeds
13620000–015, each deal played in both seatings, lockstep, turn budget 40. There
were 0 stalls.

The window is rare: it changed one game in 64. The fix is kept because it
removes a clearly wrong decision and nothing measured got worse.

Games in all: 20 judged, 64 head to head, 1 replay and 2 × 24 against the pin,
for 133. Every arena and strength run used `--no-tally`.

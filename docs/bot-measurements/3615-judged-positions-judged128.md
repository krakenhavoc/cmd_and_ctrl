# Judged positions, judged128 (#3615, S75)

28 all-heuristic games on develop `59d67a2f5` (roll-up 147), judged on **team
tables**: 16 Two-Headed Giant games (`--two-headed-giant`, four seats, two teams
sharing a life total) and 12 Emperor games (`--emperor`, six seats, two teams
of three). judged127 played only free-for-all tables. Every table ran `--rotate
--lockstep --block-grace 0 --turn-budget 40 --oracle-text --pressure
--decision-log --decision-log-mode all`, `GOMAXPROCS=1`, with decks from the
`work/s82-cards` dump (its 35 `reversible_card` printings flattened to their
front face). No earlier round used seeds 1281xxxx or 1282xxxx. There were 0
stalls.

An Emperor game's decision log hits `decisionlog.DefaultMaxBytesPerGame`
(256 MiB) by about turn 4, and the arena then drops the rest. To keep the
late turns, I played T3 and T4 with a local build that turned the cap off. That
change wasn't committed.

| table | format | seeds | decks (games won by a team with the deck) |
|---|---|---|---|
| T1 | Two-Headed Giant | 12810100–107 | simic-ramp + izzet-spellslinger 3, mono-black-aristocrats + gruul-counters 5 |
| T2 | Two-Headed Giant | 12810200–207 | dsc-death-toll + mkc-deadly-disguise 6, otc-grand-larceny + m3c-graveyard-overdrive 2 |
| T3 | Emperor | 12810300–305 | the team with mardu-vampires, golgari-reanimator and jund-landfall won 5 of 6 |
| T4 | Emperor | 12810400–405 | the team with lcc-blood-rites, m3c-tricky-terrain and mkc-deep-clue-sea won 4 of 6 |

The arena's teammate-fire counts: 0 attacks at a teammate at any table. Removals
at a teammate were T1 7 (0 targeted), T2 1 (0), T3 19 (**2 targeted**, below)
and T4 17 (0). The untargeted ones are sweepers and edicts, which CR 801.10 lets
reach a teammate in range.

## The suite on develop

`boteval strength --no-games` on develop `59d67a2f5`: **2806 / 2996, 0 new
misses** (190 known). judged127's last numbers, on develop `3bcdf3764`, were
2804 / 2994 with 0 new misses, and 2805 / 2995 on its branch. The two positions
added since then pass, so the suite has not regressed. I rebased the branch onto
roll-up 148 (`f957d3f65`) before READY. There develop is 2809 / 2999 with 0 new
misses.

## The scans

- **Ballots at a team table.** T2, seed 12810203, turn 6 (seqs 587–590):
  heuristic2 cast Mob Verdict. Both seats of the other team voted for each
  other. heuristic0's vote was the third on heuristic1, and its 6 damage killed
  Gonti, Canny Acquisitor (5/5). A vote for heuristic3, the caster's teammate,
  would have done nothing. Prisoner's Dilemma was cast twice, and both times
  both seats of the opposing team snitched. With one life total that is the
  worst outcome: 16 to the team, against 8 if both stayed silent. At seed
  12810205, turn 7, the team went from 27 to 11. At seed 12810206, turn 10, a
  team at 16 took exactly 16 and lost. **#9966** (filed and fixed,
  `feat/bot-r11-judged128-1`, both halves).
- **Targeted removal at a teammate (Emperor).** T3, seed 12810301, turn 5,
  seq 1871: the general heuristic3 cast Pest Infestation for X=2 at its own
  emperor's Fellwar Stone and Lightning Greaves (+2.60). The tokens don't depend
  on what is destroyed, so X=2 with no targets was the play, but the enumerator
  only announces X equal to the target count (`announcedXCount`). The two-target
  cast also outpriced the one-target casts (2.60 against 1.00), which reads as
  a bonus for each teammate permanent destroyed (likely `OwnPermanentTarget`,
  not traced).
  **#9974** (filed, not fixed).
- **Wipes.** I opened three windows. Damnation at seed 12810105 (+7.23) took
  the other team's Hydroid Krasis, Deekah and Veyran for the bot's own
  Bloodghast. T4's Olivia's Wrath, with four Vampires out, killed the opposing
  general's five creatures, and the teammate two seats away was out of range.
  One of T3's Farewells, cast by an emperor at 11 life, exiled an opposing board
  of 7/7s. The other six (a Damnation priced as lethal, three Toxic Deluges,
  Austere Command, a second Farewell) I read only from their log lines. Nothing
  to file.
- **Chump blocks.** I listed all 24 in Two-Headed Giant and the 51 in T4, and
  opened the ones at the highest life. In Two-Headed Giant that was at 27 shared
  life, in front of 26 power. The chump stopped the 7/7 so that the gang block
  behind it killed it. In T4 it was a general at 31 in front of about 53 power.
  Nothing to file.
- **Sacrifices and discards.** A Fleshbag Marauder edict took Talrand, Sky
  Summoner (−4.0) over a Drake token (−4.4), with Thousand-Year Storm in hand.
  That's marginal, and the team won the next turn. Nothing to file.
- **Emperor deploys.** There were 72 in T4 and 77 in T3. The emperor gave its
  creatures to a general beside an opponent (CR 804.2, 809.3c). Seed 12810304
  deployed Edgar Markov on the turn it was cast. That's legal because Edgar has
  haste, and the general holding it was casting Vampires too. Smirking
  Spelljacker was held for a spell 162 times, then flashed in as an end-step
  body. Nothing to file.

## #9966: the fix and its measurement

`Config.VoteSparesTeammate` (`heuristic/vote_team.go`, with `TeamAware`). A seat
on the ballot controller's team reads `for_controller`. An option naming the
bot's teammate, on a ballot the other team controls, is the bot's last choice.
Mob Verdict's `for_opponents` now gives the caster's teammate 1, because a vote
there does nothing. Prisoner's Dilemma's hints swap to silence when every
opponent asked is on one team, as they already did for a lone opponent (#9183).
No free-for-all hint changed. The judged position is
in the suite as `judged-f48f0c2a-589-s0` (its `for_opponents` carries the
card's hint since this change; the game sent 0), and passes.

| measurement | develop | branch |
|---|---|---|
| the judged position `judged-f48f0c2a-589-s0` | heuristic1, its teammate (miss) | heuristic3 (pass) |
| strength suite, on develop `f957d3f65` (roll-up 148) | 2809 / 3000, 1 new miss (this position) | **2810 / 3000, 0 new misses** |
| `boteval strength --tables curated --seeds 4` against pin `7f9090ce8b6f`, on `59d67a2f5` | 14 / 24, 58.3% (38.8–75.5%), Elo +58, pairs 2 / 0 / 10 | the same 24 games (the vote commit; the Prisoner's Dilemma commit changes nothing at these free-for-all tables) |

**Head to head:** `heuristic` ×2 against `heuristic-without:VoteSparesTeammate`
×2 at T2's Two-Headed Giant table (the one with Mob Verdict), `--rotate`,
seeds 12820000–023. The run was played twice, with the two policies' teams
swapped (`a,a,b,b`, then `b,b,a,a`). Settings: lockstep, `--block-grace 0`,
turn budget 40, `--oracle-text`.

| | games | on wins | share | Wilson 95% | same side won both seatings |
|---|---|---|---|---|---|
| switch on vs off | 48 | 24 | 50.0% | 36.4–63.6% | on 0, off 0 (24 split) |

In every deal the same decks won whichever policy sat behind them, so the switch
decided no game here. Mob Verdict is one card in one of the four decks, and
a vote needs it cast. The switch fires only on a player ballot at a team table.
It removes a clearly wrong vote, with no regression in games or in the suite.

**The T2 replay on the branch** (seeds 12810200–207, the same settings as the
judged run): every ballot that went wrong went right. At seed 12810203,
heuristic0 and heuristic1 voted for heuristic3, and Gonti lived through the vote.
It died later that turn (seq 609), and that team lasted to turn 11 instead of
losing on turn 6. Both Prisoner's Dilemmas were answered
silence by both seats, and the team at 16 lived through it. All 8 games had the
same winners as on develop, so the change decided none of them here either.

The Prisoner's Dilemma half is card data, which both seats of a head to head
read alike, so the replay and `TestPrisonersDilemmaTeamOfOpponentsHintsSilence`
are its measurement. The curated strength tables are free-for-all, where
neither card's hints changed.

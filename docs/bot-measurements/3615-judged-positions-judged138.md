# Judged positions, judged138 (#3615, S75)

judged138 played 20 all-heuristic **four-seat** Commander games (free for all) on
develop `434f1b261` (roll-up 163). Every table ran `--seats
heuristic,heuristic,heuristic,heuristic --rotate --lockstep --block-grace 0
--turn-budget 40 --oracle-text --pressure --decision-log
--decision-log-mode all --no-tally` with `GOMAXPROCS=1`. The decks came from the
`work/s82-cards` dump, with its 35 `reversible_card` printings flattened to their
front face and the art-series rows dropped. No earlier round used seeds 1381xxxx.
T1 and T2 are Duskmourn, Bloomburrow, Thunder Junction, Karlov Manor and
Modern Horizons 3 precons that no four-seat round from judged130 to judged137
put together. T3 and T4 mix precons with wide and curated decks.

There were 0 rejected moves and 0 fallbacks. Nineteen games ended with one seat
left. The twentieth, seed 13810102, **never ended**: in round 8 Luminous Broodmoth
began returning a 0/0 Hangarback Walker that dies again at once, forever
(#10142, an engine bug, below). Its decision log hit the 256 MiB cap at seq
2346, and the game was stopped after 20 minutes in that step. Its rounds 1–7
were read like the others. T1's last two seeds, 13810103–104, were then played
as their own two-game run (rotation restarted at the first chair). Five
games hit the decision log's cap and dropped their last records: 13810102,
13810300 (45 records), 13810302 (317), 13810303 (208) and 13810304 (187).
The eliminations in the dropped records weren't read.

| table | seeds | decks (games won) | rounds |
|---|---|---|---|
| T1 (Duskmourn, Bloomburrow) | 13810100–104 | blc-peace-offering 2, blc-family-matters 1, dsc-death-toll 1, dsc-jump-scare 0, 1 hung | 9–12 |
| T2 (Thunder Junction, Karlov Manor, Modern Horizons 3) | 13810200–204 | mkc-blame-game 2, m3c-graveyard-overdrive 2, otc-desert-bloom 1, otc-grand-larceny 0 | 10–13 |
| T3 (mixed) | 13810300–304 | jund-landfall 2, group-hug 1, otc-quick-draw 1, m3c-eldrazi-incursion 1 | 9–16 |
| T4 (mixed) | 13810400–404 | orzhov-aristocrats 3, dimir-ninjas 1, mono-green-stompy 1, blc-animated-army 0 | 9–13 |

## The random sample: 60 decisions, 0 clear misses

A sampler seeded 138 drew 3 windows per game from rounds 5–9 where the deciding
seat had at least one priced move other than passing, mana or a yes/no
(repeats of the same window collapsed). Each window was judged against the
board, the hand and the candidates the heuristic priced.

| tables | windows | clear misses | marginal |
|---|---|---|---|
| T1 | 15 | 0 | 0 |
| T2 | 15 | 0 | 0 |
| T3 | 15 | 0 | 0 |
| T4 | 15 | 0 | 0 |
| **all** | **60** | **0 (Wilson 0–6.0%)** | 0 |

The windows covered held instants (Beast Within, Reality Shift, Abrade, Swords to
Plowshares, Generous Gift, Despark, Utter End, Infernal Grasp, Stroke of
Midnight, Pongify), a flash Wan Shi Tong held for an opponent's turn, Decimate's
four picks, Lord Windgrace's loot before the land drop, a Mob Verdict vote,
Walking Ballista's last-point ping, counter placement, Tireless Provisioner's
Treasure, and land drops. One looked odd and wasn't a miss. At seed 13810301,
round 6, seq 954, Arcane Bombardment (+2.40) was cast over Captivating Crew's
one-turn steal of a 2/8 Kynaios and Tiro (+3.09) behind Propaganda.

## The scans

- **Stalls and refused moves.** None reported. The arena's stall detector didn't
  fire on 13810102's loop, because each pass applies an action.
- **#10142** (new, engine, tier 2): in 13810102, round 8, first-strike damage,
  heuristic1's Hangarback Walker died under its Luminous Broodmoth. Broodmoth
  returns it with a flying counter and X = 0, so it dies to state-based actions,
  and Broodmoth triggers again although the Walker had flying as it died (CR
  603.10a). The card's own comment says the counter should stop it. Replayed
  on the same develop, the game hung the same way. A live table would hang
  too.
- **Every elimination's killing blow**, with the seat's hand, open mana and
  priced moves in its last two rounds.
  - **#10135** (new, fixed, below): at seed 13810202, round 10, seq 2028,
    heuristic3 (otc-grand-larceny) on 16 held Pongify "for an opponent's turn"
    at heuristic0's Gisela, Blade of Goldnight. heuristic1's Disa and a
    Tarmogoyf were unblocked for 10, and Gisela doubled it to 20. The seat
    was **eliminated**. Without Gisela it lives on 6.
  - **#10137** (new, tier 3, owner call): three seats didn't chump a Shredder,
    Shadow Master copy at high life and lost 16 to 26 in one halving hit
    (13810402 round 5 seq 804, 13810401 round 5 seqs 780 and 783). Two were
    eliminated within four rounds. The block reads the halving (#6791, #7725).
    Above the chump bar the saved life is priced at 0.12 a point, under a 1/2
    or 1/3 plus a card, and against a recurring halver chumping now or next
    turn can end on the same life. Whether a halving hit at high life is a
    chump at a table of three or more needs a rule, so it is filed, not
    fixed.
  - **Marginal.** Seed 13810100, round 10: heuristic2 on 10, facing a token
    swarm, kept 5 mana up for an end-step Intellectual Offering (+4.80) over
    casting Zinnia (+4.17). It chumped through that round and died in the
    next. That's #6770's family (a held draw against the turn's casts).
  - The rest were boards that couldn't be answered: Shredder halvings into
    seats with no blockers, wide Tarmogoyf and Disa swings, a 21-point Dragon
    Elemental swing at group-hug with no creatures, and a Grapeshot storm.
- **Passes at a priced move** in the last two rounds of each eliminated seat,
  on an opponent's turn during its combat: removal held "for an opponent's
  turn" (Beast Within, Infernal Grasp, Reality Shift, Putrefy, Baleful Mastery,
  Pongify) and draw spells held for the end step. Apart from #10135, none of
  them could stop that combat's lethal damage.
- **The last attacks and blocks.** One "all-in for the kill" didn't kill: at
  seed 13810201, round 11, heuristic3 lived on 6 after a flash answer. That's
  the risk the all-in prices. Chump blocks before eliminations bought a turn or
  nothing.

## Against judged130–137

The four-seat rounds since judged132 (judged135 and judged137 played heads-up):

| | judged132 | judged133 | judged134 | judged136 | judged138 |
|---|---|---|---|---|---|
| games | 20 four-seat | 20 four-seat | 20 four-seat | 20 four-seat | 20 four-seat |
| random sample | 60 windows, 0 clear (0–6.0%) | 60 windows, 0 clear (0–6.0%) | 60 windows, 0 clear (0–6.0%), 2 marginal | 60 windows, 0 clear (0–6.0%), 1 marginal | **60 windows, 0 clear (0–6.0%)** |
| targeted scans | 2 wrong windows, 2 causes, 0.10 a game | 2 wrong windows, 2 causes, 0.10 a game | 1 wrong window, 1 cause, 0.05 a game | 1 wrong window, 1 cause, 0.05 a game | **1 wrong window, 1 cause, 0.05 a game**, and 3 windows of an owner-call cause (#10137) |

The miss rate is the same as judged134 and judged136, on new tables, and all
the intervals overlap. This round's clear miss was an answer held through the
combat that killed its seat. Counted with #10137's three windows, the rate is
4 windows in 2 causes, 0.20 a game, inside judged132–133's range.

## #10135: held removal at the amplifier that makes a swing lethal

`hold_removal.go` (#6596) holds instant removal for an opponent's turn and
lets it go when its pick is in combat with the bot. A damage amplifier that
isn't attacking isn't in combat, so removal at it was held through the combat
it made lethal. `attacker_save.go`'s lethal credit (#7089) reads only removal
at an attacker, and `incomingCombatDamage` reads printed damage. The block
side already reads a third seat's Gisela (#7750, `incomingAmps`).

`Config.AmpLethalRelease` (`amp_lethal_release.go`) applies once the blocks are
known (`blocksKnown`). A cast is not held when one of its removal picks is an
opposing permanent with a declared `DamageBonus`, and the combat damage
coming at the bot, with the amplifiers that apply to each attacker (its
controller's, and any third seat's AnySource ones), kills the bot, while
without the picked permanents' amplifiers it doesn't. The hook is one call in
`holdsRemovalUnless`. The switch is on in DefaultConfig and off in
BaselineConfig.

Tests in `amp_lethal_release_internal_test.go`, on the judged window:

- On 16, Pongify goes at Gisela. With the switch off, the bot holds it.
- On 21 the doubled 20 doesn't kill, and the bot holds it.
- On 10 the undoubled 10 kills too, and the rule doesn't fire.

The strength position is `judged-4cc4ef7d-2028-s3`.

### Measurements

| measurement | develop `434f1b261` | branch |
|---|---|---|
| strength suite (`boteval strength --no-games`) | 2826 / 3014 with this round's position, 1 new miss (`judged-4cc4ef7d-2028-s3`); 2826 / 3013 and 0 new misses without it (187 known) | **2827 / 3014, 0 new misses** |
| head to head, `heuristic` vs `heuristic-without:AmpLethalRelease` | | **32 / 64, 50.0% (Wilson 38.1–61.9%)**, Elo +0: 0 deals won by the switch in both seatings, 0 by off, 32 split. All 32 deals played the same in both seatings (winning deck and rounds) |
| `boteval strength --tables curated --seeds 4` against pin `7f9090ce8b6f` | 16 / 24, 66.7% (46.7–82.0%), Elo +120, pairs 4 / 0 / 8 | 16 / 24, 66.7% (46.7–82.0%), Elo +120: all 24 games the same |
| seed 13810202 replayed (`--seed 13810200 --games 3`, third game) | heuristic3 holds Pongify and is eliminated in round 10. mkc-blame-game wins in round 12 | heuristic3 leaves round 10's combat on 6 and is eliminated in round 12. m3c-graveyard-overdrive wins in round 15. Games 1 and 2 are unchanged |

The head to head used T2's decks (`otc-desert-bloom, otc-grand-larceny,
mkc-blame-game, m3c-graveyard-overdrive`, with heuristic0's Gisela) and T4's
(`dimir-ninjas, orzhov-aristocrats, mono-green-stompy, blc-animated-army`) on
seeds 13820000–015 and 13820100–115. Each deal was played in both seatings (two
seats on, two off, alternating), lockstep, turn budget 40, with 0 stalls.

The window is rare: it changed no game in 64. The fix is kept because it
removes a clearly wrong decision and nothing measured got worse.

Games in all: 20 judged (one hung, #10142), 2 replaying T1's last seeds, 3
replaying 13810100–102 (the third hung again and was stopped), 64 head to
head, 3 replaying 13810200–202, and 2 × 24 against the pin, for 140. Every
arena and strength run used `--no-tally`.

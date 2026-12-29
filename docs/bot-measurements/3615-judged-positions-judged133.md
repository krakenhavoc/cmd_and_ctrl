# Judged positions, judged133 (#3615, S75)

20 all-heuristic **four-seat** Commander games (free for all) on develop
`38a9116db` (roll-up 154). Every table ran `--seats
heuristic,heuristic,heuristic,heuristic --rotate --lockstep --block-grace 0
--turn-budget 40 --oracle-text --pressure --decision-log
--decision-log-mode all --no-tally`, `GOMAXPROCS=1`, with decks from the
`work/s82-cards` dump (its 35 `reversible_card` printings flattened to their
front face). No earlier round used seeds 1331xxxx, and none of judged130–132's
tables were reused. There were 0 stalls, 0 rejected moves and 0 fallbacks,
and every game ended with one seat left. Six games (13310300, 13310303 and
13310400–404 except 13310402) hit the decision log's 256 MiB cap and dropped
their last 180–1541 records.

| table | seeds | decks (games won) | rounds |
|---|---|---|---|
| T1 (Duskmourn precons) | 13310100–104 | dsc-endless-punishment 3, dsc-death-toll 1, dsc-miracle-worker 1, dsc-jump-scare 0 | 8–13 |
| T2 (Lost Caverns of Ixalan precons) | 13310200–204 | lcc-veloci-ramp-tor 4, lcc-explorers-of-the-deep 1, lcc-ahoy-mateys 0, lcc-blood-rites 0 | 10–15 |
| T3 (Thunder Junction precons) | 13310300–304 | otc-desert-bloom 3, otc-grand-larceny 1, otc-most-wanted 1, otc-quick-draw 0 | 8–20 |
| T4 (wide) | 13310400–404 | atraxa-superfriends 2, golgari-reanimator 2, mardu-vampires 1, selesnya-tokens 0 | 10–22 |

## The suite on develop

`boteval strength --no-games` on develop `38a9116db`: **2816 / 3004, 0 new
misses** (188 known). With this round's position, develop is 2816 / 3005
with 1 new miss (the new position). The branch passes it: **2817 / 3005, 0
new misses**.

## The random sample: 60 decisions, 0 clear misses

`sample.py` (seeded 133) drew 3 windows per game from rounds 5–9 where the
deciding seat had at least two real moves (not passes, mana or waits). Each
window was judged against the board, the hand and the candidates the
heuristic priced.

| tables | windows | clear misses | marginal |
|---|---|---|---|
| T1 | 15 | 0 | 0 |
| T2 | 15 | 0 | 1 (seed 13310201, round 8, seq 1363: Contest of Claws priced Hulking Raptor, 8 power, and Redemption Choir, 3, the same at a 4/3 Vampire Demon (6.35), though only the Raptor's excess damage discovers. The Raptor was picked) |
| T3 | 15 | 0 | 0 |
| T4 | 15 | 0 | 1 (seed 13310402, round 6, seq 1145: Swords to Plowshares held for Carrion Feeder 3/3 (2.72) over Meren of Clan Nel Toth (2.45)) |
| **all** | **60** | **0 (Wilson 0–6.0%)** | 2 |

The windows covered held instants (Beast Within, Reality Shift, Pongify,
Swords to Plowshares, Path to Exile, Stroke of Midnight, Abrade, Baleful
Mastery, Resculpt, Nature's Claim), Zacama and Walking Ballista pings,
Brash Taunter fights, Ugin's −3, trigger orders, explore and edict choices,
searches, the command-zone question, land drops and Esper Sentinel's tax.

## The scans

- **Stalls and refused moves.** None.
- **The last windows of each eliminated seat** (60 seats). Each eliminated
  seat's last three windows with a priced move were read, along with every
  hold it made in its last 40 windows. In the six capped games the last
  eliminations weren't in the log.
  - **#10060** (new, below): seed 13310103, round 8, seq 1406.
    heuristic1 (dsc-jump-scare, 9 life) let heuristic0's Brash Taunter fight
    its own 8/8 Hydra Omnivore with Reality Shift in hand, held for Rakdos,
    Lord of Riots (10.15). Reality Shift at the Taunter was priced 1.21. The
    Taunter dealt the 8 it was dealt to heuristic1, and Theater of Horrors
    finished it in the same main phase. **heuristic1 lost that game.**
  - **#10061** (new, fixed, below): seed 13310304, round 7, seq 1288.
    heuristic1 (otc-grand-larceny) held Beast Within for Sower of Temptation
    (21.24) through blocks, then cast it at Yuma, Proud Protector (7.12) in
    the combat damage step, after Yuma's doubled 12 had already landed.
    Sower stayed, and it was in the attack that killed heuristic1 the next
    round.
  - **Not a miss.** Seed 13310100, round 7, seq 1315: heuristic0 at 1 life
    declined every creature, since heuristic1's Blood Seeker makes it lose
    1 life whenever a creature enters under its control.
  - **Not a miss.** Seed 13310101, round 9: heuristic1 at 3 life held Beast
    Within for Rakdos, Lord of Riots through another seat's combat. Rakdos
    wasn't attacking it. Black Market Connections' forced mode then cost 1
    life (it must choose one, and it chose the cheapest).
  - **Not a miss.** Seed 13310402, round 10: heuristic1 at 3 held Beast
    Within for Atraxa through another seat's combat and cast it in the end
    step before its turn.
- **Holds while dying.** The two above were the only wrong ones. The rest
  were removal with no attacker at the holder, or flash and shields with
  nothing to save.

## Against judged130, judged131 and judged132

| | judged130 | judged131 | judged132 | judged133 |
|---|---|---|---|---|
| games | 20 four-seat + 8 2HG | 20 heads-up | 20 four-seat | 20 four-seat |
| random sample | 47 windows, 0 clear (0–7.6%) | 80 windows, 2 clear (0.7–8.7%) | 60 windows, 0 clear (0–6.0%) | **60 windows, 0 clear (0–6.0%)** |
| targeted scans | 1 wrong window, 1 cause, 0.04 a game | 6 wrong windows, 6 causes, 0.30 a game | 2 wrong windows, 2 causes, 0.10 a game | **2 wrong windows, 2 causes, 0.10 a game** |

The same as judged132 at four-seat tables, on new tables. All four
intervals overlap. Both of this round's misses were held instant removal
spent at the wrong moment: too late, after a reflected fight, and too late
in a combat whose damage was already dealt.

## #10061: a combat whose damage is dealt releases nothing

`holdsRemoval` (`hold_removal.go`, #6596) lets held instant removal go at a
pick in combat with the bot (`inCombatWithMe`), because removing it stops
the damage it is about to deal. An attacker stays attacking until the end
of combat, so in the combat damage and end of combat steps the test still
held after the damage was dealt. `Config.CombatOverHoldsRemoval`
(`combat_over_release.go`) turns that release off in those steps, unless
`Turn.Upcoming` still names a damage step this combat (regular damage after
first strike, or a last-strike step). Every other release is unchanged.
The switch is on in DefaultConfig and off in BaselineConfig.

Tests: `combat_over_release_test.go`. With the switch off, every case
casts. With it on, the cast still goes in declare blockers, in first-strike
damage before the regular damage, and in combat damage with a last-strike
step to come. It holds in the combat damage step after the damage and in
end of combat. The strength position is `judged-8c559564-1288-s1`.

### Measurements

| measurement | develop `38a9116db` | branch |
|---|---|---|
| strength suite | 2816 / 3005, 1 new miss (`judged-8c559564-1288-s1`) | **2817 / 3005, 0 new misses** |
| head to head, `heuristic` vs `heuristic-without:CombatOverHoldsRemoval` | | **24 / 48, 50.0% (Wilson 36.4–63.6%)**: 0 deals won by the switch in both seatings, 0 by off, 24 split. All 24 deals played the same in both seatings (winner, rounds, final life totals and decision counts), so the rule never acted |
| `boteval strength --tables curated --seeds 4` against pin `7f9090ce8b6f` | 17 / 24, 70.8% (50.8–85.1%), Elo +154 | 17 / 24, 70.8% (50.8–85.1%), Elo +154: every game had the same winner at the same turn |
| seed 13310304 replayed | otc-desert-bloom wins at round 8 | otc-quick-draw wins at round 9; otc-grand-larceny still loses |

The head to head used T3's decks (`otc-desert-bloom, otc-grand-larceny,
otc-most-wanted, otc-quick-draw`) on seeds 13320000–023, played twice: with
the switch in chairs 0 and 2, then in chairs 1 and 3. Settings were
`--lockstep --block-grace 0 --turn-budget 40 --oracle-text`, with 0 stalls.
The window is rare: one in this round's 20 games, and none in the 48 head to
head games or the 24 against the pin. The fix is kept because it removes a
clearly wrong decision and changes nothing else measured.

Games in all: 20 judged, 48 head to head, 1 replay, and 2 × 24 against the
pin, for 117. Every run used `--no-tally`.

## #10060: an opponent's Brash Taunter fight on the stack (not fixed)

Filed, claimed, and released with the analysis on the issue. A release for
a fight on the stack is easy, but the stopped damage at a fair share (one
of three opponents) is about 5.65, which leaves the Taunter pick about 6.9.
KeepBestPick would then move the cast back to the held Rakdos (10.15), as
in #9038. The larger gap is that an opponent's indestructible Brash Taunter
isn't priced as the engine it is.

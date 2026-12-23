# Judged positions, judged17: lost seats and the middle game (#3615, S75)

The round-10 method on develop `47423f476`, weighted towards the seats
that lost and the middle of the game. 240 all-heuristic four-seat games on
20 new mixed tables, each two curated or wide decks and two precons from
different sets (seeds 95000 + 100·*t* + *g*, *t* = 1–20, *g* = 0–11,
`--rotate --lockstep --block-grace 0`, turn budget 60, decision logs in
the default escalated mode, decks from the `work/s82-cards` dump with its
35 `reversible_card` printings flattened). 0 stalls, 0 draws, median game
12 rounds. 16 windows were sampled per table (320). The weights were ×4
for a seat that lost, ×3 for rounds 4–10 and ×1.5 for three or more
non-mana moves. Each table's quota was 3 cast (own main phase, empty
stack), 2 activate (own main phase, empty stack, no cast offered), 3
target, 3 block and 2 attack (each at the first declaration of a step),
1–2 pass/hold, 1 choice, and 1 land drop on odd tables. 284 of the 320
windows are from seats that lost.

Eighteen blind passes judged the sheets. A sheet is the board, the hand,
the stack, commander damage, the last 30 log lines, the oracle text of
every card in view, and the moves without mana taps. Each pass named the
best moves and marked a window clear, arguable or trivial. The 38 clear
windows the bot got wrong were then re-derived by a second reviewer with
the bot's move shown: 29 kept, 9 arguable. An arguable window accepts the
bot's move and is never counted as a miss. The in-game picks matched
`suite run` on every window.

| kind | judged | heuristic | misses | heuristic-pinned |
|---|---:|---|---:|---|
| cast | 60 (16 arguable) | 55 (92%, 82–96) | 5 | 43 (72%) |
| activate | 40 (9 arguable, 13 trivial) | 37 (92%, 80–97) | 3 | 37 (92%) |
| target | 60 (24 arguable) | 45 (75%, 63–84) | 15 | 39 (65%) |
| block | 60 (20 arguable) | 57 (95%, 86–98) | 3 | 53 (88%) |
| attack | 40 (20 arguable) | 39 (98%, 87–100) | 1 | 31 (78%) |
| pass / hold | 30 | 29 (97%, 83–99) | 1 | 17 (57%) |
| choice | 20 (8 trivial) | 19 (95%, 76–99) | 1 | 16 (80%) |
| land | 10 | 10 (100%, 72–100) | 0 | 7 (70%) |
| **all** | **320 (102 arguable, 40 trivial)** | **291 (91%, 87–94)** | **29** | **243 (76%)** |

Targeting is again the weakest kind. Two shared causes are filed:
- #7098: a benefit that the catalog declares neither Beneficial nor
  Harmful goes to an opponent. Dusty Parlor's, Tenured Inkcaster's and
  Obsessive Skinner's +1/+1 counters went to an opponent 29 of 29 times,
  Ukkima's and Cazur's partner tutors 12 of 12, and Omo's everything
  counter 202 of 204.
- #7099: damage and copy picks that do nothing. Examples are pings and
  Grapeshot copies at creatures they cannot kill, a Reality Shift copy on
  the bot's own Atraxa, Boros Reckoner at a creature combat already kills,
  and a second stun.

The other misses are windows on #6719, #6767, #7061, #6765, #6699, #6768
and #6724, and nine single windows on #3615.

**In the suite.** 88 more `judged` positions, tagged by kind with a third
tag for the reviewer's cause, `pin-miss` or `agree`:
- the 29 disagreements, with the bot's move as a reject (27 have a line in
  `known-misses.txt`);
- the 51 windows that only the pin misses;
- one agreement per kind.

The judged area grows from 685 to 773 positions, of which today's
heuristic passes 632 and the pin 253.

## Undeclared +1/+1 counter picks (#7098)

`Config.PriceUndeclaredCounterPicks` (`counter_picks.go`) handles a
trigger's `pick_target` that is declared neither Beneficial nor Harmful.
If the prompt's wording only puts +1/+1 counters on target creature
("put a +1/+1 counter on target creature", "put +1/+1 counters equal to
the spell's mana value on up to one target creature"), the pick is priced
as a Beneficial one, so the bot's own creature comes first. Wording that
also moves, kills or taps the pick, or that names an opponent's creature,
is left alone. Off, as the arena's `heuristic-undeclaredcounters`, the
counter is priced as removal, as before.

| measurement | tables | seeds | games | result |
|---|---|---|---:|---|
| head to head against `heuristic-undeclaredcounters` | precon OTC and DSC, and judged17's tables 5 and 15 (each holds one of the three cards) | 95900–95911 | 96 | 48 / 48, 50.0% (40.2–59.8), Elo +0; pairs 1 / 1 / 46 split |
| against the pin, with the change | precon | 97100–97103 | 48 | 26 / 22, 54.2% (40.3–67.4), Elo +29; pairs 7 / 5 / 12 split |

The games cannot tell it from noise, because the pick is rare and it
decides a game only through the counter's size. It is kept because it
removes a clearly wrong decision: `judged-5326aac5-1279-s1` (Inkcaster)
and `judged-ce3bcbc2-2149-s2` (Dusty Parlor) now pass. There is no
regression in the suite.

## Omo, the partner tutor and a second stun (#7098, #7099)

What #7098's first slice left, and the stun window of #7099. Omo, Queen
of Vesuva's two everything-counter clauses and the shared partner-with
"target player" (Ukkima, Cazur and every other "Partner with" card) are
now declared `Beneficial` in the catalog. The three judged positions'
frozen views carry the declaration (additive), as
`judged-dc5224ba-1038-s3` carries Teferi's. Both policies read a
declaration, so it has no switch. Two switches go with it:

- `Config.BeneficialLandsSkipCreatures` (`beneficial_pick.go`): a
  Beneficial pick whose own clause picks a land and no creature ranks a
  land that is also a creature (Forest Dryad) below the bot's other
  lands, since the counter goes when the creature dies. Without it Omo's
  counter went on Forest Dryad in `judged-b4b51b43-505-s1`. Off, the
  arena's `heuristic-landpickcreatures`.
- `Config.StunSkipsStunned` (`stun_picks.go`): a tap-and-stun trigger of
  the bot's own prices an opposing creature already tapped with a stun
  counter at nothing. Under its own stun lock (Fear of Sleep Paralysis's
  static row), a stun is priced as removal with no commander discount, so
  the lock goes on Yuriko, not a summoning-sick Morbid Opportunist. Off,
  the arena's `heuristic-restun`.

`judged-b4b51b43-505-s1` (Omo), `judged-6262457a-1499-s3` (Ukkima),
`judged-ecaf6e2e-1531-s3` (Cazur) and `judged-694b0452-2110-s0` (the
stun) pass and leave `known-misses.txt`. `TestABeneficialLandPickSkipsACreatureLand`,
`TestAStunUnderTheLockSkipsTheStunnedAndLocksTheCommander`,
`TestAStunSkipsACreatureAlreadyStunned` and `TestPicks1ClausesAreBeneficial`
reproduce the old picks.

| measurement | tables | seeds | games | result |
|---|---|---|---:|---|
| head to head against `heuristic-restun` | precon DSC (Fear of Sleep Paralysis) | 110000–110023 | 48 | 25 / 48, 52.1% (38.3–65.5), Elo +14; pairs 1 / 0 / 23 split |
| head to head against `heuristic-landpickcreatures` | precon M3C (Omo) | 110100–110123 | 48 | 24 / 48, 50.0% (36.4–63.6), Elo +0; every deal split |
| against the pin, with the change | precon | 110300–110303 | 48 | 30 / 18, 62.5% (48.4–74.8), Elo +89; pairs 8 / 2 / 14 split |
| against the pin, `feat/bot-r11-judged17-1` without the change | precon | 110300–110303 | 48 | 30 / 18, the same winner in all 48 games (7 end on another turn) |

The games cannot tell it from noise: the picks are rare. It is kept
because it removes clearly wrong decisions. On develop `ae5257a38` the
suite goes from 991 to 995 of 1132 (judged 632 to 636 of 773), with no
new miss.

## A copy's new target (#7099)

`Config.PriceCopyRetargets` (`copy_retarget.go`) prices the bot's new
target for a copy of a spell by what the copied spell declares it does,
when it removes, exiles or deals damage: its own permanent at what losing
it costs, an opposing creature or planeswalker the copy damages at its
removal price only where the stack's damage plus the copy's kills it, and
an opponent at the copy's damage. Off, the arena's
`heuristic-nocopyretargets`, the pick is priced as a plain target.

`judged-3bcf5371-1016-s2` (a Tempt with Mayhem copy of Reality Shift on
its own Atraxa) and `judged-9aa44a66-1373-s0` (a Grapeshot copy at a 3/4
Liberator it cannot kill rather than a 2-loyalty Kiora) pass and leave
`known-misses.txt`. `judged-92088670-2244-s1` stays: the first of two
Grapeshot copies kills nothing by itself, and the prompt does not say how
many copies are still to come, so it goes at a player. Its line now says
so. `TestACopyOfRemovalNeverTakesItsOwnPermanent` and
`TestAPingCopyGoesWhereTheTotalKills` reproduce the old picks.

| measurement | tables | seeds | games | result |
|---|---|---|---:|---|
| head to head against `heuristic-nocopyretargets` | precon OTC (Grapeshot), precon M3C, wide B (atraxa-superfriends) | 110200–110215 | 96 | 48 / 48, 50.0% (40.2–59.8), Elo +0; every deal split |
| against the pin, with the change | precon | 110300–110303 | 48 | 30 / 18, 62.5% (48.4–74.8), Elo +89; the same winner in all 48 games as without it |
| against the pin, with the change | wide B | 110400–110407 | 16 | 10 / 16, 62.5% (38.6–81.5), Elo +89; every game the same as without it |

Copies are rare in these games, so they cannot tell the change from
noise. It is kept because it removes clearly wrong picks. On develop
`ae5257a38` with #7098's change above, the suite goes from 995 to 997 of
1132 (judged 636 to 638 of 773), with no new miss.

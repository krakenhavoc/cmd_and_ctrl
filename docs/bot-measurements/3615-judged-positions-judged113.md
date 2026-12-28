# Judged games, judged113: spellslinger and control tables (#3615, S75)

24 all-heuristic four-seat games on develop `c0f503768`, judged turn by
turn on what a strong Commander player watches at a control table:
counterspells (what they hit, and whether the caster could pay), instants
held up, and card draw (when the instant draws are cast). Table *t* (1–4)
played 6 games at seeds 11130000 + 100·*t* + *g*, *g* = 0–5 (`--rotate
--lockstep --block-grace 0 --decision-log --decision-log-mode all
--oracle-text`, turn budget 40, `GOMAXPROCS=1`). Cards came from the
`work/s82-cards` dump, with its `reversible_card` printings flattened to
their front face and its art-series rows dropped. There were 0 stalls, 0
rejected moves and 0 fallbacks in 59,077 decisions. Games ran 7 to 23
turns (median 14.5).

| table | decks |
|---|---|
| T1 | izzet-spellslinger, esper-control, azorius-counters, otc-quick-draw |
| T2 | esper-control, dsc-miracle-worker, mkc-deep-clue-sea, mono-red-aggro |
| T3 | azorius-counters, izzet-spellslinger, lcc-explorers-of-the-deep, golgari-reanimator |
| T4 | otc-quick-draw, dsc-miracle-worker, esper-control, selesnya-tokens |

Seven decision logs hit the 256 MB cap late in their games (11130100,
11130102, 11130105, 11130302, 11130305, 11130401–405). Those games' last
rounds were read from the life totals and the game record only.

## How the windows were read

- **Counters cast** (61): every cast of a card that targets a spell, read
  with its target, the board, and the target controller's open mana.
- **Soft counters** (8): every cast of a pay-unless counter, set against
  the open mana (untapped lands and sources) of the countered spell's
  controller.
- **Counters held** (1,023 windows): the bot passed with a counter that
  could name the top of the stack. The mana value 5+ spells and the wipes
  among them were read one by one.
- **Tapped out with a counter** (797 windows): an opponent's spell on the
  stack, a counter in hand and no mana to cast it. The windows where the
  spell's mana value was 5 or more were traced back to the bot's own last
  turn.
- **Instant draws** (86 casts): where Dig Through Time, Fact or Fiction,
  Pull from Tomorrow, Mystic Confluence's draws, Brainstorm, Opt,
  Consider and Frantic Search were cast. Every end step before the bot's
  own turn where it passed with a castable instant was also checked.

## Findings

| finding | seed, round, seat | issue |
|---|---|---|
| Spell Pierce at Treasure Cruise; the caster had 16 mana open and paid | 11130105, r18, seat 3 (azorius-counters) | #9114 (fixed on `feat/bot-r11-judged113-1`) |
| Spell Pierce at Chain Lightning; the caster had 7 open and paid | 11130100, r8, seat 2 (azorius-counters) | #9114 (fixed) |
| Mystic Confluence's counter-{3} mode, twice with a draw, at a caster with exactly 3 open, over a third draw; it paid, and Fierce Guardianship followed | 11130200, r10, seat 0 (esper-control) | #9119 (filed: the mode declares no tax) |

3 of the round's 8 soft-counter casts went at a caster who could pay, and
each of those casters paid.

**#9114.** `pierceNow` (`counter_saves.go`, #6717) reads the caster's open
mana in one direction only: it stops the bot keeping a pay-unless counter
while the caster can't pay. A pick at a caster who *can* pay was priced
like a hard counter at the same spell, so a big enough threat cleared the
bar whatever mana its caster had left. `Config.PayUnlessReadsOpenMana`
(`payable_tax.go`) declines a cast of a card that declares
`Purpose.CounterUnlessPays` when every pick is an opponent's spell whose
controller has the tax in open or floating mana. It is checked beside
#7027's uncounterable decline in `moves.go`. It reaches the 24 catalog
cards that declare the tax: Spell Pierce, Mana Leak, Daze, Quench, Censor,
Jwari Disruption, Lose Focus, Convolute, Reject, Disrupt, Miscalculation
and the rest. Mystic Confluence's mode declares no purpose, so it is left
to #9119.

**Judged right, nothing filed:**

- **Counters cast.** The bot countered Y'shtola, Dragonlord Ojutai,
  Thousand-Year Storm, Archmage of Runes, Purphoros, a Mortify at an
  attacker and Smothering Tithe. A Dispel / Absorb / Muddle war over
  Infernal Grasp was fought card for card. Spell Pierce at Blasphemous
  Act and at Thousand-Year Storm went at casters with 1 open.
- **Counters held.** The holds were against wipes that helped the bot
  (Austere Command taking an opponent's Veyran board, Negate −16.30),
  against removal at a third seat, and against cantrips and rocks.
- **Tapped out.** I traced the longest run, 11130302 seat 2 (azorius-counters,
  six windows from round 6 to 9, Spell Pierce and Arcane Denial in hand),
  back to the bot's own turns. Its mana went to Dragonlord Ojutai, an
  Austere Command for +20 and a Stroke of Midnight at Xolatoyac on an
  opponent's turn. None of it was a weak play made while a counter waited.
- **Instant draws.** 18 of the draw spells were cast at an opponent's
  end step. The main-phase ones were cast to use what they found the same
  turn: Fact or Fiction before a Wrath of God and a land drop, Dig Through
  Time before a land and a creature, Mystic Confluence on a lethal line.
  Pull from Tomorrow at an end step and Brainstorm with leftover mana were
  taken where offered.

**Arguable, not filed:**

- 11130400 r9: esper-control paid a Rhystic Study {1} on its own turn after
  Toxic Deluge. That left 2 open, so the Withering Torment its hold-up had
  planned for could not be cast, though Arcane Denial still could. The
  Study's owner was the leader at 38. `taxAgainstHeld` (#7084) weighs a
  held card only on an opponent's turn.
- Fierce Guardianship (free) at a Room, and Mana Drain at Retreat to
  Coralhelm: reserve calls a strong player could make either way.

## Measured: `Config.PayUnlessReadsOpenMana` (#9114)

On and off are the same build, with the switch on (`heuristic`) and off
(`heuristic-without:PayUnlessReadsOpenMana`).

| measurement | result |
|---|---|
| replay 11130105 game 5 (T1 chairs otc-quick-draw, izzet-spellslinger, esper-control, azorius-counters) | develop casts Spell Pierce at Treasure Cruise (seq 2788, +1.80) and the caster pays. The branch keeps it (`cast declined: its target's controller can pay the tax (#9114)`). The game then runs 24 turns, not 21, and the azorius-counters seat that kept Pierce wins |
| replay 11130100 game 0 | develop casts Spell Pierce at Chain Lightning (seq 1292, +2.76). The branch passes and holds High Fae Trickster. Same winner, 23 turns, not 22 |
| head to head, two chairs on against two off, both seatings, rotated, lockstep, turn budget 40: A = izzet-spellslinger, esper-control, azorius-counters, otc-quick-draw (seeds 9114000–015); B = azorius-counters, izzet-spellslinger, lcc-explorers-of-the-deep, esper-control (9114100–115) | on won 32 / 64, **50.0% (Wilson 38.1–61.9)**, Elo +0, 0 stalls. All 32 deals split, so the same deck won both seatings (A 16 / 32, B 16 / 32) |
| `boteval strength --seeds 4` against the pin `7f9090ce8b6f` | 14 / 24, 58.3% (38.8–75.5), Elo +58, pairs 3 / 1 / 8 split, 0 stalls. **This is identical to develop `c0f503768` game by game** (24 of 24, same winner and turn) |
| strength suite | 2768 / 2959 on both, judged 2362 / 2553, 0 new misses |

The games are noise, as expected: a pay-unless counter at a caster with
the mana is rare, and the deck decides each deal. The fix removes a
clearly wrong decision, and neither the games nor the suite regress.

`payable_tax_test.go` has three tests:

- Spell Pierce at a Wurmcoil Engine whose caster has 1 open is cast; at 2
  open it is kept. With the switch off it is cast at 2 open.
- One open land and one floating mana pay the tax too.
- A hard counter at the same Wurmcoil is unchanged at 6 open.

## Games

140 games in this round, every run in `games-tally/`: 24 judged, 64 head
to head, 4 replays (develop and branch), and 2 × 24 strength.

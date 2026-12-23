# A lookahead that reads more than board combat (#6642, S75)

`Config.Lookahead` is now on develop, **off by default** (`lookahead.go`),
with the round-11 guards: no adjustment while a land drop is on offer, a
cast is compared only with today's best cast, and a cast no channel reads
is never moved. `Config.LookaheadChannels` lets its forecast read four
channels of the next turn cycle instead of one:

- **combat**: the crack-back at the bot and its next swing, as before;
- **mana**: the mana a turn a new repeatable source or a ramp spell's
  lands add, priced by how much of the hand's deficit it closes
  (`rampFor`);
- **cards**: the cards a draw or tutor puts in hand, less those it
  discards, at `Weights.Hand`;
- **drain**: each opponent's life lost, at `DamageToOpponent` and the
  seat's threat scale, and taken off that seat's life before the next
  swing, so a drain that sets up a kill is read as one.

`heuristic.LookaheadConfig()` turns on all of it and the survival term.
The arena seats it as `heuristic-lookahead`, and `boteval strength
--current heuristic-lookahead --baseline heuristic` plays it head to head
(the suite then asks the lookahead too).

Develop `89426c2cd`, 2026-12-18 UTC, four seats (two of each), both
seatings of every deal, rotation, lockstep, turn budget 60, Wilson 95%,
decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened. The mixed tables are the curated decks dealt across
tables: `mono-red-aggro, mono-green-stompy, mono-blue-artifacts,
esper-control`; `simic-ramp, mono-white-weenie, izzet-spellslinger,
mono-black-aristocrats`; `boros-voltron, orzhov-aristocrats,
wubrg-dragons, gruul-counters`.

| tables | seeds | games | lookahead / off | share (95% CI) | Elo (95% CI) | deal pairs won both ways (lookahead / off), split |
|---|---|---:|---|---|---|---|
| curated A–C | 1000–1063 | 384 | 180 / 204 | 46.9% (41.9–51.9) | −22 (−57 to +13) | 7 / 19, 166 |
| mixed | 2000–2063 | 384 | 189 / 195 | 49.2% (44.3–54.2) | −5 (−40 to +29) | 15 / 18, 159 |
| **both** | | 768 | 369 / 399 | 48.0% (44.5–51.6) | −14 (−38 to +11) | 22 / 37 (sign test p ≈ 0.07), 325 |

A first run counted a loot's draws without its discards (Faithless
Looting as two cards); it measured 181 / 203 and 188 / 196 on the same
deals.

**The suite** (1,007 positions): identical pass counts on and off,
826 / 1,007, no new misses. Three known judged misses change which wrong
move they pick (`judged-0cb874c7-1535-s2` Divination for Faithless
Looting, `judged-221bc386-580-s1` Bristly Bill for the Hydra,
`judged-6a4f9843-2707-s2` Atraxa for Ugin).

**Decisions changed and time.** Asked every logged decision of 12
all-heuristic games (seeds 11000–11003, 11100–11103, 11200–11203 on
curated A, B and C; 12,690 decisions), it changes 23 of 4,464 precombat
and 2 of 855 postcombat main-phase decisions (round 11's combat-only
version: 5 of 4,595), and nothing in any other window. Per decision,
off: p50 78 µs, p95 1.17 ms, p99 5.56 ms, max 93 ms; on: p50 49 µs, p95
1.20 ms, p99 5.73 ms, max 111 ms. That is far inside the heuristic's 2 s
deadline.

**Why it does not win.** The bias moved instead of going away. Today's
price already counts a draw's cards at `Weights.Hand` and a rock's ramp
by the same deficit, just as it counts a body's board value, so each
channel is a second copy of a price the move already has. Which kind of
move the sum favours depends on how the four channels' scales compare,
and here cards come out ahead: 8 of the 25 changes cast a draw spell
(Divination over Lotus Cobra and over Burnished Hart, Fact or Fiction in
the main phase instead of holding Archivist of Oghma, Shamanic
Revelation +5.15 over Acidic Slime), and simic-ramp won 11 games holding
it on curated table A against 19 for the switch off. It is not shipped
on.

What would make it win, recorded on #6642: a forecast that adds only
what today's price leaves out (each channel's next-turn value less the
part of it the one-step price already counts, so a draw's cards and a
body's board value are not counted twice); the channels' scales fitted
against each other on the judged positions instead of set by hand; and,
cheaper than either, the lookahead aimed only at the decisions where a
known miss class says the one-step price is wrong.

# Games lost holding an answer (survive1): a ward's life paid to stay alive (#7168, S75)

**Games.** 81 all-heuristic four-seat games on develop `a27a19a08`
(roll-up 25). Twenty tables, each a curated or wide deck, a precon, a
curated or wide deck and a precon, drawn with Go's `math/rand` seeded
153000; table *t* deal *g* is seed 153000 + 100·*t* + *g* (deals 0–3 of
every table, and deal 4 of two). Lockstep, rotation, `BlockGrace` off,
turn budget 60, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened. No stalls. A throwaway observer
over `botarena.Play` kept each seat's windows from the round before its
death: life, hand, board, stack, the attackers and the moves offered.

**Method.** For each seat that died to life or commander damage on an
opponent's turn (221 deaths, 189 of them in combat), every instant-speed
cast or activation offered during that combat was tagged from its oracle
text (a fog, removal, a counter, a tap, life gain, protection, a
sacrifice outlet), and the blocks offered were matched greedily against
the attackers. Each flagged death was then read by hand: would the answer
or the block have kept the seat alive through that turn?

**Findings.** 4 deaths were decisions with an answer that would have
saved the seat:
- a ward's life declined below the floor (153001, #7168, fixed here);
- Take the Bait held through a lethal attack, twice (154501, 154403,
  #7169, `feat/bot-r11-survive1-2`);
- Spore Frog bounced on the attacker's turn without being sacrificed in
  response for its Fog (153500, #7172, open, tier 3).

The other flagged deaths had no saving answer: one removal or one block
against two or more lethal attackers, a sacrifice outlet with nothing to
gain, an answer already cast, or lands lost to annihilator. No death came
from a block the bot left undeclared; #6791's chumping is another lane's.

**The change.** `Config.WardPaysToSurvive` (`ward_survive.go`); the rule
is in [bot.md](../bot.md#a-wards-life-paid-to-stay-alive-7168-s75).
`TestWardPaysToSurvive` fails with the switch off. Replayed with it, seed
153001's m3c-tricky-terrain pays the 2 life, lives through round 10 and
dies in round 11 (the winner is unchanged).

| run | tables | seeds | games | result | deals won both seatings |
|---|---|---|---:|---|---|
| head to head against `heuristic-wardfloor` | audit table 0, precon DSC (both hold Valgavoth) | 153500–153515 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0 | 0 / 0, 32 split |
| `boteval strength --seeds 8` against the pin, with it | curated | 153700–153707 | 48 | 27 / 21, 56.2% (42.3–69.3), Elo +44 | 5 / 2, 17 split |
| the same, develop `a27a19a08` | curated | 153700–153707 | 48 | 27 / 21, 56.2% (42.3–69.3), Elo +44 | 5 / 2, 17 split |
| strength suite | | | 1,233 positions | 1085 both on develop and with it; the pin 489; no new miss | |

All 48 games against the pin had the same winner on the same turn on
both builds. The window is rare and did not come up in the head to head;
the change is kept because it removes a clearly wrong decision with no
regression in games or the suite.

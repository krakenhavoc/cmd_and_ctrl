# Flash creatures held for the opponents' turns (#6680, S75)

Round 8 of #3615 looked at when the heuristic uses instants, flash and
activated abilities. 48 all-heuristic four-seat games with decision logs
on develop `c988e7176` (curated tables A, B and C and wide table D, 12
games each, seeds 11000, 11100, 11200 and 11300, `--rotate --lockstep`,
decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened). 34 of the 37 flash permanents cast were cast in
the bot's own turn, 30 in an empty main phase, and none was flashed in to
block. `Config.HoldFlashCreatures` holds them (bot.md, [Flash creatures
wait for the opponents' turns](../bot.md#flash-creatures-wait-for-the-opponents-turns-6680-s75)).
Re-deciding the 174 logged windows that offered a flash creature changed
34 decisions, every one a main-phase cast turned into a hold (or a plan
holding the creature for the end step).

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-noflashhold`, tables A–E (`--tables all`) | 1000–1023 | 240 | 123 / 116, 51.5% (45.2–57.7), Elo +10 (−34 to +54) | 7 / 3, 109 split |
| `boteval strength` against the pin, curated | 1000–1023 | 144 | 78 / 66, 54.2% (46.0–62.1), Elo +29 (−28 to +86) | 15 / 9 |
| develop `c988e7176` against the pin, same deals | 1000–1023 | 144 | 77 / 66, 53.5% (45.3–61.4), Elo +24 (−32 to +81) | 14 / 9 |

By table head to head: A −14, B 0, C 0, D (tokens, counterspells,
reanimator, Vampires) +44, E (landfall, superfriends, group hug, Ninjas)
+22. The games cannot tell the switch from noise; it removes a clearly
wrong timing with no regression.

**Judged positions, round 8.** From the same logs, 56 instant-speed
windows were sampled (flash creatures in the main phase, instants and
abilities cast in the main phase, the end step before the bot's turn,
opponents' attacks at the bot, and responses to an opponent's spell) and
judged blind by two passes that saw the sheet of [Judged
positions](3615-judged-positions.md) with the oracle text of every
visible card, never the bot's pick. 38 were judged, 10 trivial and 8
arguable. The heuristic agreed on 28 of 38, 29 once one call was re-read
(Teferi's Protection cast after blocks is as good as before them). Five disagreements were dropped as move order or outside this
area (Despark before the land drop, Fact or Fiction first in a plan that
spends what it finds, two voltron sequences, Chaos Warp over a creature).
33 positions join the `judged` area with the tag `instant`: the four
disagreements kept, as known misses until fixed (Archivist of Oghma,
fixed here; Teferi, Master of Time's +1 in an end step, #6681; Resculpt
on Swiftfoot Boots, #6626; Raging Ravine animated with nothing to do,
#3615), and 29 agreements.

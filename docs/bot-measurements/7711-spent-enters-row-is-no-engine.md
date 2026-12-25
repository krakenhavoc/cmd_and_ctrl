# #7711: a spent enters row doesn't make a Clue an engine

`Config.TrinketSkipsSpentRows` (`ramp_first_minor.go`'s `trinket`; off is
`heuristic-without:TrinketSkipsSpentRows`). #6655's `RampFirstMinor` puts ramp
ahead of removal at a trinket on turns 2 and 3, and took any triggered row for an
engine's. Ransom Note's "when this enters, surveil 1" had long fired, so
Kolaghan's Command at it went ahead of Thought Vessel. The wire has marked such
rows since #7619 (`spent`) and #7637 (`enters`); `trinket` now skips them.

**The window.** `judged-1a87e343-417-s2` stays a known miss: its frozen view
predates both marks. `TestSpentCluePosition` stamps them on Ransom Note's row,
as a live view now sends it, and the bot casts Thought Vessel; with the switch
off it still casts the Command.

**Left out.** The issue also asked `idleEntersCost` to charge only a row marked
`enters`. That lost `judged-2eb709a2-589-s1` (The Master of Keys at X=0), whose
frozen view predates the mark too, so it was dropped. The live catalog marks
The Master of Keys's row (`classifyEnters`, #8019).

All runs: develop `8c583e70d` (roll-up 81) with and without the change, the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, the curated tables.

| measure | result |
|---|---|
| head to head, `boteval strength --seeds 24 --baseline heuristic-without:TrinketSkipsSpentRows` (3 tables, both seatings; stopped by the session's time limit after 134 of 144 games) | 65 / 130 decided, 50.0% (41.5–58.5), 4 draws; 67 pairs played in both seatings, every one split |
| `boteval strength --seeds 4` against the pin | 16 / 24 (66.7%, 46.7–82.0%), Elo +120, pairs 5 / 1 / 6 split: the same as develop `8c583e70d`, game for game |
| strength suite | 2602 / 2820 with the switch on and off (pin 852), no new misses; `TestStrengthSuite` passes after the rebase on roll-up 82 |

The switch decided no move in these games (the curated decks hold no Clue with an enters trigger): every pair split, as two identical
policies do. It is kept because it removes a clearly wrong decision and nothing
regressed.

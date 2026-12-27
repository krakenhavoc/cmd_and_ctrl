# Declared discards are cast (#8571, S75)

`Config.PlayerHarmKeepsProxy` ([the entry](../bot/8571-spells-that-target-a-player-say-what-they-do.md))
against `heuristic-without:PlayerHarmKeepsProxy`, both with the new declarations,
on develop `3c55b10511` plus the change. Lockstep, rotation, `GOMAXPROCS=1`.

No arena deck holds these cards (only `precon-m3c-graveyard-overdrive` has one,
Kolaghan's Command), so the first two rows play a throwaway list: `dimir-ninjas`
with 16 of its blue spells and equipment replaced by Thoughtseize, Mind Rot, Hymn
to Tourach, Distress, Coercion, Thought Erasure, Mind Rake, Sovereign's Bite,
Absorb Vis, Alms of the Vein, Soul Feast, Geth's Verdict, Three Tragedies, Drill
Bit, Go Blank and Shadow Slice. Every chair holds it. It isn't committed.

| measurement | seeds | games | on | off | on, 95% CI |
|---|---|---:|---:|---:|---|
| discard list, 2 seats | 857300-857459 | 160 | 93 | 67 | 50.4%-65.5% (null 50%) |
| discard list, 4 seats (2 and 2) | 857100-857179 | 80 | 44 | 36 | 21.2%-34.9% (null 25%) |
| `boteval strength`, curated | 8571500-8571502 | 18 | 9 | 9 | 29.0%-71.0% |

Seat-games the card was cast in, of those it was offered in, at four seats:

| card | on | off |
|---|---:|---:|
| Thoughtseize | 31 of 34 | 1 of 27 |
| Mind Rot | 30 of 42 | 1 of 31 |
| Hymn to Tourach | 26 of 37 | 5 of 27 |
| Coercion | 30 of 41 | 0 of 41 |
| Drill Bit | 36 of 38 | 0 of 36 |

Strength suite: 2756 of 2952, with no new miss. `judged-fd7d0ae5-2411-s1` stays a
known miss: its frozen view predates Gitaxian Probe's declaration.

**What this can't show.** The four-seat result is inside the noise. The curated
decks hold almost none of the declared cards, so their 9-9 says only that nothing else
moved. Neither row compares with develop before the declarations, where these
spells were cast at the same price whatever the target held: a declaration is
compiled into the catalog, so one binary can't seat both.

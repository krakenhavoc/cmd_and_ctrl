# Tutors that declare what they find (#6664, S75)

Twenty-two catalog tutor spells now declare `Purpose.Tutors` (with
`Discards` or `SelfMillTutor` where printed). The change is catalog data
that every seat reads, so it has no switch to seat against: it was
measured on the same seeded deals before and after. 60 all-heuristic games
on the 20 round 7 sweep decks that hold one of them (5 tables, seeds
9000–9411, lockstep, rotation), develop `e8315367a` without and with the
change, 2026-12-16 UTC, no stalls.

| card | seat-games cast / offered, before | after |
|---|---|---|
| Demonic Counsel | 0 / 2 | 2 / 2 |
| Sylvan Scrying | 2 / 4 | 4 / 4 |
| Steelshaper's Gift | 4 / 7 | 5 / 6 |
| Merchant Scroll | 1 / 4 | 2 / 4 |
| Gamble | 2 / 4 | 3 / 4 |
| Solve the Equation | 7 / 10 | 8 / 11 |
| Diabolic Intent | 0 / 11 | 1 / 11 |
| the other seven | 21 / 31 | 21 / 31 |
| **all fourteen offered** | **37 / 73 (51%)** | **46 / 73 (63%)** |

Thirteen of the 20 decks won one or two games more or fewer, with no
direction (16 wins moved in all). No curated deck holds these cards, so
the curated tables, `boteval strength` against the pin and the strength
suite (335 of 355) are unchanged. Diabolic Intent is still rarely cast: its
sacrifice of a creature is charged at the creature's worth.

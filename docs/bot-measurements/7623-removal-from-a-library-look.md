# #7623: removal taken from a library look

**What changed.** A look that puts a card into the hand priced a removal spell by
its mana value. A castable creature removal spell is now priced at the best
opposing creature it can remove, after the removal already in hand has answered
the better ones.

**Switch.** `LookPicksPriceAnswers`; off with
`heuristic-without:LookPicksPriceAnswers`.

**Games.** Two chairs a side, lockstep, rotation, each deal played twice with the chairs swapped, no stalls. The box was busy, so a rerun can end some games differently (#7387); that adds noise to both sides alike.

| table | seeds | games | wins | share (95% Wilson) |
|---|---|---:|---:|---|
| esper-control, azorius-counters, izzet-spellslinger, dimir-ninjas | 7623000 to 7623015 | 32 | 16 | 50.0% (33.6% to 66.4%) |
| the three curated tables | from 1000 | 48 | 24 | 50.0% (36.4% to 63.6%) |

Both are against the switch off. The whole batch against `heuristic-pinned`, `boteval strength --seeds 8` (curated, seeds 1000 to 1007): 32 of 48, 66.7% (52.5% to 78.3%). That is all of develop's lead over the pin, not the gain of this change.

**Suite.** With the other four issues of the batch (#7621, #7623, #7625, #7627, #7629): 2182 of 2637 before (develop `064990c032`), 2198 after, no new misses.
None of the 16 is from this change: the three positions it should reach are frozen
views older than a look's purposes and rows. A test replays judged-391e1346 and
judged-8faad35d with those stamped, and both take the labelled card; the first
needs the switch, the second does not.

**Why it is kept.** The replayed position, and nothing measured got worse. It is
the weakest case of the batch.

**What the games cannot show.** Any gain: every deal split between its two
seatings. **Known limits.** A narrow spell (Doom Blade) is priced as if it could
remove what it cannot. "Permanent" removal still goes by its mana value, because
the view does not say which permanents it hits, so creature removal outranks it.

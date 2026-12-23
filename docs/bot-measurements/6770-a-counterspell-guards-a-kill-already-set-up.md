# A counterspell guards a kill already set up (#6770, S75)

`judged-9685ef5d-1999-s2` (round 9) was the last window on #6696's
near-deck-out board, and it is #6770's "taps out with a counterspell in
hand". The bot is at 100 life against one opponent on 7 with Consecrated
Sphinx; its creatures alone swing for 8 past the Sphinx next turn. With
the land drop and the searches refused (`LandfallKeepsLibrary`,
`SearchKeepsLibrary`), it cast Courser of Kruphix (+3.85) and tapped the
Swan Song mana. HoldUpMana held Swan Song at `holdCounterShare` ×
`CounterValue` less a card, at one opponent's 0.3 chance of a spell:
about 0.4. `Config.CounterGuardsKill` (`kill_guard.go`): while
`nextSwing` already kills the one opponent left on a `killTracks` track
(life, poison or commander damage), a counterspell in hand is held at
`KillGuardValue` (8.0), at a 0.7 chance per live opponent with cards that
it casts an answer. The position now passes ("hold up: 1 mana for Swan
Song (+5.60) over cast permanent (+3.85)") and leaves `known-misses.txt`.
With two or more opponents left the swing is shared, so the guard does
not hold. `kill_guard_test.go` pins it; off in `heuristic-nokillguard`.

Develop `fcce33b6a` plus this change, 2026-12-21 UTC, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
lockstep, rotation, turn budget 60, Wilson 95% intervals, no stalls.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-nokillguard`, curated A–C | 112000–112023 | 144 | 72 / 72, 50.0% (41.9–58.1), Elo +0 | 0 / 0, 72 split |
| `boteval strength` against the pin, curated A–C | 112200–112207 | 48 | 30 / 18, 62.5% (48.4–74.8), Elo +89 | 8 current, 2 pinned, 14 split |
| the same deals, `heuristic-nokillguard` against the pin | 112200–112207 | 48 | 30 / 18, the same; every game the same winner, two on another turn | 8 / 2, 14 split |
| strength suite | | 1040 positions | 927, develop 926, no new miss; the pin 463 | |

The window is an endgame with one opponent left, rare inside these games.
The change is kept for the clearly wrong tap-out it removes, with no
regression in games or the suite.

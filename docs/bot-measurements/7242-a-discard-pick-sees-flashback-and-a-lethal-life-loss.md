# A discard pick sees flashback and a lethal life loss (#7242, S75)

`Config.DiscardSeesGraveyard` (`discard_graveyard.go`; off =
`heuristic-discardmissesgraveyard`), with the new `flashback_life` on the
wire and Anguished Unmaking's `damages_controller` 3. #3615's judged24
windows `judged-50945cb6-1177-s1` (connive pitched Lightning Strike over
Deep Analysis) and `judged-719f0c8c-1807-s2` (at 1 life, a Mountain over
Anguished Unmaking) are not captured as suite positions yet;
`TestDiscardPitchesTheFlashbackCard` and
`TestDiscardPitchesTheSpellThatWouldKillItsCaster` rebuild them and fail
with the switch off. The third window, `judged-7cfe592e-755-s0`
(Bloodghast's landfall return), waits on the owner's call on #7242.

Same build, settings and pin runs as #7241 above.

| run | tables | seeds | games | result | deals won both seatings |
|---|---|---|---:|---|---|
| head to head against `heuristic-discardmissesgraveyard` | izzet-spellslinger, orzhov-aristocrats, esper-control, wubrg-dragons; esper-control, izzet-spellslinger, wubrg-dragons, mono-red-aggro | 72420–72435 | 64 | 33 / 31, 51.6% (39.6–63.4), Elo +11 | 2 / 1, 29 split |

The games are noise. The change is kept because it removes clearly wrong
discards with no regression in games or the suite (1248 / 1449 against
develop's 1248, no new miss).

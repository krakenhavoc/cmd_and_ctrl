# What a drain kill counts and refuses (#6610, S75)

`Config.SacrificeKills` (`sac_kill.go`; off is the arena's
`heuristic-nosacrificekills`; see [bot.md](../bot.md)) makes the drain kill
in the bot's own main phase count the creature tokens its deaths make, and
refuse a line whose deaths don't happen, don't reach a seat or kill the bot
first.

It was built with a second half, a kill of the whole table in any window.
`Config.DrainWinsNow` ([6610-drain-that-wins.md](6610-drain-that-wins.md))
landed first with the same kill and counts it better: it plays each death
through, takes off what the opponents gain, and reads creatures past the
move-offer cap. So that half was dropped, and its checks for stopped deaths
(Rest in Peace, Leyline of the Void, Hushbringer), for hexproof and for a
seat damage can't hurt moved into `drain_win.go`. One thing was lost with
it: with its own drains on the stack the bot now waits for them, where the
dropped half went on at once so that removing the payoff in response saved
nobody.

`sac_kill_test.go` holds the guards for both switches.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-nosacrificekills`, both halves, before the merge (orzhov-aristocrats, mono-black-aristocrats, mardu-vampires, simic-ramp; orzhov-aristocrats, mono-blue-artifacts, gruul-counters, izzet-spellslinger; mono-black-aristocrats, golgari-reanimator, orzhov-aristocrats, esper-control), both seatings, rotated, lockstep | 6618000–6618007 | 48 | 24 / 48, 50.0% (36.4–63.6), Elo +0; pairs 0 / 0 / 24 split |

The merged form was not played head to head again. The two suite windows
of #6610 that pass (`judged-1fead797-1582-s2`, `judged-60d3ebac-2032-s3`)
rest on `DrainWinsNow`. `judged-794d8064-1857-s1` stays a known miss: its
drains alone kill nobody, and the kill is Grave Pact emptying the boards
and the attack that follows.

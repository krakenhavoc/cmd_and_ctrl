# Unburial Rites declares that it reanimates (#8543, bot194)

A catalog declaration, not a switch: `cards/u/unburial_rites.go` now declares
`Purpose: effects.ForTargets(effects.Reanimates(0))`, as Dread Return and Animate
Dead do. Before it, the card's view carried no `purpose`, so every reanimation
path in the heuristic (`reanimates`: an Entomb pick's plan, `discardGains`, a
tutor's pick, `reanimationFuel`) read it as a card that returns nothing, in hand or
as a flashback card in the graveyard.

Victimize is left undeclared. Its return needs a creature sacrificed as it
resolves, and no purpose field says so, so a bare `Reanimates` would price the
return without the sacrifice.

Runs on develop `2c55579e7` (roll-up 116) and the branch's commit on it, with the
flattened `work/s82-cards` dump (35 `reversible_card` printings flattened),
lockstep, Go 1.27.5.

| measure | develop | branch |
|---|---|---|
| against the pin `7f9090ce8b6f`, `probe-karador, golgari-reanimator, m3c-graveyard-overdrive, mkc-revenant-recon`, seeds 19430000–011, both seatings | 14 / 24, 58.3% (Wilson 38.8–75.5), Elo +58; pairs 2 (2 / 0), split 10 | **the same totals**. 21 of 24 games are identical. Three play one or two turns longer, and no winner changes |
| `boteval strength` on the curated, wide and precon tables | — | unchanged by construction: no checked-in deck holds Unburial Rites |

`probe-karador` is a local Karador reanimator list, not committed: Entomb,
Buried Alive, Survival of the Fittest, Final Parting, Reanimate, Animate Dead,
Exhume, Necromancy, Persist, Victimize, Unburial Rites, Dread Return and about 20
targets.

**Why it is kept.** A declaration that matches the printed card, which the bot's
existing reanimation paths need in order to see it. It changes no winner on the
one table that plays the card.

**What the games can't show.** How often the declaration matters. One card in one
deck is too rare for 24 games to show a difference.

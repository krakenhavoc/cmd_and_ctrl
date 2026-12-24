# A lone blocker and a menace attacker (#7630, S75)

A creature with menace can't be blocked except by two or more creatures
(CR 702.111b). The bot read that when it chose a seat (`canBeBlockedAt`)
and in its kill and race checks (`Config.MenaceBlocks`), but not when it
priced one attack: `attackValueOf` gave the defender its best single block.
In `judged-09e6db9b-1754-s3` Rampaging Ferocidon (3/3, menace) at a seat
whose only creature is an 8/8 was priced at −6.25, "blocked at a loss", and
stayed home. With `Config.AttackReadsMenace` (`attack_menace.go`; off =
`heuristic-without:AttackReadsMenace`) an attacker with menace that fewer
than two of the defender's untapped creatures could block is priced as
unblocked: +0.90 there, +0.48 after the threat scale and its worth at home.
With two or more possible blockers the price is unchanged.

`TestAMenaceAttackerGoesPastALoneBlocker` fails with the switch off.
`TestABlockableAttackerStillStaysHome` is the guard: menace into two
blockers, and no menace into one, both still pass the attack.
`TestJudged7630Positions` pins the two positions to the switch.

| position | before | now |
|---|---|---|
| `judged-65bdd81a-880-s0` | Pass priority | attacks heuristic1 with Satoru; passes |
| `judged-09e6db9b-1754-s3` | Pass priority | attacks heuristic1 with Ferocidon; passes |
| `judged-7797184a-1451-s1` | Mother of Runes targeting Adeline | the same; still listed as a miss |

The third needs no change. The bot already activates Mother of Runes on
Adeline, "protection opens a kill" (`protection_evasion.go`): Adeline has
12 power and has dealt heuristic2 9 commander damage, so an unblocked hit
makes 21. That is the judge's own line, but the position accepts only the
attack, not the activation before it. The label is what is off.

## Planeswalkers are left out

An attack at a planeswalker (`walkerAttackValue`) has the same fault: it
still counts the lone blocker. The first version of the switch fixed it too
and added one new miss, so that half was taken out. In
`judged-806a72d5-2043-s1` Satya (3/5, menace) at Tezzeret (6 loyalty),
whose controller has only Atraxa to block, became +7.12 (undefended, and it
puts the ultimate back) and went ahead of Hideous Taskmaster's attack, which
the judge accepts. The judge wants pressure on heuristic3, and neither
accepts nor rejects Satya at Tezzeret. The suite run with that half in was
2173 of 2637. It was removed because of that result, not because the lone
blocker can block; the gap is still open.

## Measured

Develop `cdb6d8717` plus the change, lockstep, rotation, turn budget 60,
Wilson 95% interval. The dump held only the cards of the built-in decks,
fetched from the Scryfall API on 2026-12-23, not the full bulk file. The
tables were picked before any game was played, for their menace creatures
(Satoru, Super Shredder, Noxious Gearhulk, Rampaging Ferocidon, Stormfist
Crusader and others); they are not the curated tables. Head to head is two
chairs with the switch against two without, every deal in both seatings.

| table | seeds | games | result |
|---|---|---:|---|
| mono-red-aggro, dimir-ninjas, selesnya-tokens, golgari-reanimator | 763000–763011 | 24 | 12 / 12; pairs 0 / 0 / 12 split |
| dsc-endless-punishment, lcc-veloci-ramp-tor, otc-most-wanted, lcc-blood-rites | 763000–763011 | 24 | 12 / 12; pairs 0 / 0 / 12 split |
| **both** | | 48 | **24 / 24, 50.0% (36.4–63.6), Elo +0; pairs 0 / 0 / 24 split** |

In 23 of the 24 deals both seatings also ended on the same turn, so the
switch seldom changed a game. The games show no regression, and are too few
to show a small one or a gain.

Strength suite: 2172 of 2637 on develop, 2174 with the change (judged 1790,
then 1792, of 2255), no new miss, the pin 787. It is kept because it removes
a price the rules contradict, with no regression in the suite or the games.

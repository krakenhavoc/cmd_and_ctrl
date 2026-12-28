# Judged positions, judged114 (#3615, S75)

24 all-heuristic four-seat Commander games on develop `6c1a0b8d3` (#9217).
I judged them on **aristocrats and sacrifice outlets**: sacrifices in
response to removal and wipes, edict picks, drain kills, death-trigger
targets, and the cards a sacrifice deck held and never used. Table *t*
(1–3) played 8 games at seeds 11410000 + 100·*t* + *g*, *g* = 0–7
(`--rotate --lockstep --block-grace 0 --decision-log --decision-log-mode all
--oracle-text`, turn budget 40, `GOMAXPROCS=1`). No earlier round used
1141xxxx. The decks came from the `work/s82-cards` dump. Its 35
`reversible_card` printings were flattened to their front face, its
art-series rows were dropped, and its doubled `X // X` names were cut. There
were 0 stalls and 0 draws.

| table | decks (wins) |
|---|---|
| T1 | mono-black-aristocrats 2, orzhov-aristocrats 3, mardu-vampires 1, lcc-blood-rites 2 |
| T2 | dsc-death-toll 2, mono-black-aristocrats 2, selesnya-tokens 4, jund-landfall 0 |
| T3 | orzhov-aristocrats 3, dsc-death-toll 4, lcc-blood-rites 1, gruul-counters 0 |

## The scans

- **Sacrificing in response to exile.** I matched each cast of an exile,
  bounce or steal effect at a creature against the target controller's
  next windows with an outlet move that named that creature. There were 4
  windows, and the bot took the sacrifice in all 4. Warren Soultrader ate
  the Wurmcoil Engine that Path to Exile was aimed at. Viscera Seer ate a
  Plague Belcher and a Summon: Ixion under Swords to Plowshares. Altar's Reap
  ate a Plague Belcher under Stroke of Midnight, and later a Woe Strider
  under Deadly Rollick. Nothing to file.
- **Sacrifices under a wipe.** I read every window with a wipe on the stack
  and an outlet on offer. Under Damnation, Blasphemous Act, Fumigate, Austere
  Command and Toxic Deluge, the outlets fired "dying anyway", and the
  outlet itself went last (#7853).
  Under the bot's own Living Death, Altar's Reap sacrificed Gray Merchant
  rather than a Bird token, priced equal to it. That is right: Living Death
  returns the Merchant, and a token doesn't come back. The misses were all
  under Deluge of Doom, whose −X/−X is a Partial sweep: Ashnod's Altar held
  at −0.50 for three doomed creatures, and Whisperwood Elemental under its
  own Deluge. That cause is #9144's (no deaths counted for a Partial sweep),
  which is claimed, so I filed nothing.
- **Drain kills.** There were 6 drain-win or drain-kill sequences (Woe
  Strider ×2, Viscera Seer, Drana and Linvala, Spawning Pit ×2). Each one
  ran to the kill. At seed 11410305 round 8, the Spawning Pit line spent
  Blood Artist, Falkenrath Noble and Teysa Karlov to finish a seat on 11. It
  killed that seat and won the game. The payoff-first order is #9118's
  (claimed), so I filed nothing.
- **Death-trigger targets.** 288 drain targets went "at the opponent closest
  to dead". None of them was a seat the drains couldn't reach, and I don't
  disagree with any of them.
- **Edict picks.** I scripted a check over every "Sacrifice a … : choose"
  answer for a pick that gave up the bot's only free sacrifice outlet. It
  found 6. In 2 of them the outlet went while a death payoff stayed and a
  spent creature was on offer: **#9261, fixed below**. In the other 4, the
  outlet was the cheapest option without payoffs (Carrion Feeder with none
  out), or the alternatives were the commander or Champion of Dusk.
- **Cards never used.** I summed the offers and uses of each card across the
  24 games. **Grave Pact** was offered 21 times in 5 games and never cast.
  It is priced at a flat 1.40 whatever the board holds, including beside
  Teysa Karlov with Deadly Dispute in hand (seed 11410103, round 5, where Read
  the Bones at 1.80 went instead). Filed as **#9281**. The others were fair:
  Deflecting Swat had no spell worth redirecting, and Dusk Legion Sergeant's
  and Altar of the Wretched's activations are dear.

| window | kind | seed, table, round | issue |
|---|---|---|---|
| seat 2, Viscera Seer to its own Accursed Marauder's edict beside Syr Konrad | edict pick | 11410106, T1, round 5 | #9261 (fixed) |
| seat 0, Viscera Seer to an edict beside Falkenrath Noble and Konrad | edict pick | 11410100, T1, round 13 | #9261 (fixed) |
| seat 0, Grave Pact never cast beside Teysa Karlov | cast price | 11410103, T1, round 5 | #9281 (filed) |

## #9261: an edict keeps the last outlet

`Config.KeepLastOutlet` (bot192, #8526) charges the bot's only free outlet
the deaths it would still feed, but only in `sacrificeCost`, the price of
paying a sacrifice cost. An edict's pick is priced in `choices.go`, either
as the `sacrifice_choice` kind or as the `choose_cards` prompt whose
destination is a sacrifice. That pick charged `sacrificeLoss`, the engines
and the payoffs the death fires, so the outlet was only its 1/1 body:

| position | Seer | spent Marauder | with the switch |
|---|---:|---:|---|
| `judged-09f6d6b1-778-s2` (Konrad stays, 2 creatures stay) | −1.75 | −2.35 | Seer −2.95: the Marauder goes |
| `judged-e3f7eafe-2422-s0` (Noble and Konrad, 3 creatures) | −1.15 | −1.75 | Seer −4.75: the Marauder goes |

`Config.EdictKeepsLastOutlet` (`edictOutletKeep`, `last_outlet.go`) adds
`lastOutletKeep` to both paths. It reads the pick off the battlefield,
because a prompt's options carry no ability rows.

## Measurement

| run | result |
|---|---|
| head to head, `heuristic` against `heuristic-without:EdictKeepsLastOutlet`, two chairs each, both seatings, rotated, lockstep, `--block-grace 0`, turn budget 40, on the round's three tables, seeds 11415100–115, 11415200–215, 11415300–315 | 48 / 96, 50.0% (Wilson 40.2–59.8%). The pairs are 0 / 0 / 48 split: the same deck won both seatings of every deal. 47 of 48 deals play out identically, and the 48th (11415312) has the same winner, on 40 life instead of 28. 0 stalls |
| `boteval strength --tables curated --seeds 4` against pin `7f9090ce8b6f`, branch and `--current heuristic-without:EdictKeepsLastOutlet` | 14 / 24 both (58.3%, 38.8–75.5%, Elo +58), with pairs 3 current / 1 baseline / 8 split on both. All 24 games have the same winner, deck and turn |
| strength suite | 2771 / 2962, judged 2365 / 2556, 0 new misses. The two new positions fail with the switch off (`TestAnEdictKeepsTheLastOutlet9261`) |

This is a rare event: 2 clear windows in 24 games. The games can't show it
helping, and they show nothing lost. It's kept under the second rule: it
removes a clearly wrong decision with no regression.

# Up to two +1/+1 counters on the bot's own creatures (#7431, S75)

judged41 (cube 7471301 T3, round 18, `ta11c-15-wbg`, window
`judged-7ad67a21-1842-s0`): Love Song of Night and Day's chapter III, "put
a +1/+1 counter on each of up to two target creatures", declared neither
Beneficial nor Harmful, and its summary ("— III: a +1/+1 counter on each of
up to two creatures") is not #7098's undeclared-counter wording, so the
pick was priced as removal. With Gravewaker and Twinblade Assassins at
home, a counter went on an opponent's Hydra Omnivore. The clause is now
declared `Beneficial` in the catalog, so `PriceBeneficialPicks` puts both
counters on the bot's own creatures. Rishkar, Peema Renegade, Weftblade
Enhancer and Miles Morales enter with the same clause, also undeclared.
`Config.CounterPickReadsEachOf` (`counter_picks.go`) lets #7098's reader
take the "on each of up to N target creatures" form too.
`heuristic-countereachblind` seats the switch off.

`TestHeuristicPutsLoveSongsChapterThreeCountersOnItsOwnCreatures`
(`aiseat`, the window's board: Gravewaker 5/5 flying and Assassins at
home, an opponent's 8/8 Hydra) fails on develop, where the counters go on
Gravewaker and the Hydra. With the declaration they go on Gravewaker and
the Assassins, and with `PriceBeneficialPicks` off one goes on the Hydra
again. `TestHeuristicPutsRishkarsCountersOnItsOwnCreatures` is the same
check for Rishkar's enters trigger with the switch on and off, and
`TestCounterEachOfWording` covers the wording. The judged window
itself is not in the suite: judged41's cube decks are not on any branch.

None of the curated, wide or precon decks holds these four cards. So the
games used a measurement-only copy of `selesnya-tokens` with Myr
Battlesphere, Nettlecyst and Oketra's Monument swapped for Rishkar,
Weftblade Enhancer and Love Song. That copy is not committed. Measured on
develop `2bdd60e58` plus the change, decks from the `work/s82-cards` dump
with its 35 `reversible_card` printings flattened, lockstep,
`--block-grace 0`, turn budget 60, Wilson 95% intervals:

| run | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-countereachblind`, rotated, both seatings; the copy with azorius-counters, golgari-reanimator and mardu-vampires, and with mono-red-aggro, esper-control and gruul-counters | 2200000–2200015, 2210000–2210015 | 64 | 34 / 30, 53.1% (41.1–64.8), Elo +22; pairs 2 / 0 / 30 split |
| develop against the change, all four chairs heuristic, the copy in chair 0, the same two tables | 2230000–2230015, 2240000–2240015 | 64 | the copy wins 9 / 32 on both; 10 of 32 deals play differently |
| `boteval strength --seeds 8`, against the pin, develop and the change | 1000–1007 | 48 | identical: 25 / 48, 52.1% (38.3–65.5), Elo +14; pairs 5 / 4 / 15; all 48 games the same winner on the same turn |

Strength suite: 1768 of 2105 on both (pin 663), no new miss. The games
can't tell the change from noise. It is kept because it removes a clearly
wrong decision with no regression.

# A Scion is not a Treasure (#7443, S75)

`Config.LeftoverRampSparesCreatures` (`leftover_treasure.go`) narrows
#7360's `LeftoverTreasureBuysMana`. A leftover rock or ramp cast may still
spend one-shot mana beyond the bot's repeatable sources, but only from
sources that are not creatures: a Treasure, a Gold, Lotus Petal or Cactus
Preserve. A cast that would sacrifice an Eldrazi Scion or Spawn keeps the
normal threshold. Off, as the arena's `heuristic-rampsacscreatures`, any
self-sacrificing source pays.

Found by #3615's data47 round: develop `3ded33523` (roll-up 45) against
the pin on the six precon tables, seeds 7470000–7470031. Each flip was
replayed one game at a time on develop and on roll-up 44 (`b9f16aaa3`),
and every replay gave its strength result. Two of roll-up 44's wins that
went to the pin begin at a rock cast at the leftover bar (+0.00) with an
Eldrazi Scion's mana:
- Thought Vessel, paid with Sunken Hollow and a Scion (otc 7470003 A,
  turn 7, the Gonti seat).
- Conversion Apparatus, paid with Glacial Fortress and both Scions,
  beside Drowner of Hope, whose ability sacrifices Scions (m3c 7470024 A,
  turn 5, the Ulalek seat).

Their boards are the strength suite's `leftover-scion-8e952896-1118-s1`
and `leftover-scion-6363a955-692-s2`. `TestLeftoverRampSparesCreatures`
pins both with the switch on and off, and
`TestLeftoverTreasureBuysARampCast`'s three Treasure boards still cast.
The third such first difference (otc 7470029 B, Thought Vessel paid with
Cactus Preserve) went toward today's bot and is unchanged. Decks come
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened. Lockstep, rotation, `BlockGrace` off, turn budget 60.

| run | seeds | games | result |
|---|---|---:|---|
| `boteval strength --tables precon` against the pin, develop then branch | 7470000–7470031 | 384 | 247 / 137 → 249 / 135, 64.3% → 64.8% (59.9–69.5), Elo +102 → +106; 382 winners the same; the two flips are the two Scion deals, both back to today's bot |
| head to head against `heuristic-rampsacscreatures`, `--tables precon` | 7471000–7471015 | 192 | 95 / 97, 49.5% (42.5–56.5), Elo −4; deal pairs 0 / 1 / 95 split |

The window is rare: one head-to-head deal (m3c 7471008) is won both ways,
by the side with the switch off. So the games can't tell the switch from
noise, and it is kept because the cast it removes gives up a creature for
one mana a turn. Suite: 1770 of 2107 against develop's 1768 of 2105 (pin
664 against 663), no new miss.

## A creature cast into the bot's own entering damage (#7461)

`Config.DoomedCastBodies` (`doomed_cast_body.go`): a nontoken creature
cast whose toughness the bot's own declared entering damage reaches
(Marauding Raptor's 2) is priced without its lasting body (see
[bot.md](../bot.md#a-creature-cast-into-the-bots-own-entering-damage-7461-s75)).
Develop `4050abe0a` (roll-up 50), decks from the `work/s82-cards` dump
with its 35 `reversible_card` printings flattened, lockstep, rotation,
`--block-grace 0`, turn budget 60.

| run | games | result |
|---|---:|---|
| head to head against `heuristic-doomedcastbody`: judged44's table 5 (m3c-creative-energy, lcc-ahoy-mateys, otc-most-wanted, mkc-deep-clue-sea, seeds 7461000–7461015) and a second Raptor table (lcc-veloci-ramp-tor, mkc-revenant-recon, lcc-ahoy-mateys, otc-grand-larceny, seeds 7461100–7461115), both seatings | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0; deal pairs 0 / 0 / 32 split. In the decision-logged replay of the switch's seats the switch priced 10 doomed casts, all on the veloci-ramp-tor table, at −1.20 below the pass, and once took a discovered creature to hand rather than cast it into the Raptor |
| against the pin, `boteval strength --tables precon --seeds 4`, seeds 7461200–7461203 | 48 | 35 / 48, 72.9% (59.0–83.4), Elo +172; pairs 11 / 0 / 13. Develop on the same deals: identical game for game |

Suite 1956 / 2371 on both (pin 725); no position changes, as the judged
window (`judged-d1c33589-1332-s3`) has no frozen position in the suite.
`TestNoCreatureIsCastIntoTheBotsOwnRaptor` fails with the switch off (it
casts Malcolm at 2.76); `TestDoomedCastKeepsItsEntersEffect`,
`TestDoomedCastSparesIndestructible` and
`TestEnteringToughnessCountsAnthemsAndCounters` are the guards.

The games cannot tell the fix from noise. It is kept because it removes a
clearly wrong decision with no regression in the suite or the games.

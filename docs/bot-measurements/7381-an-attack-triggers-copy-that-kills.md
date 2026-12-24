# An attack trigger's copy that kills (#7381, S75)

`Config.AttackCopyKill` (`attack_copy_kill.go`) and
`Config.PriceEntryPowerDamage` (`entry_power_damage.go`); both off =
`heuristic-without:AttackCopyKill+PriceEntryPowerDamage`. In judged42's `judged-64736e7c-1923-s1`
(seed 7481106, round 10, m3c-creative-energy) heuristic0 was on 3 life behind
five untapped blockers, and the bot had Satya, Aetherflux Genius ready beside a
tapped Pyrogoyf 6/7. Satya's attack trigger copies the Pyrogoyf, and the copy's
entry deals its power to any target, so attacking with her kills heuristic0
before blocks. The bot sent a 6/6 token at heuristic2 and kept Satya home.

Two facts are declared: `Purpose.CopiesCreature` on an attack trigger that
copies another creature (Satya; Loki, the Deceiver) and
`Purpose.EntryPowerDamage` on a trigger that deals an entering creature's power
to any target (Pyrogoyf, Terror of the Peaks, Warstorm Surge). With the switch
the copier attacks when one firing covers an opponent's life, at that opponent
if it can. Nothing else about the attack's price changes: a copy that kills
nobody is still worth nothing to it.

The damage's own target needed the second switch. The row declared nothing, so
the pick was priced as removal of whatever it named: with the seat on 6 instead
of 3, the bot copied Pyrogoyf and then aimed both 6s at a 10/10 that neither
kills. It is now priced as damage of the entering creature's power.

`TestSatyaCopiesPyrogoyfForTheKill` plays the line through the real catalog and
engine with the seat on 3 and on 6. The seat dies in both. Without
`AttackCopyKill` Satya stays home and the seat on 3 lives; without
`PriceEntryPowerDamage` the seat on 6 lives.

All games: m3c-creative-energy (it holds Satya and Pyrogoyf) in all four chairs,
`--rotate`, today's bot against both switches off.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head | 7381200–7381215 | 16 | on 6, off 10 |
| head to head, seating swapped | 7381300–7381315 | 16 | on 8, off 8 |
| together | | 32 | on 14 (43.8%, Wilson 28.2%–60.7%), off 18 |
| control: the same seeds, both switches on in every chair | both | 32 | the same winner on the same turn in all 32 |
| strength suite | | 2635 positions | 2163, from 2161 on develop; no new miss |

The control shows the 14 / 18 is chair and deck luck: turning the switches on in
the other two chairs changed no game's winner or length. The decision logs show
no attack sent by the copy rule. An earlier 32 games with `AttackCopyKill` alone
(seeds 7381000–7381015 on this table; 7381100–7381115 with two of these decks,
blc-family-matters and mkc-blame-game) went 13 / 19, and the rule never fired
there either. So the games say nothing for or against the change. It is kept
because the board is rare and the bot missed a kill on it, not for a gain in
games.

The suite was also run with today's declarations on all 149 frozen views that
hold Jacked Rabbit, Satya or Pyrogoyf: again 2163 and no new miss. Only the two
windows below keep them, so that other branches' views don't conflict.

## Jacked Rabbit's window was stale, not wrong

`judged-0dae6b33-650-s0` (judged36) stayed a known miss because its view was
frozen before the attack row declared its Rabbits. The same window, recaptured
as `judged-20d9b08a-650-s0`, already passed
([the measurement](7381-jacked-rabbit-attacks-for-its-rabbits.md)). The frozen
view now carries that declaration, and it passes with no change to the bot.

## Omo's window is left

`judged-0536f2aa-2318-s3` wants Omo, Queen of Vesuva to attack for an everything
counter. #7586 found that the counter adds little there, since Urza's Tower
already taps for three. The owner has since decided (#7586, 2026-12-24) that the
bot doesn't send a safe attacker for a trigger worth very little, so the bot is
right to keep Omo home. The label is unchanged and stays a known miss.

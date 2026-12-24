# The order of damage replacements (#7460, S75)

judged44 (`judged-6548238f-1413-s1`, seed 7502107, table 11, round 8,
dsc-miracle-worker): Satya dealt the bot 5 combat damage with two Gisela,
Blade of Goldnight out, the opponent's doubling damage to the bot and the
bot's preventing half of it, rounded up. On the CR 616.1 prompt the bot
took the listed order, doubling first: 10, then 5 prevented, 5 taken.
Halving first takes 4. `Config.OrderDamageReplacements`
(`replacement_order.go`) reads each option's label as a damage modifier
(double, triple, prevent or deal half, prevent N, prevent all) and takes
the order that leaves the least damage summed over the amounts 1 to 10; a
prompt with any other option keeps the listed order.
`heuristic-replacementlisted` seats the switch off.

`TestReplacementOrderHalvesBeforeDoubling` (the two Giselas) fails with
the switch off. `TestReplacementOrderPreventsBeforeDoubling` puts a
prevent-3 shield before Furnace of Rath, and
`TestReplacementOrderKeepsTheListedOrderForOtherEffects` keeps the listed
order beside an effect the reader does not know. The issue also asks for
the most damage dealt to opponents. Under CR 616.1 that prompt goes to the
player dealt the damage, so it never reaches the bot.

Measured on develop `4050abe0a` (roll-up 50) plus the change, decks from
the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened (`ta11c-*` cube decks from `work/tapaudit11-probe`, built into
the measuring binary only), lockstep, rotation, `BlockGrace` off, turn
budget 60, Wilson 95% intervals. Head to head is two chairs with the
switch against two without, every deal in both seatings; pairs are
deals the switch won in both / lost in both / split.

| run | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-replacementlisted`, judged44's table 11 (blc-family-matters, mkc-deadly-disguise, dsc-miracle-worker, m3c-creative-energy) and mkc-blame-game, dsc-miracle-worker, lcc-explorers-of-the-deep, m3c-eldrazi-incursion (the two Gisela decks) | 7502100–7502115, 7510200–7510215 | 64 | 32 / 64, 50.0% (38.1–61.9), Elo +0; pairs 0 / 0 / 32 split |
| `boteval strength --seeds 8` against the pin | 1000–1007 | 48 | 25 / 48, 52.1% (38.3–65.5), Elo +14; pairs 5 / 4 / 15 |
| the same with `--current heuristic-replacementlisted` | 1000–1007 | 48 | 25 / 48; all 48 games the same winner on the same turn |

Strength suite: 1956 of 2371 on develop and on the branch, the pin 725,
no position changed. The prompt is rare; the change is kept because it
removes a clearly wrong decision with no regression.

## A block's kill of an attacker that saves itself (#7477)

`Config.BlockSelfSaves` (`block_saves.go`; off = `heuristic-blockignoresselfsave`)
extends `BlockKillSaves` (#6701) to the attacker's own free save. In the
bot27 audit (seed 7550107, round 10, seat 3, blc-animated-army) Yahenni,
Undying Partisan (6/6) attacked with "Sacrifice another creature: Yahenni
gains indestructible until end of turn" and nine creatures to sacrifice.
The bot put Brightcap Badger and Bello, its commander, on Yahenni for a
"gang block to kill" (+8.66) and lost both. `killSaveCap` read only rows on
the attacker's other permanents that declare a `saves` class (Selfless
Spirit); a `survive` row that covers only its own source declares none.
With the switch on, a `survive` row on the attacker with no `saves` class,
no mana, no tap and at most a sacrifice of another permanent its controller
has caps the kill at the cheapest such sacrifice (`tradeKillBase`, the
sacrifice options when the view carries them, else the controller's other
creatures); a row with no cost caps it at nothing. In that window Bello's
step falls from +8.66 to +1.20. The rest is Yahenni's "whenever a creature
an opponent controls dies, put a +1/+1 counter" row, which declares
nothing: the Saproling chumping Edgar Markov died in the first-strike step
and made Yahenni 7/7 before regular damage. That part is left on #7477.
`TestNoGangBlockOnAnAttackerThatSavesItself` (two 3/4s on Yahenni at 30
life) fails with the switch off; `TestGangBlockWhenTheSelfSaveHasNoFodder`
and `TestSelfSaveWithManaIsNotFree` are its guards.

Develop `e08b568af` (roll-up 51) plus the change, decks from the
`work/s82-cards` dump with its `reversible_card` printings flattened,
lockstep, rotation, turn budget 60:

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-blockignoresselfsave`, both seatings, on the two tables with mardu-vampires (the only arena deck with Yahenni): mardu-vampires, selesnya-tokens, blc-animated-army, mono-white-weenie; and mardu-vampires, gruul-counters, boros-voltron, mono-green-stompy | 7551000–7551015, 7551100–7551115 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0; pairs 0 / 0 / 32 split. The rule fired only on single blocks of Yahenni (3), which it did not change |
| `boteval strength --seeds 8` against the pin, curated, then `--current heuristic-blockignoresselfsave` on the same deals | 7552000–7552007 | 48 | 29 / 48, 60.4% (46.3–73.0), Elo +73; pairs 9 / 4 / 11. The same with the switch off: all 48 games the same winner on the same turn |

The suite is 1982 of 2404 both ways (judged 1608 of 2030, pin 732), no new miss.

The games cannot tell the change from noise; it is kept because it removes
a clearly wrong kill credit with no regression.

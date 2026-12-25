# Riot takes haste only for an attack worth the counter (#8306, S75)

Riot asks "a +1/+1 counter or haste". ADR 0109 §10 decision 6 had the bot take
haste whenever the creature entered in its own turn before attackers and could
attack, and the counter otherwise (`riot.go`). It never asked whether the attack
was worth the counter it gave up for good. In bot136's games, gruul-counters took
haste on all 8 riot entries under Rhythm of the Wild, and 3 of those creatures
never attacked. Grumgully, the Generous and Taurean Mauler stayed home (seed
1361006, turn 10), and so did Gyre Sage (seed 1361002, turn 15).

With `Config.RiotPricesHaste` (on, `riot_price.go`), in the bot's main phase or
beginning of combat, haste wins only in two cases:

- this turn's best attack with the creature is worth more than the counters. The
  attack is `hasteAttackValue`, the price a dash or blitz body's haste gets.
- the haste turns the team's swing at an opponent lethal. That is
  `unblockedPower` over the bot's untapped creatures that can attack, with the
  newcomer and without it.

Otherwise it takes the counter. The counters are priced as `counter_move.go`
prices one: `Weights.Power + Weights.Toughness` each, times what the bot's board
puts for one (Hardened Scales, Doubling Season). A creature that doubles its own
counters in the bot's upkeep counts them twice. A fixed entry count ("enters
with two +1/+1 counters") is added to the creature's size. An entry count the
view doesn't carry, such as a Hydra's X, keeps decision 6's haste, because the
creature's size as it enters is unknown.

`BaselineConfig()` and `heuristic-without:RiotPricesHaste` turn the switch off.
Unleash is unchanged.

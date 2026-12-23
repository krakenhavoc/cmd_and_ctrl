# Finishers priced by the kill (#6594, S75)

Overrun (+3/+3 and trample to the team) declared nothing and was priced
at the mana-value proxy, 1.80; Craterhoof Behemoth was a 5/5 body; and
Exsanguinate at X=4 was 2.40. In develop's 30 logged games the bot cast
Kodama's Reach, Nature's Lore and Old Gnawbone in three windows where
one of them turned a short swing lethal. The cards now declare what
they do: `team_pump` on Overrun's card, `team_pump` with
`team_pump_per_creature` on Craterhoof's enters effect, and
`lose_life_each_opponent_x` on Exsanguinate. With `PriceFinishers`
(`heuristic/finisher.go`) a team-pump cast in the bot's own main phase
before combat is worth the attack it adds and `LethalBonus` once when
the whole team pumped (a hasty Craterhoof among it) makes an all-in
swing at some opponent lethal that was not, the defender blocking as
well as it can. An X drain is worth X at `DamageToOpponent` per opponent
and `LethalBonus` per seat it kills. The turn plan does not replace a
cast that makes the kill with a set of developing casts: in the first
rerun, a lethal Craterhoof (33.9) lost to Courser of Kruphix then Hour of
Promise (37.3). `heuristic-nofinishers` turns the price off.

30 all-heuristic games with decision logs (the issue's shape: seeds
9100–9109, 9200–9209, 9300–9309, rotation, lockstep, no stalls):

| build | Overrun cast / windows | Craterhoof | Exsanguinate | lethal finisher windows taken / missed |
|---|---|---|---|---|
| develop `ad5fc7925` | 5 / 48 | 1 / 12 | 1 / 16 | — (the issue counts 3 missed) |
| with the price | 7 / 41 | 2 / 2 | 2 / 13 | 3 / 0 |

Four positions join the strength suite (`finisher-lethal-*`): the
missed Craterhoof window, a taken one, an Overrun and an Exsanguinate
for X=5 into a seat at 5. Head to head, `boteval strength --seeds 16
--baseline heuristic-nofinishers`: 53 of 96, 55.2% (45.3–64.8), Elo +36
(−33 to +106); deal pairs won both ways 5 to 0, 43 split. Against the
pin, `--seeds 24`: 72 of 144, 50.0% (41.9–58.1), as develop's 72 on the
same deals; the suite 230 of 247, the pin 204. Sanguine Bond is still
priced as a bare enchantment.

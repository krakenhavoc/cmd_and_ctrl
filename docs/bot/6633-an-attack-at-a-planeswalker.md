# An attack at a planeswalker (#6633, S75)

The enumerator offers an attack at every planeswalker an opponent
controls (CR 508.1b), but the attack price read the seat it hit and
skipped every other target, so the bot never attacked a planeswalker. A
2/2 that nothing could block went at a player on 41 rather than at a
Teferi, Master of Time on 1 loyalty (`judged-9dcccd09-726-s3`).

With `Config.AttackPlaneswalkers` (on, `attack_walker.go`) an attack at
an opponent's planeswalker is priced as burn at one is
(`DamageByLethality`): the share of its loyalty the attacker removes
(CR 120.3c), all of it at or above its loyalty (CR 704.5i), of the
planeswalker's board value, times `RemovalConfidence` and the leader's
boost. Power already declared at the same planeswalker counts first, so
a second attacker adds only what is left. The walker's controller
defends it (CR 506.2): its best block keeps the loyalty and kills what
it can, and the price is the removal less that block. The reserve at
low life, the attack tax and the value of the attacker at home apply as
to a seat. While the swing kills the walker's controller, the seat is
attacked and its walker is not. `BaselineConfig()` turns it off;
`heuristic-nowalkerattacks` seats today's heuristic without it. The
measurement is in
[the measurement](../bot-measurements/6633-attacks-at-a-planeswalker.md).

## A hit trigger needs a player (#7351, judged34)

Combat damage to a planeswalker is not damage to a player (CR 120.3c),
so a creature's "deals combat damage to a player" trigger fires only on
a hit at a seat. The attack price counted the hit's damage alone, so
Yuriko, the Tiger's Shadow, with no blocker on either side, took 1 of
Nissa, Who Shakes the World's 8 loyalty rather than hitting the seat on
9 and firing its reveal and drain (`judged-02a5dffd-1664-s1`).

With `Config.AttackPricesHitTriggers` (on, `attack_hit_triggers.go`) an
attack at a player that connects (no blocker can stop it, or none
profits from the block) adds the attacker's hit triggers: a triggered
row that declares `fires: combat_damage_to_player` at one firing's
value (the engine-yield units, once per opponent with `per_opponent`),
and any other triggered row of a Ninja at a card, as ninjutsu's
`hitTriggers` reads it. An attack at a planeswalker is charged the most
those triggers would pay at an opponent it could attack instead, in
`walkerAttack`, so the near-ultimate attack (`urgentWalkerAttack`) pays
it too. `BaselineConfig()` turns it off; `heuristic-hitblind` seats
today's heuristic without it. The measurement is in
[the measurement](../bot-measurements/3615-judged-positions-judged34.md#a-hit-trigger-needs-a-player-7351).

With `Config.AttackWalkerGangs` (on, `attack_walker_gang.go`, #7332),
attackers at one planeswalker are priced together. Priced one at a
time, a single blocker turned every attacker away, since a block keeps
that attacker's loyalty: judged32 (seed 610200, round 6) sent a token and
Smirking Spelljacker at a player while Elspeth, Storm Slayer sat on 3
behind one Atraxa, which can block only one of them. The defender can
block as many attackers at the walker as it has blockers to spare, and
it blocks the hardest hitters, so the power left over that reaches the
loyalty kills it. An attacker that completes such a kill, or starts one
that other creatures offered an attack there can finish, is priced at
its even share of the kill less what those blocks gain the defender
beyond the loyalty. Power already sent counts against the loyalty only
past those blocks, so the second attacker does not read the walker as
dead. Such a gang, and the attacker that finishes one already started,
is sent before an attrition plan, which prices only seats: judged32's
window had sent the whole attack at heuristic2 for a three-exchange race.
A race inside two turns still comes first, and a walker that one
attacker kills alone with no blocker to spare for it is left to the
ordinary price (judged20's flier at Tezzeret on 1, not Morska and a
partner). `judged-7e1bb3a6-962-s1` now passes. `BaselineConfig()` turns
it off; `heuristic-walkersolo` seats today's heuristic without it.

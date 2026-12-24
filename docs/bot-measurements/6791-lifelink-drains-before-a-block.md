# Lifelink drains before a block (#6791, S75)

`Config.BlockLifeGainDrains` (`block_drains.go`; `heuristic-noblockdrains`
turns it off). Before a block calls a combat survivable, each opposing
triggered row that declares `fires: life_gain` and
`lose_life_each_opponent` N takes N from the bot for each life-gain event
its controller's attackers make: one per attacking lifelink creature with
power, two with double strike, blocked or not. Marauding Blight-Priest's
row now declares that purpose. At #6791's Dn-9027 the Blight-Priest turned
the Vampires' lifelink into a drain the block solver never counted.
`TestABlockCountsTheAttackersLifelinkDrains`: at 16 life against three 2/2
lifelink tokens, the Bears block with the Blight-Priest on the attacking
side, and they do not block without it or with the switch off.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-noblockdrains`, wide table A (with mardu-vampires) | 70000–70015 | 32 | 16 / 16, 50.0% (33.6–66.4), Elo +0 | 0 / 0, 16 split |
| head to head, mardu-vampires with mono-white-weenie, mono-green-stompy and boros-voltron | 71000–71011 | 24 | 12 / 12, 50.0% (31.4–68.6), Elo +0 | 0 / 0, 12 split |
| `boteval strength` against the pin, curated, this change | 1000–1007 | 48 | 34 / 14, 70.8% (56.8–81.8), Elo +154 | 10 / 0, 14 split |
| the same deals, develop `2908e671d` against the pin | 1000–1007 | 48 | 34 / 14, every game the same winner and turn | |
| strength suite | | 1036 positions | 901, as develop (no new miss) | |

The rule needs lifelink attackers and a drain row on the same side, which
these deals rarely deal, so it is neutral in games. It is kept for the
combat it no longer calls survivable.

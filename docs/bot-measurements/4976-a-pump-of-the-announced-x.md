# A pump of the announced X (#4976, S75)

Tyvar's Stand, Hatred and Mishra's Command's last bullet now declare that
their +X/+X or +X/+0 is the announced X (`pump_power_is_x`,
`pump_toughness_is_x`), and so do Primal Might, Bionic Blow, Kessig Wolf
Run, Martyr of Spores, Secluded Starforge and Tovolar's back face.
`PriceXPumps` reads the move's X into the pump, so Tyvar's Stand at X=3 on
an attacker before blocks is priced as a printed +3/+3 with hexproof and
indestructible, and charges Hatred's X life
([bot.md](../bot.md), [ADR 0126](../decisions/0126-bots-that-play-their-decks.md)'s
amendment for #4976). It **ships off**: the arena below found no gain.
`heuristic-xpumps` seats today's heuristic with it on. The position tests
(`heuristic/pump_x_test.go`) and the real-engine Hatred test
(`aiseat/hatred_x_bot_test.go`) hold the price itself.

No curated deck holds these cards, so the runs use the synthetic
`--decks xpumps-battle`: BattleDeck in red and green with four Tyvar's
Stand, four Mishra's Command, two Primal Might, two Kessig Wolf Runs and
ten Forests in place of eight Bears, four Ogres and ten Mountains. All
four seats, rotation and lockstep, on develop `ee606a09` plus #4976, on
2026-11-05 UTC. Every game ended with a winner and none stalled.

First, curated-arena.sh's shape (16 games, seeds 1000–1015) with all four
seats on one policy, and decision logs. "Taken" counts decision windows
that cast or activated the card, out of the windows that offered it.

| | price on | price off (today) |
|---|---|---|
| mean turns | 14.3 | 16.7 |
| Tyvar's Stand | 56 of 1714, all in the first main phase | 39 of 3942: 35 first main, 4 declare attackers |
| Kessig Wolf Run's pump | 35 of 745: 34 first main, 1 declare blockers | 43 of 1409: 35 declare attackers, 7 declare blockers, 1 first main |
| Primal Might | 40 of 60 | 46 of 76 |
| Mishra's Command | 74 of 92 (the pump bullet in 5) | 82 of 99 (the pump bullet in 1) |

With the price on, the pump is worth the attack it adds before attackers
are declared, so it clears the bar in the first main phase and is cast
there, before the bot knows which attackers are blocked. With it off the
same cards wait for combat, where `CombatGrant` and the keywords price
them. The games are shorter with the price on.

Then one head-to-head: two seats with the price on against two without,
seeds 2000–2047 (48 games). The four-seat null rate is 25%.

| Policy | Wins / 96 seat-games | 95% CI |
|---|---|---|
| price on (`heuristic-xpumps`) | 23, 24.0% | 16.5–33.4% |
| price off (today's `heuristic`) | 25, 26.0% | 18.3–35.6% |

Two seats of one policy share a game, so these trials are not
independent and the intervals are conservative. The difference is noise,
and there is no evidence the price helps, so the switch stays off. A
price that keeps the pump for combat when the attack does not need it to
be declared, or that compares the main-phase cast with the same cast
after blocks, is the next thing to measure before turning it on. The
package tests passed. Reports and decision logs stayed on the authoring
machine.

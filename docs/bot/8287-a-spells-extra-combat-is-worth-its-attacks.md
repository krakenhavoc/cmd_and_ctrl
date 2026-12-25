# A spell's extra combat is worth its attacks (#8287, S75)

A purpose's `extra_combat` was priced only on exert's rider (`secondCombat`),
so Resurgence and Overpowering Attack were cast at the instant/sorcery proxy
or `SpellFloor` (+1.20) whatever the board. A vanilla 4/4 (+4.02) went first
with three 4/4s ready and an opponent on 24, where Resurgence's two vigilant
swings were lethal. Who attacks in the added combat depends on the card, so
the card declares it (`extra_combat_attackers`):

- `attacked`: the creatures that attacked this turn, untapped by the spell.
  That covers Overpowering Attack, Fury of the Horde, Own the Day and Waves
  of Aggression. Before the turn's first combat nothing has attacked, so the
  spell is worth nothing and waits for the postcombat main. Cast first, it
  untaps nothing, and the creatures that attack in the added combat are
  tapped for the turn's own.
- `vigilant`: the bot's untapped creatures, given vigilance (Resurgence).
  Each one that can attack gets one attack more.

With `Config.PriceExtraCombatCasts` (`extra_combat_cast.go`) such a cast in a
main phase of the bot's own turn is worth those attacks as the attack planner
prices them (`attackValue`, the attacker untapped), at the opponent where
they are worth most. It also gets `LethalBonus` when the power that gets past
that seat's untapped blockers reaches its life only because of the added
swings: before combat the turn's own swing comes first. The price replaces
the proxy and gets no floor. Seize the Day (one target), Full Throttle
(untaps at each combat), Aggravated Assault's and Sokenzan's activations and
the creature triggers (Hellkite Charger, Moraug, Port Razer) declare nothing
yet and keep the proxy. `BaselineConfig()` turns it off;
`heuristic-without:PriceExtraCombatCasts` seats today's heuristic without it.

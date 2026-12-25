# An untap of target lands nets what it nets (#7134, S75)

Magus of the Candelabra's "{X}, {T}: Untap X target lands" declares no
purpose, so its opposing land picks were priced as removal: lands7's
audit (seed 143003, m3c precon table, round 7) had it pay six to untap
six lands that were already untapped, five of them the opponents', at
+8.24 over a castable Mana Reflection. With `Config.PriceLandUntaps` (on,
`untap_lands.go`) a row whose whole text untaps target lands is priced
like #2500's self-untap: the bot's tapped lands come back as their mana,
its untapped ones give back at most the row's own cost (they are chosen
before it is paid), and an opponent's tapped land is mana for that
opponent. A row that nets no mana scores below passing; one that nets
mana keeps the flat `ActivateBase`. `BaselineConfig()` turns it off;
`heuristic-landuntapsasremoval` seats today's heuristic without it.

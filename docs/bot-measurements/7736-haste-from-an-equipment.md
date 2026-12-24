# Haste from an Equipment in the kill search (#7736)

`Config.KillEquipsHaste` (`server/internal/aiseat/heuristic/lethal_equip_haste.go`).
With it on, the kill search (`lethal_search.go`) treats a haste Equipment as
a piece. Cast from hand, it costs its cast plus one equip (the card's new
projected `equip_cost`). An equip on offer counts too. Either one hastes the
biggest creature that cannot attack yet. A creature the line casts joins at
the size its entry counters make it: `creature_entry_counters`, then
`entering_counters`, each placement grown by the new `extra_plus_one_counters`
(Kami of Whispered Hopes declares 1). Off is `heuristic-without:KillEquipsHaste`.

## The window

`judged-bbcc57bb-1742-s3`: the bot casts Kami, then Swiftfoot Boots, then
equips the Kami. The 5/5 attacks beside Grumgully for exactly heuristic00's 9.
The frozen view predates both declarations, so the position stays in
`known-misses.txt`. `suite/issue7736_test.go` stamps the two purposes, and
nothing else, onto the two hand cards. With them the position passes, and it
misses with the switch off.

## Games

All games: develop `8e287ec66` (roll-up 63), lockstep, rotation, both seatings,
turn budget 40. Decks are dealt from the `work/s82-cards` dump, with its 35
`reversible_card` printings flattened.

| run | tables | seeds | games | current wins | share | 95% CI | pairs won both / split |
|---|---|---|---:|---:|---:|---|---|
| head to head, switch on vs off | blc precons; mkc precons (blc-animated-army and mkc-deadly-disguise hold Boots and Greaves) | 7736000–7736031 | 128 | 64 | 50.0% | 41.5–58.5% | 0 / 64 |
| head to head, switch on vs off, on develop `e243a22fb` (roll-up 64) | wide (every deck holds a haste Equipment) | 7736100–7736115 | 64 | 34 | 53.1% | 41.1–64.8% | 2 (both the switch's) / 30 |
| `boteval strength --seeds 8` vs the pin, develop | curated | 1000–1007 | 48 | 32 | 66.7% | 52.5–78.3% | 16 / 8 |
| `boteval strength --seeds 8` vs the pin, this branch | curated | 1000–1007 | 48 | 33 | 68.8% | 54.7–80.1% | 17 / 7 |

On the precon tables the head to head is a mirror: every deal was split, so
the switch changed no game there. On the wide tables it won two deals in both
seatings and lost none that way. Against the pin, 47 of 48 games had the same
winner on the same turn as develop. The one that changed is table 2, seed
1005, swapped: develop lost it on turn 14 (mono-blue-artifacts won), and with
the switch gruul-counters won it on turn 12.

The strength suite is 2362 / 2752 on both develop and the branch (pin 821),
with no new miss.

## Why it is kept

None of these differences is beyond noise. A kill that needs an Equipment's
haste is rare. The change removes a clearly wrong decision in the judged
window and loses no game or suite position. Where it changed a deal, the
switch's side won it.

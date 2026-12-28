# Aetherstorm Roc taps what can block (#7627, bot237)

bot237 (#3615, round 11 A) measured Aetherstorm Roc's attack trigger, which now
declares its tap (`TargetPurpose.Taps` on a `TargetsFrom` row), together with
`Config.FreeTapNeedsBlock` (`server/internal/aiseat/heuristic/tap_entries.go`).
[The rules](../bot/7627-a-tap-goes-where-it-stops-something.md#aetherstorm-roc-and-a-free-tap-after-attacks-bot237).
Before this change the Roc's pick fell to the removal price, so it tapped
creatures that were already tapped (bot170's `judged-d050f021-1135-s0`: a tapped
Valgavoth).

Every run was lockstep with rotation, turn budget 40, on the `work/s82-cards`
dump with its 35 `reversible_card` printings flattened. The branch was
`3a2a1b63b`, on develop `f4e4bc1b9`.

| measurement | result |
|---|---|
| Roc attack picks, logged four-seat games (`boteval arena`, four heuristic seats, `m3c-creative-energy, m3c-tricky-terrain, m3c-creative-energy, m3c-eldrazi-incursion`, decision log `all`, seeds 2372000–007 and 2372100–123, 32 games per side) | Picks that passed over an untapped creature able to block one of the bot's attackers at that seat: develop 8 of 32, branch 4 of 31. I checked the branch's four by hand. In three, the useful creature had already been taken by another of the bot's Roc triggers in the same combat (priced −0.5, "a pick its own item already takes"). The fourth is a no-target pick over a face-down creature, which develop makes too. On develop the misses priced a tapped pick as removal: an already-tapped Ulamog's Nullifier at +5.20 over Azlask, and an already-tapped Aetherstorm Roc at +5.78 over an untapped Beast. The branch takes Azlask (+0.35) and the Beast (+25.39). |
| head to head, `boteval strength --current heuristic --baseline heuristic-without:PriceTapEntries` (the switch that reads the Roc's declaration), table `m3c-creative-energy, m3c-tricky-terrain, m3c-creative-energy, m3c-eldrazi-incursion`, seeds 2370000–015, both seatings, 32 games | 16 / 32, 50.0% (Wilson 33.6–66.4%), Elo +0. Deal pairs: 0 won by the branch's seats in both seatings, 0 by the baseline's, 16 split |
| head to head, `--baseline heuristic-without:FreeTapNeedsBlock`, the same table plus `m3c-creative-energy, m3c-graveyard-overdrive, m3c-creative-energy, m3c-tricky-terrain`, seeds 2370000–015, both seatings | 52 of the 64 games had been played when the run hit its time limit: 25 / 50 decided, 50.0% (36.6–63.4%), 2 draws, and all 26 deal pairs split |
| `boteval strength --tables curated --seeds 4` against the pin `7f9090ce8b6f`, seeds 2371000–003, 24 games | branch 17 / 24, 70.8% (50.8–85.1%), Elo +154, pairs 5 / 0 / 7 split. Develop `f4e4bc1b9` on the same deals played the same games, with the same winner on the same turn in each |
| strength suite | 2764 / 2958 on develop and on the branch, 0 new misses. The Roc window isn't a suite position, so the unit tests rebuild it |

The games are noise: one attack trigger's tap rarely decides a game. The change
is kept because it removes a clearly wrong pick, a tap of a creature that is
already tapped, with no game or suite regression.

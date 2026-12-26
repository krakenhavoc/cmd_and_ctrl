# Athreos coins a creature that can come back (#7627, bot185)

bot185 (#3615, round 11 A) measured `Config.CoinPickNeedsReturn`
(`server/internal/aiseat/heuristic/coin_pick.go`). Athreos, Shroud-Veiled's
end-step coin counter declares no purpose, so its pick fell to the plain
removal price. In `judged-64c0fcbe-2989-s2` the coin went on Kamber, the
Plunderer, an indestructible commander under Darksteel Mutation (4.62), over
an opposing Pitiless Plunderer that can die (3.67). The switch prices each
pick by the card the counter can bring back: nothing for a token, a
commander, an indestructible creature or one already coined; an opposing
creature's body; half of the bot's own. The pick is now Plunderer (3.40;
Kamber and the bot's own commander Aminatou 0).

Every run is lockstep with rotation, turn budget 40, on the `work/s82-cards`
dump with its `reversible_card` printings flattened. No curated deck plays
Athreos, so the head to head swaps Athreos in as orzhov-aristocrats'
commander, locally and uncommitted.

| measurement | result |
|---|---|
| head to head, `boteval strength --current heuristic --baseline heuristic-without:CoinPickNeedsReturn`, branch `9871268f2` (develop `aedf32e47`, roll-up 114), tables `orzhov-aristocrats (Athreos), golgari-reanimator, wubrg-dragons, mono-green-stompy` and `orzhov-aristocrats (Athreos), esper-control, mardu-vampires, gruul-counters`, seeds 185000–007, both seatings, 32 games | 18 / 32, 56.2% (Wilson 39.3–71.8%), Elo +44, deal pairs 2 / 0 / 14 split, 0 stalls |
| `boteval strength --tables curated --seeds 4` against the pin `7f9090ce8b6f`, seeds 185500–503, 24 games | branch 20 / 24, 83.3% (64.1–93.3%), Elo +280, pairs 8 / 0 / 4 split; develop `aedf32e47` on the same deals the same, with the same winner and turn in every game |
| strength suite | 2718 / 2915 on develop → 2719 / 2915 on the branch (pinned 895); `judged-64c0fcbe-2989-s2` leaves the known-miss ledger, 0 new misses |
| coin picks, six logged four-seat games per side (`boteval arena`, four seats of one policy, `orzhov-aristocrats (Athreos), esper-control, mardu-vampires, gruul-counters`, seeds 185700–705, decision log `all`) | a coin on a token, a commander, an indestructible or an already-coined creature: 9 of 20 with the switch off, 2 of 21 with it on. Both of those were forced, since no legal pick could come back |

The head to head is noise: one end-step pick a turn rarely decides a game.
The fix is kept because it removes a clearly wrong pick, a coin on a
creature that can't come back, with no game or suite regression.

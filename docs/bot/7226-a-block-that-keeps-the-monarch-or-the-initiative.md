# A block that keeps the monarch or the initiative (#7226, S75)

The other half of #7225: any combat damage to the bot while it holds the
monarch or the initiative hands the crown to the attacking player. The
block scorer priced only the exchange and the life, so the bot kept the
monarch in 4 of the 42 combats it was attacked in (seeds 310000–310015 on
#7225's audit table), passing at 36 life against one 4/4 token with a
token to chump it.

With `Config.BlockForCrown` (on, `crown_block.go`), a block that turns an
attacker at the bot from connecting to stopped (`blockConnects` falls to
0) is credited `Config.CrownCards` cards for each crown the bot holds,
when every other attacker that would still connect can get a blocker of
its own from the single blocks on offer that stop it (a bipartite
matching that leaves out the creatures this block uses). A trampler a
chump cannot stop, or two attackers against one blocker (seed 310013
turn 8), earn nothing: the crown goes anyway. Blocks are declared one at
a time, so each block of a set that keeps the crown is credited in its
own decision. A trade of a card for a token at a comfortable total is
still priced below the crown by `cardTradeCost` and stays a pass.
`BaselineConfig()` turns it off; `heuristic-crownunguarded` seats today's
heuristic with it off. The measurement is in
[the measurement](../bot-measurements/7226-blocks-that-keep-the-monarch.md).

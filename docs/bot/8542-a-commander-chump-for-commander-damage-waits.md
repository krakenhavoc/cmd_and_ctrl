# A commander chump for commander damage waits a turn (#8542, S75)

`Config.CommanderChumpWaits` (`block_cmdr_chump.go`), read in
`block_credits.go`'s `commanderSaved` from `combat.go`'s block scorer. Off:
`heuristic-without:CommanderChumpWaits`.

**What was wrong.** #6796's `commanderSaved` prices the damage a block saves
from an attacking commander on that commander's own track. It uses the
desperate price once the hit would leave `BlockChumpLife` or less of the
track. Life has many threats, but the track has only one: this commander's
next hit. Without trample, a chump stops all of that hit, so a chump next
turn saves as much as a chump now. When the blocker is the bot's own
commander, chumping now also costs a turn of the commander, its tax and
whatever it carries. In judged96's seed 9610104 (round 5), `boros-voltron`
was at 27 life with 9 of 21 commander damage from a 9/9 Bello, Bard of the
Brambles without trample. It chumped with Aurelia, the Law Above
(`block for commander damage (+7.20)`), while it held Sword of Feast and
Famine (protection from green) and Generous Gift.

**What it does now.** Such a block gets no commander-damage price and is
priced on the life it saves, like any other block. That needs all of these:
the blocker is the bot's own commander and the attack kills it; the attacker
is a commander without trample and the block doesn't kill it; and the hit
doesn't finish the track this combat. The track's life curve was tried
first, but it is no help: at 3 points left it is as steep as the desperate
price. In the Bello window the bot takes the 9.

**Unchanged.** A chump by any other creature, a hit that finishes the track
this combat, a trampling commander, a block that kills the attacker, and a
commander that survives its block are all priced as before. A trampler stays
on the desperate price because each chump lets all but the blocker's
toughness through, so chumping now and again next turn can keep the seat
alive longer than one chump later.

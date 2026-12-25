# A race sends an attacker that forces a block it survives (#7413, S75)

`Config.RaceSendsForcingExtras` (`race_forcing_extra.go`). After a
committed race or attrition plan has declared its swing, and no free extra
(`race_free_extra.go`) is on offer, the bot also attacks the plan's seat
with a creature outside the swing when three things hold. The swing's
damage now plus the creature's own reaches the seat's life, so the seat
must block it or die. No creature there kills it in a block
(`blockerDies`, which reads first strike). And the creatures there that
could block it deal less than its toughness together. The reserve it
leaves is priced as one block: the bot's life must stay above the plan's
crack-back plus the biggest power among its opponents' creatures.

In #3615 judged47 (`judged-0bdd883b-895-s3`) Seacoast Drake raced a seat
on 2 with no flier, and Fire-Field Ogre (4/2 first strike) stayed home.
The seat's only blocker, Ancient Hydra 5/1, dies to the Ogre's
first-strike damage before it deals any, so the Ogre's attack is the kill
or the Hydra. With the switch on it attacks. `BaselineConfig()` turns it
off, and `heuristic-racekeepsforcers` seats today's heuristic without it.

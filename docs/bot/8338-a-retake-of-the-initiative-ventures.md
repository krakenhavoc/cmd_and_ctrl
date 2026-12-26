# A retake of the initiative ventures into Undercity (#8338, S75)

`Config.PriceInitiativeRetakes` (`initiative_retake.go`, in `config_attack.go`;
off in `BaselineConfig` and as `heuristic-without:PriceInitiativeRetakes`).

**What was wrong.** A player who already has the initiative and takes it again
gets no second designation, but "whenever a player takes the initiative, that
player ventures into Undercity" still triggers (CR 726.5). #8332's
`crownCastValue` and #8338's `initiativeTakeValue` price a take at `CrownCards`
cards while the bot doesn't hold the initiative and at nothing while it does. So
the holder's Undermountain Adventurer was a bare 3/4, Explore the Underdark only
its two lands, and Dungeoneer's Pack's row left the venture out.

**What it does now.** With the switch on, a take by the holder is worth one
venture at `VentureWeight` of the room it enters, read where the two existing
prices read the take. The room is chosen the way `venture_value.go` prices a
declared venture. A marker in a dungeon advances there (a venture into Undercity
still moves it along in whatever dungeon the bot is in), and with no dungeon, or
from a bottommost room, the venture enters Undercity.
`nextVentureValueInto(into)` is `nextVentureValue` with that dungeon named. A bot
without the initiative is priced as before, since the crown price is already the
take.

`initiative_retake_test.go` pins it. Holding the initiative, Explore the Underdark
and Undermountain Adventurer are each worth more with the switch on. Without the
initiative, or with an opponent holding it, they are worth the same. In Undercity's
Forge the retake is worth more than entering at the Secret Entrance. #8338's two
holder tests hold the switch off.

Measured in [../bot-measurements/8338-a-retake-of-the-initiative-ventures.md](../bot-measurements/8338-a-retake-of-the-initiative-ventures.md).

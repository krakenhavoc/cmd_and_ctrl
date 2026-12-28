# A planar die priced by the plane's chaos (#8337, S75)

The heuristic took the free planar die at a flat price under every plane, and
kept a chaos over a blank as if every chaos were its own gain. In bot139's 24
Planechase games it rolled the free die 13 times under Academy at Tolaria West,
whose chaos discards its controller's hand, and 5 under Astral Arena, whose
chaos deals 2 damage to each creature.

- **On the wire.** A plane's chaos ability now says so: `ability_rows[i].chaos`
  (`game.AbilityRow.Chaos`) is true on the triggered row that the planar die's
  chaos face, or a resolving "chaos ensues", triggers. The server reads it off
  the events the row watches (`game.IsChaosEnsuesRow`), so no card declares it.
  200 rows in the catalog carry it.
- **The price.** With `Config.PriceChaosRows` (`chaos_price.go`), a chaos row
  is priced from what it says. A declared sweep (Astral Arena, Crime Scene, The
  Western Cloud) costs what `sweepCostBy` says, with the planar controller as
  its caster: it helps the bot when the opponents' boards lose more. Academy's
  "discard your hand" costs `Weights.Hand` for each card in the bot's hand. Every
  other chaos row is unread and worth 0, as before. A roll is worth a sixth of
  that.
- **Who reads it.** The free roll is the flat price plus that sixth, so it is
  skipped under Academy with four cards in hand, or under Astral Arena with only
  the bot's creatures out, and taken otherwise. #8328's paid roll with spare
  mana reads the same price in place of its two fixed gates, so it now rolls
  under Astral Arena when only an opponent has creatures. `PriceDiceIgnore`
  ignores a chaos that costs the bot before a blank or a planeswalk.

- **The Pit's edict** (bot240, `Config.PriceChaosEdicts`, `chaos_edict.go`).
  The Pit's chaos, "each player sacrifices a nonartifact creature", is a row
  that declares only that it removes, with no target, as Merciless
  Executioner's enters trigger does. It is read off its label with
  `enter_edict.go`'s parser (which now reads "nonartifact"): each live opponent
  gives up its cheapest creature that qualifies, the bot its own (and, with
  `TeamLosses`, each teammate its own), each priced as a body. So the free roll
  is skipped when the bot's creatures are the only ones the edict can take.
  `heuristic-without:PriceChaosEdicts` turns it off.

Not priced: the planeswalk face, which gives up the face-up plane's static
abilities. Whether to price those is an owner question on #8337. Chaos rows that
declare nothing (Kessig, Llanowar, Strixhaven Rivalry, Hotel of Fears) stay at 0
until they declare a purpose. The other sacrificing chaos rows (Hotel of Fears,
Kharasha Foothills, Tember City, The Wilds) pick, target or exempt a player,
which a label read can't price faithfully.

`BaselineConfig()` and `heuristic-without:PriceChaosRows` turn it off. The games
are in
[8337-a-planar-die-priced-by-the-planes-chaos](../bot-measurements/8337-a-planar-die-priced-by-the-planes-chaos.md).

# Token doublers, first-main triggers and enters steals (#7654, S75)

Three judged windows were missed because a card said nothing about what it
does. Each has a new purpose declaration ([protocol.md](../protocol.md)) and a
switch that prices it. `BaselineConfig()` turns all three off, and
`heuristic-without:<switch>` seats the bot without one.

- `Config.PriceTokenDoublers` (`token_doubling.go`): a card that declares
  `doubles_tokens` (Parallel Lives) is worth the tokens the bot expects to make
  over the next two turns. They come from its landfall and creature-enter
  rows, its rows that say how often they fire, and one token maker a turn from
  hand that its mana sources pay for. Tokens from activated rows, deaths and
  counts are left out. With no token expected it adds nothing, and each
  doubler already out doubles it. Felidar Retreat now declares its Cat Beast.
- `Config.PriceFirstMainRows` (`first_main_rows.go`): a row that declares
  `fires: your_first_main` (Black Market Connections, Four Knocks) is an engine
  row that fires on each of the next two turns, less its
  `controller_loses_life` over both. It is never worth less than nothing, since
  the Connections let their controller choose fewer bullets.
- `Config.PriceUpkeepLifeRows` (`upkeep_row_life.go`, #8168): a `your_upkeep`
  row that declares `controller_loses_life` (Phyrexian Arena) is an engine row
  over the same two turns, less that life on `LifeCostValue`'s curve, and never
  worth less than nothing. Off, such a row yields nothing, as before Arena
  declared it. The Indomitable and Bident of Thassa now declare their
  `combat_damage_to_player` draw.
- `Config.PriceEnterSteals` (`enter_steal.go`): a permanent whose enters trigger
  takes a target (`enters_steals`; Thieving Skydiver only when kicked, up to
  mana value X) is worth the best opposing pick, as removal and as the bot's own
  permanent, with the ramp a mana source brings. Hexproof, shroud and a ward it
  can't pay after the cast leave a target out.

The Skydiver's kicker was offered at one X, the most the mana pays for, until
[#8259](8259-a-steal-bounded-by-x-is-cast-for-the-x-it-needs.md).
[Measurement](../bot-measurements/7654-three-declarations.md).

Bloodletter of Aclazotz ("if an opponent would lose life during your turn,
they lose twice that much life instead") is a replacement on life loss, not
on damage, so it declared nothing (#7841, data69: a seat at 30 took 26 from
13 unblocked, and the attacker read 16 power at 27 life as a two-turn race).
It now declares a `damage_bonus` of `times` 2 with the new
`opponents_life_on_own_turn` (additive). With `Config.OwnTurnLifeDoublers`
(`life_amps.go`), `ampsOf` hands such a bonus out only in its controller's
turn: the kill search's burn and each-opponent damage, the attack's pings
and the cast price count it then. It never makes damage to a permanent
bigger. The attackers' power, an attack trigger's sweep and the bot's
blockers skip it, and `lethalCombatWith` doubles what connects with the
defending player after blocks and trample are read. The defending seat's
own block still reads no opponent's amplifier but Uncivil Unrest's (see
above). `heuristic-without:OwnTurnLifeDoublers` in the arena.

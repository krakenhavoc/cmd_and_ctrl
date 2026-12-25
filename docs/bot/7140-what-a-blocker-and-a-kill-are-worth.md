# What a blocker and a kill are worth (#7140, S75)

Three facts the block price left out, each its own switch, all on:

- **An attacker that dies into tokens** (`Config.BlockPricesDeathTokens`,
  `block_kill_tokens.go`). A kill of an attacker with a dies row was paid
  less one card, whatever the row makes. A 4/4 token already held Wurmcoil
  Engine, and the bot added Kynaios and Tiro of Meletis to finish it:
  deathtouch kills the commander and Wurmcoil leaves two 3/3 Wurms. The
  kill now gives back the declared creature tokens (`selfDiesTokens`),
  when they are worth more than the card, times one plus the attacking
  player's death doublers.
- **A clamped blocker's death** (`Config.BlockReadsClampDeaths`,
  `block_clamp_deaths.go`). A creature that dies wearing the bot's
  Skullclamp (`clampRows`) draws, so the block is paid those cards. Each
  opposing per-draw punisher (`drawPunish`, one the block kills left out)
  takes its life from what the combat leaves, and draws that would kill
  the bot cost `shieldLethalSave`. At 6 facing 6, the double block that
  went to 2 with Yuriko clamped lost the last 2 to Fate Unraveler. Fate
  Unraveler and Underworld Dreams now declare that row (`Fires:
  opponent_draw`, `DrawerLosesLife: 1`), as Sheoldred and Nekusar do.
- **My sweeper next turn** (`Config.BlockBeforeOwnSweep`,
  `block_own_sweep.go`). When the bot's turn is next, and a sweeper in its
  hand is payable from its untapped mana and worth casting on this board,
  a creature the sweep takes counts for a quarter of itself, as the
  blocker lost and as the attacker killed. With Supreme Verdict in hand
  the bot's Rabbit now stops a 4/4 and not a 1/1. Not at a desperate
  total, or when the next attack is lethal. A sweep that kills also pays
  the bot's death payoffs then, so what a swept blocker's death earns is
  cut to the same quarter (`Config.BlockSweepPaysDeaths`, #7639,
  `block_sweep_deaths.go`). At full price, Blood Artist's drain made losing
  a Vampire token free, and it tied with Pawn of Ulamog, which kills the
  same 1/1 and lives. An exiling or bouncing sweep pays nothing, and the
  credit stays whole.

`BaselineConfig()` turns them all off. `heuristic-deathtokensfree`,
`heuristic-clampdeathblind` and `heuristic-blocksweepblind` seat today's
heuristic without each.

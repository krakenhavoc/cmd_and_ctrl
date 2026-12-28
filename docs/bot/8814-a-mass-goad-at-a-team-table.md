# A mass goad at a team table (#8814)

**`Config.TeamMassGoad`** (`aiseat/heuristic/team_mass_goad.go`; without it:
`heuristic-without:TeamMassGoad`) carries
[TeamAware](8521-the-teammate.md) to the price of a mass goad: Disrupt Decorum,
Fast Forward, Taunt from the Rampart and Kardur, Doomscourge's enters trigger. It
applies at every table where the bot has a teammate on the wire: Two-Headed Giant,
Emperor and Archenemy.

`massGoadValue` (`mass_goad.go`, #7154) prices each opposing creature it goads at
two shares. The first is the tap share: a creature without vigilance that must
attack is still tapped on the bot's next turn. The second applies while its
controller has another live opponent: the same share again, for the attack it
turns away from the bot. At a team table every other opponent of that controller
is the bot's teammate (CR 102.3). So the attack goes from the bot onto its own
team, which gains the team nothing.

judged109 caught it at an Emperor table (seed 10900001, round 7). The bot was team
1's emperor and had deployed every creature it had. It cast Taunt from the Rampart
at +66.84, against 6.27 for the next move. Its general on 7 life was the only
player the other team's general could reach (range of influence 1, CR 801, 809),
and that general's whole army came at it that turn.

With the switch on, at a table where the bot has a teammate:

- **A teammate's creature isn't goaded.** "Goad all creatures you don't control"
  makes it attack too, and that's no gain.
- **A creature whose controller can attack someone off the bot's team** keeps both
  shares, as at a free-for-all table.
- **A creature whose controller can attack only the bot's teammates** (the bot
  aside) keeps the tap share alone. Its power counts against each teammate it can
  reach. When that power is at least a teammate's life, the cast is priced as the
  heads-up forced attack is (`idleForcedAttack`, below passing).
- **A creature whose controller can attack only the bot** is read as heads-up
  (`goad_heads_up.go`): the tap share only for an attack the bot holds, and its
  power against the bot's life.

Who a controller can attack means its live opponents inside its range of influence
(CR 801.2), counted along the seats of the players still in the game. At a table
with no limited range, it's every live opponent.

In the recorded window the bot now holds up Unexplained Absence for the other
team's turn (+8.13), over Anya, Merciless Angel (+6.27).

The games that measured it are in
[8814-a-mass-goad-at-a-team-table.md](../bot-measurements/8814-a-mass-goad-at-a-team-table.md).

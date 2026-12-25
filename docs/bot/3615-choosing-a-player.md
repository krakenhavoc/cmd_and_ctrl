# Choosing a player (#3615, S75)

`Config.PricePlayerChoices` answers a "choose a player / an opponent"
option pick by what the card says the rest of it does to the seat
chosen (`choose_player.go`, the prompt's `control_purpose`, set from
`effects.ChoosePlayer.Purpose`):

- a **harm** (Myrkul's Edict, The Mighty Will Fall, Triarch Stalker's
  menace against the chosen opponent) goes to the opponent the threat
  model reads as closest to winning, and never to the bot;
- a **benefit** (Wishclaw Talisman, the Masteries' "an opponent", the
  Offerings, Stadium Vendors) goes to the bot when the card lets it
  choose itself, otherwise to the opponent furthest from winning.

Before it, every seat scored the same and the bot took the enumerator's
first, the opponent with the most life, whoever was winning. A prompt
with no purpose (an opponent who separates piles), a ballot (`vote.go`)
and a choice made for another player's effect keep their old answers.
`heuristic-noplayerchoices` turns it off in the arena; `BaselineConfig`
leaves it off.

A ballot over players gets the same read with `Config.VotePlayersByThreat`
(`vote_players.go`, #7774). Mob Verdict's hints rate every opponent of
the caster alike, and an opponent's every option except the caster, so
the vote went to the first seat offered. Every bot at the table piled
onto the lowest seat it could, whoever led (seed 7951204 round 11: the
caster voted its damage onto a 32-power board beside a 52-power one).
Now a tie between options leans towards the opponent the threat model
reads as closest to winning. The lean is ranked and stays under half a
hint step, so an opponent still never votes for the caster.
`heuristic-without:VotePlayersByThreat`; `BaselineConfig` leaves it off.

The as-enters form (CR 614.12, `effects.ChoosePlayerAsEnters`) asked
with no purpose until #7471, and its seat list is in life order with the
controller on it, so the bot named itself for Sawhorn Nemesis whenever
it led on life. The five cards whose pool is every player (Sawhorn
Nemesis, Stuffy Doll, Saskia the Unyielding, True-Name Nemesis, Sewer
Nemesis) now ask through `effects.ChoosePlayerAsEntersFor` with
`game.ControlForHarm`, so the same switch prices them.

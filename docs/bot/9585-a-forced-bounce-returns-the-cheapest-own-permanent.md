# A forced bounce returns the bot's cheapest permanent (#9585)

**`Config.BounceTriggerSparesOwn`** (`aiseat/heuristic/bounce_trigger_own.go`, the
switch in `config_choices.go`; without it: `heuristic-without:BounceTriggerSparesOwn`).
The measurement is in
[../bot-measurements/9585-a-forced-bounce-returns-the-cheapest-own-permanent.md](../bot-measurements/9585-a-forced-bounce-returns-the-cheapest-own-permanent.md).

A trigger's target is chosen as it goes on the stack (CR 603.3d), and a
mandatory target has to be chosen even when every legal one belongs to the
bot. Damage, destroy, exile and -1/-1 picks already priced that loss
(`trigger_targets.go`, `destroy_targets.go`,
[#8643](8643-the-teammates-permanents-under-the-bots-own-triggers.md),
`shrink_picks.go`), but a bounce didn't. Man-o'-War's and Mist Raven's "return
target creature to its owner's hand" declare no purpose, so the pick fell to
`targetsValue`. There every permanent of the bot's is the flat
`OwnPermanentTarget` (+0.40), and the first one listed went. With no opposing
creature, that was the bot's own commander. In a measured game (seed 9585013,
turn 3) the switch-off seat's Man-o'-War returned Veyran, Voice of Duality, its
own commander, at +0.40.

With the switch on:

- **The pick.** When a bounce trigger's pick is the bot's own permanent or
  its teammate's, it costs what the bounce takes. A token leaves play for good
  (CR 111.7, 704.5d), and so costs its whole worth; so does a land, which costs
  the land drop that replays it. Any other card costs the mana to cast it again
  (`SpellPerMana` × mana value), the counters it loses, and one turn of its
  attack (`DamageToOpponent` × power). That cost is capped at what losing the
  permanent would cost, read on the untapped, unsick body. So the cheapest
  permanent goes back, and an opponent's permanent keeps its old price and
  beats all of them. Reading the bouncer that has just entered as unsick
  matters: it costs its own recast too, so the bot doesn't return it and cast
  it again for as long as its mana lasts.
- **The cast.** If the enters bounce can take only the bot's own (or the
  teammate's) permanents, the cast is charged the cheapest of those bounces
  (`forcedOwnBounceCost`, beside #8643's `forcedOwnExileCost` in `fuel.go`).
  Man-o'-War cast onto a board with no opposing creature dropped from +1.95
  (the bare 2/2) to +1.05, because the one-mana Elf goes back to hand.

Which triggers count is read from the trigger's text (`bounceOnlyLabel`). The
text must return a target to its owner's hand. "You control" is left alone:
Kor Skyfisher's bounce is printed to aim at one's own permanents. So is
anything that mentions a graveyard, a library, the battlefield or a card. On
the cast side, "up to" and an opponent-only target are left alone too.

Left over: a cast whose enters destroy or -1/-1 counters can only hit the bot's
own creatures (Nekrataal, Skinrender) is still priced as a bare body. That's
#9594.

Tests: `heuristic/bounce_trigger_own_test.go` (a token is kept over a one-mana
Elf; Kor Skyfisher's text is no loss) and `botarena/bounce_trigger_own_test.go`.
The botarena test runs on the real engine with the catalog's Man-o'-War and Mist
Raven: they return the Elf rather than Atraxa, the 7-mana commander, and with
the switch off they return Atraxa. An opponent's Bears still go first, and the
cast is charged.

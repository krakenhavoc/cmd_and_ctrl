# The order of its own triggers (#6676, S75)

When several of the bot's triggers wait at once, the engine asks it to
order them (CR 603.3b) unless it can tell the order changes nothing
(#2884). The answer lists them in resolution order, first resolves
first. Until #6676 every ordering scored the same and the declared one
won, so Tatyova's landfall draw resolved before Temple of Mystery's
scry, and City of Brass's 1 damage before Y'shtola's 2 life.

`Config.OrderTriggers` (`trigger_order.go`) reads each trigger from its
label and its source's declared row purpose and prices an ordering by
the pairs it puts the right way round: a token or creature maker before
what counts the board or pumps the team; +1/+1 counters before what
reads power; a draw before a discard or "put a land from your hand"; a
scry or surveil before a draw; life gain before the bot's own life loss
(decisively when the loss would be lethal) and before a life-total
check; what kills before what counts the creatures that died this turn.
A batch it cannot read keeps the declared order. Placing a trigger an
opponent would want to respond to is not priced.
`heuristic-notriggerorder` turns it off in the arena; `BaselineConfig`
leaves it off. The rules live in `protocol/trigger_order_suggest.go`
(#6689), where the view also uses them to pre-sort a player's
trigger-order prompt (`trigger_order_suggested`), so a player's default
is the order the bot would pick. An ability the printed clause quotes (a
token's, in its reminder text) is not read as the trigger's own, so an
investigate is no draw and a Food maker no life gain (#6751). A count of
cards in a graveyard or of what the trigger itself destroyed is no board
count, "for each attacking creature" is one, and a count of creatures
puts only creature makers first (#6799). "Each player draws" is the
controller's draw too, connive is a draw then a discard, and "a +1/+1
counter on each Vampire you control" puts a Vampire maker first (#6766,
three round-10 judged positions). A put from the hand onto the
battlefield ("a permanent card", "creature cards": Kodama of the East
Tree, Ghalta) is a creature maker and a hand reader a draw goes before,
"reveal the top card of your library and put it into your hand" is a
draw, and "Drakes you control each get +X/+X" is a team pump that puts
a Drake maker first (#6864, round-12 audit). +1/+1 counters go before
what proliferates them, doubles them or counts the creatures with one,
and evolve is a counter maker (#6863: Avenger of Zendikar before
Evolution Sage, Scurry Oak's evolve before Armorcraft Judge). A
proliferate goes before a doubling of +1/+1 counters, which then doubles
the counter it adds (#7095: Evolution Sage before Mossborn Hydra). A
batch of more than six triggers is not priced in every order: it is
improved by moving one trigger at a time to wherever the order's price
rises most, so a trigger no rule orders cannot block a move, as it did
when adjacent swaps left ten Cordial Vampire counters before Clavileño's
Vampire Demons (#7094). A trigger
that copies its controller's other triggered abilities (Ulalek, Fused
Atrocity) resolves before the ones it would copy (#6862). Energy a
trigger gives ("you get {E}{E}", Satya, Aetherflux Genius) goes before a
trigger that pays energy ("you may pay {E}{E}", Filigree Racer,
Aetherstorm Roc) or counts it ("the amount of {E} you have", Razorfield
Ripper); a delayed payment the trigger sets up is not read as its own
(#6942). An exile with a hit counter (Mari, the Killing Quill's, Etrata,
the Silencer's) goes before a trigger that removes one ("you may remove a
hit counter from a card that player owns in exile"), so the removal can
take a card that died in the same step (#7474). Mana or a mana token a
trigger gives its controller (a Treasure, Gold or Powerstone, an Eldrazi
Spawn or Scion, "add {R}") goes before their "you may pay {N}. If you do,
…" (Emperor Mihail II, Lifecrafter's Bestiary, Timothar, Baron of Bats),
so a tapped-out player can pay with it; a maker that pays mana itself, or
costs life before a payment that also takes life, keeps its place
(#7491). An untap
(Amulet of Vigor's "untap it") resolves before a bounce land's "return a
land you control to its owner's hand", so the land can be tapped for mana
before the return (#6962). A pump until end of turn ("it gets +2/+2")
resolves before what reads power, and a fight reads power, so Trail of
Mystery's +2/+2 comes before Temur War Shaman's fight (#6963). Neither
power rule moves a pair when the counter or pump lands only on its own
source and the other trigger reads only its own source's power, from a
different source (Valgavoth's counter and Gleeful Arsonist's damage,
Marauding Raptor's +2/+0 and Apex Altisaur's fight): either order does
the same there; "tokens equal to this creature's power" (Jacked Rabbit)
is such a read too (#7158). A counter on "it", the creature that entered, or a team
pump still goes first (#7045). A mill or a
sacrifice (an annihilator, an edict) resolves before what counts the
cards or card types in a graveyard (Annihilator before Altar of the
Goyf), and Mimic Vat's optional imprint before a dying card's own "put
it on the bottom of its owner's library" (Murderous Rider) (#6964). A
surveil goes before a self-mill's "twenty or more cards in your
graveyard" (Aminatou's surveil 2 before Cemetery Tampering) only when
the graveyard, after the mill, is short of the count by no more than
the surveil's N, which the pre-sort reads from the controller's
graveyard in the view; otherwise the mill goes first, as a surveil
before it only arranges the cards it takes, and after it picks the next
draw. A manifest, a manifest dread or a cloak resolves before an
untargeted "you may turn a face-down creature you control face up"
(Curator Beastie before Ugin's Mastery): the new face-down creature is
one more for the "may" to choose. A targeted one chose as it went on the
stack, and a manifest's reminder text is no turn face up (#7067). A
permanent card put onto the battlefield, or a token copy of one, resolves
before what counts its controller's devotion (Metamorphosis Fanatic's
return before Gray Merchant of Asphodel's drain): devotion counts the
mana symbols of the permanents there as the drain resolves, and a plain
token has no mana cost, so it is not moved (#7096). Mimic Vat's optional
imprint resolves before Patron of the Vein's exile of the same dying card,
whose counters do not depend on the exile (#7100). A count of its
controller's own graveyard (Hallowed Spiritkeeper's and Seed Guardian's "X
is the number of creature cards in your graveyard", Graveblade Marauder)
goes before such a take or exile of a dying card, and before a dying
card's own move: the count moves no card, so the take finds its card
afterwards. A count that exiles its own card (Skyfisher Spider) and an
exile of an opponent's creature (Patron of the Vein) keep their places
(#8124). Nightmare Shepherd's
"you may exile it. If you do, create a token that's a copy" (Kinzu's
"pay 2 life and exile it", Timothar's "pay {1}") is the same kind of take,
so it resolves before Moldgraf Monstrosity's "exile it, then return two
creature cards", whose return happens whether or not its exile found the
card, and before Murderous Rider's move (#7390). Sage-Eye Avengers' "if
its power is less than this creature's power" and Carmen, Cruel
Skymarcher's "mana value less than or equal to Carmen's power" read their
source's power as they resolve, so the Avengers' own Melee, or Gleam of
Battle's counter on Carmen, goes first; another creature's Melee keeps its
place (#7393). So do Halana and Alena's "where X is Halana and Alena's
power", Maester Seymour's "equal to his power" and Fang's "where X is
Fang's power": Luminarch Aspirant's or Citadel Siege's counter goes first,
since it may land on that source. "That creature's power" is the creature
the event named, read as it last existed, and no counter reaches it
(#8123). A doubling of power reads it too: the creature gets +X/+0
where X is its power as the doubling resolves, so Bristly Bill's or
Ouroboroid's counter, or Glacier Godmaw's +1/+1, goes before Mightform
Harmonizer's, Tifa Lockhart's, Neyith of the Dire Hunt's or Unnatural
Growth's doubling. Tifa's "double Tifa Lockhart's power" reads only her
own, so another creature's self pump keeps its place (#8150). Morbid's "if a creature died this turn" right after the
trigger condition is an intervening "if", already true when it triggered,
so it is no count of deaths: Mobilize's sacrifice of the Warriors no longer
goes before Muster the Departed's populate (#7402). A return of your exiled
cards to the battlefield (Ghostway's "return the exiled creatures", Gisa,
Glorious Resurrector's put) resolves before a sacrifice of your choice
(Birthing Ritual, Demonic Taskmaster), which can then choose among them; a
return to a hand or under an owner's control keeps its place (#7403). The
same return resolves before your trigger that puts a counter on, or
counts, each creature you control (Brokers Ascendancy, Dawnstrike
Vanguard, Alert Heedbonder), so a flickered creature back at the end step
gets the counter; beside a destroy, damage or exile of your creatures it
keeps its place (#8040). "The
number of tapped creatures you control" (Throne of the God-Pharaoh) is a
count of creatures that an untapped token does not raise, and a count of
its controller's creatures goes before a forced sacrifice of their own
(Stenchskipper's "sacrifice this creature", Mobilize's Warriors), unless
it reads deaths or the graveyard (#7404). A doubling of the +1/+1
counters on each creature you control (Kalonian Hydra) gains nothing
from a new token without counters, so Threefold Thunderhulk's Gnomes no
longer go first and the doubling goes before the Thunderhulk's read of
its power (#7414). "If you control a creature with power 4 or greater"
after the effect (Scalestorm Summoner's Dinosaur, Fight Rigging's free
cast) is checked as the trigger resolves, so a pump or a counter (Kolaghan,
the Storm's Fury's +1/+0) goes before it and its token no longer goes
first under "tokens before what counts them"; the same check right after
the trigger condition (Ferocious) is an intervening "if" and keeps its
place (#7415). An effect-side "if creatures you control have total power
N or greater" (Finneas, Ace Archer; Ultra Magnus, Armored Carrier) and
"then if Cloud has power 7 or greater" (Viv Vision's "if her power is 4
or greater") are read the same way, so a pump goes before them, though
not a spell's power on the stack (Eshki); Formidable's and Owlbear
Shepherd's, which open the effect, keep their place (#7428). An
effect-side "if you control N or more <kind>" of creatures, a creature
type or attacking creatures (Docent of Perfection's Wizards, Stormbeacon
Blade's attackers, Rabble Rousing's ten creatures) is a count of the
board as it resolves, so a token maker of that kind goes before it under
"tokens before what counts them"; an intervening one keeps its place.
"Then if it has three or more +1/+1 counters on it" (the Ordeals,
Hadana's Climb) reads the counters as it resolves, so another counter
maker goes before it; other kinds of counter keep their place, since
Cursed Recording's seventh time counter hurts its controller (#7429). A
maker of a creature token with at least such a floor's power goes before
it ("a token big enough for a power check before it"): Gut, True-Soul
Zealot's 4/1 Skeleton before the Summoner's power 4, and any creature token
before a total power. It is weighed above "tokens before a sacrifice of
your choice", since the wrong order there loses the whole token; a floor
on one creature ("if Cloud has power 7") keeps its place (#7433). A
discard of its controller's whole hand ("discard your hand": Manabond,
Smellerbee, Ox of Agonas; "each player discards their hand") goes
before that player's draws, a loot's included, since a card drawn first
is discarded with the rest ("your hand discarded before you draw"), and
after a discard of one chosen card that draws nothing (Wolf of Devil's
Breach), which takes a card that was going anyway. One that counts what
it discarded (Malfegor's "for each card discarded this way") or draws
"that many" back (Book Devourer) keeps "draws before discards", and a
refill of "that many" (Mindmoil) is no draw it can waste (#7453). A
team grant of an ability until end of turn ("creatures you control gain
trample", "attacking creatures you control gain flying", "Warrior
creatures you control gain menace") is given to the creatures there as
it resolves (CR 611.2c), so it is counted like a team pump: Rite of
Ascension's tapped and attacking Warriors go before Thunderhawk
Gunship's flying. A grant to targets (K't'inga-Class Battle Cruiser) or
to a narrower set ("legendary creatures", "attacking modified
creatures") keeps its place (#7454). A +1/+1 counter put on
the creature that entered (Llanowar Reborn's graft, The Great Henge)
resolves before what reads that creature's toughness or power (Pantlaza,
Sun-Favored's discover X, Trostani), #7101. "You draw a card and lose 1
life" (Phyrexian Arena) is read as a loss, so a life gain goes first
(#7102). A +1/+1 counter that lands on a creature the trigger's
controller controls (evolve, a counter on its source, "on each creature
you control") resolves before damage dealt to each creature (evolve
before Raging Swordtooth's "1 damage to each other creature"): the
counter raises the toughness the damage has to reach. A counter on
"target creature" may go on another player's creature, so it keeps its
place, as does a sweep of only the opponents' creatures (#7103, owner
decision). Evolve's counter is on its own source, the evolving creature,
so it misses another source's own fight (#7130). Evolve's own comparison
reads the creature that entered as it resolves, so a graft onto that
creature goes before it, and graft's reminder ("enters with a +1/+1
counter") is no read of the counters already there (#7157). The entering
creature's own trigger that makes it bigger goes before that comparison
too: Whiptongue Hydra's "a +1/+1 counter on this creature for each
creature destroyed this way" before "Evolve — Whiptongue Hydra entered"
(#10175, trig171). If the Hydra destroys the evolving creature, its
counter is lost in either order. Counters
on a token the trigger creates (Printlifter Ooze's "the token enters
with X +1/+1 counters") miss a fight or another read of creatures set
before it resolves, so they aren't put before Temur War Shaman's fight
(#7180); a read across the board (Goreclaw) still comes after them. A
count of attacking creatures (Drana's "each attacking creature you
control") misses a Treasure or a manifest, which doesn't enter attacking
(CR 508.4), so only a maker of tapped and attacking tokens goes before
it (#7181). A loss of a share of a life total that includes the
controller (Dire Fleet Ravager's "each player loses a third of their
life, rounded up") resolves before that player's life gain, which would
only make the share larger, unless the share would take them to 0; then
the gain goes first (#7197). Decayed's reminder text ("sacrifice it at
end of combat") is no sacrifice, and a sacrifice or mill that fills only
another player's graveyard (annihilator, an opponent's edict) isn't put
before a count of the controller's own graveyard (Demolisher Spawn's
delirium); a count of all graveyards (Altar of the Goyf) still comes
after it (#7198). A manifest, a manifest dread or a cloak is a creature
maker, so it resolves before a team pump (Curator Beastie before
Salvation Colossus) or a count of creatures (#7199). A loss of half an
opponent's life (Shredder, Shadow Master's "that player loses half their
life" after combat damage) resolves before a fixed loss that may reach
that opponent (Yuriko's "each opponent loses life equal to …", Massacre
Wurm's "that player loses 2 life"), which would only shrink the half; a
halving that can reach its controller (Havoc Festival) keeps its place
(#7232). A sacrifice of tokens only (Satya's "sacrifice the token")
puts no card in a graveyard, so it isn't put before a count of one
(#7233). A creature card returned to the battlefield (Valkyrie's Call's
"return that card to the battlefield", a reanimation of "target creature
card") is a creature maker too, so it resolves before Sally Pride's
"+1/+1 counter on each creature you control" or a team pump, and its
"with a +1/+1 counter on it" no longer reads as a counter reader (#7250).
A pump that raises the toughness of its controller's own creatures
(Steel-Plume Marshal's "other attacking creatures you control with flying
get +2/+2") resolves before damage to each creature, as a +1/+1 counter
on them does, and damage to "each attacking creature" (Lightmine Field)
is read as such damage (#7267). A +1/+1 counter that reaches the
creature that entered (Cathars' Crusade's "on each creature you control",
The Great Henge's "on it") resolves before damage dealt to that creature
when only its controller's creature triggers it (Marauding Raptor's
"deals 2 damage to it"): under Panharmonicon and Yarok every copy of the
damage had resolved first and killed a 5/5 (#9100, trig116). A count of the controller's own
graveyard (Graveblade Marauder's "creature cards in your graveyard")
resolves before a trigger that takes a card out of it (Archpriest of
Shadows' "return target creature card from your graveyard"), unless that
trigger mills first (#7268). An upkeep "sacrifice this creature unless
you exile the top creature card of your graveyard" (Barrow Ghoul, Anurid
Scavenger) is such a take, not a feeder, and a count that is a condition
checked as it resolves (Oversold Cemetery's "four or more creature cards
in your graveyard") goes before it even though it takes a card itself
(#7288). "Draw a card for each graveyard with seven or more cards in it"
counts graveyards, so a mill goes first (#7289), and a discard of the
controller's own card (a loot) feeds their graveyard (#7290).
Damage dealt to each creature (Kozilek's
Return's "5 damage to each creature") resolves before a trigger that
puts its controller's creature onto the battlefield (Artisan of
Kozilek's reanimation, a creature token, a manifest), so the new
creature is not dealt it: the counterpart of a counter on your creature
going first (#7159, owner decision). A maker of another player's
creature ("target opponent creates"), a return from any graveyard under
its owner's control, and a token copy (Benthic Anomaly's copy of the
creatures the sweep may kill) keep their places, as does damage whose
amount counts the board. Prowess, Exalted and Melee carry only their
label ("Prowess — +1/+1 until end of turn"), which is read as a +1/+1
on its controller's creature, so Monastery Swiftspear's Prowess goes
before Tibor and Lumia's "1 damage to each creature without flying"
(#7298). "+1/+1 counters on each other creature you control" (Canopy
Gargantuan's upkeep) counts the board as the singular "+1/+1 counter on
each creature you control" does, so Wolfcaller's Howl's Wolves come
first and get their counters (#7307); "on each of up to two target
creatures" does not. "Target creature you control with power 2 or less
gets +1/+0" (Slimy Dualleech) is a ceiling, not Goreclaw's "power 4 or
greater", so it goes before Training Regimen's counter on that creature
(#7335). Pathbreaker Ibex's "+X/+X, where X is the greatest power among
creatures you control" reads power, and a label that is only a pump of
its source ("Slimy Piper — +1/+1 until end of turn") is a pump, so the
pump goes first (#7336). A token maker goes before its controller's
sacrifice of a permanent of their choice (Mycoloth's Saprolings before
Chitterspitter's "you may sacrifice a token"), unless the maker counts
deaths or its controller's graveyard, which the sacrifice can raise
(#7337). "Each player sacrifices a creature of their choice" (Fleshbag
Marauder, Plaguecrafter) is such a sacrifice too, since its controller
chooses their own; "each player sacrifices a nontoken creature" is not
(#7580). Exploit is such a sacrifice, read from its label since its only
text is reminder text, and Genesis Chamber's "that creature's controller
creates a Myr" is its controller's own token when the batch holds an
enter trigger of a nontoken creature they control (Silumgar Scavenger's
exploit), so the Myr goes first and the exploit can take it (#7394). A sacrifice of "creatures each with base power or toughness N or less"
(Angelic Aberration) takes only a token that small: fabricate's 1/1 Servo
goes before it, read from the bare label "Cayth, Famed Mechanist —
fabricate 1" with its reminder text, while a 4/4 Angel maker or a Treasure
keeps its place, and the Aberration's "create that many" is no count of the
board (#10174, trig171). A token named by its creature type alone ("create a Citizen",
"create an Eldrazi Spawn") is a creature, so it comes before a count of
creatures; Sanctuary Warden's "remove a counter from a creature" needs a
counter there, so it keeps its place against a counter maker (#7338).
A count of creatures "with power 2 or less" (Arabella, Abandoned Doll)
resolves before a +1/+1 counter, a pump of +1 or more power or a
doubling of power, which can only take a creature out of it; Haazda
Vigilante's target with that ceiling goes first the same way (#7291).
Kinscaer Sentry's "X is the number of attacking creatures you control"
and Rampaging Classmate's "for each other attacking creature" count
attackers, so Adeline's tapped and attacking Humans go first; Lightmine
Field's damage "equal to the number of attacking creatures" keeps its
place, since more attackers is more damage to them (#7363). Evolve goes
before the creature that entered's own boost of the others (End-Raze
Forerunners' "other creatures you control get +2/+2", Ridgescale Tusker's
counters): evolve compares the two creatures as it resolves, and the boost
raises only the evolving one. A boost from another source reaches both and
keeps its place (#7376).
An "if" that compares an opponent's count with its controller's is
checked again as it resolves (CR 603.4), so it goes before its
controller's own trigger that raises that count: Keeper of the Accord's
"if that player controls more creatures than you" before Thalisse's
Spirits or a return of exiled creatures, Knight of the White Orchid's
"more lands than you" before Solemn Simulacrum's land, Joined
Researchers' "more cards in hand than you" before a draw. A life
comparison is read with the life checks (#7707).

keeps its place (#7376). A check that its controller has N or less life
(Second Chance, Convalescent Care) and a life total set to a new number
(Form of the Dragon, Elderscale Wurm, Soulgorger Orgg's "lose all but 1
life") go before that player's life gain, which would fail the check or be
wasted; "N or more life" still gets the gain first (#7658). Rakdos, the
Showstopper's "flip a coin for each creature" is no count: he destroys the
ones that come up tails (#7659). With no cards in hand, "draw a card if
you have no cards in hand, otherwise discard a card" (Flubs, the Fool)
goes before the controller's other draws; with a card in hand the draw
goes first, as before any discard. The hand size is read from the view,
as the graveyard's is (#7661). Whose tokens a maker makes is read from
the subject of its "create": Wolfcaller's Howl's Wolves "for each
opponent" are its controller's own and go before Demonic Taskmaster's
sacrifice, while "its controller creates" and "each opponent creates" are
another player's (#7662). #7159's order also covers its controller's own
"destroy all" and "destroy each" (#7674, owner decision, 2026-12-23):
Novablast Wurm goes before Razorkin Hordecaller's Gremlin and Rakdos, the
Showstopper before Blessed Sanctuary's Unicorn. A destroy that can't hit
the new creature (the opponents' creatures only, a type or colour it
isn't, an indestructible token), one that counts or replaces what it
destroys, and a sweep that exiles, returns, shrinks or makes players
sacrifice keep their places. So does a maker whose condition or count
needs creatures where its own might outlive the destroy (Endless Ranks
of the Dead and Rakdos, but not Novablast Wurm, which would kill the new
Zombies too). A maker whose condition or count needs lands, artifacts or
enchantments its controller's destroy takes goes before the destroy when
the destroy can't hit its new creature (#7876): Dragonmaster Outcast's
"six or more lands" before Impending Disaster, Honden of Life's Web's
Shrines before Serenity. A need of another player's permanents (Priest of
the Blessed Graf) and a maker whose creature the destroy would also hit
(Thopter Spy Network's Thopter and Hulk) keep their places. A maker that
exiles or returns its controller's own permanents is not put behind
their destroy (#7875, decided 2026-12-24): Abdel Adrian, Gorion's Ward's
"exile any number of … until Abdel Adrian leaves the battlefield" goes
before a destroy that may hit creatures (so do Glorious Protector and
Lumbering Battlement), since what he exiles comes back when the destroy
takes him; Day of the Dragons and Indoctrination Attendant keep their
places. The same holds for #7159's damage dealt to each creature
(Kozilek's Return beside Abdel Adrian).
A token copy of a creature is a creature maker, though its label names no
size: Helm of the Host's "copy of equipped creature", Rionya's "copies of
another target creature you control", Mirage Phalanx's "of this
creature" and Flamerush Rider's attacking copy go before Kamahl, Heart of
Krosa's +3/+3, Ouroboroid's counters on each creature and Legion
Loyalist's battalion grant. So does populate (CR 701.36a). A copy of a
noncreature artifact, a token or "it" names no creature (#8125).
Satya, Aetherflux Genius's attacking copy of "up to one other target
nontoken creature you control" is one too, so it goes before Salvation
Colossus's +2/+2 and indestructible (#8473, data110).
Discover and cascade cast the card they find as they resolve (CR
701.57a, 702.85a), and that spell resolves before the rest of the batch,
so they are makers of their controller's creature: Pantlaza, Sun-Favored's
discover goes after its controller's Wakening Sun's Avatar, which had
destroyed the Hornet Nest the discover cast first (#8472, data110, seed
11010100).
For the same reason a discover or cascade goes before a count of the
spells its controller has cast this turn: Chimil, the Inner Sun's
end-step discover before Murmuration's "for each spell you've cast this
turn", whose Storm Crows count the spell the discover casts (#8740,
trig105). A count of its controller's graveyard goes before a creature
that died beside it returns itself: Skyfisher Spider's "1 life for each
creature card in your graveyard" before undying, persist, Enduring
Curiosity's or Ashcloud Phoenix's return, and before Murderous Rider's
"put it on the bottom" (#8739, trig105). The count moves none of those
cards. The Spider keeps its place beside Mimic Vat, which could take the
Spider's own card, and beside its own return.
A return of the dying card to the battlefield by another trigger goes
before a mandatory exile or move of that card: Athreos, Shroud-Veiled's
"return that card to the battlefield under your control" before Mari,
the Killing Quill's hit-counter exile, Patron of the Vein's exile or
Murderous Rider's "put it on the bottom" (#10173, trig170, seed 170002).
Once the card is exiled the return finds nothing (CR 400.7). Mimic Vat's
"you may exile that card" keeps its place, since it can be declined.
The
expert check behind these is
in [Trigger prompts a player
sees](../bot-measurements/6720-trigger-prompts-a-player-sees.md).

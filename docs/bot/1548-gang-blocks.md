# Gang blocks (#1548)

A block move names one pair, so two Ogres on a Wurm are declared one at
a time. The block planner scores each one as the whole group in front of
the attacker, less what the group without it already did:

- **the kill**: does the group kill the attacker now, when it did not
  before? Combat damage is played in its two steps: a first striker
  picks off the blockers it can before they deal regular damage, and
  spends that damage on the ones that would finish it; a deathtoucher
  needs one point per blocker; a double striker hits twice.
- **the losses**: the attacker divides its damage as badly for the
  defender as it can, so the group loses the most value whose lethal
  damage adds up to the attacker's power. A second Ogre on a chumped
  Wurm costs nothing, since the Wurm's 7 kills one Ogre either way.
- **the damage saved**: a trampler puts over what its blockers do not
  absorb, so a second chump on a Wurm saves its toughness. The same
  overflow counts toward whether the bot is desperate enough to chump.

The race predicts the same defender. Once the defender would survive,
the model adds spare blockers to any block that does not kill its
attacker when the kill is worth what they cost, and the joiners soak up
a trampler's overflow as they go. A blocked attacker of the bot's lives
into next turn only when its blockers plus every spare blocker that
could join them cannot kill it.

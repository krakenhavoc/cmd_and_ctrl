# Removal priced by the threat to the bot (#6719, #6660, S75)

`Config.RemovalByThreat` (bot.md [Removal priced by the threat to the
bot](../bot.md#removal-priced-by-the-threat-to-the-bot-6719-6660-s75)) gives a
removal pick's `LeaderBoost` to the table threat model's leader and lifts
#2679's commander cap for a commander one hit from lethal commander
damage. `removal_threat_lethal_test.go` pins both: an opposing 5/5
commander at 19 commander damage is removed over a 5/5 cast (and still
capped at 10), and removal goes at the 40-life seat's Serra Angel rather
than the 12-life seat's Ogre.

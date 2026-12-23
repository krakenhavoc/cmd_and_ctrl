# Probe only (tap19): audit-only Commander and 40-card cube decks around
# Talismans, Treasure/Gold/Powerstone makers, restricted lands, fast/slow/
# battlebond/snarl lands, storage lands, Prisms and Lenses, mana auras.
import json,random,sys,re
S=sys.argv[1]
d=json.load(open(S+'/cards.json'))
cat={l.split('\t')[0] for l in open(S+'/catalog.tsv')}
by={}
for c in d:
    if c.get('oracle_id') in cat and c.get('layout') not in ('token','emblem','art_series','double_faced_token'): by.setdefault(c['name'],c)
def ci(c): return set(c.get('color_identity',[]))
def legal(c): return c.get('legalities',{}).get('commander')=='legal'
BASIC={'W':'Plains','U':'Island','B':'Swamp','R':'Mountain','G':'Forest'}
TYPE={v:k for k,v in BASIC.items()}
FAST="Seachrome Coast,Darkslick Shores,Blackcleave Cliffs,Copperline Gorge,Razorverge Thicket,Concealed Courtyard,Spirebluff Canal,Blooming Marsh,Inspiring Vantage,Botanical Sanctum".split(',')
SLOW="Deserted Beach,Shipwreck Marsh,Haunted Ridge,Rockfall Vale,Overgrown Farmland,Shattered Sanctum,Stormcarved Coast,Deathcap Glade,Sundown Pass,Dreamroot Cascade".split(',')
BATTLE="Prairie Stream,Sunken Hollow,Smoldering Marsh,Cinder Glade,Canopy Vista,Bountiful Promenade,Luxury Suite,Morphic Pool,Sea of Clouds,Spire Garden".split(',')
SNARL="Port Town,Choked Estuary,Foreboding Ruins,Game Trail,Fortified Village,Shineshadow Snarl,Frostboil Snarl,Necroblossom Snarl,Furycalm Snarl,Vineglimmer Snarl".split(',')
TALIS="Talisman of Progress,Talisman of Dominance,Talisman of Indulgence,Talisman of Impulse,Talisman of Unity,Talisman of Hierarchy,Talisman of Creativity,Talisman of Resilience,Talisman of Conviction,Talisman of Curiosity".split(',')
ODD=['Pillar of the Paruns','Cavern of Souls','Ancient Ziggurat','Eldrazi Temple',"Mishra's Workshop",'Reflecting Pool','Exotic Orchard','Mana Confluence','Tarnished Citadel','Gemstone Mine','Grand Coliseum','Rupture Spire','Forbidden Orchard','Lotus Field','Tendo Ice Bridge','Crystal Quarry','Vivid Crag','Vivid Grove','Vivid Marsh','Vivid Creek','Vivid Meadow','Hall of the Bandit Lord','Shimmering Grotto','Unknown Shores','Path of Ancestry','Opal Palace','Myriad Landscape','Thran Quarry','Corrupted Crossroads']
STORAGE=['Calciform Pools','Dreadship Reef','Fungal Reaches','Molten Slagheap','Saltcrusted Steppe','Bottomless Vault','Dwarven Hold','Hollow Trees','Icatian Store','Sand Silos','Mercadian Bazaar','Rushwood Grove','Saprazzan Cove','Subterranean Hangar','Fountain of Cho']
ROCKS=['Prismatic Lens','Mana Prism','Darksteel Ingot','Coldsteel Heart','Fire Diamond','Marble Diamond','Sky Diamond','Charcoal Diamond','Moss Diamond','Chromatic Orrery','Lotus Petal','Springleaf Drum','Pyramid of the Pantheon','Celestial Prism','Star Compass','Guardian Idol','Pristine Talisman','Fractured Powerstone','Mana Geode','Liquimetal Torque','Prophetic Prism','Manakin','Gold Myr','Iron Myr','Leaden Myr','Silver Myr','Copper Myr','Alloy Myr','Plague Myr','Ornithopter of Paradise','Jeweled Lotus','Honored Heirloom','Mind Stone','Wayfarer\'s Bauble']
TOKENS=['Dockside Extortionist','Smothering Tithe','Pirate\'s Pillage','Big Score','Unexpected Windfall','Treasure Map','Gilded Goose','Goldspan Dragon','Professional Face-Breaker','Strike It Rich','Seize the Spoils','Brass\'s Bounty','Xorn','Tireless Provisioner','Prosperous Innkeeper','Old Gnawbone','Magda, Brazen Outlaw','Storm-Kiln Artist','Urza, Lord High Artificer','Karn, the Great Creator','Karn\'s Bastion','The Mightstone and Weakstone','Cityscape Leveler','Excavated Wall','Retrieval Agent','Gala Greeters','Powerstone Fracture','Pyrexian Scriptures','Mishra, Excavation Prodigy','Tocasia\'s Welcome','Monument to Endurance','Liberator, Urza\'s Battlethopter']
AURA=['Utopia Sprawl','Wild Growth','Fertile Ground','Overgrowth','Trace of Abundance','Dawn\'s Truce','Weirding Wood','Market Festival','Gift of Paradise','Abundant Growth','Elvish Guidance']
DORKS=['Bloom Tender','Faeburrow Elder','Devoted Druid','Leaf Gilder','Fyndhorn Elves','Avacyn\'s Pilgrim','Elvish Mystic','Arbor Elf','Wild Cantor','Orcish Lumberjack','Sakura-Tribe Elder','Utopia Mycon','Druid of the Cowl','Joraga Treespeaker','Elves of Deep Shadow','Boreal Druid','Coiling Oracle','Bird of Paradise','Ignoble Hierarch','Delighted Halfling','Lotus Cobra','Dryad Arbor','Tyvar\'s Stand','Llanowar Tribe','Topiary Stomper','Beast Whisperer']
def fits(n,C): return n in by and ci(by[n])<=C and legal(by[n])
SPECIAL=set(FAST+SLOW+BATTLE+SNARL+TALIS+ODD+STORAGE+ROCKS+TOKENS+AURA+DORKS+['Command Tower','Sol Ring','Arcane Signet'])
nl=[c for c in by.values() if 'Land' not in c['type_line'] and c['name'] not in SPECIAL and c.get('mana_cost') and legal(c) and c.get('cmc',0)<=8 and c.get('layout') in ('normal','adventure','split','transform','modal_dfc','flip','saga','class','prototype','leveler','mutate','case')]
cost=lambda c:c.get('mana_cost','')
isH=lambda c: re.search(r'\{[WUBRG2]/[WUBRG]\}',cost(c)) is not None
isX=lambda c: '{X}' in cost(c)
isA=lambda c: 'Artifact' in c['type_line']
isCre=lambda c: 'Creature' in c['type_line']
def gen(k,cols,cmdr,size):
    rng=random.Random(93000+k+size); C=set(cols)
    L=[]
    def pick(pool,n):
        p=[x for x in pool if x not in L and fits(x,C)]; rng.shuffle(p); return p[:n]
    big = size==99
    for pool,n in ((FAST,2 if big else 1),(SLOW,2 if big else 1),(BATTLE,1),(SNARL,1),(ODD,6 if big else 3),(STORAGE,2 if big else 1)):
        if len(C)==1 and pool in (FAST,SLOW,BATTLE,SNARL): continue
        L+=pick(pool,n)
    if big: L.append('Command Tower')
    nland=36 if big else 17
    rocks=(['Sol Ring','Arcane Signet'] if big else [])+pick(TALIS,3 if big else 1)+pick(ROCKS,6 if big else 2)
    tok=pick(TOKENS,5 if big else 2)
    aura=pick(AURA,3 if big else 1) if 'G' in C else []
    dorks=pick(DORKS,5 if big else 2)
    pool=[c for c in nl if ci(c)<=C and (cmdr is None or c['name']!=cmdr['name'])]
    rng.shuffle(pool)
    sel=[]
    for f,n in ((isH,6 if big else 2),(isX,5 if big else 2),(isA,6 if big else 2),(isCre,20 if big else 8)):
        sel+=[c['name'] for c in pool if f(c) and c['name'] not in sel][:n]
    cl=[x for x in 'WUBRG' if x in C]
    nb=nland-len(L)
    basics=[(BASIC[x],nb//len(cl)+(1 if i<nb%len(cl) else 0)) for i,x in enumerate(cl)]
    rest=[c['name'] for c in pool if c['name'] not in sel]
    need=size-nland-len(rocks)-len(tok)-len(aura)-len(dorks)-len(sel)
    main=L+rocks+tok+aura+dorks+sel+rest[:max(need,0)]
    return C,[(n,1) for n in main],basics
KIDS=['W','U','B','R','G','WU','BR','GW','UB','RG','WBG','URW','BRG','GWU','WUBR','WUBRG']
CIDS=['WG','UR','BG','RW','UB','GU','WB','BR']
def idn(s): return ''.join(x for x in 'WUBRG' if x in s)
cmdrs=[c for c in by.values() if 'Legendary' in c['type_line'] and 'Creature' in c['type_line'] and legal(c) and c.get('layout')=='normal']
rng=random.Random(93000); rng.shuffle(cmdrs)
out=[]
for k,ids in enumerate(KIDS):
    cm=next((c for c in cmdrs if idn(ci(c))==idn(ids)),None)
    if cm is None: print('NO',ids); continue
    out.append(('k',k,cm)+gen(k,ids,cm,99))
for k,ids in enumerate(CIDS):
    out.append(('c',k,None)+gen(100+k,ids,None,40))
q=json.dumps
with open(sys.argv[2],'w') as f:
    f.write('package botarena\n\nimport "github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"\n\n// Probe only (tap19): audit decks. Never merge.\n\nfunc init() {\n\twideDecks = append(wideDecks')
    for kind,k,*_ in out: f.write(', ta19%s%02d'%(kind,k))
    f.write(')\n}\n\n')
    for kind,k,cm,C,main,basics in out:
        ident=idn(C); did='ta19%s-%02d-%s'%(kind,k,ident.lower())
        f.write('var ta19%s%02d = decks.Deck{\n\tID: %s, Name: %s, Archetype: "audit", Identity: %s, Summary: "tap19 audit deck.",\n'%(kind,k,q(did),q(did),q(ident)))
        if cm: f.write('\tCommander: decks.Card{Name: %s, OracleID: %s, Identity: %s, Count: 1},\n'%(q(cm['name']),q(cm['oracle_id']),q(idn(ci(cm)))))
        f.write('\tMainboard: []decks.Card{\n')
        for n,c in main:
            cc=by[n]; f.write('\t\t{Name: %s, OracleID: %s, Identity: %s, Count: %d},\n'%(q(cc['name'].split(' // ')[0]),q(cc['oracle_id']),q(idn(ci(cc))),c))
        for b,c in basics:
            f.write('\t\t{Name: %s, Identity: %s, Count: %d, Basic: true},\n'%(q(b),q(TYPE.get(b,'')),c))
        f.write('\t},\n}\n\n')
        print(did,cm['name'] if cm else '-',len(main)+sum(c for _,c in basics),[n for n,_ in main if n in SPECIAL][:40])

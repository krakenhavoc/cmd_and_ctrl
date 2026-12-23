# Probe only (tapaudit19): audit-only Commander decks around filter lands,
# painlands, horizon lands, bounce lands, manlands, Signets, {C} costs
# (Eldrazi), kicker/cycling/flashback, mana sinks and activated abilities.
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
FILTER="Mystic Gate,Sunken Ruins,Graven Cairns,Fire-Lit Thicket,Wooded Bastion,Fetid Heath,Cascade Bluffs,Twilight Mire,Rugged Prairie,Flooded Grove,Skycloud Expanse,Darkwater Catacombs,Shadowblood Ridge,Mossfire Valley,Sungrass Prairie,Desolate Mire,Ferrous Lake,Viridescent Bog,Sunscorched Divide,Overflowing Basin".split(',')
PAIN="Adarkar Wastes,Underground River,Sulfurous Springs,Karplusan Forest,Brushland,Caves of Koilos,Shivan Reef,Llanowar Wastes,Battlefield Forge,Yavimaya Coast".split(',')
HORIZON="Horizon of Progress,Silent Clearing,Fiery Islet,Nurturing Peatland,Sunbaked Canyon,Waterlogged Grove,Razortide Bridge,Mistvault Bridge,Drossforge Bridge,Thornglint Bridge".split(',')
KAROO="Azorius Chancery,Dimir Aqueduct,Rakdos Carnarium,Gruul Turf,Selesnya Sanctuary,Orzhov Basilica,Izzet Boilerworks,Golgari Rot Farm,Boros Garrison,Simic Growth Chamber".split(',')
MANL="Celestial Colonnade,Creeping Tar Pit,Lavaclaw Reaches,Raging Ravine,Stirring Wildwood,Shambling Vent,Wandering Fumarole,Needle Spires,Lumbering Falls,Hissing Quagmire,Mutavault,Mishra's Factory,Restless Anchorage,Restless Bivouac,Restless Cottage,Restless Fortress,Restless Prairie,Restless Reef,Restless Ridgeline,Restless Spire,Restless Vents,Restless Vinestalk".split(',')
COLL=['Wastes','Eldrazi Temple','Shrine of the Forsaken Gods','Sea Gate Wreckage','Ghost Quarter','Rogue\'s Passage','Reliquary Tower','Buried Ruin','Sunken Citadel','Grim Backwoods','Kessig Wolf Run','Gavony Township','Vault of the Archangel','Command Tower','Exotic Orchard','Path of Ancestry','Unclaimed Territory','Tarnished Citadel','Ancient Tomb','City of Brass','Mana Confluence']
SIGN="Azorius Signet,Dimir Signet,Rakdos Signet,Gruul Signet,Selesnya Signet,Orzhov Signet,Izzet Signet,Golgari Signet,Boros Signet,Simic Signet,Sol Ring,Arcane Signet,Mind Stone,Hedron Archive,Worn Powerstone,Thran Dynamo,Gilded Lotus,Basalt Monolith,Grim Monolith,Everflowing Chalice,Coalition Relic,Chromatic Lantern,Commander's Sphere,Fellwar Stone,Prismatic Lens,Manalith,Cultivator's Caravan".split(',')
SINK=['Staff of Domination','Mind\'s Eye','Lightning Greaves','Swiftfoot Boots','Skullclamp','Sword of Fire and Ice','Loxodon Warhammer','Batterskull','Jitte','Umezawa\'s Jitte','Grafted Exoskeleton','Bonesplitter','Helm of the Host','Pentad Prism','Mirrorworks','Krark-Clan Ironworks','Sensei\'s Divining Top','Crystal Ball','Scroll Rack','Endless Atlas','Shrine of Limitless Power','Walking Ballista','Hangarback Walker','Everflowing Chalice','Ugin\'s Nexus','Druidic Satchel','Treasure Map','Expedition Map','Thought Vessel','Mimic Vat']
ELD=[n for n,c in by.items() if '{C}' in c.get('mana_cost','') and 'Land' not in c['type_line']]
def fits(n,C): return n in by and ci(by[n])<=C and legal(by[n])
SPECIAL=set(FILTER+PAIN+HORIZON+KAROO+MANL+COLL+SIGN+SINK+ELD)
okl=('normal','adventure','split','transform','modal_dfc','flip','saga','class','prototype','leveler','mutate','case')
nl=[c for c in by.values() if 'Land' not in c['type_line'] and c['name'] not in SPECIAL and c.get('mana_cost') and legal(c) and c.get('cmc',0)<=8 and c.get('layout') in okl]
cost=lambda c:c.get('mana_cost','')
txt=lambda c:c.get('oracle_text','')
isK=lambda c: re.search(r'\b(Kicker|Multikicker|Flashback|Cycling|Buyback|Entwine|Escape|Overload|Retrace|Madness|Unearth|Embalm|Eternalize|Ninjutsu|Evoke|Bestow|Dash)\b',txt(c)) is not None
isAct=lambda c: re.search(r'^\{[^}]*\}[^:\n]*: ',txt(c),re.M) is not None and 'Land' not in c['type_line']
isH=lambda c: re.search(r'\{[WUBRG2C]/[WUBRGP]\}',cost(c)) is not None
isX=lambda c: '{X}' in cost(c)
def gen(k,cols,cmdr):
    rng=random.Random(105000+k); C=set(cols)
    taken=set()
    def pick(pool,n):
        p=[x for x in pool if x not in taken and fits(x,C)]; rng.shuffle(p); taken.update(p[:n]); return p[:n]
    L=pick(FILTER,4)+pick(PAIN,3)+pick(HORIZON,2)+pick(KAROO,2)+pick(MANL,3)+pick(COLL,6)
    rocks=pick(SIGN,8)+pick(SINK,4)
    eld=pick(ELD,5)
    pool=[c for c in nl if ci(c)<=C and c['name']!=cmdr['name']]
    rng.shuffle(pool)
    sel=[]
    for f,n in ((isK,10),(isAct,10),(isH,6),(isX,5)):
        sel+=[c['name'] for c in pool if f(c) and c['name'] not in sel][:n]
    nland=37
    cl=[x for x in 'WUBRG' if x in C]
    nb=nland-len(L)
    basics=[]
    for i,x in enumerate(cl):
        n=nb//len(cl)+(1 if i<nb%len(cl) else 0)
        if n: basics.append((BASIC[x],n))
    rest=[c['name'] for c in pool if c['name'] not in sel]
    need=99-nland-len(rocks)-len(eld)-len(sel)
    main=L+rocks+eld+sel+rest[:max(need,0)]
    return C,[(n,1) for n in main],basics
KIDS=['WU','UB','BR','RG','GW','WB','UR','BG','RW','GU','WUB','UBR','BRG','RGW','GWU','WUBRG']
def idn(s): return ''.join(x for x in 'WUBRG' if x in s)
cmdrs=[c for c in by.values() if 'Legendary' in c['type_line'] and 'Creature' in c['type_line'] and legal(c) and c.get('layout')=='normal' and c.get('cmc',0)>=4]
rng=random.Random(105000); rng.shuffle(cmdrs)
out=[]
for k,ids in enumerate(KIDS):
    cm=next((c for c in cmdrs if idn(ci(c))==idn(ids)),None)
    if cm is None: print('NO',ids); continue
    out.append((k,cm)+gen(k,ids,cm))
q=json.dumps
with open(sys.argv[2],'w') as f:
    f.write('package botarena\n\nimport "github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"\n\n// Probe only (tapaudit19): audit decks. Never merge.\n\nfunc init() {\n\twideDecks = append(wideDecks')
    for k,*_ in out: f.write(', ta22k%02d'%k)
    f.write(')\n}\n\n')
    for k,cm,C,main,basics in out:
        ident=idn(C); did='ta22k-%02d-%s'%(k,ident.lower())
        f.write('var ta22k%02d = decks.Deck{\n\tID: %s, Name: %s, Archetype: "audit", Identity: %s, Summary: "tapaudit19 audit deck.",\n'%(k,q(did),q(did),q(ident)))
        f.write('\tCommander: decks.Card{Name: %s, OracleID: %s, Identity: %s, Count: 1},\n'%(q(cm['name']),q(cm['oracle_id']),q(idn(ci(cm)))))
        f.write('\tMainboard: []decks.Card{\n')
        for n,c in main:
            cc=by[n]; f.write('\t\t{Name: %s, OracleID: %s, Identity: %s, Count: %d},\n'%(q(cc['name'].split(' // ')[0]),q(cc['oracle_id']),q(idn(ci(cc))),c))
        for b,c in basics:
            f.write('\t\t{Name: %s, Identity: %s, Count: %d, Basic: true},\n'%(q(b),q(TYPE.get(b,'')),c))
        f.write('\t},\n}\n\n')
        print(did,cm['name'],cm.get('cmc'),len(main)+sum(c for _,c in basics),[n for n,_ in main if n in SPECIAL][:40])

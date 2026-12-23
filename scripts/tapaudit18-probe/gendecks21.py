# Probe only (tapaudit18): audit-only Commander decks around snow ({S}) costs,
# snow lands and rocks, Phyrexian and hybrid/twobrid costs, X spells,
# Treasure makers, and pricey commanders (tax recasts).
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
SNOWB={k:'Snow-Covered '+v for k,v in BASIC.items()}
TYPE={v:k for k,v in BASIC.items()}; TYPE.update({v:k for k,v in SNOWB.items()})
SNOWL=['Frost Marsh','Sulfurous Mire','Highland Weald','Snowfield Sinkhole','Boreal Shelf','Tresserhorn Sinks','Rimewood Falls','Highland Forest','Arctic Flats','Alpine Meadow','Ice Tunnel','Glacial Floodplain','Woodland Chasm','Shimmerdrift Vale','Arctic Treeline','Volatile Fjord','Scrying Sheets','Mouth of Ronom','Faceless Haven','Snow-Covered Wastes']
SNOWA=["Arcum's Astrolabe",'Icehide Golem','Coldsteel Heart','Wowzer, the Aspirational','Boreal Druid','Thermopod','Tundra Fumarole']
SNOWX=[n for n,c in by.items() if '{S}' in c.get('oracle_text','')+c.get('mana_cost','') and 'Land' not in c['type_line']]
TREAS=['Dockside Extortionist','Smothering Tithe',"Pirate's Pillage",'Big Score','Unexpected Windfall','Treasure Map','Goldspan Dragon','Professional Face-Breaker','Strike It Rich','Seize the Spoils','Xorn','Tireless Provisioner','Prosperous Innkeeper','Old Gnawbone','Storm-Kiln Artist','Gala Greeters','Deadly Dispute','Jewel Thief','Captain Lannery Storm','Revel in Riches','Ragavan, Nimble Pilferer','Pitiless Plunderer','Mahadi, Emporium Master','Shark Typhoon','Lotus Petal','Treasure Vault']
ROCKS=['Sol Ring','Arcane Signet','Mind Stone','Fellwar Stone','Thought Vessel','Commander\'s Sphere','Coalition Relic','Worn Powerstone','Basalt Monolith','Mana Vault','Everflowing Chalice']
DORKS=['Birds of Paradise','Llanowar Elves','Elvish Mystic','Fyndhorn Elves','Noble Hierarch','Sakura-Tribe Elder','Paradise Druid','Avacyn\'s Pilgrim','Bloom Tender']
OTHER=['Command Tower','Exotic Orchard','Mana Confluence','City of Brass','Ancient Tomb','Reflecting Pool','Path of Ancestry']
def fits(n,C): return n in by and ci(by[n])<=C and legal(by[n])
SPECIAL=set(SNOWL+SNOWA+SNOWX+TREAS+ROCKS+DORKS+OTHER)
nl=[c for c in by.values() if 'Land' not in c['type_line'] and c['name'] not in SPECIAL and c.get('mana_cost') and legal(c) and c.get('cmc',0)<=8 and c.get('layout') in ('normal','adventure','split','transform','modal_dfc','flip','saga','class','prototype','leveler','mutate','case')]
cost=lambda c:c.get('mana_cost','')
isH=lambda c: re.search(r'\{[WUBRG2C]/[WUBRG]\}',cost(c)) is not None
isP=lambda c: '/P}' in cost(c)
isX=lambda c: '{X}' in cost(c)
def gen(k,cols,cmdr):
    rng=random.Random(101000+k); C=set(cols)
    L=[]; taken=set()
    def pick(pool,n):
        p=[x for x in pool if x not in taken and fits(x,C)]; rng.shuffle(p); taken.update(p[:n]); return p[:n]
    L+=pick(SNOWL,9)
    L+=pick(OTHER,4)
    snow=pick(SNOWA,5)+pick(SNOWX,6)
    rocks=pick(ROCKS,6)
    tre=pick(TREAS,7)
    dk=pick(DORKS,3) if 'G' in C else []
    pool=[c for c in nl if ci(c)<=C and c['name']!=cmdr['name']]
    rng.shuffle(pool)
    sel=[]
    for f,n in ((isH,9),(isP,8),(isX,7)):
        sel+=[c['name'] for c in pool if f(c) and c['name'] not in sel][:n]
    nland=37
    cl=[x for x in 'WUBRG' if x in C]
    nb=nland-len(L)
    # even decks: all snow basics; odd: half snow, half plain
    basics=[]
    for i,x in enumerate(cl):
        n=nb//len(cl)+(1 if i<nb%len(cl) else 0)
        if k%2==0: basics.append((SNOWB[x],n))
        else:
            basics.append((SNOWB[x],(n+1)//2)); 
            if n//2: basics.append((BASIC[x],n//2))
    rest=[c['name'] for c in pool if c['name'] not in sel]
    need=99-nland-len(snow)-len(rocks)-len(tre)-len(dk)-len(sel)
    main=L+snow+rocks+tre+dk+sel+rest[:max(need,0)]
    return C,[(n,1) for n in main],basics
KIDS=['W','U','B','R','G','WU','UB','BR','RG','GW','WB','UR','BG','RW','GU','WUBRG']
def idn(s): return ''.join(x for x in 'WUBRG' if x in s)
cmdrs=[c for c in by.values() if 'Legendary' in c['type_line'] and 'Creature' in c['type_line'] and legal(c) and c.get('layout')=='normal' and c.get('cmc',0)>=5]
rng=random.Random(101000); rng.shuffle(cmdrs)
out=[]
for k,ids in enumerate(KIDS):
    cm=next((c for c in cmdrs if idn(ci(c))==idn(ids)),None)
    if cm is None: print('NO',ids); continue
    out.append((k,cm)+gen(k,ids,cm))
q=json.dumps
with open(sys.argv[2],'w') as f:
    f.write('package botarena\n\nimport "github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"\n\n// Probe only (tapaudit18): audit decks. Never merge.\n\nfunc init() {\n\twideDecks = append(wideDecks')
    for k,*_ in out: f.write(', ta21k%02d'%k)
    f.write(')\n}\n\n')
    for k,cm,C,main,basics in out:
        ident=idn(C); did='ta21k-%02d-%s'%(k,ident.lower())
        f.write('var ta21k%02d = decks.Deck{\n\tID: %s, Name: %s, Archetype: "audit", Identity: %s, Summary: "tapaudit18 audit deck.",\n'%(k,q(did),q(did),q(ident)))
        f.write('\tCommander: decks.Card{Name: %s, OracleID: %s, Identity: %s, Count: 1},\n'%(q(cm['name']),q(cm['oracle_id']),q(idn(ci(cm)))))
        f.write('\tMainboard: []decks.Card{\n')
        for n,c in main:
            cc=by[n]; f.write('\t\t{Name: %s, OracleID: %s, Identity: %s, Count: %d},\n'%(q(cc['name'].split(' // ')[0]),q(cc['oracle_id']),q(idn(ci(cc))),c))
        for b,c in basics:
            bc=by.get(b)
            if True:
                f.write('\t\t{Name: %s, Identity: %s, Count: %d, Basic: true},\n'%(q(b),q(TYPE.get(b,'')),c))
        f.write('\t},\n}\n\n')
        print(did,cm['name'],cm.get('cmc'),len(main)+sum(c for _,c in basics),[n for n,_ in main if n in SPECIAL][:30])

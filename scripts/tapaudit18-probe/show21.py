import json,sys,glob,os
d=sys.argv[1]
tot={'a':0,'m':0};totx={'a':0,'m':0};recs=[]
for f in glob.glob(d+'/[am]*.jsonl'):
    b=os.path.basename(f); kind=b[0]; t=int(b[1:-6])
    base=(101000 if kind=='a' else 102000)+100*t
    for l in open(f):
        try: r=json.loads(l)
        except Exception: continue
        if 'a' in r:
            tot[kind]+=1
            if 'xv' in r: totx[kind]+=1
        elif 'x' in r: pass
        else: r['seed']=base+r['seq']; r['kind']=kind; recs.append(r)
recs.sort(key=lambda r:(r['kind'],r['seed'],r['turn']))
for k in 'am':
    n=sum(1 for r in recs if r['kind']==k); nx=sum(1 for r in recs if r['kind']==k and '{X}' in r['cost'])
    print(k,'audited',tot[k],'(X casts %d)'%totx[k],'worse',n,'(X %d)'%nx,'per100 %.3f'%(100*n/max(tot[k],1)))
T=tot['a']+tot['m'];N=len(recs);print('all audited',T,'worse',N,'per100 %.3f'%(100*N/max(T,1)))
for r in recs:
    c=r['chosen'];b=r['better']
    diff=[k for k in ('Life','Sacs','Cards','Energy','Keep','Left') if c[k]!=b[k]]
    if c['Held']!=b['Held']: diff.append('Held')
    print(r['kind'],r['seed'],'t%d'%r['turn'],r['card'],r['cost'],'X=%d'%r.get('xv',0) if '{X}' in r['cost'] else '','| why',{k:(c[k],b[k]) for k in diff},'| locks',r['locks'],'| snap',os.path.basename(r.get('snap','')) )
    print('    chosen',c['Used'],'pool',c['Pool']); print('    better',b['Used'],'pool',b['Pool'])
    if '-v' in sys.argv: print('    board',r['board']); print('    hand',r['hand'])

"""Pack independent Web captures, keeping hashes and input events only."""
import gzip,json,sys,pathlib,struct
root=pathlib.Path(sys.argv[1])
with open("catalog.bin","rb") as f:
    assert f.read(4)==b"MOV1"
    index=json.loads(f.read(struct.unpack("<I",f.read(4))[0]))
for hz,prefix,total in [(30,"experiments/web",323222),(47,"B/h",497512)]:
    groups={}
    for i in range(6):
        for line in gzip.open(root/f"{prefix}{i}.gz"):
            a=json.loads(line)
            key=(a["n"],a["s"])
            frames=groups.setdefault(key,[])
            assert len(frames)==a["k"]
            frames.append([a["t"],a["h"],{"hover":2,"state":4}.get(a.get("kind"),0)-int(a.get("on") or False)])
    assert set(index)=={k[0] for k in groups} and sum(map(len,groups.values()))==total
    out=[[n,s,groups[n,s]] for n,s in sorted(groups,key=lambda k:(index[k[0]][0],k))]
    pathlib.Path(f"testdata/{hz}.json.gz").write_bytes(gzip.compress(json.dumps(out,separators=(',',':')).encode(),mtime=0))

#!/usr/bin/env python3
"""Verify the package internal HTTP helper is inaccessible from an external module. No network run."""
import os,pathlib,subprocess,tempfile
ROOT=pathlib.Path(__file__).resolve().parent.parent
compiler=os.environ.get("WANG_GATE_COMPILER","wang")
with tempfile.TemporaryDirectory(prefix="wang-hdfs-private-") as temp:
    root=pathlib.Path(temp);(root/"src").mkdir()
    (root/"wang.toml").write_text('[package]\nname="private-probe"\nversion="0.1.0"\nentry="src/Main.wang"\n[dependencies]\nhdfs={path="'+str(ROOT)+'"}\n')
    for name in ("metadataFetch","MetadataFetch"):
        (root/"src/Main.wang").write_text('import hdfs;\nfn main(){const result=hdfs.'+name+'("192.0.2.1:80","/private",100);Print(result.TransportOk);}\n')
        run=subprocess.run([compiler,"check",str(root)],capture_output=True,text=True,timeout=30)
        diagnostic=run.stdout+run.stderr
        assert run.returncode!=0 and name in diagnostic,(name,diagnostic)
        assert ("private" in diagnostic.lower() if name=="metadataFetch" else "unknown" in diagnostic.lower() or "not found" in diagnostic.lower()),diagnostic
        print(name,"external strict refusal PASS")

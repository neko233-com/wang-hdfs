#!/usr/bin/env python3
"""External code cannot forge/private mutate the checked batch scope. No network."""
import os,pathlib,subprocess,tempfile
ROOT=pathlib.Path(__file__).resolve().parent.parent
compiler=os.environ.get("WANG_GATE_COMPILER","wang")
start='import Hdfs;\nfn main(){const cursor=Hdfs.BeginListStatusBatch("nn.fixture:443","/path","fixture","",2);'
with tempfile.TemporaryDirectory(prefix="wang-hdfs-batch-private-") as temp:
    root=pathlib.Path(temp);(root/"src").mkdir()
    (root/"wang.toml").write_text('[package]\nname="batch-private"\nversion="0.1.0"\nentry="src/Main.wang"\n[dependencies]\nHdfs={path="'+str(ROOT)+'"}\n')
    for expression in ['AssertEq(cursor.seal,"");','Reflect.FieldSet(cursor,"seal","");','const other=Reflect.New("DirectoryBatchCursor");']:
        (root/"src/Main.wang").write_text(start+expression+'}\n')
        run=subprocess.run([compiler,"check",str(root)],capture_output=True,text=True,timeout=30)
        assert run.returncode and 'E_PRIVATE_FIELD_SCOPE' in run.stdout+run.stderr,run.stdout+run.stderr
    (root/"src/Main.wang").write_text(start+'Assert(!Reflect.Fields("DirectoryBatchCursor").Contains("seal"));}\n')
    subprocess.run([compiler,"run",str(root)],check=True,timeout=30)
print("batch cursor private direct/reflect/construct refusal PASS")

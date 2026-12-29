#!/usr/bin/env python3
"""Independent bounded WebHDFS wire fixture, no real cluster or credentials."""
import json,os,pathlib,socket,subprocess,tempfile,threading,urllib.parse
ROOT=pathlib.Path(__file__).resolve().parent.parent
PATH="/webhdfs/v1/%E4%BB%93%E5%BA%93/large"
RPC="nn-fixture:8020"
OFFSET="1099511627772"
LENGTH="4"
def take(sock,n):
    result=bytearray()
    while len(result)<n:
        part=sock.recv(n-len(result))
        if not part:raise AssertionError("unexpected close")
        result.extend(part)
    return bytes(result)
def request(sock):
    head=bytearray()
    while not head.endswith(b"\r\n\r\n"):
        if len(head)>=16384:raise AssertionError("header cap")
        head.extend(take(sock,1))
    line,*raw=head[:-4].decode("ascii").split("\r\n")
    method,target,version=line.split(" ");assert method=="GET" and version=="HTTP/1.1"
    headers={}
    for line in raw:
        k,v=line.split(":",1);k=k.lower();assert k not in headers;headers[k]=v.strip()
    assert "authorization" not in headers and "cookie" not in headers
    assert headers.get("content-length","0")=="0"
    parsed=urllib.parse.urlsplit(target);pairs=urllib.parse.parse_qsl(parsed.query,keep_blank_values=True,strict_parsing=True)
    assert len(dict(pairs))==len(pairs)
    return parsed.path,dict(pairs)
def response(conn,body,media=b"application/json",status=b"200 OK",declared=None):
    conn.sendall(b"HTTP/1.1 "+status+b"\r\nContent-Type: "+media+b"\r\nContent-Length: "+str(len(body) if declared is None else declared).encode()+b"\r\n\r\n"+body)
def status(suffix,length):
    return {"pathSuffix":suffix,"type":"FILE","length":length,"modificationTime":1320173277227,"accessTime":0,"blockSize":134217728,"replication":3,"permission":"644","owner":"fixture","group":"users","fileId":9007199254740993}
def endpoint(listener):return "127.0.0.1:"+str(listener.getsockname()[1])
def nn_peer(listener,dn,mode,errors):
    try:
        conn,_=listener.accept()
        with conn:
            conn.settimeout(3);path,query=request(conn)
            if mode in ("status","status_bad"):
                assert path==PATH and query=={"op":"GETFILESTATUS","user.name":"fixture"}
                response(conn,b"{}" if mode=="status_bad" else json.dumps({"FileStatus":status("",9007199254740993)}).encode());return
            if mode in ("list","list_bad"):
                assert path=="/webhdfs/v1/%E4%BB%93%E5%BA%93" and query=={"op":"LISTSTATUS","user.name":"fixture"}
                response(conn,b"{}" if mode=="list_bad" else json.dumps({"FileStatuses":{"FileStatus":[status("first",0),status("second",1099511627776)]}}).encode());return
            assert path==PATH and query=={"op":"OPEN","offset":OFFSET,"length":LENGTH,"user.name":"fixture","noredirect":"true"}
            params={"op":"OPEN","offset":OFFSET,"length":LENGTH,"user.name":"fixture","namenoderpcaddress":RPC}
            host=dn;target=PATH
            if mode=="bad_host":host="192.0.2.1:9870"
            if mode=="bad_path":target="/webhdfs/v1/other"
            if mode=="bad_operation":params["op"]="CREATE"
            if mode=="bad_offset":params["offset"]="0"
            if mode=="token":params["delegation"]="synthetic-disallowed-token"
            if mode=="wrong_user":params["user.name"]="other"
            if mode=="wrong_rpc":params["namenoderpcaddress"]="different:8020"
            url="http://"+host+target+"?"+urllib.parse.urlencode(params)
            if mode=="duplicate_query":url+="&offset="+OFFSET
            if mode=="redirect":
                conn.sendall(b"HTTP/1.1 307 Temporary Redirect\r\nLocation: "+url.encode()+b"\r\nContent-Length: 0\r\n\r\n");return
            data=json.dumps({"Location":url}).encode()
            if mode=="duplicate_json":data=b'{"Location":'+json.dumps(url).encode()+b',"Locati\\u006fn":'+json.dumps(url).encode()+b'}'
            response(conn,data)
        listener.settimeout(.1)
        try:
            extra,_=listener.accept();extra.close();raise AssertionError("unexpected NameNode retry")
        except TimeoutError:pass
    except BaseException as exc:errors.append(exc)
def dn_peer(listener,mode,errors):
    allow=mode in {"range","truncate","short"}
    try:
        listener.settimeout(1.2 if not allow else 3)
        try:conn,_=listener.accept()
        except TimeoutError:
            if allow:raise
            return
        with conn:
            if not allow:raise AssertionError("disallowed DataNode hop")
            conn.settimeout(3);path,query=request(conn)
            assert path==PATH and query=={"op":"OPEN","offset":OFFSET,"length":LENGTH,"user.name":"fixture","namenoderpcaddress":RPC}
            body=bytes.fromhex("00ff807f");declared=None
            if mode=="truncate":body=body[:1];declared=4
            if mode=="short":body=body[:2]
            response(conn,body,b"application/octet-stream",declared=declared)
        listener.settimeout(.15)
        try:extra,_=listener.accept();extra.close();raise AssertionError("unexpected DataNode retry")
        except TimeoutError:pass
    except BaseException as exc:errors.append(exc)
def main():
    compiler=os.environ.get("WANG_GATE_COMPILER","wang")
    with tempfile.TemporaryDirectory(prefix="wang-hdfs-peer-") as output:
        subprocess.run([compiler,"build",str(ROOT/"integration/LocalPeer.wang"),"-o",output],check=True,timeout=60)
        native=pathlib.Path(output)/("wang-hdfs.exe" if os.name=="nt" else "wang-hdfs");assert native.is_file()
        cases=("status","status_bad","list","list_bad","range","bad_host","bad_path","bad_operation","bad_offset","token","wrong_user","wrong_rpc","duplicate_query","duplicate_json","redirect","truncate","short")
        selected=tuple(os.environ.get("WANG_HDFS_CASES",",".join(cases)).split(","));assert all(mode in cases for mode in selected)
        for lane in ("vm","native"):
            for mode in selected:
                errors=[]
                with socket.socket() as nn,socket.socket() as dn:
                    for listener in (nn,dn):listener.bind(("127.0.0.1",0));listener.listen(2);listener.settimeout(4)
                    a=threading.Thread(target=nn_peer,args=(nn,endpoint(dn),mode,errors));b=threading.Thread(target=dn_peer,args=(dn,mode,errors))
                    a.start();b.start()
                    command=[compiler,"run",str(ROOT/"integration/LocalPeer.wang"),"--",mode,endpoint(nn),endpoint(dn)] if lane=="vm" else [str(native),mode,endpoint(nn),endpoint(dn)]
                    result=subprocess.run(command,cwd=ROOT,capture_output=True,timeout=6)
                    a.join(5);b.join(5);assert not a.is_alive() and not b.is_alive()
                    assert not errors,(lane,mode,str(errors[0]) if errors else "")
                    assert result.returncode==0,(lane,mode,result.returncode)
                    print(lane,mode,"PASS",flush=True)
if __name__=="__main__":main()

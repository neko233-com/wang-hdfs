#!/usr/bin/env python3
"""Independent two-hop bounded WebHDFS CREATE peer; no real cluster or writes."""
import json,os,pathlib,socket,subprocess,tempfile,threading,urllib.parse
ROOT=pathlib.Path(__file__).resolve().parent.parent
def read(conn):
 f=conn.makefile('rb');method,target,version=f.readline(8192).decode().strip().split();assert method=='PUT' and version=='HTTP/1.1'
 headers={}
 while True:
  line=f.readline(8192)
  if line==b'\r\n':break
  assert line;key,val=line.decode().strip().split(':',1);key=key.lower();assert key not in headers;headers[key]=val.strip()
 assert not {'authorization','expect','transfer-encoding'} & headers.keys()
 u=urllib.parse.urlsplit(target);assert u.path=='/webhdfs/v1/data/file'
 q=urllib.parse.parse_qs(u.query,strict_parsing=True,keep_blank_values=True);assert all(len(v)==1 for v in q.values())
 return {k:v[0] for k,v in q.items()},f.read(int(headers['content-length']))
def endpoint(listener):return f'127.0.0.1:{listener.getsockname()[1]}'
def no_more(listener):
 listener.settimeout(.16)
 try:c,_=listener.accept();c.close();raise AssertionError('unexpected retry/hop')
 except TimeoutError:pass
def peer(name,data,mode,errors):
 try:
  common={'op':'CREATE','user.name':'fixture','permission':'600','overwrite':'false','createparent':'false','createflag':'CREATE'}
  c,_=name.accept()
  with c:
   c.settimeout(3);q,b=read(c);assert q==dict(common,noredirect='true') and b==b''
   target='http://'+endpoint(data)+'/webhdfs/v1/data/file?'+urllib.parse.urlencode(dict(common,namenoderpcaddress='nn:8020'))
   mods={'wrong_host':target.replace(endpoint(data),'127.0.0.1:9'),'wrong_path':target.replace('/data/file','/other'),'wrong_user':target.replace('fixture','other'),'wrong_rpc':target.replace('nn%3A8020','evil%3A8020'),'overwrite':target.replace('overwrite=false','overwrite=true'),'parent':target.replace('createparent=false','createparent=true'),'flag':target.replace('createflag=CREATE','createflag=APPEND'),'token':target+'&delegation=synthetic','dup':target+'&overwrite=false','wrong_op':target.replace('op=CREATE','op=OPEN'),'wrong_scheme':target.replace('http:','https:')}
   body=json.dumps({'Location':mods.get(mode,target)},separators=(',',':')).encode()
   if mode=='redirect':c.sendall(b'HTTP/1.1 307 Temporary Redirect\r\nLocation: '+target.encode()+b'\r\nContent-Length: 0\r\n\r\n')
   else:c.sendall(b'HTTP/1.1 200 OK\r\nContent-Type: application/json\r\nContent-Length: '+str(len(body)).encode()+b'\r\n\r\n'+body)
  if mode not in mods and mode!='redirect':
   c,_=data.accept()
   with c:
    c.settimeout(3);q,b=read(c);assert q==dict(common,namenoderpcaddress='nn:8020') and b==bytes([0,255,128,127])
    if mode!='final_only':c.sendall(b'HTTP/1.1 100 Continue\r\n\r\n')
    location=b'hdfs://nn:8020/data/file'
    if mode=='wrong_final':location=b'hdfs://nn:8020/other'
    resp=b'HTTP/1.1 201 Created\r\nLocation: '+location+b'\r\n'
    if mode=='duplicate_final':resp+=b'location: hdfs://nn:8020/other\r\n'
    if mode=='body_final':resp+=b'Content-Length: 1\r\n\r\nx'
    elif mode=='exists':resp=b'HTTP/1.1 403 Forbidden\r\nContent-Length: 0\r\n\r\n'
    elif mode=='truncated':resp=b''
    else:resp+=b'Content-Length: 0\r\n\r\n'
    if resp:c.sendall(resp)
  no_more(name);no_more(data)
 except BaseException as e:errors.append(e)
def main():
 w=os.environ.get('WANG_GATE_COMPILER','wang')
 modes=('valid','final_only','wrong_final','duplicate_final','body_final','exists','truncated','wrong_host','wrong_path','wrong_user','wrong_rpc','overwrite','parent','flag','token','dup','wrong_op','wrong_scheme','redirect')
 with tempfile.TemporaryDirectory(prefix='wang-hdfs-create-peer-') as output:
  subprocess.run([w,'build',str(ROOT/'integration/CreatePeer.wang'),'-o',output],check=True,timeout=60)
  binary=pathlib.Path(output)/('wang-hdfs.exe' if os.name=='nt' else 'wang-hdfs')
  for lane in ('vm','native'):
   for mode in modes:
    errors=[]
    with socket.socket() as name,socket.socket() as data:
     for listener in (name,data):listener.bind(('127.0.0.1',0));listener.listen(2);listener.settimeout(4)
     t=threading.Thread(target=peer,args=(name,data,mode,errors));t.start()
     command=[w,'run',str(ROOT/'integration/CreatePeer.wang'),'--',mode,endpoint(name),endpoint(data)] if lane=='vm' else [str(binary),mode,endpoint(name),endpoint(data)]
     result=subprocess.run(command,capture_output=True,timeout=10);t.join(5);assert not t.is_alive() and not errors,(lane,mode,errors);assert result.returncode==0,(lane,mode,result.stderr.decode(errors='replace'));print(lane,mode,'PASS',flush=True)
if __name__=='__main__':main()

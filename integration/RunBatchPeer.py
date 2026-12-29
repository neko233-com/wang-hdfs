#!/usr/bin/env python3
"""Independent bounded WebHDFS LISTSTATUS_BATCH peer; no real cluster."""
import json,os,pathlib,socket,subprocess,tempfile,threading
from RunLocalPeer import request,response,status
ROOT=pathlib.Path(__file__).resolve().parent.parent
PATH='/webhdfs/v1/%E4%BB%93%E5%BA%93'
def page(rows,remaining):return json.dumps({'DirectoryListing':{'partialListing':{'FileStatuses':{'FileStatus':rows}},'remainingEntries':remaining}},ensure_ascii=False,separators=(',',':')).encode()
def peer(listener,mode,errors):
    try:
        for index in range(2 if mode=='complete' else 1):
            conn,_=listener.accept()
            with conn:
                conn.settimeout(3);path,query=request(conn);expected={'op':'LISTSTATUS_BATCH','user.name':'fixture'}
                if index:expected['startAfter']='空+%&'
                assert path==PATH and query==expected
                data=page([status('alpha',0),status('空+%&',9007199254740993)],1)
                if index:data=page([status('龙',7)],0)
                if mode=='bad_order':data=page([status('z',0),status('a',0)],1)
                if mode=='empty_more':data=page([],1)
                if mode=='remaining_overflow':data=page([status('a',0)],2147483648)
                if mode=='remote_error':data=b'{"RemoteException":{"exception":"FileNotFoundException"}}'
                if mode=='redirect':conn.sendall(b'HTTP/1.1 307 Temporary Redirect\r\nLocation: http://127.0.0.1:9/forbidden\r\nContent-Length: 0\r\n\r\n');continue
                if mode=='truncate':response(conn,data[:10],declared=len(data));continue
                response(conn,data,media=b'text/html' if mode=='media' else b'application/json')
        listener.settimeout(.15)
        try:extra,_=listener.accept();extra.close();raise AssertionError('unexpected page/retry')
        except TimeoutError:pass
    except BaseException as e:errors.append(e)
def main():
    compiler=os.environ.get('WANG_GATE_COMPILER','wang')
    with tempfile.TemporaryDirectory(prefix='wang-hdfs-batch-') as output:
        subprocess.run([compiler,'build',str(ROOT/'integration/BatchPeer.wang'),'-o',output],check=True,timeout=60);native=pathlib.Path(output)/('wang-hdfs.exe' if os.name=='nt' else 'wang-hdfs');assert native.is_file()
        for lane in ('vm','native'):
            for mode in ('complete','bad_order','empty_more','remaining_overflow','remote_error','redirect','truncate','media'):
                errors=[]
                with socket.socket() as listener:
                    listener.bind(('127.0.0.1',0));listener.listen(3);listener.settimeout(4);endpoint=f'127.0.0.1:{listener.getsockname()[1]}'
                    t=threading.Thread(target=peer,args=(listener,mode,errors));t.start();command=[compiler,'run',str(ROOT/'integration/BatchPeer.wang'),'--',mode,endpoint] if lane=='vm' else [str(native),mode,endpoint];result=subprocess.run(command,capture_output=True,timeout=10);t.join(5);assert not t.is_alive() and not errors,(lane,mode,errors);assert result.returncode==0,(lane,mode,result.returncode,result.stderr.decode(errors='replace'));print(lane,mode,'PASS',flush=True)
if __name__=='__main__':main()

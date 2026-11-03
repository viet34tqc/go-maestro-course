#!/usr/bin/env python3
"""Build and run the capstone with disposable local providers, then clean up."""
from pathlib import Path
import os, subprocess, time, urllib.request, urllib.error, json, socket, tempfile
root=Path(__file__).resolve().parent
build_tmp=tempfile.TemporaryDirectory(prefix='go-course-capstone-smoke-')
binary=Path(build_tmp.name)/'server'
build_env=dict(os.environ,GOWORK='off',GOTOOLCHAIN='local')
try:
    subprocess.run(['go','build','-buildvcs=false','-o',str(binary),'./cmd/server'],cwd=root,env=build_env,check=True)
except BaseException:
    build_tmp.cleanup();raise
ports=[]
for _ in range(3):
    with socket.socket() as sock:
        sock.bind(('127.0.0.1',0));ports.append(sock.getsockname()[1])
ao,cc,api=ports
log=tempfile.TemporaryFile(mode='w+')
fixtures=subprocess.Popen(['python3','fixtures.py','--ao-port',str(ao),'--cc-port',str(cc)],cwd=root,stdout=log,stderr=log)
server=None
# Ignore configured corporate HTTP proxies for explicit loopback fixtures.
opener=urllib.request.build_opener(urllib.request.ProxyHandler({}))
try:
    env=dict(os.environ,AO_URL=f'http://127.0.0.1:{ao}',CC_URL=f'http://127.0.0.1:{cc}',CAPSTONE_PORT=str(api))
    server=subprocess.Popen([str(binary)],cwd=root,env=env,stdout=log,stderr=log)
    deadline=time.monotonic()+10
    for port in ports:
        while True:
            try:
                opener.open(f'http://127.0.0.1:{port}/health/live' if port==api else f'http://127.0.0.1:{port}/devices/x',timeout=.5).close();break
            except Exception:
                if fixtures.poll() is not None or server.poll() is not None or time.monotonic()>deadline:
                    log.seek(0);print(log.read());raise
                time.sleep(.05)
    for token,expected_name,online in [('demo-a','AO fixture',False),('demo-b','CloudCheck fixture',None)]:
        req=urllib.request.Request(f'http://127.0.0.1:{api}/devices/x',headers={'Authorization':f'Bearer {token}'})
        with opener.open(req,timeout=2) as res:data=json.load(res)
        assert data=={'id':'x','displayName':expected_name,'online':online},data
    try:
        opener.open(urllib.request.Request(f'http://127.0.0.1:{api}/devices/x',headers={'X-Tenant-ID':'tenant-a'}),timeout=2)
        raise AssertionError('unverified tenant header accepted')
    except urllib.error.HTTPError as err:assert err.code==401,err.code
    server.terminate();server.wait(timeout=5)
    assert server.returncode==0,server.returncode
    print('Capstone binary smoke: both adapters + identity rejection + SIGTERM shutdown PASS')
finally:
    for proc in [server,fixtures]:
        if proc and proc.poll() is None:
            proc.terminate()
            try:proc.wait(timeout=5)
            except subprocess.TimeoutExpired:proc.kill();proc.wait()
    log.close()
    build_tmp.cleanup()

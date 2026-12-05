"""Run: python3 smoke.py /path/to/built/scope (no hardware required)."""
import subprocess,math,struct,time,sys,threading,json,re,urllib.request
p=subprocess.Popen([sys.argv[1],'-port','0'],stdin=subprocess.PIPE,stderr=subprocess.PIPE)
try:
    line=p.stderr.readline().decode()
    print(line.strip())
    root=re.search(r'http://127.0.0.1:\d+/',line).group()
    bits=[(0x4d5a7>>i)&1 for i in range(20)]
    while len(bits)<15000: bits.append(bits[-20]^bits[-3])
    def send():
        for block in range(140):
            pcm=bytearray()
            for i in range(240):
                c=10000.25+(block*240+i)/48
                a=0.36*(1+bits[math.floor(c+.5)])*32767
                pcm+=struct.pack('<hh',int(a*math.sin(2*math.pi*c)),int(a*math.cos(2*math.pi*c)))
            p.stdin.write(pcm);p.stdin.flush();time.sleep(.005)
    t=threading.Thread(target=send);t.start()
    assert b'canvas' in urllib.request.urlopen(root,timeout=2).read()
    mode=None
    for _ in range(50):
        time.sleep(.015)
        try: v=json.load(urllib.request.urlopen(root+'snapshot',timeout=2))
        except urllib.error.HTTPError as e:
            assert e.code==503;continue
        if v['mode']=='absolute':
            assert len(v['xy'])==256
            print('HTTP snapshot: mode=%s points=%d position=%.2f pitch=%.4f'%(v['mode'],len(v['xy']),v['position_ms'],v['pitch_ratio']))
            mode=v['mode'];break
    assert mode=='absolute'
    t.join();time.sleep(.42)
    try: urllib.request.urlopen(root+'snapshot',timeout=2)
    except urllib.error.HTTPError as e: assert e.code==503 and json.load(e)['mode']=='offline'
    else: raise AssertionError('stale snapshot not marked offline')
    print('stalled capture: HTTP 503 offline')
    p.stdin.close();assert p.wait(timeout=3)==0;print('EOF clean exit 0')
finally:
    if p.poll() is None:p.kill();p.wait()

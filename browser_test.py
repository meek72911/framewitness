"""Linux integration check. Runs three bounded CPU workers for six seconds."""
import os, json, statistics, subprocess, time, sys
import psutil
from playwright.sync_api import sync_playwright, expect

app=subprocess.Popen(['./framewitness','-no-open'],stdout=subprocess.PIPE,text=True)
workers=[]
try:
    url=app.stdout.readline().strip()
    with sync_playwright() as pw:
        browser=pw.chromium.launch(args=['--disable-gpu','--renderer-process-limit=1'],executable_path=os.getenv("CHROMIUM"))
        p=browser.new_page(viewport={'width':1280,'height':1000})
        errors=[]
        p.on('pageerror',lambda e:errors.append(str(e)))
        p.goto(url)
        def get(i):return p.locator('#'+i)
        expect(get('live')).to_contain_text('REAL DATA')
        expect(get('duration')).to_have_value('60')
        get('duration').select_option('10')
        p.wait_for_timeout(1500)
        print(get('cpu').inner_text(),get('ram').inner_text(),get('toplist').inner_text(),flush=True)
        assert '%' in get('toplist').inner_text()
        proc=psutil.Process(app.pid)
        proc.cpu_percent()
        start=time.monotonic()
        for slot in 'AB':
            get(slot).click()
            expect(get('status')).to_contain_text('Recording')
            if slot=='B':
                p.wait_for_timeout(1500)
                for _ in range(3):
                    workers.append(subprocess.Popen([sys.executable,'-c','import time; t=time.monotonic()+6\nwhile time.monotonic()<t: pass']))
                p.wait_for_timeout(2600)
                get('mark').click()
                expect(get('right')).to_contain_text('Stutter at')
            expect(get('status')).to_have_text('Ready',timeout=30000)
        print('wall seconds',time.monotonic()-start,'collector % one core',proc.cpu_percent(),'RSS MiB',proc.memory_info().rss/2**20)
        with p.expect_download() as dl:get('export').click()
        dl.value.save_as('FrameWitness.json')
        data=json.load(open('FrameWitness.json'))
        assert set(data)=={'A','B'}
        means=[]
        for slot,side in [('A','left'),('B','right')]:
            run=data[slot]
            assert set(run)=={'Duration','Samples','Markers'} and run['Duration']==10
            assert len(run['Samples'])==10
            for pt in run['Samples']:
                assert set(pt)=={'Seconds','CPU','RAM'} and all(type(x) in [float,int] for x in pt.values())
            means.append(statistics.mean(pt['CPU'] for pt in run['Samples']))
            expect(get(side).locator('.big').first).to_have_text(f'{means[-1]:.1f}%')
        assert not data['A']['Markers'] and len(data['B']['Markers'])==1
        marker=data['B']['Markers'][0]
        assert 0<marker<10
        expect(get('right')).to_contain_text(f'{marker:.2f} s')
        change=means[1]-means[0]
        print(means,marker,get('insight').inner_text(),errors)
        assert change>0 and not errors
        expect(get('insight')).to_contain_text(f'{change:.1f} percentage points higher')
        expect(get('rows')).to_contain_text('python')
        print(get('rows').inner_text())
        expect(get('right')).to_contain_text('interval ending')
        expect(get('left')).to_contain_text('10/10 samples')
        p.screenshot(path='FrameWitness.png',full_page=True)
        p.reload()
        expect(get('right')).to_contain_text('Stutter at')
        get('B').click()
        get('cancel').click()
        expect(get('right')).to_contain_text('Stutter at')
        browser.close()
finally:
    app.terminate()
    app.wait()
    for worker in workers:worker.wait()

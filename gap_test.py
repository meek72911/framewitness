"""Linux only. Suspend just this test's collector briefly to verify missing coverage."""
import json, os, signal, subprocess, time
from playwright.sync_api import sync_playwright, expect
app=subprocess.Popen(['./framewitness','-no-open'],stdout=subprocess.PIPE,text=True)
try:
    with sync_playwright() as pw:
        browser=pw.chromium.launch(executable_path=os.getenv('CHROMIUM'))
        page=browser.new_page()
        page.goto(app.stdout.readline().strip())
        page.locator('#duration').select_option('10')
        page.locator('#A').click()
        expect(page.locator('#status')).to_contain_text('Recording')
        page.wait_for_timeout(1200)
        page.locator('#mark').click()
        try:
            app.send_signal(signal.SIGSTOP)
            time.sleep(2.3)
        finally:
            app.send_signal(signal.SIGCONT)
        expect(page.locator('#status')).to_have_text('Ready',timeout=16000)
        card=page.locator('#left')
        print(card.inner_text())
        expect(card).to_contain_text('Check coverage')
        expect(card).to_contain_text('Sampling gap')
        assert card.locator('svg rect').count()>=1
        with page.expect_download() as dl:page.locator('#export').click()
        run=json.load(open(dl.value.path()))['A']
        times=[0]+[p['Seconds'] for p in run['Samples']]
        longest=max(y-x for x,y in zip(times,times[1:]))
        assert longest>1.5 and len(run['Samples'])<10
        expect(card).to_contain_text(f'Longest interval {longest:.2f} s')
        browser.close()
finally:
    app.terminate()
    app.wait()

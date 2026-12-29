"""Exercise the Windows dashboard against synthetic readings in local Chrome.

Run from the repo root with python tests/windows_preview.py. No Windows
processes, account data, device credentials, or external requests are used.
"""
import math
import os
from pathlib import Path
from urllib.parse import parse_qs, urlsplit

from playwright.sync_api import expect, sync_playwright


def sample(i):
    fps = round(181 + 8 * math.sin(i / 5) + 6 * math.cos(i * 1.83) - (15 if i % 29 == 4 else 0))
    return {
        "games": {"demo.exe": {"title": "Game session", "fps": fps, "ms": 1000 / fps,
                               "100": 146, "1000": 124}},
        "focused": "demo.exe",
        "gpu": "GPU", "load": 77 + 8 * math.cos(i / 6) + 6 * math.sin(i * 2),
        "gt": 67, "clock": 2445, "watts": 193, "vram": 6230, "total": 12288,
        "model": "CPU", "cpu": 42 + 11 * math.sin(i / 5) + 7 * math.sin(i * 1.2),
        "ct": 61, "freq": 4200, "cw": 66, "ram": 15.4 * 2**30, "memory": 32 * 2**30,
        "sensorSource": "CPU service", "service": "Running", "driver": "Installed",
        "cpuInfo": "CPU sensors connected", "down": 18.49, "up": 7.03,
        "read": 8400000, "write": 3100000, "busy": 9,
        "streamlabs": {"State": "live", "FPS": 60, "Kbps": 6000, "Skipped": 0, "Dropped": 0},
    }


def preview(page):
    version = Path("VERSION").read_text().strip()
    html = Path("index.html").read_text(encoding="utf-8").replace("__VERSION__", version)
    prefs = dict(Game="Auto", Target="165", Range="60", Temp="85", Color="#ad91ff",
                 FrameTime=False, Offline=True)  # Before Compact was introduced
    desktop = dict(background=True, startup=True, icon=True)
    mobile = dict(on=True, paired=True, live=True, viewer="", url="https://desktop.example.invalid:8443/")
    actions, errors = [], []
    page.on("pageerror", lambda error: errors.append(str(error)))

    def mock(route):
        req = route.request
        url = urlsplit(req.url)
        action = parse_qs(url.query).get("action", [""])[0]
        if url.path == "/":
            return route.fulfill(content_type="text/html", body=html)
        if url.path == "/brand.png":
            return route.fulfill(path="brand.png")
        if url.path == "/data":
            return route.fulfill(json=sample(60))
        if url.path == "/prefs":
            if req.method == "POST":
                prefs.update(req.post_data_json)
                return route.fulfill(status=204)
            return route.fulfill(json=prefs)
        if url.path == "/benchmark":
            return route.fulfill(json={"history": []})
        if url.path == "/desktop":
            if action == "startup-off":
                desktop["startup"] = False
            return route.fulfill(json=desktop)
        if url.path == "/mobile":
            actions.append(action)
            if action == "qr":
                # Use an icon to exercise the image path without a real pairing QR.
                return route.fulfill(path="brand.png")
            if action == "viewer-code":
                mobile["viewerCode"] = "123456"
            if action == "code":
                mobile["code"] = "654321"
            if action == "off":
                mobile.clear()
                mobile.update(on=False, url="")
            return route.fulfill(json=mobile)
        if url.path == "/memory-apps":
            return route.fulfill(json={"ram": [{"Name": "Browser", "Bytes": 2**30}],
                                       "vram": [{"Name": "Game", "Bytes": 2**31}]})
        if url.path == "/check":
            return route.fulfill(json={"available": True, "tag": "v99.0.0", "notes": "Test release"})
        errors.append(f"Unexpected request to {url.path}")
        return route.abort()

    page.route("**/*", mock)
    page.goto("http://127.0.0.1:48999/")
    page.wait_for_function("prefsReady && alive")
    el = page.locator
    expect(el("body")).not_to_have_class("compact")
    normal_height = el(".plot").bounding_box()["height"]
    page.keyboard.press("Space")
    expect(el("#status")).to_have_text("Paused")
    page.keyboard.press("Space")
    expect(el("#status")).to_have_text("Live")
    page.keyboard.press("Control+,")
    expect(el("[data-pane=display]")).to_be_visible()
    el("#compact").focus()
    page.keyboard.press("Space")
    expect(el("#compact")).to_be_checked()
    expect(el("#saved")).to_have_text("Settings saved on this PC")
    assert prefs["Compact"] is True
    el("#closeBtn").click()
    expect(el("#status")).to_have_text("Live")
    page.reload()
    page.wait_for_function("prefsReady && alive")
    expect(el("body")).to_have_class("compact")
    assert el(".plot").bounding_box()["height"] < normal_height
    # Fill a minute of chart history without a minute-long CI delay.
    page.evaluate("""rows => {
        const now = Date.now()
        historyData = rows.map((row,i) => ({...row,stamp:now-(rows.length-1-i)*1000}))
        current = historyData.at(-1)
        render()
    }""", [sample(i) for i in range(61)])
    page.screenshot(path="/tmp/windows-compact.png", full_page=True, animations="disabled")
    el("#settings").focus()
    page.keyboard.press("Space")  # The focused button must keep native keyboard behavior.
    expect(el("#modal")).to_be_visible()
    expect(el("#status")).to_have_text("Live")
    page.mouse.move(0, 0)
    page.screenshot(path="/tmp/windows-settings.png", animations="disabled")
    el("[data-pref=windows]").click()
    expect(el("#loginMode")).to_be_checked()
    el("#loginMode").uncheck()
    expect(el("#desktopNote")).to_contain_text("Closing the dashboard")
    expect(el("#loginMode")).to_be_enabled()
    assert not desktop["startup"]
    el("[data-pref=sensors]").click()
    expect(el("#serviceState")).to_have_text("Running")
    el("[data-pref=devices]").click()
    expect(el("#pairLabel")).to_have_text("Replace paired phone")
    assert set(actions) == {"status"}
    page.mouse.move(0, 0)
    page.screenshot(path="/tmp/windows-devices.png", animations="disabled")
    el("#chooseViewer").click()
    expect(el("#phoneCode")).to_be_hidden()
    el("#viewerCode").click()
    expect(el("#pairPin")).to_have_text("123456")
    el("#pairBack").click()
    expect(el("#pairPin")).to_be_empty()
    el("#choosePhone").click()
    expect(el("#viewerCode")).to_be_hidden()
    expect(el("#pairImage")).to_be_visible()
    expect(el("#pairPin")).to_be_empty()
    el("#phoneCode").click()
    expect(el("#pairPin")).to_have_text("654321")
    el("[data-pref=updates]").click()
    expect(el("#pairPin")).to_be_empty()
    expect(el("[data-pane=updates] h3")).to_have_text(f"Pulse v{version}")
    el("#check").click()
    expect(el("#apply")).to_be_visible()
    page.keyboard.press("Escape")
    el("#notice").click()
    expect(el("[data-pref=updates]")).to_have_attribute("aria-pressed", "true")
    expect(el("#notes")).to_have_text("Test release")
    el("[data-pref=devices]").click()
    expect(el("#pairChoices")).to_be_visible()
    page.once("dialog", lambda dialog: dialog.dismiss())
    el("#phoneOff").click()
    assert "off" not in actions
    page.once("dialog", lambda dialog: dialog.accept())
    el("#phoneOff").click()
    expect(el("#phoneStart")).to_have_text("Enable mobile")
    expect(el("#privacy p")).to_be_visible()
    expect(el("#pairChoices")).to_be_hidden()
    page.set_viewport_size({"width": 440, "height": 500})
    for tab in ("display", "windows", "devices", "sensors", "updates"):
        el(f"[data-pref={tab}]").click()
        expect(el(f"[data-pane={tab}]")).to_be_visible()
        assert el("#settingsBody").evaluate("el => el.scrollWidth <= el.clientWidth + 1"), tab
    el("#closeBtn").click()
    page.set_viewport_size({"width": 1152, "height": 720})
    el("#appToggle").click()
    expect(el("#appList")).to_contain_text("Browser")
    el("#appVRAM").click()
    expect(el("#appList")).to_contain_text("Game")
    # Freeze the synthetic data feed while inspecting a known 30-second history.
    el("#pause").click()
    page.evaluate("""() => {
        const end=Date.now()-1000
        samples.length=0
        for(let i=0;i<=30;i++){
            const t=end-30000+i*1000
            recordSample({stamp:t,sampledAt:t,gpuSampledAt:t,cpu:i<=15?30:80,load:40,
                memory:16*2**30,ram:8*2**30,up:0,down:i<=15?8:16,read:1e6})
        }
    }""")
    el('[data-panel="cpu"]').click()
    el('#comparePeriods').click()
    expect(el('#periodComparison')).to_be_visible()
    expect(el('#comparePeriods')).to_have_attribute('aria-expanded','true')
    expect(el('#periodCompareSummary')).to_have_text('Largest measured utilization change: CPU load rose from 30.0% to 80.0%. 3 of 3 CPU, GPU and memory metrics had enough readings in both periods.')
    assert el('#periodCompareRows tr').first.locator('b').all_text_contents()==['30.0%','80.0%']
    assert el('#periodCompareRows tr').nth(4).locator('b').all_text_contents()==['0.0 Mbps','0.0 Mbps']
    assert el('#periodCompareRows tr').nth(6).locator('b').all_text_contents()==['Not enough data','Not enough data']
    assert el('#periodCompareRows tr').nth(6).locator('small').all_text_contents()==['0 distinct readings; longest gap 15.000 s']*2
    assert el('#periodCompareRows tr').first.locator('small').all_text_contents()==['15 distinct readings; longest gap 1.000 s']*2
    with page.expect_download() as info:
        el('#saveComparisonReport').click()
    download=info.value
    assert download.suggested_filename.startswith('Pulse-Comparison-') and download.suggested_filename.endswith('.txt')
    report=Path(download.path()).read_text(encoding='utf-8')
    assert report.splitlines()==page.evaluate("comparisonReport(visibleComparison,'Windows')").splitlines()
    assert 'CPU load: 30.0% (15 distinct readings; longest gap 1.000 s) -> 80.0%' in report
    assert 'Upload: 0.0 Mbps (15 distinct readings;' in report
    assert 'Disk write: Not enough data (0 distinct readings; longest gap 15.000 s)' in report
    assert 'not evidence of causation' in report
    lines=[line.split('\t') for line in report.splitlines() if line.startswith(('Earlier\t','Selected\t'))]
    assert len(lines)==180
    assert all(len(line)==7 and line[3]==line[5]==line[6] for line in lines)
    assert 'Held chart moment UTC: '+page.evaluate('new Date(visibleComparison.anchorStamp).toISOString()') in report
    assert [line[4] for line in lines if line[:2]==['Earlier','CPU load']]==['30']*15
    assert [line[4] for line in lines if line[:2]==['Selected','CPU load']]==['80']*15
    assert not any(line[1]=='Disk write' for line in lines)
    expect(el('#periodReportStatus')).to_have_text('Download requested')
    el('#area').select_option('net')
    expect(el('#periodCompareSummary')).to_contain_text('CPU load rose')
    page.set_viewport_size({"width":440,"height":500})
    assert el('#periodComparison').evaluate('el=>el.scrollWidth<=el.clientWidth+1')
    page.set_viewport_size({"width":1152,"height":720})
    el('#seriesSlider').focus()
    page.keyboard.press('ArrowLeft')
    assert page.evaluate('cursorTime===heldRows.at(-2).stamp')
    expect(el('#periodReportStatus')).to_have_text('')
    el('#seriesLive').click()
    expect(el('#periodComparison')).to_be_hidden()
    expect(el('#saveComparisonReport')).to_be_disabled()
    assert not page.evaluate('heldRows || cursorTime')
    el('#activityClose').click()
    el('#pause').click()
    assert page.evaluate("""() => {
        const end=40000,rows=Array.from({length:31},(_,i)=>{
            const t=end-30000+i*1000
            return {stamp:t,sourceStamp:t,gpuStamp:t,cpu:i<=15?30:80,load:40,ramLoad:50,up:0}
        })
        const target=rows.at(-1),result=compareHistoryPeriods(rows,target)
        const byKey=(r,k)=>r.fields.find(x=>x.def[0]===k)
        const cpu=byKey(result,'cpu'),up=byKey(result,'up')
        if(cpu.earlier.value!==30||cpu.recent.value!==80||cpu.earlier.count!==15||cpu.recent.count!==15||up.recent.value!==0)return false
        const duplicate=compareHistoryPeriods([...rows,...rows],target)
        if(byKey(duplicate,'cpu').recent.count!==15)return false
        const gap=compareHistoryPeriods(rows.filter((_,i)=>i<19||i>25),target)
        if(byKey(gap,'cpu').recent.value!==null)return false
        const bad=rows.map((r,i)=>i>15?{...r,stamp:r.sourceStamp+5000}:r)
        if(byKey(compareHistoryPeriods(bad,target),'cpu').recent.value!==null)return false
        const gpuStale=rows.map(r=>({...r,gpuStamp:r.sourceStamp-7000}))
        if(byKey(compareHistoryPeriods(gpuStale,target),'load').recent.value!==null)return false
        const gpuDuplicate=rows.map(r=>({...r,gpuStamp:20000}))
        if(byKey(compareHistoryPeriods(gpuDuplicate,target),'load').recent.value!==null)return false
        // A GPU sample received across the boundary still belongs to its source period.
        const lagged=rows.map(r=>({...r,gpuStamp:r.sourceStamp-1000}))
        const shifted=compareHistoryPeriods(lagged,target),gpu=byKey(shifted,'load')
        if(gpu.earlier.count!==15||gpu.recent.count!==14||gpu.earlier.value!==40)return false
        const boundary=gpu.earlier.points.at(-1)
        if(boundary[0]!==end-15000||boundary[2]!==end-14000||boundary[3]!==end-14000)return false
        if(gpu.recent.points.some(p=>p[0]===boundary[0]))return false
        if(!comparisonReport(shifted,'Test').includes(boundary.map((v,i)=>i===1?v:new Date(v).toISOString()).join('\t')))return false
        // A later observation of the same collector timestamp must not change the held result.
        const anchor={...target,load:undefined}
        const later={...target,stamp:end+1000,load:99}
        const cutoff=compareHistoryPeriods([...rows.slice(0,-1),anchor,later],anchor)
        if(byKey(cutoff,'load').recent.count!==14||byKey(cutoff,'load').recent.points.some(p=>p[3]>anchor.stamp))return false
        // Eight readings and a four-second gap are inclusive; 4.001 seconds is not.
        const edge=offsets=>offsets.map(offset=>{const t=end-15000+offset;return {stamp:t,sourceStamp:t,cpu:50}})
        const limit=edge([1000,2000,3000,7000,8000,10000,12000,15000])
        const over=edge([1000,2000,3000,7001,8000,10000,12000,15000])
        const pass=byKey(compareHistoryPeriods(limit,limit.at(-1)),'cpu').recent
        const fail=byKey(compareHistoryPeriods(over,over.at(-1)),'cpu').recent
        if(pass.count!==8||pass.maxGapMs!==4000||pass.value!==50||fail.count!==8||fail.maxGapMs!==4001||fail.value!==null)return false
        const partial=rows.map(r=>({...r,ramLoad:undefined,load:undefined}))
        if(!periodSummary(compareHistoryPeriods(partial,target).fields).includes('1 of 3 CPU, GPU and memory metrics'))return false
        const tied=rows.map((r,i)=>({...r,cpu:i<=15?0.1:0.3,load:i<=15?0.2:0.4,ramLoad:50}))
        if(!periodSummary(compareHistoryPeriods(tied,target).fields).startsWith('One of the largest'))return false
        if(compareHistoryPeriods(rows,{...target,sourceStamp:undefined})!==null)return false
        const missing=rows.map(r=>({...r,ramLoad:undefined,load:undefined,cpu:undefined}))
        if(!periodSummary(compareHistoryPeriods(missing,target).fields).startsWith('Not enough'))return false
        return true
    }""")
    print('Verified Windows period comparison, source freshness, gaps and missing data')
    assert not errors, errors
    print("Windows preview passed. Synthetic data only.")


if __name__ == "__main__":
    with sync_playwright() as playwright:
        browser = playwright.chromium.launch(
            executable_path=os.getenv("CHROME_BIN", "/usr/bin/google-chrome"), headless=True
        )
        try:
            preview(browser.new_page(viewport={"width": 1440, "height": 900},
                                     reduced_motion="reduce", locale="en-US"))
        finally:
            browser.close()

"""Offline smoke checks for both mobile dashboards using synthetic samples only."""
import json
from math import cos, sin
from pathlib import Path
from shutil import which

from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parents[1]
SITE = "https://desk.example.ts.net:8443"
FOLDED = dict(width=390, height=844)
UNFOLDED = dict(width=960, height=670)


def sample(i, mac=False):
    """Plausible changing readings without using a real computer's hardware names."""
    cpu = round(42 + 10 * cos(i * 0.31) + 8 * sin(i * 0.8) + 5 * cos(i * 2.4))
    load = round(81 + 7 * sin(i * 0.38) + 5 * cos(i * 1.73))
    data = dict(cpu=cpu, load=load, ct=59 + i % 5, gt=65 + i % 4,
                loads=[cpu + n for n in range(-20, 20, 5)],
                memory=32 * 2**30, ram=14.8 * 2**30, down=12 + 2 * cos(i / 4) + sin(i),
                up=6.2, read=22e6, write=3.2e6, busy=12 + 5 * sin(i) + 2 * cos(i * 2.45),
                sl=dict(State='live', FPS=60, Kbps=6000, Skipped=0, Dropped=0))
    if mac:
        data.update(mac=True, batterylevel=82, batterywatts=6 * sin(i * 0.2),
                    batterystate="Charging", user=cpu - 8, system=8,
                    thermal=0, renderer=load, tiler=38, fan0=2100, fan1=2150)
    else:
        fps = round(156 + 9 * sin(i * 0.4) + 10 * cos(i * 2.05))
        data.update(fps=fps, title="Time trial", ms=1000 / fps, watts=215, clock=2400,
                    cw=63, freq=4300, vram=5200, total=8192)
        data.update({"100": 118, "1000": 94})
    return data


def seed(page, mac=False):
    page.evaluate("""rows=>{
        clearTimeout(timer)
        const end=Date.now()
        for(const [i,row] of rows.entries()){
            render(row)
            row.sampleTime=end-(rows.length-i-1)*1000
        }
    }""", [sample(i, mac) for i in range(60)])


def capture(page, name):
    page.screenshot(path=f"/tmp/mobile-{name}.png", animations="disabled")


def check_layout(page):
    page.wait_for_function("""()=>{
        const board=document.getElementById('board').getBoundingClientRect()
        return board.height>0 && board.bottom<=innerHeight+1 &&
            Array.from(document.querySelectorAll('#board article')).every(el=>{
                const r=el.getBoundingClientRect()
                return r.left>=0 && r.right<=innerWidth+1 && r.bottom<=innerHeight+1
            })
    }""")
    assert page.evaluate("scrollY===0 && scrollX===0")
    assert page.locator("#board .expand").count()==7


def check(page):
    errors = []
    page.on("pageerror", lambda error: errors.append(str(error)))
    page.set_default_timeout(7000)

    def serve(route):
        if route.request.url == SITE + "/":
            route.fulfill(path=ROOT / "phone.html", content_type="text/html")
        elif route.request.url == SITE + "/icon.png":
            route.fulfill(path=ROOT / "brand.png", content_type="image/png")
        else:
            route.fulfill(status=404)

    page.route("**/*", serve)
    page.add_init_script("""
        window.fixture = """ + json.dumps(sample(59)) + """
        window.linked = false
        window.fetch = async (raw, opts={}) => {
            const url = new URL(raw,location.href)
            const other = url.origin!==location.origin
            if(url.pathname==='/viewer/pair' && other && opts.body==='654321'){
                linked=true
                return Response.json({token:'a'.repeat(64)})
            }
            if(url.pathname==='/stats'){
                if(other && (!linked || opts.headers?.['X-Pulse-Viewer']!=='a'.repeat(64)))
                    return new Response('',{status:401})
                return Response.json(fixture)
            }
            if(url.pathname==='/top-apps')
                return Response.json({ram:[{Name:'Browser',Bytes:1200000000,Processes:6}],
                    vram:[{Name:'Time trial',Bytes:5200000000,Processes:1}],source:'Direct'})
            throw Error('Unexpected endpoint '+url.pathname)
        }
    """)
    page.goto(SITE + "/")
    page.wait_for_selector("#board")
    seed(page)
    check_layout(page)
    capture(page, "unfolded")
    page.set_viewport_size(FOLDED)
    check_layout(page)
    capture(page, "front")

    page.click("#gpuCard .expand")
    scrub = page.locator("#scrub")
    assert scrub.is_enabled()
    box = scrub.bounding_box()
    page.mouse.click(box['x'] + box['width'] * 0.35, box['y'] + box['height'] / 2)
    page.wait_for_selector("#resume")
    index = int(scrub.input_value())
    assert 0 < index < 59
    assert page.inner_text("#metrics button:first-child b") == str(sample(index)["load"]) + "%"
    frozen = page.inner_text("#samples")
    page.evaluate("row=>render(row)", dict(sample(59), load=99))
    assert page.inner_text("#samples") == frozen and page.inner_text("#gpu") == "99%"
    page.click("#metrics button:nth-child(2)")
    assert page.inner_text("#samples").endswith(str(sample(index)["gt"]) + " °C")
    capture(page, "inspect")
    scrub.press("ArrowLeft")
    assert int(scrub.input_value()) == index - 1
    page.click("#resume")
    assert page.inner_text("#metrics button:first-child b") == "99%"
    page.click("#done")
    page.click("#memCard .expand")
    page.wait_for_selector("#ranking li")
    assert "Browser" in page.inner_text("#ranking")
    page.click('[data-tab="vram"]')
    assert "Time trial" in page.inner_text("#ranking")
    page.click('#tabs [data-tab="usage"]')
    scrub.press("Home")
    page.click('[data-tab="ram"]')
    assert page.is_hidden("#resume")
    page.click("#done")
    page.set_viewport_size(UNFOLDED)
    check_layout(page)

    # Dismissing the switcher by selecting the current device keeps history.
    page.click("#choose")
    page.click("#pcList button:first-child")
    assert page.evaluate("points.length") == 60
    page.click("#choose")
    page.click("#addPC")
    page.fill("#pcLabel", "Studio")
    page.fill("#pcAddress", "studio.example.ts.net")
    page.fill("#pcCode", "654321")
    page.click("#savePC")
    page.wait_for_selector("#board")
    assert page.inner_text("#pcName") == "Studio"
    page.evaluate("async()=>{linked=false;await poll()}")
    assert page.inner_text("#retry") == "Reconnect"
    page.click("#retry")
    assert page.evaluate("document.querySelector('#pcCode').required")
    page.evaluate("row=>window.fixture=row", sample(59, mac=True))
    page.fill("#pcCode", "654321")
    page.click("#savePC")
    page.wait_for_selector("#board")
    seed(page, mac=True)
    check_layout(page)
    assert page.inner_text("#gameLabel") == "Battery"
    capture(page, "mac")
    page.click("#game .expand")
    assert page.is_hidden("#widgetSetup")
    page.click("#metrics button:nth-child(2)")
    scrub.press("Home")
    assert "0.0 W" in page.inner_text("#samples")
    page.click("#done")
    page.click("#diskCard .expand")
    assert page.is_hidden("#diskTabs")
    page.click("#done")
    assert not errors, errors


if __name__ == "__main__":
    with sync_playwright() as playwright:
        chrome = which("google-chrome") or which("chromium")
        browser = playwright.chromium.launch(executable_path=chrome)
        page = browser.new_page(viewport=UNFOLDED, device_scale_factor=2, is_mobile=True,
                                has_touch=True, reduced_motion="reduce", service_workers="block")
        check(page)
        browser.close()
    print("Pulse phone dashboard checks passed.")

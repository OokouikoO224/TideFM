"""Linux integration test. Use a throwaway directory with empty marker files only."""
from pathlib import Path
from playwright.sync_api import sync_playwright
from subprocess import Popen,PIPE
from tempfile import TemporaryDirectory
import os,sys,struct,zlib,time,zipfile
from contextlib import contextmanager

base=Path(__file__).resolve().parents[1]
fixtures=base/'codec-test/fixtures'
def png():
    def chunk(t,b):return struct.pack('>I',len(b))+t+b+struct.pack('>I',zlib.crc32(t+b))
    return b'\x89PNG\r\n\x1a\n'+chunk(b'IHDR',struct.pack('>IIBBBBB',2,2,8,2,0,0,0))+chunk(b'IDAT',zlib.compress((b'\0'+b'\x00\xad\x82'*2)*2))+chunk(b'IEND',b'')

@contextmanager
def start(root=None):
    with TemporaryDirectory() as config:
        p=Popen([str(base/'linux')]+([str(root)] if root else []),stdout=PIPE,env={**os.environ,'XDG_CONFIG_HOME':config,'LOCALAPPDATA':config},text=True)
        try:
            url=p.stdout.readline().strip()
            assert url.startswith("http://127.0.0.1:")
            yield url
        finally:
            if p.poll() is None:p.terminate()
            p.wait(timeout=5)
with TemporaryDirectory() as temp, sync_playwright() as pw:
    root=Path(temp)/"测试 Vodka (单机) +!";root.mkdir()
    for marker in ['vodka.exe','vise_core.dll','xinput1_4.dll']:(root/marker).touch()
    browser=pw.chromium.launch(headless=True,executable_path=os.environ.get("CHROMIUM","/usr/bin/chromium"),args=['--no-sandbox','--autoplay-policy=no-user-gesture-required'])
    page=browser.new_page(locale="zh-CN",viewport={"width":1310,"height":910})
    page.set_default_timeout(5500)
    page.on('console',lambda m: print(m.type,m.text[:100]) if m.type=="error" else None)
    errors=[]
    page.on("pageerror",lambda e:errors.append(e))
    page.on("dialog",lambda d:d.accept())
    def shot(f):
        if "--screens" in sys.argv:page.screenshot(path=str(base/(f+".png")),full_page=True)
    def until(script):
        end=time.monotonic()+7
        while not page.evaluate(script):
            if time.monotonic()>end:raise AssertionError(script)
            page.wait_for_timeout(30)
    try:
        with start() as url:
            page.goto(url)
            page.wait_for_selector('#pick')
            shot('start')
            page.click("#exit");page.get_by_text("已退出本机管理器").wait_for()
        with start(root) as url:
            page.goto(url);page.click('#install');page.wait_for_selector('#drop')
            data=root/'plugins/gta6-custom-radio'
            assert (root/'plugins/gta6-custom-radio.asi').is_file()
            assert (root/'plugins/tidefm-menu-032.exe').read_bytes()==(base/'manager/tidefm-menu.exe').read_bytes()
            print('PASS landing, launch path with Unicode and punctuation, installation')
            page.uncheck("#onlineCovers")
            page.set_input_files("#files",[fixtures/('Drive.'+ext) for ext in ["mp3","wav","flac","ogg"]]+[fixtures/'broken.mp3'])
            until('document.getElementById("result").innerText.includes("已导入 4 首，跳过 1 首")')
            assert page.locator('.row').count()==4
            page.click('#sample');until('document.getElementById("error").innerText.includes("相同内容")')
            print('PASS 4 imports, duplicate and broken MP3 rejected')
            for i in range(4):
                page.locator(".preview").nth(i).click()
                until('document.querySelector("audio").currentTime>0.08 && !document.querySelector("audio").paused')
                player=page.locator("audio")
                length=player.evaluate('a=>a.duration')
                assert 5.95<length<6.2
                player.evaluate('a=>{a.currentTime=2}')
                until('document.querySelector("audio").currentTime>2.05')
                player.evaluate("a=>a.pause()")
                print('PASS browser playback + seeking',page.inner_text('#artist'),round(length,3))
            page.locator('.row .quiet').first.click()
            until('document.querySelectorAll(".row").length===3')
            page.click('#off');page.locator('.row .quiet').first.click()
            until('document.getElementById("off").innerText.includes("0")')
            page.click('#on');page.locator('.select').first.click()
            page.set_input_files("#text",dict(name="歌词.lrc",mimeType="text/plain",buffer="[00:00.00]潮起\n[00:01.00]潮落\n".encode()))
            until('document.querySelector("#line").textContent==="潮起"')
            page.locator("audio").evaluate("a=>a.currentTime=2")
            until('document.querySelector("#line").textContent==="潮落"')
            page.set_input_files("#image",dict(name="专辑.png",mimeType="image/png",buffer=png()))
            until('document.querySelector("#coverPick").textContent==="更换封面"')
            assert len(list((data/'lyrics').glob("*.lrc")))==1
            print('PASS remove/re-add, LRC sync, PNG')
            page.click('#settings');page.fill('#Name','潮汐 FM')
            assert page.input_value("#Card")=="2" and page.input_value("#Duration")=="6"
            page.fill('#Duration','8')
            page.click('#Shuffle');page.click('#config .primary')
            until('!document.querySelector("dialog").open')
            assert 'station_name=潮汐 FM' in (data/'radio.ini').read_text()
            assert len(list((data/'TideFM-backup').glob('*.ini.bak')))==1
            assert 'now_playing_seconds=8' in (data/'radio.ini').read_text()
            logo=data/'TideFM-station.png'
            sunset=logo.read_bytes()
            assert len(sunset)>500
            page.click('#stationCover')
            page.click('[data-preset=vinyl]')
            shot('presets')
            page.click('#saveStation')
            until('!document.querySelector("#artDialog").open')
            vinyl=logo.read_bytes()
            assert vinyl!=sunset
            page.click('#settings')
            page.click('#editStationArt')
            page.set_input_files('#stationFile',dict(name="测试.png",mimeType="image/png",buffer=png()))
            page.click('#saveStation')
            until('!document.querySelector("#artDialog").open')
            assert logo.read_bytes()!=vinyl and 'station_name=潮汐 FM' in (data/'radio.ini').read_text()
            page.click('#cancel')
            page.click('#stationCover')
            page.click('[data-preset=pulse]')
            page.click('#saveStation')
            until('!document.querySelector("#artDialog").open')
            assert logo.read_bytes()!=sunset and logo.read_bytes()!=vinyl
            print('PASS name, card timer, all presets, upload, configuration backups')
            page.locator('.select').nth(1).click()
            page.fill('#search','rive');assert page.locator(".row").count()==4
            page.fill('#search','no such');assert page.locator(".row").count()==0
            page.fill('#search','')
            page.click('#scan')
            until('document.querySelector("#result").innerText.includes("重新扫描")')
            shot('studio')
            (data/'radio.log').write_text('custom-radio: session started\ncustom-radio: 4 music files\ncustom-radio: [Local Music] test\nnative radio: 10 s of music played\n')
            page.click('#refresh')
            until('document.querySelector("#hint").textContent.includes("本次日志有本地曲目")')
            page.click("#report")
            page.wait_for_selector("#reportText")
            report=page.input_value("#reportText")
            assert "原生播放记录　是" in report and "测试 Vodka" not in report and "Drive" not in report and "test" not in report
            page.click("#closeSummary")
            print('PASS simulated game log and redacted summary')
            page.set_viewport_size({"width":390,"height":844})
            assert page.evaluate('document.documentElement.scrollWidth<=390')
            print('PASS 390px layout')
            page.click("#exit");page.get_by_text("已退出本机管理器").wait_for()
        root=Path(temp)/"Clean";root.mkdir()
        for marker in ['vodka.exe','vise_core.dll','xinput1_4.dll']:(root/marker).touch()
        with start(root) as url:
            page.goto(url);page.click('#install');page.click('#sample')
            until('document.querySelector("#result").innerText.includes("试音曲已加入")')
            page.click('.preview');until('document.querySelector("audio").currentTime>0.08')
            print('PASS built-in MP3 demo, fresh install')
        saved=(root/'plugins/gta6-custom-radio/radio.ini')
        old=b'; preserved old config\r\nstation_name=Night FM\r\nvolume=74\r\ncustom_logo=old.png\r\n'
        saved.write_bytes(old)
        song=next((saved.parent/'music').rglob("*.mp3"))
        before=song.read_bytes()
        with zipfile.ZipFile(base/'manager/upstream.zip') as z:
            orig=z.read('GTA6-Custom-Radio/plugins/gta6-custom-radio.asi')
        mod=root/'plugins/gta6-custom-radio.asi'
        mod.write_bytes(orig)
        menu=root/'plugins/tidefm-menu-032.exe'
        menu.unlink()
        with start(root) as url:
            page.goto(url)
            page.click('#install');page.wait_for_selector('#drop')
            assert mod.read_bytes()==(base/'manager/tidefm.asi').read_bytes()
            assert menu.read_bytes()==(base/'manager/tidefm-menu.exe').read_bytes()
            assert any(file.read_bytes()==orig for file in (saved.parent/'TideFM-backup').glob('*.asi.bak'))
            assert old==saved.read_bytes() and song.read_bytes()==before
            print('PASS v0.2 to v0.3.3 upgrade preserving existing settings and music')
        assert not errors,errors
    except Exception:
        print('DEBUG',errors,page.locator('body').inner_text()[-950:])
        shot('fail');raise
    finally:browser.close()

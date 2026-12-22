"""Check both languages against the real manager in a disposable launcher directory.

Build the Linux test server first (see TESTING.md). Optional TIDE_PREVIOUS_ASI
points to the unmodified v0.3.0 or v0.3.1 binary. No plugin or game is executed here.
"""
import hashlib
import os
import re
import subprocess
import tempfile
import time
from contextlib import contextmanager
from pathlib import Path

from playwright.sync_api import sync_playwright, expect

PROJECT = Path(__file__).resolve().parents[1]
HAN = re.compile(r"[\u3400-\u9fff]")
PREVIOUS = {
    "62fc0ba34f4a8ffdda401ca7d9369e5ac92000305af265ddaf2334256160eea2": "v0.3.0",
    "6c6af3c57895351645f2eadbbabe5064391fa80efebabcd5a7a05ce925724a16": "v0.3.1",
}


@contextmanager
def server(profile, root=None):
    env = dict(os.environ, LOCALAPPDATA=str(profile), XDG_CONFIG_HOME=str(profile))
    cmd = [str(PROJECT / "linux")] + ([str(root)] if root else [])
    proc = subprocess.Popen(cmd, env=env, stdout=subprocess.PIPE, text=True)
    try:
        url = proc.stdout.readline().strip()
        assert url.startswith("http://127.0.0.1:")
        yield url
    finally:
        proc.terminate()
        proc.wait(timeout=5)


def prepare(root):
    root.mkdir()
    for marker in ["vodka.exe", "vise_core.dll", "xinput1_4.dll"]:
        (root / marker).touch()


def until(page, predicate):
    deadline = time.monotonic() + 7
    while not page.evaluate(predicate):
        if time.monotonic() > deadline:
            raise AssertionError(predicate)
        page.wait_for_timeout(25)


def switch(page, locale):
    button = "#langZh" if locale == "zh-CN" else "#langEn"
    page.click(button)
    expect(page.locator("html")).to_have_attribute("lang", locale)
    until(page, "!document.body.hasAttribute('aria-busy')")


def english(page, selector):
    # Real track metadata and the language selector deliberately keep their own text.
    shown = page.inner_text(selector)
    assert not HAN.search(shown.replace("简体中文", "")), (selector, shown)


def verify(browser, temp):
    profile = temp / "profile"
    root = temp / "Vodka"
    prepare(root)
    data = root / "plugins/gta6-custom-radio"
    plugin = root / "plugins/gta6-custom-radio.asi"
    menu = root / "plugins/tidefm-menu-032.exe"
    settings = data / "radio.ini"
    errors, confirms = [], []

    def open_tab(locale):
        tab = browser.new_page(locale=locale, viewport={"width": 1280, "height": 900})
        tab.set_default_timeout(6000)
        tab.on("pageerror", lambda error: errors.append(error))
        tab.on("dialog", lambda d: (confirms.append(d.message), d.accept()))
        return tab

    page = open_tab("en-US")
    with server(profile) as url:
        page.goto(url)
        expect(page.locator("#pick")).to_contain_text("Select vodka.exe")
        english(page, "#welcome")
        switch(page, "zh-CN")
        expect(page.locator("#pick")).to_have_text("选择 vodka.exe")
        page.reload()
        expect(page.locator("#pick")).to_have_text("选择 vodka.exe")
    print("PASS browser default, live translation and reload without a selected launcher")
    with server(profile, root) as url:
        page.goto(url)
        expect(page.locator("#install")).to_have_text("安装电台")
        switch(page, "en")
        expect(page.locator("#install")).to_have_text("Install station")
        page.click("#install")
        page.wait_for_selector("#drop")
        expect(page.locator(".version")).to_have_text("v0.3.2")
        assert menu.read_bytes() == (PROJECT / "manager/tidefm-menu.exe").read_bytes()
        expect(page.locator("#settings")).to_have_text("Station settings")
        expect(page.locator("#sample")).to_have_text("Add test track")
        for part in ["#prefs", "#artDialog", "#summary"]:
            assert not HAN.search(page.locator(part).text_content().replace("简体中文", "")), part
        english(page, "#studio")
        page.click("#settings")
        expect(page.locator("#Card option[value='2']")).to_have_text("Every track")
        page.fill("#Name", "Drive FM")
        page.click('#prefs [data-language="zh-CN"]')
        expect(page.locator("#config .primary")).to_have_text("保存设置")
        expect(page.locator("#Name")).to_have_value("Drive FM")
        page.click('#prefs [data-language="en"]')
        expect(page.locator("#config .primary")).to_have_text("Save settings")
        expect(page.locator("#Name")).to_have_value("Drive FM")
        page.click("#config .primary")
        expect(page.locator("#prefs")).not_to_be_visible()
        page.click("#stationCover")
        page.click('[data-preset="vinyl"]')
        expect(page.locator("#artChoice")).to_contain_text("Cosmic Vinyl")
        page.click('#artDialog [data-language="zh-CN"]')
        expect(page.locator("#artChoice")).to_contain_text("星际黑胶")
        page.click('#artDialog [data-language="en"]')
        expect(page.locator("#artChoice")).to_contain_text("Cosmic Vinyl")
        page.click("#saveStation")
        expect(page.locator("#artDialog")).not_to_be_visible()
        assert "station_name=Drive FM" in settings.read_text()
        page.click("#report")
        page.wait_for_selector("#reportText")
        assert not HAN.search(page.input_value("#reportText"))
        page.click('#summary [data-language="zh-CN"]')
        expect(page.locator("#reportText")).to_have_value(HAN)
        page.click('#summary [data-language="en"]')
        expect(page.locator("#reportText")).not_to_have_value(HAN)
        page.click("#closeSummary")
        page.set_input_files("#files", PROJECT / "codec-test/fixtures/broken.mp3")
        until(page, "!document.body.hasAttribute('aria-busy') && (!!document.querySelector('#result').innerText || !!document.querySelector('#error').innerText)")
        for part in ["#result", "#error"]:
            english(page, part)
        print("PASS English controls, settings, presets, failure feedback and diagnostics")
        page.click("#sample")
        page.wait_for_selector(".preview")
        page.fill("#search", "Radio")
        page.click(".preview")
        until(page, "!document.querySelector('audio').paused && document.querySelector('audio').currentTime > 0.05")
        name = page.inner_text("#song")
        audio = page.locator("audio")
        src = audio.evaluate("el => el.currentSrc")
        assert name and src
        snapshot = {f: f.read_bytes() for f in [plugin, menu, settings, data / "TideFM-station.png", *list((data / "music").rglob("*.mp3"))]}
        switch(page, "zh-CN")
        expect(page.locator("#settings")).to_have_text("电台设置")
        expect(page.locator("#search")).to_have_value("Radio")
        expect(page.locator("#song")).to_have_text(name)
        assert audio.evaluate("el => el.currentSrc") == src and not audio.evaluate("el => el.paused")
        switch(page, "en")
        expect(page.locator("#settings")).to_have_text("Station settings")
        assert audio.evaluate("el => el.currentSrc") == src
        audio.evaluate("el => el.pause()")
        assert all(path.read_bytes() == content for path, content in snapshot.items())
        for width in (390, 820, 1280):
            page.set_viewport_size({"width": width, "height": 860})
            assert page.evaluate("document.documentElement.scrollWidth <= window.innerWidth"), width
            expect(page.locator("#langZh")).to_be_visible()
        print("PASS live switch keeps metadata, search, playing stream, files and config; responsive layouts")
    page.close()

    # Re-use the user profile with a different browser locale, process, port and URL.
    page = open_tab("zh-CN")
    previous = os.environ.get("TIDE_PREVIOUS_ASI")
    if previous:
        original = Path(previous).read_bytes()
        version = PREVIOUS[hashlib.sha256(original).hexdigest()]
        plugin.write_bytes(original)
        menu.unlink()
    with server(profile, root) as url:
        page.goto(url)
        if previous:
            expect(page.locator("#install")).to_have_text("Back up and replace plugin")
            page.click("#install")
            page.wait_for_selector("#drop")
            assert confirms and menu.name in confirms[-1] and not HAN.search(confirms[-1]), confirms
            assert any(f.read_bytes() == original for f in (data / "TideFM-backup").glob("*.asi.bak"))
            assert all(path.read_bytes() == content for path, content in snapshot.items())
            print(f"PASS {version} backup and upgrade preserving artwork, settings and music")
        menu.write_bytes(b"unexpected file")
        page.reload()
        expect(page.locator("#lead")).to_contain_text("Could not verify")
        expect(page.locator("#install")).to_be_hidden()
        assert menu.read_bytes() == b"unexpected file"
        menu.unlink()
        page.click("#check")
        expect(page.locator("#install")).to_have_text("Repair station")
        expect(page.locator("#lead")).to_contain_text("F7 menu program is missing")
        switch(page, "zh-CN")
        expect(page.locator("#lead")).to_contain_text("缺少 F7 菜单程序")
        switch(page, "en")
        page.click("#install")
        page.wait_for_selector("#drop")
        assert all(path.read_bytes() == content for path, content in snapshot.items())
        print("PASS modified F7 helper protected, missing helper repaired with settings and music intact")
        expect(page.locator("#settings")).to_have_text("Station settings")
        switch(page, "zh-CN")
        expect(page.locator("#settings")).to_have_text("电台设置")
    page.close()
    assert not errors, errors
    print("PASS persisted preference overrides browser locale after a manager restart")


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as folder, sync_playwright() as pw:
        browser = pw.chromium.launch(executable_path=os.environ.get("CHROMIUM", "/usr/bin/chromium"),
                                     headless=True, args=["--no-sandbox", "--autoplay-policy=no-user-gesture-required"])
        try:
            verify(browser, Path(folder))
        finally:
            browser.close()

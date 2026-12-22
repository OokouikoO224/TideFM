"""Offline artwork regression. Build ./linux, then run python tests/covers.py."""
import os
import struct
import subprocess
import tempfile
import zlib
from contextlib import contextmanager
from pathlib import Path
from urllib.parse import parse_qs, urlsplit

from playwright.sync_api import expect, sync_playwright

BASE = Path(__file__).resolve().parents[1]


def png(red):
    def chunk(tag, data):
        return struct.pack(">I", len(data)) + tag + data + struct.pack(">I", zlib.crc32(tag + data))
    header = struct.pack(">IIBBBBB", 2, 2, 8, 2, 0, 0, 0)
    pixels = (b"\0" + bytes([red, 81, 130]) * 2) * 2
    return b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", header) + chunk(b"IDAT", zlib.compress(pixels)) + chunk(b"IEND", b"")


def with_cover(audio, image):
    # Replace the bundled synthetic sample's ID3 tag with a single ID3v2.3 APIC.
    if audio.startswith(b"ID3"):
        size = sum(n << shift for n, shift in zip(audio[6:10], (21, 14, 7, 0)))
        audio = audio[10 + size:]
    payload = b"\0image/png\0\x03\0" + image
    frame = b"APIC" + struct.pack(">I", len(payload)) + b"\0\0" + payload
    size = bytes((len(frame) >> shift) & 127 for shift in (21, 14, 7, 0))
    return b"ID3\x03\0\0" + size + frame + audio


@contextmanager
def manager(root, profile):
    env = dict(os.environ, LOCALAPPDATA=str(profile), XDG_CONFIG_HOME=str(profile))
    with subprocess.Popen([BASE / "linux", root], env=env, stdout=subprocess.PIPE, text=True) as proc:
        try:
            url = proc.stdout.readline().strip()
            assert url.startswith("http://127.0.0.1:")
            yield url
        finally:
            proc.terminate()
            proc.wait(timeout=5)


def check(browser, temp):
    root, profile = temp / "Vodka", temp / "profile"
    root.mkdir()
    for marker in ("vodka.exe", "vise_core.dll", "xinput1_4.dll"):
        (root / marker).touch()
    data = root / "plugins/gta6-custom-radio"
    page = browser.new_page(locale="en-US")
    page.set_default_timeout(6000)
    errors, requests = [], []
    page.on("pageerror", lambda error: errors.append(str(error)))

    def offline(route):
        url = urlsplit(route.request.url)
        # Prevent a real query even if the UI accidentally requests one.
        if url.hostname == "127.0.0.1":
            if not url.path.endswith("/fill-cover"):
                return route.continue_()
            query = parse_qs(url.query)
            if query.get("online") == ["0"]:
                requests.append(query["id"][0])
                return route.continue_()
        errors.append("Unexpected network request")
        route.abort()

    page.route("**/*", offline)
    toggle, bulk = page.locator("#onlineCovers"), page.locator("#fillCovers")
    def save_change(control):
        with page.expect_response(lambda r: r.url.endswith("/covers") and r.request.method == "POST") as saved:
            control.click()
        prefs = saved.value.json()
        assert saved.value.ok and prefs["Sources"]
        return [source["ID"] for source in prefs["Sources"] if source["Enabled"]]

    def source(ident, part="input"):
        return page.locator(f'.sourceRow[data-id="{ident}"] {part}')

    with manager(root, profile) as url:
        page.goto(url)
        page.click("#install")
        expect(toggle).to_be_checked()
        expect(page.locator("#coverNotice")).to_contain_text("full paths")
        page.click("#coverSources summary")
        order = page.locator("#sourceOrder")
        expect(order).to_contain_text("Deezer")
        expect(order).to_contain_text("NetEase Cloud Music")
        ids = [s["ID"] for s in page.request.get(url + "covers").json()["Sources"] if s["Enabled"]]
        assert ids[:2] == ["deezer", "netease"] and len(ids) >= 3
        ids[0], ids[1] = ids[1], ids[0]
        assert save_change(source("netease", "button")) == ids
        expect(source("netease", "button")).to_be_disabled()
        for ident in ids[1:]:
            assert save_change(source(ident))[0] == "netease"
        expect(source("netease")).to_be_disabled()
        expect(order).to_have_text("NetEase Cloud Music")
        assert save_change(source("deezer")) == ["netease", "deezer"]
        page.click("#langZh")
        expect(order).to_have_text("网易云音乐 → Deezer")
        expect(source("deezer", "button")).to_have_text("上移")
        page.set_viewport_size({"width": 390, "height": 844})
        assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
        page.set_viewport_size({"width": 1280, "height": 900})
        page.click("#langEn")
        assert save_change(toggle) == ["netease", "deezer"]
        assert page.request.get(url + "covers").json()["Online"] is False
    with manager(root, profile) as url:
        page.goto(url)
        expect(toggle).to_be_visible()
        expect(toggle).not_to_be_checked()
        expect(order).to_have_text("NetEase Cloud Music → Deezer")
        page.click("#coverSources summary")
        expect(source("netease")).to_be_checked()
        expect(source("deezer")).to_be_checked()
        expect(source(ids[2])).not_to_be_checked()
        page.click("#coverSources summary")
        print("PASS source priority, last-source guard, bilingual labels and offline selection across restart")
        original = (BASE / "manager/soundcheck.mp3").read_bytes()
        art, manual = png(70), png(190)
        song = with_cover(original, art)
        page.set_input_files("#files", [
            dict(name="Embedded.mp3", mimeType="audio/mpeg", buffer=song),
            dict(name="Plain.mp3", mimeType="audio/mpeg", buffer=original),
        ])
        expect(page.locator("#coverAction")).to_have_text("Cover check complete · 2 / 2")
        expect(page.locator("#coverStatus")).to_contain_text("Found 1")
        embedded = next((data / "music").rglob("Embedded.mp3"))
        plain = next((data / "music").rglob("Plain.mp3"))
        assert embedded.with_name("cover.png").read_bytes() == art
        assert embedded.read_bytes() == song and plain.read_bytes() == original
        expect(page.locator('.row [data-source="embedded"]')).to_have_count(1)
        expect(page.locator('.row [data-source="fallback"]')).to_have_count(1)
        print("PASS opt-out survives restart, embedded extraction and offline import queue")

        # Move the tagged song out of rotation, then change BOTH covers on
        # disk. A pass over the stale in-memory list would miss these edits.
        page.locator(".row").filter(has_text="Embedded").locator(".quiet").click()
        expect(page.locator("#off")).to_contain_text("1")
        parked = next((data / "TideFM-off").rglob("Embedded.mp3"))
        parked.with_name("cover.png").unlink()
        plain.with_name("cover.png").write_bytes(manual)
        page.click("#langZh")
        expect(bulk).to_have_text("一键补全曲库封面")
        page.fill("#search", "Radio Demo")
        requests.clear()
        bulk.click()
        expect(page.locator("#coverStatus")).to_contain_text("已有 1")
        expect(bulk).to_be_enabled()
        assert requests == [parked.parent.name], requests
        assert parked.with_name("cover.png").read_bytes() == art
        assert plain.with_name("cover.png").read_bytes() == manual
        expect(page.locator("#search")).to_have_value("Radio Demo")
        expect(page.locator('.row [data-source="manual"]')).to_have_text("手动封面")
        page.click("#langEn")
        expect(bulk).to_have_text("Fill missing covers")
        expect(page.locator("#coverStatus")).to_contain_text("Existing 1")
        page.fill("#search", "")
        page.click("#off")
        expect(page.locator('.row [data-source="embedded"]')).to_have_text("Embedded art")
        print("PASS fresh disk scan, parked cover restored, manual image untouched, bilingual summary")

        # Mock only the local library response for a track previously matched
        # online. It must use its actual provider even without a live lookup.
        rows = page.request.get(url + "tracks").json()
        online = next(t for t in rows if t["On"])
        online.update(CoverSource="online", Provider="NetEase Cloud Music")
        page.route("**/tracks", lambda r: r.fulfill(json=rows))
        page.reload()
        page.click(".row .select")
        expect(page.locator('.row [data-source="online"]')).to_have_text("NetEase Cloud Music")
        expect(page.locator("#previewSource")).to_have_text("NetEase Cloud Music")
        page.click("#langZh")
        expect(page.locator("#previewSource")).to_have_text("网易云音乐")
        assert not errors, errors
        print("PASS provider badges on reload and live language switch")


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as temp, sync_playwright() as pw:
        browser = pw.chromium.launch(executable_path=os.getenv("CHROMIUM", "/usr/bin/chromium"), headless=True)
        try:
            check(browser, Path(temp))
        finally:
            browser.close()

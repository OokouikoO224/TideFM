"""Fetch the pinned upstream release only when missing. Python 3.10+."""
import hashlib
from pathlib import Path
import urllib.request
BASE = Path(__file__).resolve().parent
URL = 'https://github.com/kunaiss/GTA-6-Custom-Radio-Station/releases/download/v2.0.1/GTA6-Custom-Radio.zip'
ASSET = '6fe468cde5f7fbe552edf93fdc7f360854b806df27ddb4df58964282d329ead0'
SOURCE = 'https://codeload.github.com/kunaiss/GTA-6-Custom-Radio-Station/zip/refs/tags/v2.0.1'
SOURCE_SHA = 'eeee5c2f9ef6e03fa3021b59c844dadabf6fdb1274d22855b75dab19a5c8eb1a'
SDK = 'https://codeload.github.com/letilav0/VISE/zip/5f08670876891d680828b344b8e0f765ee5199f9'
SDK_SHA = 'd8e9c2dc2c20e36cff984da72d39ab7416b00682f6ec1af8f98e09fdf2bfa6b7'

def ensure(dest, url, want):
    dest.parent.mkdir(exist_ok=True, parents=True)
    if dest.exists():
        data = dest.read_bytes()
    else:
        with urllib.request.urlopen(url, timeout=120) as resp:
            data = resp.read(32*1024*1024)
    if hashlib.sha256(data).hexdigest() != want:
        raise RuntimeError(f'Unexpected SHA-256 of {dest.name}. Check the exact release.')
    if not dest.exists():
        dest.write_bytes(data)
    return dest

def prepare():
    ensure(BASE/'manager/upstream.zip', URL, ASSET)
    if hashlib.sha256((BASE/'manager/soundcheck.mp3').read_bytes()).hexdigest() != '5a1b74efe52ee9944c8c4c4a274fde1fe506bb28b7873972c78ce52217cba485':
        raise RuntimeError('Check out the original Tide FM demo track before building.')

if __name__ == '__main__':
    prepare()

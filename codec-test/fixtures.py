"""Generate six seconds of original music in each supported cross-platform format."""
import array
from math import pi, sin, exp
from pathlib import Path
import subprocess
import sys
import wave

HERE = Path(__file__).resolve().parent
RATE = 48_000
B = 0.375
DURATION = 16 * B


def chord_hz(n):
    return 440 * 2 ** ((n - 69) / 12)


def tone(n, t, damp, duration=B):
    p = (2 * pi * chord_hz(n)) * t
    attack = min(t / 0.005, 1)
    release = min((duration - t) / 0.030, 1)
    return attack * release * exp(-damp * t) * (
        sin(p) + 0.18 * sin(2 * p) + 0.07 * sin(3 * p)
    )


def generate():
    d = HERE / "fixtures"
    d.mkdir(exist_ok=True)
    path = d / "Drive.wav"
    pads = [
        (45, 60, 64, 67, 71),
        (41, 57, 60, 64, 67),
        (48, 59, 62, 64, 67),
        (43, 59, 62, 65, 69),
    ]
    lead = [76, 79, 83, 81, 79, 76, 72, 69, 71, 74, 76, 79, 77, 74, 71, 69]
    samples = array.array("h")
    sr = RATE
    pulses = int(sr * B)
    total = 16 * pulses
    for i in range(total):
        beat, offset = divmod(i, pulses)
        root, l1, r1, l2, r2 = pads[beat // 4]
        bar = (i % (4 * pulses)) / sr
        local = offset / sr
        bass = tone(root, (i % (2 * pulses)) / sr, 2.3, 2 * B)
        key = tone(lead[beat], local, 7)
        lead_gain = 0.125 if beat % 2 == 0 else 0.077
        center = bass * 0.12 + key * lead_gain
        left = 0.054 * (tone(l1,bar,1.7,4*B) + tone(l2,bar,1.7,4*B))
        right = 0.054 * (tone(r1,bar,1.7,4*B) + tone(r2,bar,1.7,4*B))
        fade = min(1, (total-i)/(0.165*sr))
        samples.append(round((center + left + 0.25*right) * fade * 32767))
        samples.append(round((center + right + 0.25*left) * fade * 32767))
    if sys.byteorder != 'little':
        samples.byteswap()
    with wave.open(str(path), 'wb') as w:
        w.setparams((2,2,sr,0,'NONE','not compressed'))
        w.writeframes(samples.tobytes())
    for ext, codec in [('mp3', ['libmp3lame','-b:a','192k']), ('flac', ['flac']), ('ogg',['libvorbis','-q:a','6'])]:
        subprocess.run(['ffmpeg','-hide_banner','-loglevel','error','-nostdin','-y','-i',str(path),
                        '-c:a',*codec,'-metadata','title=海岸试音','-metadata','artist=Radio Demo',
                        str(d / ('Drive.'+ext))], check=True)
    (d/'broken.mp3').write_bytes(b'Not a valid MPEG audio stream.\n' * 8)


if __name__ == '__main__':
    generate()

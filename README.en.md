<p align="center">
  <a href="README.md">简体中文</a> &nbsp;|&nbsp; <strong><a href="README.en.md">English</a></strong>
</p>

<div align="center">
  <img src="manager/ui/mark.svg" width="56" height="56" alt="">
  <h1>Tide FM · 潮汐电台</h1>
  <p>Bring your own playlist to GTA VI Story Mode. Pick your station on the radio wheel and listen as you drive.</p>
  <p>
    <strong><a href="https://github.com/OokouikoO224/TideFM/releases/download/v0.3.0/TideFM-0.3.0-Windows-x64.zip">Download v0.3.0 · Windows x64</a></strong>
    &nbsp; · &nbsp; <a href="https://github.com/OokouikoO224/TideFM/releases">All releases</a>
    &nbsp; · &nbsp; <a href="docs/GUIDE.md">User guide &amp; troubleshooting</a>
    &nbsp; · &nbsp; <a href="CHANGELOG.md">Changelog</a>
  </p>
</div>

![The music manager showing the playlist, album art, playback controls and synced lyrics](docs/images/studio.png)

*The v0.3.0 manager running in a local browser with sample tracks. The in-game Now Playing card and pause menu appear separately.*

Tide FM is an unofficial single-player radio mod. Organize local music and choose your station artwork in the manager. Once you import your tracks, you can close the manager. The plugin handles playback in the car.

The v0.3.0 manager, in-game settings and supporting guides are in Simplified Chinese. The steps below pair English instructions with the labels you'll see on screen.

> **Before you install**
>
> You'll need Windows x64, [Vodka](https://github.com/skuza-oss/vodka) and the standalone version of [VISE](https://github.com/letilav0/VISE). Tide FM targets GTA VI 1.0.2.1 and VISE 0.9.5. The integrated `script-host` is currently unsupported.
>
> v0.3.0 has passed build checks, audio preview tests and a simulated upgrade. In-car audio, Chinese font rendering and keyboard focus still need testing in the game. [See test coverage](TESTING.md)

## Play your first track

1. **Install the station.** Close the game and all Vodka processes. Extract the entire Windows ZIP, run `TideFM.exe`, select the `vodka.exe` you normally use to launch the game, then click **安装电台** (Install station).
2. **Add some music.** Click **添加试音曲** (Add test track) or drag unencrypted MP3, FLAC, PCM WAV or OGG Vorbis files into the library. Each track can be up to 512 MB. Stop the browser preview before launching the game.
3. **Tune in.** Enter Story Mode, get into a vehicle and open the radio wheel. Choose **Custom** or your station name. If you have multiple sources, keep the wheel open and press <kbd>Page Down</kbd> to switch to **Local Music**.

**Upgrading from v0.2?** Open the new manager, select the same launcher and click **备份并替换插件** (Back up and replace plugin). Your music and settings carry over. To show artwork at the start of each track, open **电台设置** (Station settings), choose **每首歌都显示** (Every track), check **显示封面** (Show artwork) and click **保存设置** (Save settings). [Upgrade and rollback guide](docs/GUIDE.md#upgrade)

## Make the station yours

| What you want to do | How to do it |
| --- | --- |
| Change the name and logo | Edit the name in **电台设置** (Station settings). Open **预设与自定义** (Presets and custom artwork), choose a preset or upload a JPG or PNG, then click **保存封面** (Save artwork). Save the station name separately with **保存设置** (Save settings). |
| See what's playing | The Now Playing card reads the title and artist from the track's tags. It uses the cover you added to the track, then falls back to embedded album art or the station logo. Open the radio wheel to see the card again. |
| Manage the playlist and lyrics | Search by title or artist. You can remove a song from rotation and add it back later. Select a track to attach a cover or a synced LRC lyrics file. |
| Adjust in-game settings | Look for **潮汐电台设置** (Tide FM settings) in the pause menu. If you see the <kbd>F7</kbd> prompt, press it to open the standalone panel. The available menu depends on your setup. |

<details>
<summary>Preview the three station logos · Coastal Sunset, Cosmic Vinyl and Deep Sea Waves</summary>

<p align="center"><img src="docs/images/presets.png" width="390" alt="Station artwork picker with Cosmic Vinyl selected"></p>

Custom images can be up to 4 MB and 3,000 pixels on the longest side. The manager crops the center into a 256 × 256 square and saves the station logo separately from individual track covers.

</details>

## Default controls

| <kbd>End</kbd> | <kbd>Home</kbd> | <kbd>Pause</kbd> | <kbd>Page Down</kbd> |
| :---: | :---: | :---: | :---: |
| Next track | Restart or play the previous track | Pause or resume | Switch sources with the wheel open |

**Can you hear the preview but nothing in the car?** Try the **海岸试音** test track, then check **游戏播放检查** (Game playback diagnostics) in the manager. [Troubleshoot playback](docs/GUIDE.md#playback) · [Report an issue](https://github.com/OokouikoO224/TideFM/issues)

## Choose a version

| Version | What's included | Windows x64 |
| --- | --- | --- |
| [v0.3.0](https://github.com/OokouikoO224/TideFM/releases/tag/v0.3.0) | Chinese in-game settings, Now Playing card, custom station name and artwork | [Download ZIP · 17.01 MB](https://github.com/OokouikoO224/TideFM/releases/download/v0.3.0/TideFM-0.3.0-Windows-x64.zip) |
| [v0.2.0](https://github.com/OokouikoO224/TideFM/releases/tag/v0.2.0) | Chinese manager with the original English game plugin, for rollback or comparison | [Download ZIP · 14.79 MB](https://github.com/OokouikoO224/TideFM/releases/download/v0.2.0/TideFM-0.2.0-Windows-x64.zip) |

Both Windows packages include the manager, plugin and a test track. GitHub's **Source code** archives are for developers. Each release lists the SHA-256 checksum for its Windows ZIP.

## Development and licensing

- [Build from source](docs/BUILD.md) · [Test results](TESTING.md) · [Compare the two versions](https://github.com/OokouikoO224/TideFM/compare/v0.2.0...v0.3.0)
- **Storage and network access** — Importing copies music to the drive that holds your launcher. In-game lyrics are off by default. If you enable them and no local lyrics match, the plugin may send the track title, artist and duration to LRCLIB. You decide whether to copy and share a diagnostic summary.
- **Credits** — Tide FM builds on [GTA6 Custom Radio v2.0.1](https://github.com/kunaiss/GTA-6-Custom-Radio-Station/tree/168661c3c344bc09fe6ffdd8d7fe1b20fe0d9a66) by kunaiss, Switchbladd and the upstream contributors. Tide FM adds a Chinese music manager, localized menus, a Now Playing card and station artwork.
- **Licensing** — Tide FM and the upstream radio code use [GPL-3.0-or-later](LICENSE.txt). [Go](LICENSE-Go.txt), Rust, Barlow, MinHook and other components retain their own licenses. The downloads do not include the game, launcher, VISE or a commercial music library.

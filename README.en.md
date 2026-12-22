<p align="center">
  <a href="README.md">简体中文</a> &nbsp;|&nbsp; <strong><a href="README.en.md">English</a></strong>
</p>

<div align="center">
  <img src="manager/ui/mark.svg" width="56" height="56" alt="">
  <h1>Tide FM</h1>
  <p>Bring your own playlist to GTA VI Story Mode. Pick your station on the radio wheel and listen as you drive.</p>
  <p>
    <strong><a href="https://github.com/OokouikoO224/TideFM/releases/download/v0.3.3/TideFM-0.3.3-Windows-x64.zip">Download v0.3.3 · Windows x64</a></strong>
    &nbsp; · &nbsp; <a href="https://github.com/OokouikoO224/TideFM/releases">All releases</a>
    &nbsp; · &nbsp; <a href="docs/GUIDE.md">User guide &amp; troubleshooting</a>
    &nbsp; · &nbsp; <a href="CHANGELOG.md">Changelog</a>
  </p>
</div>

> **v0.3.3** extracts embedded art and fills missing covers from four selectable sources. For an existing library, click **Fill missing covers**. The game plugin and F7 window are unchanged from v0.3.2. [F7 troubleshooting in Chinese](docs/GUIDE.md#f7)

![The music manager showing the playlist, album art, playback controls and synced lyrics](docs/images/studio.en.png)

*The v0.3.1 manager running in a local browser with sample tracks. The in-game Now Playing card and pause menu appear separately.*

Tide FM is an unofficial single-player radio mod. Organize local music and choose your station artwork in the manager. Once you import your tracks, you can close the manager. The plugin handles playback in the car.

## Choose your language

- **Manager** — Click **English** at the top of the page. On first launch, Tide FM uses your browser language. Switching languages keeps your playlist and the current preview in place.
- **In the game** — Open **Tide FM Settings** in the pause menu, or press <kbd>F7</kbd> when prompted. Select the first row, **Language**, on the **Playback** tab to switch languages. The standalone F7 panel also has a language button. If the menu starts in Chinese, look for **English**.

The manager and the game remember their choices separately. The game initially follows your Windows display language. A previously loaded menu title may take a restart to refresh.

> **Before you install**
>
> You'll need Windows x64, [Vodka](https://github.com/skuza-oss/vodka) and the standalone version of [VISE](https://github.com/letilav0/VISE). Tide FM targets GTA VI 1.0.2.1 and VISE 0.9.5. The integrated `script-host` is currently unsupported.
>
> v0.3.3 has passed build checks, audio preview tests and a simulated upgrade. A player confirmed album artwork in the game with the preview build. In-car audio, Chinese font rendering and keyboard focus still need testing in the game. [See test coverage](TESTING.md)

## Play your first track

1. **Install the station.** Close the game and all Vodka processes. Extract the entire Windows ZIP, run `TideFM.exe`, select the `vodka.exe` you normally use to launch the game, then click **Install station**.
2. **Add some music.** Click **Add test track** or drag unencrypted MP3, FLAC, PCM WAV or OGG Vorbis files into the library. Each track can be up to 512 MB. Stop the browser preview before launching the game.
3. **Tune in.** Enter Story Mode, get into a vehicle and open the radio wheel. Choose **Custom** or your station name. If you have multiple sources, keep the wheel open and press <kbd>Page Down</kbd> to switch to **Local Music**.

**Already using v0.3.2?** Close the game and the old manager. Start the new `TideFM.exe` and select the same launcher. Your plugin and library are ready to use. For older versions, choose **Back up and replace plugin** when prompted. [Upgrade and rollback guide](docs/GUIDE.md#upgrade)

## Using the F7 panel

Pause the game and press <kbd>F7</kbd> when prompted. Pick **Sources**, **Stations** or another tab from the dropdown. You can also press <kbd>Ctrl</kbd> + <kbd>Tab</kbd> for the next tab or add <kbd>Shift</kbd> for the previous one. Press <kbd>F7</kbd> again to close the panel and return to the game, even in a submenu or while editing.

The manager installs `tidefm-menu-032.exe` alongside `gta6-custom-radio.asi` in `plugins`. The plugin starts the panel in a separate foreground process to receive keyboard and mouse input. You can close the manager. If your setup shows the native sidebar entry, use it as usual. Input handling still needs testing in the game.

If the panel stays hidden, try borderless windowed mode. If F7 also switches the camera, try temporarily disabling first-person view in Vodka.

## Show album art in the game

1. Quit the game and open the v0.3.3 manager. New imports get artwork automatically. For an existing library, click **Fill missing covers**. You can cancel the scan at any time. Each track shows the source of its artwork.
2. The order is **manual cover → embedded art → online art → station logo**. The manager extracts common JPG and PNG pictures from MP3 and FLAC files. It preserves manual covers. To correct a match, select the track and click **Replace cover**. Choose a JPG or PNG up to 4 MB and 3,000 × 3,000 pixels.
3. In **Station settings**, set **Now Playing card** to **Every track**, enable **Show artwork** and click **Save settings**. Restart the game and play that track in a car. Look at the left of the card or the thumbnail in the standalone F7 panel. The radio wheel keeps the station logo.

**Search sources** starts with Deezer, followed by NetEase Cloud Music, TheAudioDB and MusicBrainz with Cover Art Archive. Expand the list to choose sources. Click **Move up** to change priority. If a service is unavailable, a match is uncertain or the image is invalid, the manager tries the next source. It stops at the first reliable cover. Reordering keeps existing pictures.

**Look up missing covers online** is on by default. Searches run on import or bulk fill for managed tracks missing artwork. Each queried source receives only the artist, title and version as search terms. These may come from the filename. Album and duration checks happen locally. Audio and full paths stay on your computer. Turn off lookup to use local extraction only. [More troubleshooting in Chinese](docs/GUIDE.md#album-art)

## Make the station yours

| What you want to do | How to do it |
| --- | --- |
| Change the name and logo | Edit the name in **Station settings**. Open **Presets and custom artwork**, choose a preset or upload a JPG or PNG, then click **Save artwork**. Save the station name separately with **Save settings**. |
| See what's playing | The Now Playing card reads the title and artist from the track's tags. It shows the track cover when available and falls back to the station logo. Open the radio wheel to see the card again. |
| Manage the playlist and lyrics | Search by title or artist. You can remove a song from rotation and add it back later. Select a track to attach a cover or a synced LRC lyrics file. |
| Adjust in-game settings | Look for **Tide FM Settings** in the pause menu. If you see the <kbd>F7</kbd> prompt, press it to open the standalone panel. The available menu depends on your setup. |

<details>
<summary>Preview the three station logos · Coastal Sunset, Cosmic Vinyl and Deep Sea Waves</summary>

<p align="center"><img src="docs/images/presets.en.png" width="390" alt="Station artwork picker with Cosmic Vinyl selected"></p>

Custom images can be up to 4 MB and 3,000 pixels on the longest side. The manager crops the center into a 256 × 256 square and saves the station logo separately from individual track covers.

</details>

## Default controls

| <kbd>End</kbd> | <kbd>Home</kbd> | <kbd>Pause</kbd> | <kbd>Page Down</kbd> |
| :---: | :---: | :---: | :---: |
| Next track | Restart or play the previous track | Pause or resume | Switch sources with the wheel open |

**Can you hear the preview but nothing in the car?** Click **Add test track**, play it in the car, then check **Game playback diagnostics** in the manager. [Troubleshoot playback](docs/GUIDE.md#playback) · [Report an issue](https://github.com/OokouikoO224/TideFM/issues)

## Choose a version

| Version | What's included | Windows x64 |
| --- | --- | --- |
| [v0.3.3](https://github.com/OokouikoO224/TideFM/releases/tag/v0.3.3) | Embedded art, four search sources and one-click cover lookup | [Download ZIP](https://github.com/OokouikoO224/TideFM/releases/download/v0.3.3/TideFM-0.3.3-Windows-x64.zip) |
| [v0.3.2](https://github.com/OokouikoO224/TideFM/releases/tag/v0.3.2) | F7 input isolation, dropdown navigation and Ctrl + Tab shortcuts | [Download ZIP](https://github.com/OokouikoO224/TideFM/releases/download/v0.3.2/TideFM-0.3.2-Windows-x64.zip) |
| [v0.3.1](https://github.com/OokouikoO224/TideFM/releases/tag/v0.3.1) | English and Simplified Chinese for the manager and in-game settings, with separate language preferences | [Download ZIP](https://github.com/OokouikoO224/TideFM/releases/download/v0.3.1/TideFM-0.3.1-Windows-x64.zip) |
| [v0.3.0](https://github.com/OokouikoO224/TideFM/releases/tag/v0.3.0) | Chinese in-game settings, Now Playing card, custom station name and artwork | [Download ZIP · 17.01 MB](https://github.com/OokouikoO224/TideFM/releases/download/v0.3.0/TideFM-0.3.0-Windows-x64.zip) |
| [v0.2.0](https://github.com/OokouikoO224/TideFM/releases/tag/v0.2.0) | Chinese manager with the original English game plugin, for rollback or comparison | [Download ZIP · 14.79 MB](https://github.com/OokouikoO224/TideFM/releases/download/v0.2.0/TideFM-0.2.0-Windows-x64.zip) |

Each Windows package includes the manager, plugin and a test track. GitHub's **Source code** archives are for developers. Each release lists the SHA-256 checksum for its Windows ZIP.

## Development and licensing

The detailed guides, changelog and test notes are in Simplified Chinese.

- [Build from source](docs/BUILD.md) · [Test results](TESTING.md) · [Compare v0.3.2 and v0.3.3](https://github.com/OokouikoO224/TideFM/compare/v0.3.2...v0.3.3)
- **Storage and network access** — Importing copies music to the drive that holds your launcher. You can disable online cover lookup or turn off individual sources in the library. In-game lyrics are off by default. If you enable them and no local lyrics match, the plugin may send the track title, artist and duration to LRCLIB. You decide whether to copy and share a diagnostic summary.
- **Credits** — Tide FM builds on [GTA6 Custom Radio v2.0.1](https://github.com/kunaiss/GTA-6-Custom-Radio-Station/tree/168661c3c344bc09fe6ffdd8d7fe1b20fe0d9a66) by kunaiss, Switchbladd and the upstream contributors. Tide FM adds a bilingual music manager, localized menus, a Now Playing card and station artwork.
- **Licensing** — Tide FM and the upstream radio code use [GPL-3.0-or-later](LICENSE.txt). [Go](LICENSE-Go.txt), Rust, Barlow, MinHook and other components retain their own licenses. The downloads do not include the game, launcher, VISE or a commercial music library.

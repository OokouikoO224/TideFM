// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"math"
	"strings"
	"testing"
)

func TestCoverHarborRemix(t *testing.T) {
	track := Track{File: "Tidal Hours _ Harbor - Waves (Harbor Remix).flac",
		AudioInfo: AudioInfo{Title: "Waves", Artist: "Tidal Hours", Album: "Waves EP", Seconds: 191.35}}
	q := makeCoverQuery(track)
	if q != (coverQuery{Title: "Waves", Artist: "Tidal Hours", Album: "Waves EP", Version: "Harbor Remix", Seconds: 191.35}) {
		t.Fatal(q)
	}
	hit := coverCandidate{Title: "Waves (Harbor Remix)", Version: "(Harbor Remix)", Artist: "Tidal Hours", Album: "Waves EP", ReleaseID: "1234", Seconds: 191}
	misses := []coverCandidate{
		{Title: "Waves (Harbor Extended Club Remix)", Artist: hit.Artist, Album: hit.Album, ReleaseID: "extended", Seconds: 287, Score: 100},
		{Title: "Waves", Artist: hit.Artist, Album: hit.Album, ReleaseID: "studio", Seconds: 191.35, Score: 100},
		{Title: "Waves", Version: "(Live)", Artist: hit.Artist, Album: hit.Album, ReleaseID: "live", Seconds: 191.35, Score: 100},
		{Title: "Waves [Another Remix]", Artist: hit.Artist, Album: hit.Album, ReleaseID: "another", Seconds: 191.35, Score: 100},
		{Title: "Waves (Harbor Remix)", Version: "Radio Edit", Artist: hit.Artist, Album: hit.Album, ReleaseID: "conflict", Seconds: 191.35, Score: 100},
	}
	if _, ok := chooseCover(q, misses); ok {
		t.Fatal("accepted a different edition")
	}
	for _, all := range [][]coverCandidate{append(misses, hit), append([]coverCandidate{hit}, misses...)} {
		if c, ok := chooseCover(q, all); !ok || c != hit {
			t.Fatal(c, ok)
		}
	}
	for _, c := range []coverCandidate{
		{Title: "WAVES", Version: "Harbor remix", Artist: hit.Artist, Album: hit.Album, ReleaseID: "v", Seconds: 192},
		{Title: "Waves [Harbor Remix]", Artist: hit.Artist, Album: "Waves", ReleaseID: "title", Seconds: 192},
		{Title: "Waves", Artist: hit.Artist, Album: "Waves (Harbor Remix)", ReleaseID: "album", Seconds: 192},
	} {
		if got, ok := chooseCover(q, []coverCandidate{c}); !ok || got != c {
			t.Fatal(c, ok)
		}
	}
}

func TestCoverTagPrecedenceAndUnicode(t *testing.T) {
	for _, tc := range []struct {
		title, artist, file string
		want                coverQuery
	}{
		{"", "", "周杰伦 - 晴天.flac", coverQuery{Title: "晴天", Artist: "周杰伦"}},
		{"王菲 - 红豆", "", "王菲 - 红豆.MP3", coverQuery{Title: "红豆", Artist: "王菲"}},
		{"春風", "", "歌手 — 春風.ogg", coverQuery{Title: "春風", Artist: "歌手"}},
		{"", "歌手", "标题.wav", coverQuery{Title: "标题", Artist: "歌手"}},
		{"Title - Part Two", "Artist", "Wrong - Another (Live).mp3", coverQuery{Title: "Title - Part Two", Artist: "Artist"}},
		{"Song (A Dream)", "Artist", "other.mp3", coverQuery{Title: "Song (A Dream)", Artist: "Artist"}},
		{"Song (Radio Edit)", "Artist", "Artist - Song (Remix).mp3", coverQuery{Title: "Song", Artist: "Artist", Version: "Radio Edit"}},
		{"Song", "Artist", "Other - Song (Acoustic).mp3", coverQuery{Title: "Song", Artist: "Artist"}},
		{"夜曲（现场版）", "歌手", "123.flac", coverQuery{Title: "夜曲", Artist: "歌手", Version: "现场版"}},
	} {
		tr := Track{File: tc.file, AudioInfo: AudioInfo{Title: tc.title, Artist: tc.artist}}
		if got := makeCoverQuery(tr); got != tc.want {
			t.Errorf("%s: %+v, want %+v", tc.file, got, tc.want)
		}
	}
	q := coverQuery{Title: "ＤＯＮ’Ｔ 忘记", Artist: "ＭＵＳＩＣ", Album: "专辑", Seconds: 100}
	c := coverCandidate{Title: "Don't 忘记", Artist: "Music", Album: "专辑", Seconds: 101, ReleaseID: "1"}
	if _, ok := chooseCover(q, []coverCandidate{c}); !ok {
		t.Fatal("width, case or curly apostrophe mismatch")
	}
}

func TestCoverPrivateFields(t *testing.T) {
	for _, name := range []string{"unknown", "Track 01", "\x00broken", "crazy\ntext", "www.example.com", "https://example.com", "file:secret", "私密/路径", `D:\private\secret`, "/home/user/track", "another.flac", "ab\u202Ename", strings.Repeat("a", 999)} {
		tr := Track{AudioInfo: AudioInfo{Title: name, Artist: "Example"}}
		if got := makeCoverQuery(tr); got != (coverQuery{}) {
			t.Errorf("unsafe title %q: %+v", name, got)
		}
		tr = Track{File: name + " - Song.flac"}
		if got := makeCoverQuery(tr); got != (coverQuery{}) {
			t.Errorf("unsafe artist %q: %+v", name, got)
		}
	}
	tr := Track{File: `D:\music\Singer - Test.mp3`, AudioInfo: AudioInfo{Title: "Track", Artist: "Singer", Album: "https://example.org"}}
	if q := makeCoverQuery(tr); q != (coverQuery{Title: "Track", Artist: "Singer"}) {
		t.Fatal(q)
	}
}

func TestCoverConfidence(t *testing.T) {
	q := coverQuery{Title: "Song", Artist: "Artist", Album: "Album", Seconds: 180}
	base := coverCandidate{Title: q.Title, Artist: q.Artist, Album: q.Album, ReleaseID: "abc", Seconds: 181}
	for _, mutate := range []func(*coverCandidate){
		func(c *coverCandidate) { c.Artist = "Different" },
		func(c *coverCandidate) { c.Title += " (Live)" },
		func(c *coverCandidate) { c.Version = "Remix" },
		func(c *coverCandidate) { c.Album = "Another Album" },
		func(c *coverCandidate) { c.Seconds = 188 },
		func(c *coverCandidate) { c.Seconds = math.NaN() },
		func(c *coverCandidate) { c.Seconds = 0 },
		func(c *coverCandidate) { c.ReleaseID = "" },
		func(c *coverCandidate) { c.Score = 50 },
	} {
		c := base
		mutate(&c)
		if _, ok := chooseCover(q, []coverCandidate{c}); ok {
			t.Error("weak match", c)
		}
	}
	alt := base
	alt.Album = "Album (Deluxe Edition)"
	alt.ReleaseID = "deluxe"
	alt.Score = 100
	if got, ok := chooseCover(q, []coverCandidate{alt, base}); !ok || got != base {
		t.Fatal("exact album lost", got)
	}
	q.Album = ""
	if _, ok := chooseCover(q, []coverCandidate{base, alt}); ok {
		t.Fatal("guessed between equally plausible releases")
	}
	alt.Album = base.Album
	if _, ok := chooseCover(q, []coverCandidate{base, alt}); !ok {
		t.Fatal("rejected duplicate pressings")
	}
}

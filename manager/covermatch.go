// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"math"
	"path"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

type coverQuery struct {
	Title, Artist, Album, Version string
	Seconds                       float64
}

type coverCandidate struct {
	Title, Artist, Album, Version, ReleaseID, ProviderID string
	Seconds                                              float64
	Score                                                int
}

var (
	coverSeparator   = regexp.MustCompile(`\s+[-–—－]\s+`)
	coverCredit      = regexp.MustCompile(`(?i)\s+(?:_|&|feat\.?|featuring|ft\.?|with|vs\.?)\s+`)
	coverSuffix      = regexp.MustCompile(`(?:[\[（(【]([^\[\]（）()【】]+)[\]）)】]|\s+[-–—－]\s+(.+))$`)
	coverEdition     = regexp.MustCompile(`(?i)\b(re[- ]?mix(es)?|mix|edit|version|edition|live|instrumental|acoustic|extended|demo|dub|rework|remaster(ed)?|karaoke|sped up|slowed|nightcore|unplugged|a ?cap+pella|cover|vip|clean|explicit)\b|混音|现场|現場|伴奏|纯音乐|純音樂|翻唱|重制版|重製版|加速版|慢速版`)
	coverUnsafe      = regexp.MustCompile(`(?i)[/\\／＼@]|(?:^|\s)(?:[a-z]|file|https?|ftp|mailto)[:：]|www\.|\.(com|net|org|cn|io|fm|dev|test|invalid|mp3|flac|ogg|wav|m4a|aac|wma|opus)\b|\p{Cc}|\p{Cf}`)
	coverPlaceholder = regexp.MustCompile(`^(unknown( artist| album| title)?|various artists|untitled|track ?[0-9]+|未知(歌手|艺术家|专辑|曲目)?|群星)$`)
)

// Normalize for comparison only. The query keeps the original Unicode spelling.
func coverKey(s string) string {
	var b strings.Builder
	gap := false
	for _, r := range s {
		if r >= '！' && r <= '～' {
			r -= 0xfee0
		}
		r = unicode.ToLower(r)
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			if gap && b.Len() > 0 {
				b.WriteByte(' ')
			}
			b.WriteRune(r)
			gap = false
		} else if r != '\'' && r != '’' && !unicode.IsMark(r) {
			gap = true
		}
	}
	return b.String()
}

// Never submit a path, URL, malformed/oversized tag or placeholder as metadata.
func invalidCoverText(s string) bool {
	return len(s) > 640 || !utf8.ValidString(s) || coverUnsafe.MatchString(s)
}

func coverText(s string) string {
	if invalidCoverText(s) {
		return ""
	}
	s = strings.Join(strings.Fields(s), " ")
	if k := coverKey(s); k == "" || coverPlaceholder.MatchString(k) {
		return ""
	}
	return s
}

// Strip recognized edition suffixes only. Parentheses may be part of the title.
func splitCoverVersion(title string) (string, string) {
	m := coverSuffix.FindStringSubmatch(title)
	if m != nil {
		v := strings.TrimSpace(m[1] + m[2])
		if base := strings.TrimSpace(strings.TrimSuffix(title, m[0])); base != "" && coverEdition.MatchString(v) {
			return base, v
		}
	}
	return title, ""
}

func coverPrimary(artist string) string {
	return coverKey(coverCredit.Split(artist, 2)[0])
}

func makeCoverQuery(t Track) coverQuery {
	if t.Issue != "" || invalidCoverText(t.Artist) || invalidCoverText(t.Title) || math.IsNaN(t.Seconds) || math.IsInf(t.Seconds, 0) || t.Seconds < 0 {
		return coverQuery{}
	}
	q := coverQuery{Title: coverText(t.Title), Artist: coverText(t.Artist), Album: coverText(t.Album), Seconds: t.Seconds}
	// listTracks fills missing titles with the file stem. Never send the full
	// filename as an artist, and never replace good tags with a filename guess.
	var stem string
	if allowed(t.File) {
		stem = coverText(strings.TrimSuffix(t.File, path.Ext(t.File)))
	}
	fileTitle, fileArtist := stem, ""
	if p := coverSeparator.Split(stem, 2); len(p) == 2 {
		fileArtist, fileTitle = coverText(p[0]), coverText(p[1])
	}
	fileTitle, fileVersion := splitCoverVersion(fileTitle)
	q.Title, q.Version = splitCoverVersion(q.Title)
	artistAgrees := fileArtist == "" || q.Artist == "" || coverPrimary(fileArtist) == coverPrimary(q.Artist)
	if q.Title == "" || (fileArtist != "" && coverText(t.Title) == stem) {
		if !artistAgrees {
			return coverQuery{}
		}
		q.Title, q.Version = fileTitle, fileVersion
	}
	if coverKey(fileTitle) == coverKey(q.Title) {
		if q.Artist == "" {
			q.Artist = fileArtist
		}
		// A tagged "Waves" can be "Waves (Harbor Remix)" on disk. Only
		// borrow the qualifier when the base track and artist agree.
		if q.Version == "" && artistAgrees {
			q.Version = fileVersion
		}
	}
	if coverText(q.Title) == "" || q.Artist == "" {
		return coverQuery{}
	}
	return q
}

func coverAlbumKey(album string) string {
	base, _ := splitCoverVersion(album)
	key := coverKey(base)
	for _, end := range []string{" ep", " single", " deluxe", " remastered"} {
		key = strings.TrimSuffix(key, end)
	}
	return key
}

func coverRank(q coverQuery, c coverCandidate) (int, bool) {
	if strings.TrimSpace(c.ReleaseID) == "" || c.Score < 0 || c.Score > 100 || (c.Score != 0 && c.Score < 75) ||
		c.Seconds < 0 || math.IsNaN(c.Seconds) || math.IsInf(c.Seconds, 0) {
		return 0, false
	}
	title, edition := splitCoverVersion(c.Title)
	if coverKey(title) != coverKey(q.Title) {
		return 0, false
	}
	artistExact := coverKey(q.Artist) == coverKey(c.Artist)
	if !artistExact && (coverPrimary(q.Artist) != coverPrimary(c.Artist) ||
		(coverPrimary(q.Artist) != coverKey(q.Artist) && coverPrimary(c.Artist) != coverKey(c.Artist))) {
		return 0, false
	}
	// Catalogs can put remix details in the track title, version field, or
	// the title of a separately issued single. A duration match alone is
	// never evidence that the requested remix is the recording we found.
	if strings.TrimSpace(c.Version) != "" {
		if edition != "" && coverKey(edition) != coverKey(c.Version) {
			return 0, false
		}
		edition = c.Version
	}
	if base, v := splitCoverVersion(c.Album); edition == "" && coverKey(base) == coverKey(q.Title) && coverEdition.MatchString(v) {
		edition = v
	}
	if coverKey(edition) != coverKey(q.Version) {
		return 0, false
	}

	rank := 0
	if artistExact {
		rank += 6
	}
	albumExact := q.Album != "" && coverKey(q.Album) == coverKey(c.Album)
	if albumExact {
		rank += 20
	} else if q.Album != "" {
		if c.Album == "" || coverAlbumKey(q.Album) != coverAlbumKey(c.Album) {
			return 0, false
		}
		rank += 7
		// A catalog may omit the EP suffix. Prefer that pressing over a
		// separately released remix single when both match the recording.
		if coverKey(c.Album) == coverAlbumKey(q.Album) && strings.HasSuffix(coverKey(q.Album), " ep") {
			rank += 7
		}
	}
	if q.Seconds > 0 && c.Seconds > 0 {
		delta := math.Abs(q.Seconds - c.Seconds)
		if delta > math.Min(4, math.Max(1, 0.02*q.Seconds)) {
			return 0, false
		}
		rank += 12 - int(delta*2)
	} else if !albumExact || !artistExact || c.Score < 90 {
		return 0, false
	}
	if c.Score > 0 {
		rank += (c.Score - 75) / 5
	}
	return rank, true
}

func chooseCover(q coverQuery, candidates []coverCandidate) (coverCandidate, bool) {
	if coverText(q.Title) == "" || coverText(q.Artist) == "" || q.Seconds < 0 || math.IsNaN(q.Seconds) || math.IsInf(q.Seconds, 0) {
		return coverCandidate{}, false
	}
	var best coverCandidate
	top := -1
	for _, c := range candidates {
		if rank, ok := coverRank(q, c); ok && rank > top {
			best, top = c, rank
		}
	}
	if top < 0 {
		return coverCandidate{}, false
	}
	// Multiple pressings of one album are fine. Do not guess between a
	// compilation and a different album on a tiny search-score difference.
	for _, c := range candidates {
		if c.ReleaseID == best.ReleaseID || (best.Album != "" && coverKey(best.Album) == coverKey(c.Album)) {
			continue
		}
		if rank, ok := coverRank(q, c); ok && top-rank < 6 {
			return coverCandidate{}, false
		}
	}
	return best, true
}

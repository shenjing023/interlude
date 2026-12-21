package source

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"
)

// FallbackCandidate pairs a candidate track from another source with its match score.
type FallbackCandidate struct {
	Track
	Score       int
	SourceLabel string
}

const (
	fallbackMinScore        = 30
	fallbackFastScore       = 150
	fallbackSourceTimeout   = 4 * time.Second
	fallbackPeerGraceWindow = 1100 * time.Millisecond
)

var negativeFallbackCues = []string{
	"翻唱", "cover", "翻弹", "翻奏", "鬼畜", "教学", "教程",
	"吉他谱", "钢琴谱", "reaction", "伴奏", "karaoke", "ktv",
	"消音", "纯音乐", "instrumental", "dj", "remix", "慢摇",
	"sped up", "nightcore", "8d", "合集", "串烧", "循环",
	"1小时", "1 hour", "一小时", "片段", "剪辑", "高能",
}

var liveFallbackCues = []string{"live", "现场", "演唱会", "音乐节"}

var positiveFallbackCues = []string{
	"official audio", "官方", "hi-res", "hires", "flac", "无损", "原版", "音质",
}

// DetectVersion extracts a concise version tag (Live, 翻唱, 伴奏, Remix) from a
// track title so fallback pickers can distinguish studio versions from variants.
func DetectVersion(title string) string {
	low := strings.ToLower(strings.TrimSpace(title))
	if low == "" {
		return ""
	}
	for _, cue := range liveFallbackCues {
		if strings.Contains(low, cue) {
			return "Live"
		}
	}
	for _, cue := range []string{"翻唱", "cover", "翻弹", "翻奏"} {
		if strings.Contains(low, cue) {
			return "翻唱"
		}
	}
	for _, cue := range []string{"伴奏", "karaoke", "ktv", "消音", "instrumental"} {
		if strings.Contains(low, cue) {
			return "伴奏"
		}
	}
	for _, cue := range []string{"remix", "dj", "慢摇", "sped up", "nightcore"} {
		if strings.Contains(low, cue) {
			return "Remix"
		}
	}
	return ""
}

// PrimaryArtist returns the leading artist name before common delimiters.
func PrimaryArtist(artist string) string {
	s := strings.TrimSpace(artist)
	if s == "" {
		return ""
	}
	for _, sep := range []string{"/", "、", ",", "，", "&", " feat.", " ft."} {
		if idx := strings.Index(strings.ToLower(s), sep); idx > 0 {
			s = strings.TrimSpace(s[:idx])
		}
	}
	return s
}

// FallbackQuery builds a concise search query for cross-source matching.
func FallbackQuery(target Track) string {
	title := cleanBaseTitle(target.Title)
	if title == "" {
		title = strings.TrimSpace(target.Title)
	}
	artist := PrimaryArtist(target.Artist)
	if artist != "" && !strings.Contains(strings.ToLower(title), strings.ToLower(artist)) {
		return strings.TrimSpace(title + " " + artist)
	}
	return title
}

// RankFallbackCandidates scores and sorts candidate tracks from alternate sources
// against the target track, filtering out low-confidence or non-original matches.
func RankFallbackCandidates(target Track, candidates []Track, labelOf func(string) string) []FallbackCandidate {
	targetTitle := normalizeText(cleanBaseTitle(target.Title))
	targetFull := normalizeText(target.Title)
	targetArtist := normalizeText(PrimaryArtist(target.Artist))
	targetLower := strings.ToLower(target.Title + " " + target.Artist)

	out := make([]FallbackCandidate, 0, len(candidates))
	for _, c := range candidates {
		if c.ID == "" || c.Title == "" {
			continue
		}
		score := scoreCandidate(target, targetTitle, targetFull, targetArtist, targetLower, c)
		if score < fallbackMinScore {
			continue
		}
		lbl := c.Source
		if labelOf != nil {
			if l := labelOf(c.Source); l != "" {
				lbl = l
			}
		}
		if c.Version == "" {
			c.Version = DetectVersion(c.Title)
		}
		out = append(out, FallbackCandidate{
			Track:       c,
			Score:       score,
			SourceLabel: lbl,
		})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		if target.Seconds > 0 {
			di := absInt(out[i].Seconds - target.Seconds)
			dj := absInt(out[j].Seconds - target.Seconds)
			if di != dj {
				return di < dj
			}
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func scoreCandidate(target Track, targetTitle, targetFull, targetArtist, targetLower string, cand Track) int {
	score := 0
	candTitle := normalizeText(cleanBaseTitle(cand.Title))
	candFull := normalizeText(cand.Title)
	candArtist := normalizeText(cand.Artist)
	candCombined := candFull + " " + candArtist
	candLower := strings.ToLower(cand.Title + " " + cand.Artist)

	// 1. Title similarity.
	if targetTitle != "" {
		switch {
		case candTitle == targetTitle || candFull == targetFull:
			score += 110
		case strings.Contains(candFull, targetTitle):
			score += 75
		case len(candTitle) >= 2 && strings.Contains(targetTitle, candTitle):
			score += 55
		default:
			overlap := runeOverlapRatio(targetTitle, candFull)
			switch {
			case overlap >= 0.75:
				score += 55
			case overlap >= 0.5:
				score += 25
			default:
				score -= 150
			}
		}
	}

	// 2. Artist match.
	if targetArtist != "" {
		if strings.Contains(candCombined, targetArtist) {
			score += 65
		} else if runeOverlapRatio(targetArtist, candCombined) >= 0.65 {
			score += 35
		}
	}

	// 3. Duration alignment (strongest guard against 30s previews, covers, or compilations).
	if target.Seconds > 0 {
		if cand.Seconds <= 0 {
			score -= 20
		} else {
			if target.Seconds >= 90 && cand.Seconds < 45 {
				score -= 200
			}
			diff := absInt(cand.Seconds - target.Seconds)
			switch {
			case diff <= 3:
				score += 120
			case diff <= 8:
				score += 90
			case diff <= 15:
				score += 55
			case diff <= 30:
				score += 15
			case diff <= 60:
				score -= 35
			default:
				score -= 130
			}
		}
	}

	// 4. Official channel & studio cues.
	if strings.HasSuffix(strings.ToLower(strings.TrimSpace(cand.Artist)), " - topic") {
		score += 85
	}
	for _, cue := range positiveFallbackCues {
		if strings.Contains(candLower, cue) {
			score += 20
			break
		}
	}

	// 5. Penalize non-original derivatives unless the target itself carries the same cue.
	for _, cue := range negativeFallbackCues {
		if strings.Contains(candLower, cue) && !strings.Contains(targetLower, cue) {
			score -= 130
		}
	}
	for _, cue := range liveFallbackCues {
		if strings.Contains(candLower, cue) && !strings.Contains(targetLower, cue) {
			score -= 35
			break
		}
	}

	return score
}

// MatchFallback searches all registered sources except excludeSource in parallel
// and returns ranked full-track candidates.
func (r *Registry) MatchFallback(ctx context.Context, target Track, excludeSource string, limit int) []FallbackCandidate {
	if r == nil || strings.TrimSpace(target.Title) == "" {
		return nil
	}
	query := FallbackQuery(target)
	if query == "" {
		return nil
	}
	exclude := strings.ToLower(strings.TrimSpace(excludeSource))
	var providers []AudioSource
	for _, k := range r.Keys() {
		if k == exclude {
			continue
		}
		if p, ok := r.Get(k); ok {
			providers = append(providers, p)
		}
	}
	if len(providers) == 0 {
		return nil
	}

	type searchRes struct {
		tracks []Track
	}
	resCh := make(chan searchRes, len(providers))
	searchCtx, cancel := context.WithTimeout(ctx, fallbackSourceTimeout)
	defer cancel()

	var wg sync.WaitGroup
	for _, p := range providers {
		wg.Add(1)
		go func(src AudioSource) {
			defer wg.Done()
			tracks, err := src.Search(searchCtx, query, 8)
			if err != nil {
				tracks = nil
			}
			resCh <- searchRes{tracks: tracks}
		}(p)
	}
	go func() {
		wg.Wait()
		close(resCh)
	}()

	var all []Track
	var grace <-chan time.Time
	received := 0
	for received < len(providers) {
		select {
		case res, ok := <-resCh:
			if !ok {
				received = len(providers)
				break
			}
			received++
			all = append(all, res.tracks...)
			if grace == nil && received < len(providers) && len(all) > 0 {
				ranked := RankFallbackCandidates(target, all, r.Label)
				if len(ranked) > 0 && ranked[0].Score >= fallbackFastScore {
					grace = time.After(fallbackPeerGraceWindow)
				}
			}
		case <-grace:
			cancel()
			received = len(providers)
		case <-searchCtx.Done():
			received = len(providers)
		}
	}

	ranked := RankFallbackCandidates(target, all, r.Label)
	if limit > 0 && len(ranked) > limit {
		ranked = ranked[:limit]
	}
	return ranked
}

// ResolveFallback resolves a full-length audio stream from an alternate source.
// If pinnedID is non-empty, it tries that exact source track first.
func (r *Registry) ResolveFallback(ctx context.Context, target Track, excludeSource, pinnedID string) (Stream, Track, bool) {
	if r == nil {
		return Stream{}, Track{}, false
	}
	if pinnedID != "" {
		if srcKey, rawID, ok := ParseID(pinnedID); ok {
			if p, exists := r.Get(srcKey); exists {
				if st, err := p.Resolve(ctx, rawID); err == nil && st.URL != "" {
					st.Quality = formatFallbackQuality(p.Label(), st.Quality)
					st.Trial = false
					return st, Track{ID: pinnedID, Source: srcKey}, true
				}
			}
		}
	}

	candidates := r.MatchFallback(ctx, target, excludeSource, 5)
	tried := 0
	for _, cand := range candidates {
		if tried >= 3 {
			break
		}
		srcKey, rawID, ok := ParseID(cand.ID)
		if !ok {
			continue
		}
		p, exists := r.Get(srcKey)
		if !exists {
			continue
		}
		tried++
		st, err := p.Resolve(ctx, rawID)
		if err == nil && st.URL != "" {
			st.Quality = formatFallbackQuality(p.Label(), st.Quality)
			st.Trial = false
			return st, cand.Track, true
		}
	}
	return Stream{}, Track{}, false
}

func formatFallbackQuality(sourceLabel, quality string) string {
	prefix := sourceLabel + "代播"
	if q := strings.TrimSpace(quality); q != "" {
		return prefix + " · " + q
	}
	return prefix
}

func cleanBaseTitle(s string) string {
	s = strings.TrimSpace(s)
	// Remove trailing parenthetical annotations like (feat. X) / （Live） for cleaner search & base match.
	var b strings.Builder
	depth := 0
	for _, r := range s {
		switch r {
		case '(', '（', '[', '【':
			depth++
		case ')', '）', ']', '】':
			if depth > 0 {
				depth--
			}
		default:
			if depth == 0 {
				b.WriteRune(r)
			}
		}
	}
	out := strings.TrimSpace(b.String())
	if out == "" {
		return s
	}
	return out
}

func normalizeText(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func runeOverlapRatio(needle, haystack string) float64 {
	if needle == "" || haystack == "" {
		return 0
	}
	set := make(map[rune]struct{}, len(haystack))
	for _, r := range haystack {
		set[r] = struct{}{}
	}
	total := 0
	matched := 0
	for _, r := range needle {
		total++
		if _, ok := set[r]; ok {
			matched++
		}
	}
	if total == 0 {
		return 0
	}
	return float64(matched) / float64(total)
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

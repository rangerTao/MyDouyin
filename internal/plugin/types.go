// Package plugin defines the cross-platform plugin manifest, typed media
// domain contract, watch-history store, and pure-Go moejs plugin host shared
// by internal/core, internal/app, and internal/companiond.
package plugin

import (
	"context"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
)

const (
	GroupShortVideo     = "short_video"
	GroupHongguo        = "hongguo"
	GroupVideoCommunity = "video_community"
	GroupVODDrama       = "vod_drama"
	GroupLiveHub        = "live_hub"
	GroupReadListen     = "read_listen"
)

const (
	CapHome       = "home"
	CapCatalog    = "catalog"
	CapShortDrama = "short_drama"
	CapCalendar   = "calendar"
	CapDetail     = "detail"
	CapSearch     = "search"
	CapSuggest    = "suggest"
	CapDanmaku    = "danmaku"
	CapAISearch   = "ai_search"
	CapCookieAuth = "cookie_auth"
)

// RuntimeConfig configures network and persistence paths for one plugin instance.
type RuntimeConfig struct {
	BaseURL    string // optional override of Manifest.Network.BaseURL (e.g. httptest server)
	ProfileDir string // directory holding <id>-session.json and <id>-history.json ("" for in-memory)
	ProxyURL   string // optional outbound HTTP/SOCKS5 proxy URL
	Direct     bool   // true bypasses ProxyURL and uses direct/system proxy
}

type NetworkPolicy struct {
	BaseURL      string   `json:"baseUrl,omitempty"`
	ProxyPolicy  string   `json:"proxyPolicy,omitempty"` // "direct", "proxy", "system"
	AllowedHosts []string `json:"allowedHosts,omitempty"`
	TLSProfile   string   `json:"tlsProfile,omitempty"` // "classical" uses X25519 and P-256
	ImageReferer string   `json:"imageReferer,omitempty"`
}

type RouteSpec struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	ProviderID string `json:"providerId,omitempty"`
}

type FilterOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type FilterGroup struct {
	Key     string         `json:"key"`
	Label   string         `json:"label"`
	Options []FilterOption `json:"options"`
}

type ChannelSpec struct {
	ID      string        `json:"id"`
	Title   string        `json:"title"`
	Kind    string        `json:"kind"` // "shelves", "grid", "short_feed"
	Filters []FilterGroup `json:"filters,omitempty"`
}

type OpenMatcher struct {
	URLHosts          []string `json:"urlHosts,omitempty"`
	IDPattern         string   `json:"idPattern,omitempty"`
	IDQueryParams     []string `json:"idQueryParams,omitempty"`
	SearchQueryParams []string `json:"searchQueryParams,omitempty"`
}

type Manifest struct {
	ID               string         `json:"id"`
	Version          string         `json:"version,omitempty"`
	Name             string         `json:"name"`
	Label            string         `json:"label"`
	Aliases          []string       `json:"aliases,omitempty"`
	Group            string         `json:"group,omitempty"`
	AccentColor      string         `json:"accentColor,omitempty"`
	IsVertical       bool           `json:"isVertical,omitempty"`
	Entry            string         `json:"entry,omitempty"`
	Icon             string         `json:"icon,omitempty"`
	IconPNG          string         `json:"iconPng,omitempty"`
	Network          NetworkPolicy  `json:"network,omitempty"`
	Capabilities     []string       `json:"capabilities,omitempty"`
	Channels         []ChannelSpec  `json:"channels,omitempty"`
	Routes           []RouteSpec    `json:"routes,omitempty"`
	CatalogFilters   []FilterGroup  `json:"catalogFilters,omitempty"`
	ShortSortOptions []FilterOption `json:"shortSortOptions,omitempty"`
	CalendarKinds    []FilterOption `json:"calendarKinds,omitempty"`
	AIExamplePrompts []string       `json:"aiExamplePrompts,omitempty"`
	SearchHint       string         `json:"searchHint,omitempty"`
	Open             OpenMatcher    `json:"open,omitempty"`

	Builtin   bool   `json:"builtin,omitempty"`
	SourceDir string `json:"-"`
	IconBytes []byte `json:"-"`
	PNGBytes  []byte `json:"-"`
}

func (m Manifest) EffectiveGroup() string {
	if g := strings.TrimSpace(m.Group); g != "" {
		return g
	}
	return GroupVODDrama
}

func (m Manifest) EffectiveAccent() string {
	if c := strings.TrimSpace(m.AccentColor); c != "" {
		return c
	}
	return "#6366F1"
}

func (m Manifest) SessionFileName() string {
	return strings.TrimSpace(m.ID) + "-session.json"
}

func (m Manifest) HistoryFileName() string {
	return strings.TrimSpace(m.ID) + "-history.json"
}

func (m Manifest) HasCapability(capName string) bool {
	capName = strings.TrimSpace(capName)
	return slices.ContainsFunc(m.Capabilities, func(c string) bool {
		return strings.EqualFold(strings.TrimSpace(c), capName)
	})
}

func (m Manifest) MatchesAlias(raw string) bool {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" {
		return false
	}
	if strings.ToLower(m.ID) == s || strings.ToLower(m.Name) == s || strings.ToLower(m.Label) == s {
		return true
	}
	return slices.ContainsFunc(m.Aliases, func(a string) bool {
		return strings.ToLower(strings.TrimSpace(a)) == s
	})
}

func (m Manifest) MatchesHost(rawHost string) bool {
	host := strings.ToLower(strings.TrimSpace(rawHost))
	host = strings.TrimPrefix(host, "www.")
	host = strings.TrimPrefix(host, "m.")
	if host == "" {
		return false
	}
	for _, h := range m.Open.URLHosts {
		want := strings.ToLower(strings.TrimSpace(h))
		want = strings.TrimPrefix(want, "www.")
		if want == "" {
			continue
		}
		if host == want || strings.HasSuffix(host, "."+want) {
			return true
		}
	}
	return false
}

var reAnyHTTPURL = regexp.MustCompile(`https?://[^\s<>"']+`)

// MatchOpen matches raw user paste text (an ID or a share link) against m.Open.
// When ok is true and itemID != "", the caller can open that item directly;
// when ok is true and searchQuery != "", the link belongs to this plugin's host
// without a direct item ID so the caller can run a search in this plugin.
func (m Manifest) MatchOpen(text string) (itemID, rawURL, searchQuery string, ok bool) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return "", "", "", false
	}
	var idRe *regexp.Regexp
	if pat := strings.TrimSpace(m.Open.IDPattern); pat != "" {
		idRe, _ = regexp.Compile(pat)
	}
	foundURL := reAnyHTTPURL.FindString(trimmed)
	if foundURL == "" {
		if idRe != nil {
			if sub := idRe.FindStringSubmatch(trimmed); len(sub) > 0 {
				id := sub[0]
				if len(sub) > 1 && sub[1] != "" {
					id = sub[1]
				}
				return id, "", "", true
			}
		}
		return "", "", "", false
	}

	u, err := url.Parse(foundURL)
	if err != nil || !m.MatchesHost(u.Hostname()) {
		return "", "", "", false
	}
	var segs []string
	for _, seg := range strings.Split(u.Path, "/") {
		if seg = strings.TrimSpace(seg); seg != "" {
			segs = append(segs, seg)
		}
	}
	if idRe != nil {
		for _, seg := range segs {
			if sub := idRe.FindStringSubmatch(seg); len(sub) > 0 {
				id := sub[0]
				if len(sub) > 1 && sub[1] != "" {
					id = sub[1]
				}
				return id, foundURL, "", true
			}
		}
	}
	q := u.Query()
	idParams := m.Open.IDQueryParams
	if len(idParams) == 0 {
		idParams = []string{"id", "variant_id", "variantId"}
	}
	for _, key := range idParams {
		v := strings.TrimSpace(q.Get(key))
		if v == "" {
			continue
		}
		if idRe == nil || idRe.MatchString(v) {
			return v, foundURL, "", true
		}
	}

	searchParams := m.Open.SearchQueryParams
	if len(searchParams) == 0 {
		searchParams = []string{"q", "query", "prompt"}
	}
	for _, key := range searchParams {
		if v := strings.TrimSpace(q.Get(key)); v != "" {
			return "", foundURL, v, true
		}
	}
	if around := strings.TrimSpace(strings.Replace(trimmed, foundURL, "", 1)); around != "" {
		return "", foundURL, around, true
	}
	return "", foundURL, "", false
}

type CatalogCard struct {
	ID          string   `json:"id"`
	WorkID      string   `json:"work_id,omitempty"`
	Title       string   `json:"title"`
	ContentKind string   `json:"content_kind,omitempty"`
	Year        int      `json:"year,omitempty"`
	Area        string   `json:"area,omitempty"`
	Language    string   `json:"language,omitempty"`
	Genres      []string `json:"genres,omitempty"`
	Actors      []string `json:"actors,omitempty"`
	Directors   []string `json:"directors,omitempty"`
	PosterURL   string   `json:"poster_url,omitempty"`
	BackdropURL string   `json:"backdrop_url,omitempty"`
	Remarks     string   `json:"remarks,omitempty"`
	Description string   `json:"description,omitempty"`
	HeatValue   float64  `json:"heat_value,omitempty"`
	Score       string   `json:"score,omitempty"`
	Playable    bool     `json:"playable,omitempty"`
}

type FeedSection struct {
	ID       string        `json:"id"`
	Type     string        `json:"type,omitempty"`
	Title    string        `json:"title"`
	Subtitle string        `json:"subtitle,omitempty"`
	Cards    []CatalogCard `json:"cards"`
}

type HomeFeed struct {
	Sections   []FeedSection `json:"sections"`
	NextCursor string        `json:"next_cursor,omitempty"`
	HasMore    bool          `json:"has_more,omitempty"`
}

type BrowseQuery struct {
	CreatorURL string            `json:"creator_url,omitempty"`
	Query      string            `json:"query,omitempty"`
	Kind       string            `json:"kind,omitempty"`
	Genre      string            `json:"genre,omitempty"`
	Area       string            `json:"area,omitempty"`
	Year       string            `json:"year,omitempty"`
	Sort       string            `json:"sort,omitempty"`
	Page       int               `json:"page,omitempty"`
	Limit      int               `json:"limit,omitempty"`
	Filters    map[string]string `json:"filters,omitempty"`
}

type BrowsePage struct {
	Cards   []CatalogCard `json:"cards"`
	Page    int           `json:"page"`
	HasMore bool          `json:"has_more"`
}

type Suggestion struct {
	Label     string `json:"label"`
	Subtitle  string `json:"subtitle,omitempty"`
	VariantID string `json:"variant_id,omitempty"`
	Playable  bool   `json:"playable,omitempty"`
}

type PlaybackEntry struct {
	EpisodeID       string `json:"episode_id"`
	Token           string `json:"token"`
	DisplayName     string `json:"display_name,omitempty"`
	EpisodeNumber   int    `json:"episode_number,omitempty"`
	ProviderID      string `json:"provider_id,omitempty"`
	PlayFrom        string `json:"play_from,omitempty"`
	ResolveRequired bool   `json:"resolve_required,omitempty"`
}

type ShortDramaItem struct {
	Card  CatalogCard   `json:"card"`
	Entry PlaybackEntry `json:"playback_entry"`
}

type ShortDramaFeed struct {
	Items      []ShortDramaItem `json:"items"`
	NextCursor string           `json:"next_cursor,omitempty"`
	HasMore    bool             `json:"has_more,omitempty"`
}

type CalendarDay struct {
	Day   string        `json:"day"`
	Label string        `json:"label"`
	Cards []CatalogCard `json:"cards"`
}

type SeasonVariant struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Season  string `json:"season,omitempty"`
	Remarks string `json:"remarks,omitempty"`
}

type WorkDetail struct {
	Card                CatalogCard     `json:"card"`
	Description         string          `json:"description,omitempty"`
	CurrentEpisodeCount int             `json:"current_episode_count,omitempty"`
	TotalEpisodeCount   int             `json:"total_episode_count,omitempty"`
	EpisodeProgressText string          `json:"episode_progress_text,omitempty"`
	Variants            []SeasonVariant `json:"variants,omitempty"`
	CreatorName         string          `json:"creator_name,omitempty"`
	CreatorURL          string          `json:"creator_url,omitempty"`
	CreatorVideos       []CatalogCard   `json:"creator_videos,omitempty"`
	Related             []CatalogCard   `json:"related,omitempty"`
}

type EpisodeItem struct {
	ID            string `json:"id"`
	Number        int    `json:"number"`
	Track         string `json:"track,omitempty"`
	Key           string `json:"key,omitempty"`
	Title         string `json:"title"`
	Token         string `json:"token"`
	PlaybackCount int    `json:"playback_count,omitempty"`
}

type EpisodePage struct {
	Episodes   []EpisodeItem `json:"episodes"`
	Offset     int           `json:"offset"`
	Limit      int           `json:"limit"`
	TotalCount int           `json:"total_count"`
	HasMore    bool          `json:"has_more"`
}

type LineOption struct {
	ID               string `json:"id"`
	ProviderID       string `json:"provider_id"`
	Label            string `json:"label"`
	URL              string `json:"url"`
	URLKind          string `json:"url_kind"`
	ResolveRequired  bool   `json:"resolve_required,omitempty"`
	PreferenceWeight int    `json:"preference_weight,omitempty"`
	Quality          string `json:"quality,omitempty"`
}

type EpisodeResolve struct {
	EpisodeID        string       `json:"episode_id"`
	EpisodeToken     string       `json:"episode_token"`
	DisplayName      string       `json:"display_name,omitempty"`
	EpisodeNumber    int          `json:"episode_number,omitempty"`
	PrevEpisodeToken string       `json:"prev_episode_token,omitempty"`
	NextEpisodeToken string       `json:"next_episode_token,omitempty"`
	Lines            []LineOption `json:"lines"`
}

type ResolvedStream struct {
	StreamURL           string            `json:"stream_url"`
	URLKind             string            `json:"url_kind"`
	IsLive              bool              `json:"is_live,omitempty"`
	ProviderID          string            `json:"provider_id,omitempty"`
	Label               string            `json:"label,omitempty"`
	Headers             map[string]string `json:"headers,omitempty"`
	SniffContainerMagic bool              `json:"sniff_container_magic,omitempty"`
	EpisodeID           string            `json:"episode_id,omitempty"`
	EpisodeToken        string            `json:"episode_token,omitempty"`
	DisplayName         string            `json:"display_name,omitempty"`
	NextEpisodeToken    string            `json:"next_episode_token,omitempty"`
	Lines               []LineOption      `json:"lines,omitempty"`
}

// IsLiveURLKind reports whether urlKind identifies a continuous live stream.
func IsLiveURLKind(urlKind string) bool {
	switch strings.ToLower(strings.TrimSpace(urlKind)) {
	case "live", "live_audio", "live_hls", "audio_live":
		return true
	default:
		return false
	}
}

// IsAudioURLKind reports whether urlKind identifies a pure-audio stream.
func IsAudioURLKind(urlKind string) bool {
	switch strings.ToLower(strings.TrimSpace(urlKind)) {
	case "live_audio", "audio_live", "audio", "mp3", "aac", "m4a", "ogg", "flac":
		return true
	default:
		return false
	}
}

func (r ResolvedStream) IsLiveStream() bool {
	return r.IsLive || IsLiveURLKind(r.URLKind)
}

func (r ResolvedStream) IsAudioOnly() bool {
	return IsAudioURLKind(r.URLKind)
}

func (l LineOption) IsLiveStream() bool {
	return IsLiveURLKind(l.URLKind)
}

func (l LineOption) IsAudioOnly() bool {
	return IsAudioURLKind(l.URLKind)
}

type DanmakuItem struct {
	TimeMs float64 `json:"time_ms"`
	Text   string  `json:"text"`
	Color  uint32  `json:"color"`
	Mode   int     `json:"mode"`
}

type AISearchResult struct {
	Answer string        `json:"answer"`
	Cards  []CatalogCard `json:"cards"`
}

type AuthInfo struct {
	SignedIn  bool   `json:"signed_in"`
	IsGuest   bool   `json:"is_guest,omitempty"`
	UserID    string `json:"user_id,omitempty"`
	Nickname  string `json:"nickname,omitempty"`
	QuotaUsed int64  `json:"quota_used,omitempty"`
	QuotaMax  int64  `json:"quota_max,omitempty"`
}

type HistoryEntry struct {
	VariantID    string    `json:"variant_id"`
	Title        string    `json:"title"`
	PosterURL    string    `json:"poster_url,omitempty"`
	ContentKind  string    `json:"content_kind,omitempty"`
	Remarks      string    `json:"remarks,omitempty"`
	EpisodeID    string    `json:"episode_id,omitempty"`
	EpisodeToken string    `json:"episode_token,omitempty"`
	EpisodeNum   int       `json:"episode_num,omitempty"`
	EpisodeTitle string    `json:"episode_title,omitempty"`
	ProviderID   string    `json:"provider_id,omitempty"`
	PositionSec  float64   `json:"position_sec"`
	DurationSec  float64   `json:"duration_sec"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Instance is one loaded plugin runtime ready to answer platform requests.
type Instance interface {
	ID() string
	Manifest() Manifest
	History() *HistoryStore
	Reconfigure(cfg RuntimeConfig) error
	Channels(ctx context.Context) ([]ChannelSpec, error)
	HomeFeed(ctx context.Context, cursor string) (HomeFeed, error)
	BrowseCatalog(ctx context.Context, q BrowseQuery) (BrowsePage, error)
	Suggest(ctx context.Context, prefix string) ([]Suggestion, error)
	ShortDramaFeed(ctx context.Context, sort, cursor string, limit int) (ShortDramaFeed, error)
	WatchCalendar(ctx context.Context, kind string) ([]CalendarDay, error)
	Detail(ctx context.Context, variantID string) (WorkDetail, error)
	Episodes(ctx context.Context, variantID string, offset, limit int) (EpisodePage, error)
	AllEpisodes(ctx context.Context, variantID string) ([]EpisodeItem, error)
	ResolveEpisode(ctx context.Context, episodeToken string) (EpisodeResolve, error)
	ResolveLine(ctx context.Context, ticket string) (LineOption, error)
	ResolvePlayable(ctx context.Context, episodeToken, preferredProviderID string) (ResolvedStream, error)
	Danmaku(ctx context.Context, episodeID string) ([]DanmakuItem, error)
	AISearch(ctx context.Context, prompt string, onDelta func(text string)) (AISearchResult, error)
	AuthStatus(ctx context.Context) (AuthInfo, error)
	ImportCookie(raw string) error
	Logout(ctx context.Context) error
	MediaClient() *http.Client
	Close() error
}

// DanmakuStreamer is optionally implemented by Instance runtimes that emit
// progressive danmaku batches (such as window 0 before remaining windows).
type DanmakuStreamer interface {
	DanmakuStream(ctx context.Context, episodeID string, onBatch func([]DanmakuItem)) ([]DanmakuItem, error)
}

// Factory builds an Instance for a custom/mock registered plugin (used in tests
// or compiled-in Go adapters).
type Factory func(manifest Manifest, cfg RuntimeConfig, hist *HistoryStore) (Instance, error)

// Bundle packages a plugin directory for installation or Companion sync.
type Bundle struct {
	ID           string            `json:"id"`
	ManifestJSON []byte            `json:"manifestJson"`
	Files        map[string][]byte `json:"files"`
}

type VerifyStep struct {
	Name       string `json:"name"`
	OK         bool   `json:"ok"`
	DurationMs int64  `json:"durationMs"`
	Detail     string `json:"detail,omitempty"`
	Error      string `json:"error,omitempty"`
}

type VerifyReport struct {
	PluginID string       `json:"pluginId"`
	OK       bool         `json:"ok"`
	Steps    []VerifyStep `json:"steps"`
}

type RegistryOptions struct {
	PluginsDir     string
	ProfileDir     string
	ProxyURL       string
	DisableBuiltin bool
}

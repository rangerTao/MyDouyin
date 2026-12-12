package plugin

import "strings"

func cloneStringSlice(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	out := make([]string, len(in))
	for i, s := range in {
		out[i] = strings.Clone(s)
	}
	return out
}

func cloneStringMap(in map[string]string) map[string]string {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[strings.Clone(k)] = strings.Clone(v)
	}
	return out
}

func cloneFilterOptions(in []FilterOption) []FilterOption {
	if len(in) == 0 {
		return nil
	}
	out := make([]FilterOption, len(in))
	for i, o := range in {
		out[i] = FilterOption{
			Value: strings.Clone(o.Value),
			Label: strings.Clone(o.Label),
		}
	}
	return out
}

func cloneFilterGroups(in []FilterGroup) []FilterGroup {
	if len(in) == 0 {
		return nil
	}
	out := make([]FilterGroup, len(in))
	for i, g := range in {
		out[i] = FilterGroup{
			Key:     strings.Clone(g.Key),
			Label:   strings.Clone(g.Label),
			Options: cloneFilterOptions(g.Options),
		}
	}
	return out
}

func cloneChannelSpecs(in []ChannelSpec) []ChannelSpec {
	if len(in) == 0 {
		return nil
	}
	out := make([]ChannelSpec, len(in))
	for i, ch := range in {
		out[i] = ChannelSpec{
			ID:      strings.Clone(ch.ID),
			Title:   strings.Clone(ch.Title),
			Kind:    strings.Clone(ch.Kind),
			Filters: cloneFilterGroups(ch.Filters),
		}
	}
	return out
}

func cloneCatalogCard(c CatalogCard) CatalogCard {
	return CatalogCard{
		ID:          strings.Clone(c.ID),
		WorkID:      strings.Clone(c.WorkID),
		Title:       strings.Clone(c.Title),
		ContentKind: strings.Clone(c.ContentKind),
		Year:        c.Year,
		Area:        strings.Clone(c.Area),
		Language:    strings.Clone(c.Language),
		Genres:      cloneStringSlice(c.Genres),
		Actors:      cloneStringSlice(c.Actors),
		Directors:   cloneStringSlice(c.Directors),
		PosterURL:   strings.Clone(c.PosterURL),
		BackdropURL: strings.Clone(c.BackdropURL),
		Remarks:     strings.Clone(c.Remarks),
		Description: strings.Clone(c.Description),
		HeatValue:   c.HeatValue,
		Score:       strings.Clone(c.Score),
		Playable:    c.Playable,
	}
}

func cloneCatalogCards(in []CatalogCard) []CatalogCard {
	if in == nil {
		return nil
	}
	out := make([]CatalogCard, len(in))
	for i, c := range in {
		out[i] = cloneCatalogCard(c)
	}
	return out
}

func cloneHomeFeed(hf HomeFeed) HomeFeed {
	var secs []FeedSection
	if hf.Sections != nil {
		secs = make([]FeedSection, len(hf.Sections))
		for i, s := range hf.Sections {
			secs[i] = FeedSection{
				ID:       strings.Clone(s.ID),
				Type:     strings.Clone(s.Type),
				Title:    strings.Clone(s.Title),
				Subtitle: strings.Clone(s.Subtitle),
				Cards:    cloneCatalogCards(s.Cards),
			}
		}
	}
	return HomeFeed{
		Sections:   secs,
		NextCursor: strings.Clone(hf.NextCursor),
		HasMore:    hf.HasMore,
	}
}

func cloneBrowsePage(bp BrowsePage) BrowsePage {
	return BrowsePage{
		Cards:   cloneCatalogCards(bp.Cards),
		Page:    bp.Page,
		HasMore: bp.HasMore,
	}
}

func cloneSuggestions(in []Suggestion) []Suggestion {
	if in == nil {
		return nil
	}
	out := make([]Suggestion, len(in))
	for i, s := range in {
		out[i] = Suggestion{
			Label:     strings.Clone(s.Label),
			Subtitle:  strings.Clone(s.Subtitle),
			VariantID: strings.Clone(s.VariantID),
			Playable:  s.Playable,
		}
	}
	return out
}

func clonePlaybackEntry(e PlaybackEntry) PlaybackEntry {
	return PlaybackEntry{
		EpisodeID:       strings.Clone(e.EpisodeID),
		Token:           strings.Clone(e.Token),
		DisplayName:     strings.Clone(e.DisplayName),
		EpisodeNumber:   e.EpisodeNumber,
		ProviderID:      strings.Clone(e.ProviderID),
		PlayFrom:        strings.Clone(e.PlayFrom),
		ResolveRequired: e.ResolveRequired,
	}
}

func cloneShortDramaFeed(sf ShortDramaFeed) ShortDramaFeed {
	var items []ShortDramaItem
	if sf.Items != nil {
		items = make([]ShortDramaItem, len(sf.Items))
		for i, it := range sf.Items {
			items[i] = ShortDramaItem{
				Card:  cloneCatalogCard(it.Card),
				Entry: clonePlaybackEntry(it.Entry),
			}
		}
	}
	return ShortDramaFeed{
		Items:      items,
		NextCursor: strings.Clone(sf.NextCursor),
		HasMore:    sf.HasMore,
	}
}

func cloneCalendarDays(in []CalendarDay) []CalendarDay {
	if in == nil {
		return nil
	}
	out := make([]CalendarDay, len(in))
	for i, d := range in {
		out[i] = CalendarDay{
			Day:   strings.Clone(d.Day),
			Label: strings.Clone(d.Label),
			Cards: cloneCatalogCards(d.Cards),
		}
	}
	return out
}

func cloneWorkDetail(wd WorkDetail) WorkDetail {
	var vars []SeasonVariant
	if wd.Variants != nil {
		vars = make([]SeasonVariant, len(wd.Variants))
		for i, v := range wd.Variants {
			vars[i] = SeasonVariant{
				ID:      strings.Clone(v.ID),
				Title:   strings.Clone(v.Title),
				Season:  strings.Clone(v.Season),
				Remarks: strings.Clone(v.Remarks),
			}
		}
	}
	return WorkDetail{
		Card:                cloneCatalogCard(wd.Card),
		Description:         strings.Clone(wd.Description),
		CurrentEpisodeCount: wd.CurrentEpisodeCount,
		TotalEpisodeCount:   wd.TotalEpisodeCount,
		EpisodeProgressText: strings.Clone(wd.EpisodeProgressText),
		Variants:            vars,
		CreatorName:         strings.Clone(wd.CreatorName),
		CreatorURL:          strings.Clone(wd.CreatorURL),
		CreatorVideos:       cloneCatalogCards(wd.CreatorVideos),
		Related:             cloneCatalogCards(wd.Related),
	}
}

func cloneEpisodeItem(ep EpisodeItem) EpisodeItem {
	return EpisodeItem{
		ID:            strings.Clone(ep.ID),
		Number:        ep.Number,
		Track:         strings.Clone(ep.Track),
		Key:           strings.Clone(ep.Key),
		Title:         strings.Clone(ep.Title),
		Token:         strings.Clone(ep.Token),
		PlaybackCount: ep.PlaybackCount,
	}
}

func cloneEpisodeItems(in []EpisodeItem) []EpisodeItem {
	if in == nil {
		return nil
	}
	out := make([]EpisodeItem, len(in))
	for i, ep := range in {
		out[i] = cloneEpisodeItem(ep)
	}
	return out
}

func cloneEpisodePage(ep EpisodePage) EpisodePage {
	return EpisodePage{
		Episodes:   cloneEpisodeItems(ep.Episodes),
		Offset:     ep.Offset,
		Limit:      ep.Limit,
		TotalCount: ep.TotalCount,
		HasMore:    ep.HasMore,
	}
}

func cloneLineOption(lo LineOption) LineOption {
	return LineOption{
		ID:               strings.Clone(lo.ID),
		ProviderID:       strings.Clone(lo.ProviderID),
		Label:            strings.Clone(lo.Label),
		URL:              strings.Clone(lo.URL),
		URLKind:          strings.Clone(lo.URLKind),
		ResolveRequired:  lo.ResolveRequired,
		PreferenceWeight: lo.PreferenceWeight,
		Quality:          strings.Clone(lo.Quality),
	}
}

func cloneLineOptions(in []LineOption) []LineOption {
	if in == nil {
		return nil
	}
	out := make([]LineOption, len(in))
	for i, lo := range in {
		out[i] = cloneLineOption(lo)
	}
	return out
}

func cloneEpisodeResolve(er EpisodeResolve) EpisodeResolve {
	return EpisodeResolve{
		EpisodeID:        strings.Clone(er.EpisodeID),
		EpisodeToken:     strings.Clone(er.EpisodeToken),
		DisplayName:      strings.Clone(er.DisplayName),
		EpisodeNumber:    er.EpisodeNumber,
		PrevEpisodeToken: strings.Clone(er.PrevEpisodeToken),
		NextEpisodeToken: strings.Clone(er.NextEpisodeToken),
		Lines:            cloneLineOptions(er.Lines),
	}
}

func cloneResolvedStream(rs ResolvedStream) ResolvedStream {
	return ResolvedStream{
		StreamURL:           strings.Clone(rs.StreamURL),
		URLKind:             strings.Clone(rs.URLKind),
		IsLive:              rs.IsLive,
		ProviderID:          strings.Clone(rs.ProviderID),
		Label:               strings.Clone(rs.Label),
		Headers:             cloneStringMap(rs.Headers),
		SniffContainerMagic: rs.SniffContainerMagic,
		EpisodeID:           strings.Clone(rs.EpisodeID),
		EpisodeToken:        strings.Clone(rs.EpisodeToken),
		DisplayName:         strings.Clone(rs.DisplayName),
		NextEpisodeToken:    strings.Clone(rs.NextEpisodeToken),
		Lines:               cloneLineOptions(rs.Lines),
	}
}

func cloneDanmakuItems(in []DanmakuItem) []DanmakuItem {
	if in == nil {
		return nil
	}
	out := make([]DanmakuItem, len(in))
	for i, d := range in {
		out[i] = DanmakuItem{
			TimeMs: d.TimeMs,
			Text:   strings.Clone(d.Text),
			Color:  d.Color,
			Mode:   d.Mode,
		}
	}
	return out
}

func cloneAISearchResult(res AISearchResult) AISearchResult {
	return AISearchResult{
		Answer: strings.Clone(res.Answer),
		Cards:  cloneCatalogCards(res.Cards),
	}
}

func cloneAuthInfo(ai AuthInfo) AuthInfo {
	return AuthInfo{
		SignedIn:  ai.SignedIn,
		IsGuest:   ai.IsGuest,
		UserID:    strings.Clone(ai.UserID),
		Nickname:  strings.Clone(ai.Nickname),
		QuotaUsed: ai.QuotaUsed,
		QuotaMax:  ai.QuotaMax,
	}
}

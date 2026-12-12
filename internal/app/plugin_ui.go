package app

import (
	"fmt"
	"hash/fnv"
	"strconv"
	"strings"
	"unicode"

	"github.com/egoist/mygo/ui"

	"douyin/internal/plugin"
)

type radioCoverPalette struct {
	from   ui.Color
	to     ui.Color
	accent ui.Color
}

var radioCoverPalettes = []radioCoverPalette{
	{from: ui.Hex("#0C3B4E"), to: ui.Hex("#0F766E"), accent: ui.Hex("#5EEAD4")},
	{from: ui.Hex("#451A03"), to: ui.Hex("#B45309"), accent: ui.Hex("#FCD34D")},
	{from: ui.Hex("#1E1B4B"), to: ui.Hex("#4338CA"), accent: ui.Hex("#A5B4FC")},
	{from: ui.Hex("#4C0519"), to: ui.Hex("#BE123C"), accent: ui.Hex("#FDA4AF")},
	{from: ui.Hex("#064E3B"), to: ui.Hex("#047857"), accent: ui.Hex("#6EE7B7")},
	{from: ui.Hex("#3B0764"), to: ui.Hex("#7E22CE"), accent: ui.Hex("#D8B4FE")},
	{from: ui.Hex("#0F172A"), to: ui.Hex("#0369A1"), accent: ui.Hex("#7DD3FC")},
	{from: ui.Hex("#431407"), to: ui.Hex("#C2410C"), accent: ui.Hex("#FDBA74")},
}

func isRadioPlugin(p *pluginApp) bool {
	return p != nil && (p.manifest.EffectiveGroup() == plugin.GroupReadListen || p.id == "radio")
}

func isRadioCard(p *pluginApp, card plugin.CatalogCard) bool {
	return strings.EqualFold(strings.TrimSpace(card.ContentKind), "radio") || isRadioPlugin(p)
}

func radioCoverPaletteFor(id, title string) radioCoverPalette {
	h := fnv.New32a()
	_, _ = h.Write([]byte(id))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(title))
	return radioCoverPalettes[int(h.Sum32())%len(radioCoverPalettes)]
}

func radioCoverMonogram(title string) string {
	s := strings.TrimSpace(title)
	if s == "" {
		return "FM"
	}
	upper := strings.ToUpper(s)
	// Match well-known broadcast call-signs first (e.g. CNR-1, CCTV, NHK, BBC, RTHK, CRI, VOA, NPR).
	if strings.HasPrefix(upper, "CNR") {
		rest := strings.TrimLeft(upper[3:], "-_ ")
		digits := ""
		for _, r := range rest {
			if r >= '0' && r <= '9' && len(digits) < 2 {
				digits += string(r)
			} else {
				break
			}
		}
		if digits != "" {
			return "CNR-" + digits
		}
		return "CNR"
	}
	for _, sign := range []string{"CCTV", "RTHK", "NHK", "BBC", "CRI", "VOA", "NPR"} {
		if strings.HasPrefix(upper, sign) {
			return sign
		}
	}

	// Leading ASCII alphanumeric token (e.g. WKDM, KEXP, 891, AsiaFM -> ASIA).
	runes := []rune(s)
	if len(runes) > 0 && runes[0] < 128 && (unicode.IsLetter(runes[0]) || unicode.IsDigit(runes[0])) {
		var tok []rune
		for _, r := range runes {
			if r < 128 && (unicode.IsLetter(r) || unicode.IsDigit(r)) {
				tok = append(tok, unicode.ToUpper(r))
				if len(tok) == 4 {
					break
				}
			} else {
				break
			}
		}
		if len(tok) >= 2 {
			return string(tok)
		}
	}

	// Prefer the first 2 Han characters for CJK station names (e.g. "怀集", "第一", "清晨").
	var han []rune
	for _, r := range runes {
		if unicode.Is(unicode.Han, r) {
			han = append(han, r)
			if len(han) == 2 {
				return string(han)
			}
		}
	}
	if len(han) > 0 {
		return string(han)
	}

	var fallback []rune
	for _, r := range runes {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			fallback = append(fallback, unicode.ToUpper(r))
			if len(fallback) == 3 {
				break
			}
		}
	}
	if len(fallback) > 0 {
		return string(fallback)
	}
	return "FM"
}

func renderRadioProceduralCover(c *ui.Context, key string, card plugin.CatalogCard, size float32, compact bool) {
	title := pluginFirstNonEmpty(card.Title, card.ID)
	cp := radioCoverPaletteFor(card.ID, title)
	mono := radioCoverMonogram(title)
	ringOuter := max(48, size*0.82)
	ringInner := max(32, size*0.58)
	fontSize := min(float32(30), max(float32(18), size*0.18))
	if len([]rune(mono)) >= 4 {
		fontSize = min(float32(23), max(float32(14), size*0.145))
	}
	if compact {
		fontSize = min(float32(22), max(float32(14), size*0.24))
		if len([]rune(mono)) >= 4 {
			fontSize = min(float32(16), max(float32(11), size*0.18))
		}
	}

	ui.Box(c.Key(key+":radio-art")).Absolute().Top(0).Left(0).Right(0).Bottom(0).Center().
		Gradient(cp.from, cp.to, 135).PassThrough().Children(func() {
		ui.Box(c).Absolute().Size(ringOuter, ringOuter).Radius(ringOuter/2).
			Border(1, ui.RGBA(255, 255, 255, 0.11)).PassThrough()
		ui.Box(c).Absolute().Size(ringInner, ringInner).Radius(ringInner/2).
			Border(1, cp.accent.Alpha(0.24)).PassThrough()
		ui.Column(c).Center().Gap(onOff(compact, float32(2), 4)).PaddingX(8).PassThrough().Children(func() {
			rawText(c, mono).FontSize(fontSize).FontWeight(800).TextColor(white).SingleLine().PassThrough()
			if !compact {
				sub := strings.TrimSpace(card.Area)
				if sub != "" && len([]rune(sub)) <= 8 {
					rawText(c, sub).FontSize(10.5).FontWeight(600).TextColor(cp.accent.Alpha(0.92)).SingleLine().PassThrough()
				} else {
					ui.Text(c, tl("FM · LIVE")).FontSize(10.5).FontWeight(600).TextColor(cp.accent.Alpha(0.92)).SingleLine().PassThrough()
				}
			}
		})
	})
}

const (
	pluginMaxContentW = 1500
	pluginPosterMinW  = 164
	pluginPosterGap   = 18
)

func pluginPageInset(winW float32) float32 {
	avail := winW - contentLeft
	if avail > pluginMaxContentW+40 {
		return (avail - pluginMaxContentW) / 2
	}
	return 16
}

func pluginPosterCols(winW, inset float32) int {
	inner := max(360, winW-contentLeft-inset*2-barGutter)
	return max(3, min(7, int((inner+pluginPosterGap)/(pluginPosterMinW+pluginPosterGap))))
}

func pluginPosterCardWidth(winW, inset float32, cols int) float32 {
	inner := max(360, winW-contentLeft-inset*2-barGutter)
	if cols <= 0 {
		cols = 4
	}
	return max(120, (inner-pluginPosterGap*float32(cols-1))/float32(cols))
}

func (a *app) pluginView(c *ui.Context) {
	p := a.ensureActivePlugin()
	if p == nil {
		return
	}
	a.pluginEnsureLoadedFor(p)

	_, winH := a.roomSize(c)
	prefix := "pl-" + p.id
	ui.Box(c.Key(prefix + "-root")).Fill().Children(func() {
		a.mainVideo.background(c, pal.bg)
		if a.theater && a.pluginPlaying() {
			ui.Row(c.Key(prefix + "-theater-row")).Fill().AlignItems(ui.Stretch).Children(func() {
				a.pluginPlayerView(c, p, p.top())
			})
			return
		}
		a.pluginDock(c, p, winH)
		a.topRight(c)
		ui.Column(c.Key(prefix + "-shell")).Fill().Children(func() {
			a.pluginTopBar(c, p)
			ui.Column(c.Key(prefix + "-main-body")).Grow(1).MinHeight(0).PaddingStart(a.pageLeft()).Children(func() {
				if top := p.top(); top != nil {
					switch top.kind {
					case pluginPageSearch:
						a.pluginSearchView(c, p, top)
					case pluginPagePlayer:
						a.pluginPlayerView(c, p, top)
					}
					return
				}
				switch p.root {
				case pluginRootCatalog:
					a.pluginCatalogView(c, p)
				case pluginRootShortDrama:
					a.pluginShortDramaView(c, p)
				case pluginRootCalendar:
					a.pluginCalendarView(c, p)
				case pluginRootAISearch:
					a.pluginAISearchView(c, p)
				default:
					a.pluginHomeView(c, p)
				}
			})
		})
		a.renderDockBackToTop(c)
	})
}

func (a *app) pluginDock(c *ui.Context, p *pluginApp, winH float32) {
	type pluginDockItem struct {
		key   string
		icon  *ui.SVG
		label string
		root  pluginRootKind
	}
	var items []pluginDockItem
	for _, root := range p.availableRoots() {
		switch root {
		case pluginRootHome:
			items = append(items, pluginDockItem{key: "home", icon: iconCompass, label: "推荐", root: pluginRootHome})
		case pluginRootCatalog:
			catLbl := onOff(isRadioPlugin(p), "电台库", "影视库")
			items = append(items, pluginDockItem{key: "catalog", icon: iconGrid, label: catLbl, root: pluginRootCatalog})
		case pluginRootShortDrama:
			items = append(items, pluginDockItem{key: "short", icon: iconDrama, label: "短剧", root: pluginRootShortDrama})
		case pluginRootCalendar:
			items = append(items, pluginDockItem{key: "calendar", icon: iconLater, label: "追剧周表", root: pluginRootCalendar})
		case pluginRootAISearch:
			items = append(items, pluginDockItem{key: "ai", icon: iconSpark, label: "AI 找片", root: pluginRootAISearch})
		}
	}

	prefix := "pl-" + p.id + "-dock"
	dock, look := a.dockFrame(c, prefix, winH, len(items)+1, 1)
	dock.Children(func() {
		if dockRow(c, prefix+":hist", iconHistory, "历史", a.hubUI.open, pal.accent, look, "") {
			a.openHubHistory()
		}
		ui.Box(c.Key(prefix+"-div-hist")).Height(1).Margin(2, 10).Background(pal.hairline)
		for _, it := range items {
			on := len(p.stack) == 0 && p.root == it.root
			if dockRow(c, prefix+":"+it.key, it.icon, it.label, on, pal.accent, look, "") {
				a.pluginSelectRootFor(p, it.root)
			}
		}
	})
}

func (a *app) pluginTopBar(c *ui.Context, p *pluginApp) {
	prefix := "pl-" + p.id
	ui.Row(c.Key(prefix+"-topbar")).Height(topBarHeight).Padding(0, 8, 0, brandBarLeft()).Gap(4).AlignItems(ui.Center).DragWindow().Children(func() {
		a.topLeft(c, prefix+"-top-left", func() {
			if top := p.top(); top != nil {
				if iconButton(c.Key(prefix+"-back"), iconBack, 18, pal.muted, "返回").Clicked() {
					a.pluginPopFor(p)
				}
				if top.kind != pluginPagePlayer && top.title != "" {
					rawText(c, top.title).FontSize(15).FontWeight(600).TextColor(pal.text).SingleLine().Shrink(1).MinWidth(0).MaxWidth(220)
				}
			} else {
				a.brandSwitcher(c)
			}
		})

		if !p.hasCap(plugin.CapSearch) && !p.hasCap(plugin.CapAISearch) {
			return
		}

		left, fieldW := a.searchField(c)
		focused := c.Focused(p.searchBox)
		field := ui.Row(c.Key(prefix+"-search-field")).Absolute().Top(10).Left(left).Width(fieldW).Height(36).
			Radius(10).Padding(0, 4, 0, 14).Gap(6).AlignItems(ui.Center).
			Background(onOff(focused, pal.searchFocus, pal.searchTint)).
			Border(1, onOff(focused, pal.focusBorder, pal.searchBorder)).
			Shadow(0, 6, 18, -8, pal.searchShadow)
		p.searchFieldEl = field
		field.Children(func() {
			searchLbl := "搜索 " + p.displayLabel()
			if p.id == "dongpian" {
				searchLbl = "搜索懂片帝"
			}
			in := ui.TextInputBase(c.Key(prefix+"-search"), &p.searchQuery).Bind(&p.searchBox).Grow(1).MinWidth(0).
				Placeholder(tl(p.searchPlaceholder())).FontSize(13.5).Label(tl(searchLbl))
			if in.Submitted() {
				if p.hasCap(plugin.CapSearch) {
					a.pluginSearchFor(p, p.searchQuery)
				} else if p.hasCap(plugin.CapAISearch) {
					a.pluginRunAISearchFor(p, p.searchQuery)
				}
			} else if in.Changed() {
				a.pluginSuggestFor(p)
			}
			if p.searchQuery != "" {
				if iconButton(c.Key(prefix+"-search-clear"), iconClose, 12, pal.muted, "清空搜索").Clicked() {
					p.searchQuery = ""
					p.suggests, p.sugFor = nil, ""
					p.sugSeq++
					if p.sugTimer != nil {
						p.sugTimer.Stop()
						p.sugTimer = nil
					}
				}
			}
			if p.hasCap(plugin.CapSearch) {
				ui.Box(c).Width(1).Height(16).Background(pal.hairline)
				goBtn := ui.ButtonBase(c.Key(prefix + "-go")).Height(28).PaddingX(10).Gap(4).Radius(7).
					AlignItems(ui.Center).FocusRing(false).Label(tl("搜索按钮"))
				if goBtn.Hovered() {
					goBtn.Background(pal.hover)
				}
				goBtn.Children(func() {
					ui.Icon(c, iconSearch).Size(13.5, 13.5).TextColor(onOff(goBtn.Hovered(), pal.accent, pal.text))
					if fieldW >= searchIconW+40 {
						ui.Text(c, tl("搜索")).FontSize(12.5).FontWeight(600).TextColor(onOff(goBtn.Hovered(), pal.accent, pal.text)).SingleLine()
					}
				})
				if goBtn.Clicked() {
					a.pluginSearchFor(p, p.searchQuery)
				}
			}

			if p.hasCap(plugin.CapAISearch) {
				aiBtn := ui.ButtonBase(c.Key(prefix + "-ai-go")).Height(28).PaddingX(9).Gap(4).Radius(7).
					AlignItems(ui.Center).FocusRing(false).Label(tl("AI 智能找片"))
				aiBtn.Background(onOff(aiBtn.Hovered(), pal.accent.Alpha(0.24), pal.accent.Alpha(0.14)))
				aiBtn.Children(func() {
					ui.Icon(c, iconSpark).Size(13, 13).TextColor(pal.accent)
					if fieldW >= searchIconW {
						ui.Text(c, tl("AI 智能找片")).FontSize(12).FontWeight(600).TextColor(pal.accent).SingleLine()
					}
				})
				if aiBtn.Clicked() {
					a.pluginRunAISearchFor(p, p.searchQuery)
				}
			}
		})
	})
}

func (a *app) pluginTopRight(c *ui.Context, nameW float32) {
	p := a.activePlugin()
	if p == nil || !p.hasCap(plugin.CapCookieAuth) {
		return
	}
	on := p.authOpen
	signedIn := p.authInfo.SignedIn
	btn := ui.ButtonBase(c.Key("pl-" + p.id + "-auth-btn")).Height(32).PaddingX(12).Gap(6).Radius(16).
		AlignItems(ui.Center).FocusRing(false).Label(tl(p.displayLabel() + "会话"))
	btn.Background(onOff(on || btn.Hovered(), pal.pillHoverBg, pal.pillBg)).
		Border(1, onOff(on || signedIn, pal.accent.Alpha(0.5), pal.pillBorder)).Children(func() {
		ui.Icon(c, iconUser).Size(14, 14).TextColor(onOff(signedIn, pal.accent, pal.text))
		if signedIn && strings.TrimSpace(p.authInfo.Nickname) != "" {
			rawText(c, p.authInfo.Nickname).FontSize(12.5).FontWeight(600).TextColor(pal.text).SingleLine().MaxWidth(nameW)
		} else if signedIn {
			ui.Text(c, tl("已导入会话")).FontSize(12.5).FontWeight(600).TextColor(pal.text).SingleLine()
		} else {
			ui.Text(c, tl("会话 / 额度")).FontSize(12.5).FontWeight(500).TextColor(pal.text).SingleLine()
		}
	})
	if btn.Clicked() {
		p.authOpen = !p.authOpen
		p.authErr = ""
		if p.authOpen {
			a.pluginRefreshAuthFor(p)
		}
	}
}

func (a *app) pluginDialogs(c *ui.Context) {
	p := a.activePlugin()
	if p == nil || !p.authOpen || !p.hasCap(plugin.CapCookieAuth) {
		return
	}
	prefix := "pl-" + p.id
	dlgTitle := p.displayLabel() + "会话与额度"
	if p.hasCap(plugin.CapAISearch) {
		dlgTitle = p.displayLabel() + "会话与 AI 额度"
	}
	panelW, _, topPad := dialogSafeSize(c, 520, 420, 32, 48)
	ui.DialogBase(c.Key(prefix+"-auth-dialog"), &p.authOpen, func(back, panel ui.Element) {
		back.Background(ui.RGBA(0, 0, 0, 0.5))
		if topPad > 0 {
			back.Padding(topPad, 0, 16, 0)
		}
		panel.Width(panelW).Padding(20, 22).Gap(14).Radius(16).Background(pal.popover).
			Border(1, pal.popoverBd).Shadow(0, 24, 64, -12, pal.cardShadow).Label(tl(dlgTitle))
		dlgTheme := *c.Theme()
		dlgTheme.Background = pal.popover
		ui.Themed(c, &dlgTheme).FillWidth().Background(ui.Transparent).Children(func() {
			ui.Column(c).Gap(12).Children(func() {
				ui.Row(c).AlignItems(ui.Center).Children(func() {
					ui.Text(c, tl(dlgTitle)).FontSize(16).FontWeight(700).TextColor(pal.strong).Grow(1)
					if iconButton(c.Key(prefix+"-auth-close"), iconClose, 15, pal.muted, "关闭").Clicked() {
						p.authOpen = false
					}
				})

				ui.Column(c).Padding(12, 14).Gap(6).Radius(10).Background(pal.hover).Border(1, pal.hairline).Children(func() {
					status := "当前状态：匿名直连（免登录即可浏览全库影视、短剧与多线路播放）"
					if p.authInfo.SignedIn {
						status = "当前状态：已导入会话 Cookie"
					}
					ui.Text(c, tl(status)).FontSize(12.5).FontWeight(600).TextColor(pal.text)
					if p.authInfo.SignedIn && strings.TrimSpace(p.authInfo.Nickname) != "" {
						rawText(c, p.authInfo.Nickname).FontSize(12).TextColor(pal.muted)
					}
					if p.authInfo.QuotaMax > 0 {
						ui.Text(c, tl(fmt.Sprintf("今日 AI / 解析额度：%d / %d", p.authInfo.QuotaUsed, p.authInfo.QuotaMax))).
							FontSize(12).TextColor(pal.accent)
					}
				})

				ui.Text(c, tl("如需更高每日 AI 智能找片与官方高码率解析额度，可在浏览器登录后粘贴会话 Cookie 或 Copy as cURL：")).
					FontSize(12).LineHeight(1.45).TextColor(pal.muted)

				ui.TextInput(c.Key(prefix+"-cookie-input"), &p.cookieDraft).Bind(&p.cookieBox).Height(34).
					Placeholder(tl("粘贴会话 Cookie 请求头或 Copy as cURL")).Label(tl(p.displayLabel() + " Cookie 输入框"))

				if p.authErr != "" {
					if p.authErr == "请先粘贴 Cookie 或 cURL 命令" {
						ui.Text(c, tl(p.authErr)).FontSize(12).TextColor(pal.accent)
					} else {
						rawText(c, p.authErr).FontSize(12).TextColor(pal.accent)
					}
				}

				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					if ui.Button(c.Key(prefix+"-cookie-clip"), tl("从剪贴板导入")).Disabled(p.importing).Clicked() {
						clip := pluginClipboardText()
						if strings.TrimSpace(clip) != "" {
							p.cookieDraft = clip
						}
						a.pluginImportCookieFor(p, p.cookieDraft)
					}
					if ui.Button(c.Key(prefix+"-cookie-save"), tl("保存会话")).Disabled(p.importing).Clicked() {
						a.pluginImportCookieFor(p, p.cookieDraft)
					}
					if ui.Button(c.Key(prefix+"-auth-refresh"), tl("刷新状态")).Disabled(p.authLoading).Clicked() {
						a.pluginRefreshAuthFor(p)
					}
					ui.Box(c).Grow(1)
					if p.authInfo.SignedIn {
						if ui.Button(c.Key(prefix+"-auth-logout"), tl("退出会话")).Disabled(p.logoutBusy).Clicked() {
							a.pluginLogoutFor(p)
						}
					}
				})
			})
		})
	})
}

func (a *app) pluginSearchList(c *ui.Context) {
	p := a.activePlugin()
	if p == nil {
		return
	}
	prefix := "pl-" + p.id
	q := strings.TrimSpace(p.searchQuery)
	left, width := a.searchField(c)
	top := float32(topBarHeight - 4)
	if p.searchFieldEl.Valid() {
		if b := p.searchFieldEl.Bounds(); b.W > 100 {
			left, width, top = b.X, b.W, b.Y+b.H+4
		}
	}

	if q != "" {
		var sugs []plugin.Suggestion
		if q == p.sugFor {
			sugs = p.suggests[:min(8, len(p.suggests))]
		}
		ui.Column(c.Key(prefix+"-sug-list")).Absolute().Top(top).Left(left).Width(width).Padding(8, 6).Gap(2).Radius(10).
			Background(pal.popover).Border(1, pal.popoverBd).Shadow(0, 10, 30, -6, pal.cardShadow).ZIndex(60).Children(func() {
			for i, sug := range sugs {
				s := sug
				lbl := pluginFirstNonEmpty(s.Label, s.VariantID)
				row := ui.Row(c.Key(fmt.Sprintf("%s-sug:%d:%s", prefix, i, lbl))).Height(34).PaddingX(10).Gap(8).Radius(6).
					AlignItems(ui.Center).Cursor(ui.CursorPointer).Label(rawStr(lbl))
				if row.Hovered() {
					row.Background(pal.hover)
				}
				row.HandleInput(func(ev ui.InputEvent) bool {
					if ev.Kind == ui.InputPointerDown && ev.Button == 0 {
						if strings.TrimSpace(s.VariantID) != "" {
							a.pluginOpenCardFor(p, plugin.CatalogCard{
								ID:       s.VariantID,
								Title:    lbl,
								Remarks:  s.Subtitle,
								Playable: s.Playable,
							})
						} else {
							p.searchQuery = lbl
							a.pluginSearchFor(p, lbl)
						}
						return true
					}
					return false
				})
				row.Children(func() {
					ui.Icon(c, iconSearch).Size(13, 13).TextColor(pal.faint)
					rawText(c, lbl).FontSize(13.5).TextColor(pal.text).SingleLine().Grow(1).Shrink(1).MinWidth(0)
					if strings.TrimSpace(s.Subtitle) != "" {
						rawText(c, s.Subtitle).FontSize(11.5).TextColor(pal.muted).SingleLine().MaxWidth(140)
					}
				})
			}

			if p.hasCap(plugin.CapAISearch) {
				aiRow := ui.Row(c.Key(prefix + "-sug-ai")).Height(34).PaddingX(10).Gap(8).Radius(8).
					AlignItems(ui.Center).Cursor(ui.CursorPointer).Label(tl("用 AI 智能找片搜索"))
				if aiRow.Hovered() {
					aiRow.Background(pal.hover)
				}
				aiRow.HandleInput(func(ev ui.InputEvent) bool {
					if ev.Kind == ui.InputPointerDown && ev.Button == 0 {
						a.pluginRunAISearchFor(p, q)
						return true
					}
					return false
				})
				aiRow.Children(func() {
					ui.Icon(c, iconSpark).Size(13, 13).TextColor(pal.accent)
					ui.Text(c, tl("用 AI 智能找片深度检索")).FontSize(13).FontWeight(600).TextColor(pal.accent).SingleLine()
				})
			}

			a.hubEverywhereRow(c, q)
		})
		return
	}

	if a.hub == nil || len(a.hub.Searches(1)) == 0 {
		return
	}
	ui.Column(c.Key(prefix+"-recent-list")).Absolute().Top(top).Left(left).Width(width).Padding(10, 8).Gap(4).Radius(10).
		Background(pal.popover).Border(1, pal.popoverBd).Shadow(0, 10, 30, -6, pal.cardShadow).ZIndex(60).Children(func() {
		a.hubRecentRows(c, func(w string) {
			p.searchQuery = w
			a.pluginSearchFor(p, w)
		})
	})
}

func (a *app) pluginPill(c *ui.Context, key, label string, active bool) bool {
	btn := ui.ButtonBase(c.Key(key)).Height(28).PaddingX(12).Radius(14).Center().FocusRing(false).Label(tl(label))
	bg, tc := pal.pillBg, pal.muted
	switch {
	case active:
		bg, tc = pal.accent.Alpha(0.14), pal.accent
		btn.Border(1, pal.accent.Alpha(0.4))
	case btn.Hovered():
		bg, tc = pal.pillHoverBg, pal.text
		btn.Border(1, pal.pillBorder)
	default:
		btn.Border(1, pal.pillBorder)
	}
	btn.Background(bg).Children(func() {
		ui.Text(c, tl(label)).FontSize(12.5).FontWeight(onOff(active, 600, 500)).TextColor(tc).SingleLine()
	})
	return btn.Clicked()
}

func (a *app) pluginRefreshBtn(c *ui.Context, key string, loading bool, onClick func()) {
	rb := ui.ButtonBase(c.Key(key)).Height(30).PaddingX(12).Gap(5).Radius(8).
		AlignItems(ui.Center).FocusRing(false).Label(tl("刷新"))
	rb.Background(onOff(rb.Hovered(), pal.pillHoverBg, pal.pillBg)).Border(1, pal.pillBorder)
	rb.Children(func() {
		spinningRefresh(c, rb, iconRefresh, 13).TextColor(onOff(rb.Hovered(), pal.accent, pal.text))
		ui.Text(c, tl(onOff(loading, "刷新中", "刷新"))).FontSize(12.5).FontWeight(500).
			TextColor(onOff(rb.Hovered(), pal.accent, pal.text)).SingleLine()
	})
	if rb.Clicked() && onClick != nil {
		onClick()
	}
}

func (a *app) pluginErrorBanner(c *ui.Context, key, msg string, onRetry func()) {
	if msg == "" {
		return
	}
	ui.Row(c.Key("pl-err:"+key)).Padding(14, 16).Gap(12).Radius(12).AlignItems(ui.Center).
		Background(pal.raised).Border(1, pal.accent.Alpha(0.32)).Children(func() {
		rawText(c, msg).FontSize(13).TextColor(pal.text).MaxLines(3).Grow(1).Shrink(1).MinWidth(0)
		if ui.Button(c.Key("pl-retry:"+key), tl("重试")).Clicked() && onRetry != nil {
			onRetry()
		}
	})
}

func (a *app) pluginLoadMoreBtn(c *ui.Context, key string, loading, hasMore bool, onMore func()) {
	if !hasMore && !loading {
		return
	}
	ui.Row(c.Key("pl-more-row:"+key)).Justify(ui.Center).Padding(10, 0, 8, 0).Children(func() {
		label := onOff(loading, "正在加载…", "加载更多")
		if ui.Button(c.Key("pl-more:"+key), tl(label)).Disabled(loading).Clicked() && onMore != nil {
			onMore()
		}
	})
}

func (a *app) pluginCardGrid(c *ui.Context, p *pluginApp, keyPrefix string, cards []plugin.CatalogCard, cols int, cardW float32) {
	if cols <= 0 {
		cols = 4
	}
	for i := 0; i < len(cards); i += cols {
		end := min(len(cards), i+cols)
		rowCards := cards[i:end]
		ui.Row(c.Key(fmt.Sprintf("%s:row:%d", keyPrefix, i))).Gap(pluginPosterGap).AlignItems(ui.Start).Children(func() {
			for j, card := range rowCards {
				a.pluginPosterCard(c, p, fmt.Sprintf("%s:%d:%s", keyPrefix, i+j, card.ID), card, cardW, "", func(picked plugin.CatalogCard) {
					a.pluginOpenCardFor(p, picked)
				})
			}
		})
	}
}

func (a *app) pluginPosterCard(
	c *ui.Context,
	p *pluginApp,
	key string,
	card plugin.CatalogCard,
	cardW float32,
	badgeOverride string,
	onPick func(plugin.CatalogCard),
) {
	title := pluginFirstNonEmpty(card.Title, card.ID)
	isRadio := isRadioCard(p, card)
	posterH := cardW * 1.42
	if isRadio {
		posterH = cardW
	}
	btn := ui.ButtonBase(c.Key(key)).Column().Width(cardW).Gap(7).AlignItems(ui.Stretch).
		FocusRing(false).Label(rawStr(title))
	hovered := btn.Hovered()
	btn.Children(func() {
		poster := ui.Box(c.Key(key+":poster")).Width(cardW).Height(posterH).Radius(11).Clip().
			Background(pal.well).Border(1, onOff(hovered, pal.cardHoverBd, pal.cardBorder))
		if hovered {
			poster.Shadow(0, 10, 24, -8, pal.cardShadow)
		}
		poster.Children(func() {
			var bmp *ui.Bitmap
			if p != nil && p.img != nil && card.PosterURL != "" {
				bmp = p.img.getSized(card.PosterURL, coverEdge)
			}
			if bmp != nil {
				ui.Image(c, bmp).Absolute().Top(0).Left(0).Right(0).Bottom(0).Fit(ui.Cover).Transition(coverFade)
			} else if isRadio {
				renderRadioProceduralCover(c, key, card, cardW, false)
			}
			if kindLbl := pluginKindLabel(card.ContentKind); kindLbl != "" {
				ui.Row(c).Absolute().Top(8).Left(8).Height(20).PaddingX(7).Radius(5).
					AlignItems(ui.Center).Background(ui.RGBA(0, 0, 0, 0.62)).Children(func() {
					ui.Text(c, tl(kindLbl)).FontSize(10.5).FontWeight(600).TextColor(white).SingleLine()
				})
			}
			if s := strings.TrimSpace(card.Score); s != "" && s != "0" && s != "0.0" {
				ui.Row(c).Absolute().Top(8).Right(8).Height(20).PaddingX(6).Radius(5).
					AlignItems(ui.Center).Background(ui.RGBA(0, 0, 0, 0.68)).Children(func() {
					rawText(c, s).FontSize(11).FontWeight(700).TextColor(ui.Hex("#ffd166")).SingleLine()
				})
			}
			remark := pluginFirstNonEmpty(badgeOverride, card.Remarks)
			if remark != "" {
				ui.Row(c).Absolute().Left(0).Right(0).Bottom(0).Padding(16, 8, 7, 8).
					Gradient(ui.RGBA(0, 0, 0, 0), ui.RGBA(0, 0, 0, 0.78), 180).AlignItems(ui.End).Children(func() {
					rawText(c, remark).FontSize(11).FontWeight(600).TextColor(white).SingleLine().Shrink(1).MinWidth(0)
				})
			}
		})

		rawText(c, title).FontSize(13.5).FontWeight(600).
			TextColor(onOff(hovered, pal.accent, pal.strong)).MaxLines(1)

		var subParts []string
		if card.Year > 0 {
			subParts = append(subParts, strconv.Itoa(card.Year))
		}
		if strings.TrimSpace(card.Area) != "" {
			subParts = append(subParts, strings.TrimSpace(card.Area))
		}
		for _, g := range card.Genres {
			if len(subParts) >= 3 {
				break
			}
			if gs := strings.TrimSpace(g); gs != "" {
				subParts = append(subParts, gs)
			}
		}
		if len(subParts) == 0 && len(card.Actors) > 0 {
			subParts = append(subParts, strings.TrimSpace(card.Actors[0]))
		}
		if len(subParts) > 0 {
			rawText(c, strings.Join(subParts, " · ")).FontSize(11.5).TextColor(pal.muted).SingleLine()
		}
	})
	if btn.Clicked() && onPick != nil {
		onPick(card)
	}
}

func (a *app) pluginHomeView(c *ui.Context, p *pluginApp) {
	winW, _ := a.roomSize(c)
	inset := pluginPageInset(winW)
	cols := pluginPosterCols(winW, inset)
	cardW := pluginPosterCardWidth(winW, inset, cols)
	prefix := "pl-" + p.id

	a.registerBackToTopScroll(&p.homeScroll)
	ui.Scroll(c.Key(prefix+"-home-scroll")).Grow(1).Padding(8, inset+barGutter, 28, inset).Gap(22).
		TrackScroll(&p.homeScroll).Children(func() {
		ui.Row(c.Key(prefix + "-home-head")).AlignItems(ui.Center).Children(func() {
			sub := "热播影视精选与你的续看片单"
			if isRadioPlugin(p) {
				sub = "全球直播电台精选与最近收听"
			} else if p.hasCap(plugin.CapShortDrama) {
				sub = "热播电影、剧集、动漫、短剧与你的续看片单"
			}
			ui.Column(c).Gap(2).Grow(1).Children(func() {
				ui.Text(c, tl(p.displayLabel()+"推荐")).FontSize(20).FontWeight(700).TextColor(pal.strong)
				ui.Text(c, tl(sub)).FontSize(12.5).TextColor(pal.muted)
			})
			a.pluginRefreshBtn(c, prefix+"-home-refresh", p.homeLoading, func() { a.pluginLoadHomeFor(p, false) })
		})

		if p.hist != nil {
			entries := p.hist.List()
			if len(entries) > 0 {
				a.pluginContinueWatchingRail(c, p, entries[:min(cols, len(entries))], cardW)
			}
		}

		a.pluginErrorBanner(c, prefix+":home", p.homeErr, func() { a.pluginLoadHomeFor(p, false) })

		if p.homeLoading && len(p.homeSections) == 0 {
			loadMsg := onOff(isRadioPlugin(p), "正在加载推荐电台…", "正在加载推荐片单…")
			ui.Text(c, tl(loadMsg)).FontSize(13.5).TextColor(pal.muted).Padding(20, 0)
			return
		}
		if p.homeLoaded && len(p.homeSections) == 0 && p.homeErr == "" {
			ui.Text(c, tl("暂无推荐内容")).FontSize(13.5).TextColor(pal.muted).Padding(20, 0)
			return
		}

		for idx, sec := range p.homeSections {
			ui.Column(c.Key(fmt.Sprintf("%s-home-sec:%d:%s", prefix, idx, sec.ID))).Gap(12).Children(func() {
				ui.Column(c).Gap(2).Children(func() {
					rawText(c, pluginFirstNonEmpty(sec.Title, sec.ID)).FontSize(16.5).FontWeight(700).TextColor(pal.strong)
					if strings.TrimSpace(sec.Subtitle) != "" {
						rawText(c, sec.Subtitle).FontSize(12).TextColor(pal.muted)
					}
				})
				a.pluginCardGrid(c, p, fmt.Sprintf("%s-sec-grid:%d", prefix, idx), sec.Cards, cols, cardW)
			})
		}

		a.pluginLoadMoreBtn(c, prefix+":home", p.homeLoading, p.homeHasMore, func() { a.pluginLoadHomeFor(p, true) })
	})
}

func (a *app) pluginContinueWatchingRail(c *ui.Context, p *pluginApp, entries []plugin.HistoryEntry, cardW float32) {
	prefix := "pl-" + p.id
	railTitle := onOff(isRadioPlugin(p), "最近收听", "继续观看")
	ui.Column(c.Key(prefix + "-continue-rail")).Gap(10).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Children(func() {
			ui.Text(c, tl(railTitle)).FontSize(16.5).FontWeight(700).TextColor(pal.strong).Grow(1)
		})
		ui.Row(c).Gap(pluginPosterGap).AlignItems(ui.Start).Children(func() {
			for i, entry := range entries {
				e := entry
				title := pluginFirstNonEmpty(e.Title, e.VariantID)
				key := fmt.Sprintf("%s-cont:%d:%s", prefix, i, e.VariantID)
				wrap := ui.Box(c.Key(key + ":wrap")).Width(cardW)
				hovered := wrap.Hovered()
				wrap.Children(func() {
					badge := e.EpisodeTitle
					if badge == "" && e.EpisodeNum > 0 {
						badge = fmt.Sprintf("第%d集", e.EpisodeNum)
					}
					if e.PositionSec > 0 {
						badge = strings.TrimSpace(badge + " · " + clock(pluginSecDuration(e.PositionSec)))
					}
					card := plugin.CatalogCard{
						ID:          e.VariantID,
						Title:       title,
						PosterURL:   e.PosterURL,
						ContentKind: e.ContentKind,
						Remarks:     e.Remarks,
					}
					a.pluginPosterCard(c, p, key, card, cardW, badge, func(_ plugin.CatalogCard) {
						a.pluginOpenHistoryEntryFor(p, e)
					})
					rm := ui.ButtonBase(c.Key(key+":rm")).Absolute().Top(6).Right(6).Size(22, 22).Radius(11).Center().
						FocusRing(false).Label(tl("移除记录")).Opacity(onOff(hovered, float32(1), 0)).
						Background(ui.RGBA(0, 0, 0, 0.68))
					rm.Children(func() {
						ui.Icon(c, iconClose).Size(11, 11).TextColor(white)
					})
					if rm.Clicked() {
						p.hist.Remove(e.VariantID)
						_ = p.hist.Flush()
					}
				})
			}
		})
	})
}

func (a *app) pluginCatalogView(c *ui.Context, p *pluginApp) {
	winW, _ := a.roomSize(c)
	inset := pluginPageInset(winW)
	cols := pluginPosterCols(winW, inset)
	cardW := pluginPosterCardWidth(winW, inset, cols)
	prefix := "pl-" + p.id
	fgs := p.catalogFilterGroups()

	a.registerBackToTopScroll(&p.catalog.scroll)
	ui.Scroll(c.Key(prefix+"-catalog-scroll")).Grow(1).Padding(8, inset+barGutter, 28, inset).Gap(16).
		TrackScroll(&p.catalog.scroll).Children(func() {
		ui.Column(c.Key(prefix+"-cat-filters")).Padding(14, 16).Gap(10).Radius(12).
			Background(pal.raised).Border(1, pal.cardBorder).Children(func() {
			for idx, fg := range fgs {
				group := fg
				curVal := p.catFilters[group.Key]
				isLast := idx == len(fgs)-1
				ui.Row(c.Key(fmt.Sprintf("%s-fg:%s", prefix, group.Key))).Gap(6).AlignItems(ui.Center).Wrap().Children(func() {
					ui.Text(c, tl(pluginFirstNonEmpty(group.Label, group.Key))).FontSize(12.5).FontWeight(600).TextColor(pal.faint).Margin(0, 4, 0, 0)
					for _, opt := range group.Options {
						o := opt
						if a.pluginPill(c, fmt.Sprintf("%s-fopt:%s:%s", prefix, group.Key, o.Value), o.Label, curVal == o.Value) && curVal != o.Value {
							p.catFilters[group.Key] = o.Value
							a.pluginLoadCatalogFor(p, false)
						}
					}
					if isLast {
						ui.Box(c).Grow(1)
						a.pluginRefreshBtn(c, prefix+"-cat-refresh", p.catalog.loading, func() { a.pluginLoadCatalogFor(p, false) })
					}
				})
			}
		})

		a.pluginErrorBanner(c, prefix+":catalog", p.catalog.err, func() { a.pluginLoadCatalogFor(p, false) })

		if p.catalog.loading && len(p.catalog.items) == 0 {
			loadMsg := onOff(isRadioPlugin(p), "正在检索电台库…", "正在检索影视库…")
			ui.Text(c, tl(loadMsg)).FontSize(13.5).TextColor(pal.muted).Padding(20, 0)
			return
		}
		if p.catalog.loaded && len(p.catalog.items) == 0 && p.catalog.err == "" {
			emptyMsg := onOff(isRadioPlugin(p), "没有符合筛选条件的电台", "没有符合筛选条件的影视")
			ui.Text(c, tl(emptyMsg)).FontSize(13.5).TextColor(pal.muted).Padding(20, 0)
			return
		}

		a.pluginCardGrid(c, p, prefix+"-cat-grid", p.catalog.items, cols, cardW)
		a.pluginLoadMoreBtn(c, prefix+":catalog", p.catalog.loading, p.catalog.hasMore, func() { a.pluginLoadCatalogFor(p, true) })
	})
}

func (a *app) pluginShortDramaView(c *ui.Context, p *pluginApp) {
	winW, _ := a.roomSize(c)
	inset := pluginPageInset(winW)
	cols := pluginPosterCols(winW, inset)
	cardW := pluginPosterCardWidth(winW, inset, cols)
	prefix := "pl-" + p.id

	a.registerBackToTopScroll(&p.shortScroll)
	ui.Scroll(c.Key(prefix+"-short-scroll")).Grow(1).Padding(8, inset+barGutter, 28, inset).Gap(18).
		TrackScroll(&p.shortScroll).Children(func() {
		ui.Row(c.Key(prefix + "-short-head")).AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Column(c).Gap(2).Grow(1).Children(func() {
				ui.Text(c, tl("竖屏短剧")).FontSize(20).FontWeight(700).TextColor(pal.strong)
				ui.Text(c, tl("点击任意短剧即刻直达第 1 集播放，支持自动连播与选集")).FontSize(12.5).TextColor(pal.muted)
			})
			for _, opt := range p.shortSortOptions() {
				o := opt
				if a.pluginPill(c, prefix+"-short-sort:"+o.Value, o.Label, p.shortSort == o.Value) && p.shortSort != o.Value {
					p.shortSort = o.Value
					a.pluginLoadShortDramaFor(p, false)
				}
			}
			a.pluginRefreshBtn(c, prefix+"-short-refresh", p.shortLoading, func() { a.pluginLoadShortDramaFor(p, false) })
		})

		a.pluginErrorBanner(c, prefix+":short", p.shortErr, func() { a.pluginLoadShortDramaFor(p, false) })

		if p.shortLoading && len(p.shortItems) == 0 {
			ui.Text(c, tl("正在加载短剧列表…")).FontSize(13.5).TextColor(pal.muted).Padding(20, 0)
			return
		}
		if p.shortLoaded && len(p.shortItems) == 0 && p.shortErr == "" {
			ui.Text(c, tl("暂无短剧内容")).FontSize(13.5).TextColor(pal.muted).Padding(20, 0)
			return
		}

		for i := 0; i < len(p.shortItems); i += cols {
			end := min(len(p.shortItems), i+cols)
			rowItems := p.shortItems[i:end]
			ui.Row(c.Key(fmt.Sprintf("%s-short-row:%d", prefix, i))).Gap(pluginPosterGap).AlignItems(ui.Start).Children(func() {
				for j, item := range rowItems {
					it := item
					badge := pluginFirstNonEmpty(it.Card.Remarks, it.Entry.DisplayName)
					a.pluginPosterCard(c, p, fmt.Sprintf("%s-short:%d:%s", prefix, i+j, it.Card.ID), it.Card, cardW, badge, func(_ plugin.CatalogCard) {
						a.pluginOpenShortDramaFor(p, it)
					})
				}
			})
		}

		a.pluginLoadMoreBtn(c, prefix+":short", p.shortLoading, p.shortHasMore, func() { a.pluginLoadShortDramaFor(p, true) })
	})
}

func (a *app) pluginCalendarView(c *ui.Context, p *pluginApp) {
	winW, _ := a.roomSize(c)
	inset := pluginPageInset(winW)
	cols := pluginPosterCols(winW, inset)
	cardW := pluginPosterCardWidth(winW, inset, cols)
	prefix := "pl-" + p.id

	a.registerBackToTopScroll(&p.calScroll)
	ui.Scroll(c.Key(prefix+"-cal-scroll")).Grow(1).Padding(8, inset+barGutter, 28, inset).Gap(18).
		TrackScroll(&p.calScroll).Children(func() {
		ui.Column(c.Key(prefix+"-cal-filters")).Padding(14, 16).Gap(10).Radius(12).
			Background(pal.raised).Border(1, pal.cardBorder).Children(func() {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Wrap().Children(func() {
				ui.Text(c, tl("类型")).FontSize(12.5).FontWeight(600).TextColor(pal.faint).Margin(0, 4, 0, 0)
				for _, opt := range p.calendarKindOptions() {
					o := opt
					if a.pluginPill(c, prefix+"-cal-kind:"+o.Value, o.Label, p.calKind == o.Value) && p.calKind != o.Value {
						p.calKind = o.Value
						a.pluginLoadCalendarFor(p, true)
					}
				}
				ui.Box(c).Grow(1)
				a.pluginRefreshBtn(c, prefix+"-cal-refresh", p.calLoading, func() { a.pluginLoadCalendarFor(p, true) })
			})
			ui.Row(c).Gap(6).AlignItems(ui.Center).Wrap().Children(func() {
				ui.Text(c, tl("星期")).FontSize(12.5).FontWeight(600).TextColor(pal.faint).Margin(0, 4, 0, 0)
				for _, wd := range pluginWeekdayOptions {
					dayOpt := wd
					if a.pluginPill(c, prefix+"-cal-day:"+dayOpt, dayOpt, p.calDay == dayOpt) {
						p.calDay = dayOpt
					}
				}
			})
		})

		a.pluginErrorBanner(c, prefix+":calendar", p.calErr, func() { a.pluginLoadCalendarFor(p, true) })

		if p.calLoading && len(p.calDays) == 0 {
			ui.Text(c, tl("正在加载追剧周表…")).FontSize(13.5).TextColor(pal.muted).Padding(20, 0)
			return
		}

		shownDays := 0
		for idx, day := range p.calDays {
			if len(day.Cards) == 0 {
				continue
			}
			if p.calDay != "" && p.calDay != "全部" {
				if !strings.Contains(day.Day, p.calDay) && !strings.Contains(day.Label, p.calDay) {
					continue
				}
			}
			shownDays++
			heading := pluginFirstNonEmpty(day.Label, day.Day)
			ui.Column(c.Key(fmt.Sprintf("%s-cal-sec:%d:%s", prefix, idx, day.Day))).Gap(12).Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					if strings.TrimSpace(day.Day) != "" {
						ui.Row(c).Height(24).PaddingX(9).Radius(6).AlignItems(ui.Center).
							Background(pal.accent.Alpha(0.14)).Children(func() {
							rawText(c, day.Day).FontSize(12).FontWeight(700).TextColor(pal.accent).SingleLine()
						})
					}
					if heading != "" && heading != day.Day {
						rawText(c, heading).FontSize(16).FontWeight(700).TextColor(pal.strong)
					}
					ui.Text(c, tl(fmt.Sprintf("共 %d 部", len(day.Cards)))).FontSize(12).TextColor(pal.muted)
				})
				a.pluginCardGrid(c, p, fmt.Sprintf("%s-cal-grid:%d", prefix, idx), day.Cards, cols, cardW)
			})
		}

		if p.calLoaded && shownDays == 0 && p.calErr == "" {
			ui.Text(c, tl("当天暂无排播更新")).FontSize(13.5).TextColor(pal.muted).Padding(20, 0)
		}
	})
}

func (a *app) pluginAISearchView(c *ui.Context, p *pluginApp) {
	winW, _ := a.roomSize(c)
	inset := pluginPageInset(winW)
	cols := pluginPosterCols(winW, inset)
	cardW := pluginPosterCardWidth(winW, inset, cols)
	prefix := "pl-" + p.id

	a.registerBackToTopScroll(&p.ai.scroll)
	ui.Scroll(c.Key(prefix+"-ai-scroll")).Grow(1).Padding(8, inset+barGutter, 28, inset).Gap(18).
		TrackScroll(&p.ai.scroll).Children(func() {
		ui.Column(c.Key(prefix+"-ai-composer")).Padding(18, 20).Gap(12).Radius(14).
			Background(pal.raised).Border(1, pal.cardBorder).Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Icon(c, iconSpark).Size(18, 18).TextColor(pal.accent)
				ui.Text(c, tl("AI 智能找片")).FontSize(18.5).FontWeight(700).TextColor(pal.strong)
			})
			ui.Text(c, tl("描述剧情片段、人物设定、经典台词或此刻的观影心情，AI 将实时为你检索并推荐可直接播放的影视与短剧。")).
				FontSize(13).LineHeight(1.45).TextColor(pal.muted)

			ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
				in := ui.TextInput(c.Key(prefix+"-ai-input"), &p.ai.promptDraft).Bind(&p.ai.inputBox).Grow(1).Height(38).
					Placeholder(tl("描述你想看的剧情、题材、氛围或台词…")).Label(tl("AI 找片输入框"))
				if in.Submitted() && !p.ai.loading {
					a.pluginRunAISearchFor(p, p.ai.promptDraft)
				}
				if p.ai.loading {
					if ui.Button(c.Key(prefix+"-ai-stop"), tl("停止生成")).Clicked() {
						a.pluginCancelAISearchFor(p)
					}
				} else {
					goBtn := ui.ButtonBase(c.Key(prefix + "-ai-submit")).Height(38).PaddingX(16).Gap(6).Radius(10).
						AlignItems(ui.Center).FocusRing(false).Label(tl("开始 AI 找片")).
						Background(pal.accent)
					goBtn.Children(func() {
						ui.Icon(c, iconSpark).Size(14, 14).TextColor(white)
						ui.Text(c, tl("开始 AI 找片")).FontSize(13.5).FontWeight(600).TextColor(white).SingleLine()
					})
					if goBtn.Clicked() {
						a.pluginRunAISearchFor(p, p.ai.promptDraft)
					}
				}
			})

			examples := p.aiExamplePrompts()
			if len(examples) > 0 {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Wrap().Children(func() {
					ui.Text(c, tl("试试这样问：")).FontSize(12).TextColor(pal.faint)
					for i, ex := range examples {
						prompt := ex
						if a.pluginPill(c, fmt.Sprintf("%s-ai-ex:%d", prefix, i), prompt, false) {
							p.ai.promptDraft = prompt
							a.pluginRunAISearchFor(p, prompt)
						}
					}
				})
			}
		})

		a.pluginErrorBanner(c, prefix+":ai", p.ai.err, func() {
			if p.ai.activePrompt != "" {
				a.pluginRunAISearchFor(p, p.ai.activePrompt)
			}
		})

		if p.ai.loading || p.ai.answer != "" {
			ui.Column(c.Key(prefix+"-ai-answer-card")).Padding(16, 20).Gap(10).Radius(14).
				Background(pal.raised).Border(1, pal.accent.Alpha(0.28)).Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, tl("AI 推荐解读")).FontSize(14.5).FontWeight(700).TextColor(pal.accent)
					if p.ai.activePrompt != "" {
						rawText(c, p.ai.activePrompt).FontSize(12).TextColor(pal.faint).SingleLine().Shrink(1).MinWidth(0)
					}
					ui.Box(c).Grow(1)
					if p.ai.loading {
						ui.Text(c, tl("AI 正在思考并检索片库…")).FontSize(12).TextColor(pal.accent)
					}
				})
				if p.ai.answer != "" {
					rawText(c, p.ai.answer).FontSize(13.5).LineHeight(1.6).TextColor(pal.text).Selectable()
				}
			})
		}

		if len(p.ai.cards) > 0 {
			ui.Column(c.Key(prefix + "-ai-results")).Gap(12).Children(func() {
				ui.Text(c, tl(fmt.Sprintf("为你匹配 %d 部可播影视", len(p.ai.cards)))).
					FontSize(16).FontWeight(700).TextColor(pal.strong)
				a.pluginCardGrid(c, p, prefix+"-ai-grid", p.ai.cards, cols, cardW)
			})
		} else if p.ai.loaded && !p.ai.loading && p.ai.err == "" && p.ai.answer == "" {
			ui.Text(c, tl("未匹配到相关可播片源，试试换一种剧情描述")).FontSize(13.5).TextColor(pal.muted).Padding(12, 0)
		}
	})
}

func (a *app) pluginSearchView(c *ui.Context, p *pluginApp, pg *pluginPage) {
	if pg == nil || pg.search == nil {
		return
	}
	winW, _ := a.roomSize(c)
	inset := pluginPageInset(winW)
	cols := pluginPosterCols(winW, inset)
	cardW := pluginPosterCardWidth(winW, inset, cols)
	l := pg.search
	prefix := "pl-" + p.id
	isCreator := pg.creatorURL != ""
	hasAI := !isCreator && p.hasCap(plugin.CapAISearch)

	a.registerBackToTopScroll(&l.scroll)
	ui.Scroll(c.Key(prefix+"-search-scroll:"+pg.query+pg.creatorURL)).Grow(1).Padding(8, inset+barGutter, 28, inset).Gap(16).
		TrackScroll(&l.scroll).Children(func() {
		ui.Row(c.Key(prefix + "-search-head")).AlignItems(ui.Center).Gap(10).Children(func() {
			rawText(c, pluginFirstNonEmpty(pg.title, pg.query)).FontSize(18.5).FontWeight(700).TextColor(pal.strong).SingleLine().Shrink(1).MinWidth(0)
			if l.loaded {
				foundMsg := fmt.Sprintf("共找到 %d 部相关影视", len(l.items))
				if isCreator {
					foundMsg = fmt.Sprintf("已加载 %d 个视频", len(l.items))
				} else if isRadioPlugin(p) {
					foundMsg = fmt.Sprintf("共找到 %d 个相关电台", len(l.items))
				}
				ui.Text(c, tl(foundMsg)).FontSize(12.5).TextColor(pal.muted)
			}
			ui.Box(c).Grow(1)
			if hasAI {
				aiBtn := ui.ButtonBase(c.Key(prefix+"-search-to-ai")).Height(30).PaddingX(12).Gap(5).Radius(8).
					AlignItems(ui.Center).FocusRing(false).Label(tl("改用 AI 智能找片")).
					Background(pal.accent.Alpha(0.14)).Border(1, pal.accent.Alpha(0.35))
				aiBtn.Children(func() {
					ui.Icon(c, iconSpark).Size(13, 13).TextColor(pal.accent)
					ui.Text(c, tl("改用 AI 智能找片")).FontSize(12.5).FontWeight(600).TextColor(pal.accent).SingleLine()
				})
				if aiBtn.Clicked() {
					a.pluginRunAISearchFor(p, pg.query)
				}
			}
		})

		a.pluginErrorBanner(c, prefix+":search", l.err, func() { a.pluginLoadSearchPage(p, pg, false) })

		if l.loading && len(l.items) == 0 {
			searchLoad := onOff(isRadioPlugin(p), "正在搜索电台库…", "正在搜索片库…")
			if isCreator {
				searchLoad = "正在加载发布者视频…"
			}
			ui.Text(c, tl(searchLoad)).FontSize(13.5).TextColor(pal.muted).Padding(20, 0)
			return
		}
		if l.loaded && len(l.items) == 0 && l.err == "" {
			emptyMsg := onOff(hasAI, "没有找到匹配的影视，可点击右上角「改用 AI 智能找片」试试剧情检索", "没有找到匹配的影视")
			if isRadioPlugin(p) {
				emptyMsg = "没有找到匹配的电台"
			} else if isCreator {
				emptyMsg = "暂无可显示的视频"
			}
			ui.Text(c, tl(emptyMsg)).FontSize(13.5).TextColor(pal.muted).Padding(20, 0)
			return
		}

		a.pluginCardGrid(c, p, prefix+"-search-grid", l.items, cols, cardW)
		a.pluginLoadMoreBtn(c, prefix+":search", l.loading, l.hasMore, func() { a.pluginLoadSearchPage(p, pg, true) })
	})
}

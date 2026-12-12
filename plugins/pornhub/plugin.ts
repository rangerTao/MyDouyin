const origin = "https://www.pornhub.com";
const viewKey = /^[a-z0-9]{5,64}$/;

type Card = {
  id: string;
  title: string;
  poster_url?: string;
  content_kind: string;
  playable: boolean;
};

type BrowseQuery = { query?: string; page?: number; creator_url?: string };
type Line = {
  id: string;
  provider_id: string;
  label: string;
  quality: string;
  url: string;
  url_kind: string;
};

function decode(text: string): string {
  const named: Record<string, string> = { amp: "&", quot: '"', apos: "'", lt: "<", gt: ">", nbsp: " " };
  return text.replace(/&(#x[0-9a-f]+|#\d+|[a-z]+);/gi, (entity, key: string) => {
    if (key[0] !== "#") return named[key.toLowerCase()] ?? entity;
    const hex = key[1].toLowerCase() === "x";
    const code = parseInt(key.slice(hex ? 2 : 1), hex ? 16 : 10);
    return code > 0 && code <= 0x10ffff ? String.fromCodePoint(code) : entity;
  });
}

function textContent(html: string): string {
  return decode(html.replace(/<[^>]*>/g, "")).replace(/\s+/g, " ").trim();
}

function attribute(tag: string, name: string): string {
  const pattern = new RegExp("\\s" + name + "\\s*=\\s*(?:\"([^\"]*)\"|'([^']*)'|([^\\s>]+))", "i");
  const match = pattern.exec(tag);
  return match ? decode(match[1] ?? match[2] ?? match[3]) : "";
}

function httpsURL(raw: string, base = origin): URL | undefined {
  if (!raw.trim()) return undefined;
  try {
    const url = new URL(raw, base);
    if (url.protocol === "https:" && !url.username && !url.password) return url;
  } catch {
    return undefined;
  }
}

function onSite(url: URL): boolean {
  return url.hostname === "pornhub.com" || url.hostname.endsWith(".pornhub.com");
}

function creatorProfileURL(raw: string): URL | undefined {
  const url = httpsURL(raw);
  if (url && onSite(url) && /^\/(model|pornstar|channels|users)\/[a-z0-9_-]+\/?$/i.test(url.pathname)) {
    return new URL(url.pathname.replace(/\/$/, ""), url.origin);
  }
}

function watchURL(id: string): string {
  if (!viewKey.test(id)) throw new Error("视频编号无效");
  return origin + "/view_video.php?viewkey=" + id;
}

async function getPage(url: string, referer?: string) {
  const response = await fetch(url, referer ? { headers: { Referer: referer } } : {});
  if (!response.ok) throw new Error("Pornhub 请求失败（HTTP " + response.status + "）");
  const finalURL = httpsURL(response.url || url);
  if (!finalURL || !onSite(finalURL)) throw new Error("Pornhub 返回了站外地址");
  const body = await response.text();
  if (body.length > 4 * 1024 * 1024) throw new Error("Pornhub 响应过大");
  return { body, url: finalURL.href };
}

function makeCard(id: string, title: string, poster: string): Card {
  return {
    id,
    title,
    poster_url: httpsURL(poster)?.href,
    content_kind: "movie",
    playable: true,
  };
}

function parseCards(html: string): Card[] {
  const cards: Card[] = [];
  const seen = new Set<string>();
  const items = /(<li\b[^>]*\sdata-video-vkey\s*=[^>]*>)([\s\S]*?)<\/li\s*>/gi;
  let item: RegExpExecArray | null;
  while ((item = items.exec(html)) !== null) {
    const id = attribute(item[1], "data-video-vkey");
    if (!viewKey.test(id) || seen.has(id)) continue;
    const anchors = /(<a\b[^>]*>)([\s\S]*?)<\/a\s*>/gi;
    let anchor: RegExpExecArray | null;
    let title = "";
    while ((anchor = anchors.exec(item[2])) !== null) {
      const target = httpsURL(attribute(anchor[1], "href"));
      if (!target || !onSite(target) || target.pathname !== "/view_video.php" || target.searchParams.get("viewkey") !== id) continue;
      title = textContent(anchor[2]) || attribute(anchor[1], "title").trim();
      if (title) break;
    }
    if (!title) continue;
    const image = /<img\b[^>]*>/i.exec(item[2])?.[0] || "";
    cards.push(makeCard(id, title, attribute(image, "data-image") || attribute(image, "src")));
    seen.add(id);
  }
  return cards;
}

function hasNextPage(html: string, url: URL, page: number): boolean {
  const anchors = /<(?:a|link)\b[^>]*>/gi;
  let anchor: RegExpExecArray | null;
  while ((anchor = anchors.exec(html)) !== null) {
    const next = httpsURL(attribute(anchor[0], "href"), url.href);
    if (next && onSite(next) && next.pathname === url.pathname &&
        next.searchParams.get("search") === url.searchParams.get("search") &&
        Number(next.searchParams.get("page")) === page + 1) return true;
  }
  return false;
}

export async function browseCatalog(query: BrowseQuery) {
  const keyword = (query.query || "").trim();
  const page = Math.max(1, Math.floor(query.page || 1));
  const profile = query.creator_url ? creatorProfileURL(query.creator_url) : undefined;
  if (query.creator_url && !profile) throw new Error("发布者主页地址无效");
  const url = profile ? new URL(profile.pathname + "/videos", profile.origin) :
    new URL(keyword ? "/video/search" : "/recommended", origin);
  if (keyword && !profile) url.searchParams.set("search", keyword);
  if (page > 1) url.searchParams.set("page", String(page));
  const result = await getPage(url.href);
  return { cards: parseCards(result.body), page, has_more: hasNextPage(result.body, new URL(result.url), page) };
}

export async function homeFeed(cursor: string) {
  const page = await browseCatalog({ page: Number(cursor) || 1 });
  return {
    sections: [{ id: "recommended", title: "推荐", cards: page.cards }],
    next_cursor: page.has_more ? String(page.page + 1) : "",
    has_more: page.has_more,
  };
}

function meta(html: string, property: string): string {
  const tags = /<meta\b[^>]*>/gi;
  let tag: RegExpExecArray | null;
  while ((tag = tags.exec(html)) !== null) {
    if ((attribute(tag[0], "property") || attribute(tag[0], "name")) === property) {
      return attribute(tag[0], "content");
    }
  }
  return "";
}

export async function detail(id: string) {
  const { body } = await getPage(watchURL(id));
  const heading = /<h1\b[^>]*>([\s\S]*?)<\/h1\s*>/i.exec(body);
  const title = meta(body, "og:title").trim() || textContent(heading?.[1] || "");
  if (!title) throw new Error("无法读取视频标题");
  const uploaderLink = /class=["'][^"']*\busernameWrapper\b[^"']*["'][^>]*>[\s\S]{0,1000}?(<a\b[^>]*>)([\s\S]*?)<\/a\s*>/i.exec(body);
  const creator = uploaderLink ? textContent(uploaderLink[2]) || attribute(uploaderLink[1], "title") : "";
  const relatedStart = /\bid=["']relatedVideosListing["']/i.exec(body);
  const related = relatedStart ? parseCards(body.slice(relatedStart.index)).filter(card => card.id !== id).slice(0, 12) : [];
  let creatorVideos: Card[] = [];
  const creatorProfile = uploaderLink ? creatorProfileURL(attribute(uploaderLink[1], "href")) : undefined;
  if (creatorProfile) {
    try {
      const page = await browseCatalog({ creator_url: creatorProfile.href });
      creatorVideos = page.cards.filter(card => card.id !== id).slice(0, 8);
    } catch {
      // The video detail remains available when the author's listing cannot load.
    }
  }
  const creatorIDs = new Set(creatorVideos.map(card => card.id));
  return {
    card: makeCard(id, title, meta(body, "og:image")),
    creator_name: creator,
    creator_url: creatorProfile?.href,
    creator_videos: creatorVideos,
    related: related.filter(card => !creatorIDs.has(card.id)),
    description: meta(body, "og:description") || meta(body, "description"),
    current_episode_count: 1,
    total_episode_count: 1,
  };
}

export function episodes(id: string, offset: number, limit: number) {
  watchURL(id);
  return {
    episodes: offset > 0 ? [] : [{ id, number: 1, title: "正片", token: id }],
    offset,
    limit,
    total_count: 1,
    has_more: false,
  };
}

function mediaDefinitions(html: string): Array<{ format?: string; quality?: unknown; videoUrl?: string }> {
  const assignment = /\bflashvars_\d+\s*=\s*\{/.exec(html);
  if (!assignment) throw new Error("视频页没有提供播放数据");
  const start = assignment.index + assignment[0].length - 1;
  let depth = 0;
  let inString = false;
  let escaped = false;
  for (let i = start; i < html.length; i++) {
    const char = html[i];
    if (inString) {
      if (escaped) escaped = false;
      else if (char === "\\") escaped = true;
      else if (char === '"') inString = false;
    } else if (char === '"') {
      inString = true;
    } else if (char === "{") {
      depth++;
    } else if (char === "}" && --depth === 0) {
      const player = JSON.parse(html.slice(start, i + 1));
      return Array.isArray(player.mediaDefinitions) ? player.mediaDefinitions : [];
    }
  }
  throw new Error("视频页的播放数据不完整");
}

async function loadLines(id: string): Promise<{ lines: Line[]; referer: string }> {
  const page = await getPage(watchURL(id));
  const definitions = mediaDefinitions(page.body);
  const lines: Line[] = [];
  const addLine = (raw: unknown, value: unknown, kind: string) => {
    if (typeof raw !== "string") return;
    const url = httpsURL(raw, page.url);
    const quality = Number(value);
    if (!url || !Number.isInteger(quality) || quality < 144 || quality > 4320) return;
    const id = kind + "-" + quality;
    if (lines.some(line => line.id === id)) return;
    lines.push({ id, provider_id: id, label: String(quality) + "P " + kind.toUpperCase(), quality: String(quality), url: url.href, url_kind: kind });
  };
  for (const definition of definitions) {
    if (definition?.format === "hls") addLine(definition.videoUrl, definition.quality, "hls");
  }
  const mp4 = definitions.find(definition => definition?.format === "mp4" && typeof definition.videoUrl === "string");
  const endpoint = mp4?.videoUrl ? httpsURL(mp4.videoUrl, page.url) : undefined;
  if (endpoint && onSite(endpoint) && endpoint.pathname === "/video/get_media") {
    try {
      const response = await getPage(endpoint.href, page.url);
      const payload = JSON.parse(response.body);
      for (const source of Array.isArray(payload) ? payload : []) {
        addLine(source?.videoUrl, source?.quality, "mp4");
      }
    } catch (err) {
      if (!lines.length) throw err;
    }
  }
  lines.sort((a, b) => a.url_kind === b.url_kind ? Number(b.quality) - Number(a.quality) : a.url_kind === "hls" ? -1 : 1);
  if (!lines.length) throw new Error("视频没有可用的播放线路");
  return { lines, referer: page.url };
}

export async function resolveEpisode(token: string) {
  const { lines } = await loadLines(token);
  return { episode_id: token, episode_token: token, episode_number: 1, display_name: "正片", lines };
}

export async function resolvePlayable(token: string, preferredProviderID: string) {
  const { lines, referer } = await loadLines(token);
  const line = lines.find(item => item.provider_id === preferredProviderID) ||
    lines.find(item => item.url_kind === "hls" && Number(item.quality) <= 1080) ||
    lines.find(item => item.url_kind === "hls") ||
    lines.find(item => Number(item.quality) <= 1080) || lines[0];
  return {
    stream_url: line.url,
    url_kind: line.url_kind,
    provider_id: line.provider_id,
    label: line.label,
    headers: { Referer: referer },
    episode_id: token,
    episode_token: token,
    display_name: "正片",
    lines,
  };
}

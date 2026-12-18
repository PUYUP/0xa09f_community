/**
 * YouTube links in text, as videos to show under it. Only youtube.com,
 * m.youtube.com, music.youtube.com and youtu.be addresses count; the video
 * plays from youtube-nocookie.com (see youtube-embed.svelte).
 */
export type YouTubeVideo = { id: string; start: number; url: string };

const ID_RE = /^[A-Za-z0-9_-]{11}$/;
const HOSTS = new Set(['youtube.com', 'www.youtube.com', 'm.youtube.com', 'music.youtube.com']);
/** At most this many videos per text: more would bury the text itself. */
export const MAX_VIDEOS = 3;

/** "90", "90s", "1m30s", "1h2m3s" as seconds; anything else is 0. */
function seconds(t: string | null): number {
	if (!t) return 0;
	if (/^\d+$/.test(t)) return Number(t);
	const m = /^(?:(\d+)h)?(?:(\d+)m)?(?:(\d+)s)?$/.exec(t);
	if (!m || !t) return 0;
	return Number(m[1] ?? 0) * 3600 + Number(m[2] ?? 0) * 60 + Number(m[3] ?? 0);
}

/** The video a link points at, or null when it is not a YouTube video. */
export function youtubeVideo(url: string): YouTubeVideo | null {
	let u: URL;
	try {
		u = new URL(url);
	} catch {
		return null;
	}
	if (u.protocol !== 'https:' && u.protocol !== 'http:') return null;
	const host = u.hostname.toLowerCase();
	let id: string | null = null;
	if (host === 'youtu.be') {
		id = u.pathname.split('/')[1] ?? null;
	} else if (HOSTS.has(host)) {
		const parts = u.pathname.split('/').filter(Boolean);
		if (parts[0] === 'watch') id = u.searchParams.get('v');
		else if (['shorts', 'embed', 'live', 'v'].includes(parts[0] ?? '')) id = parts[1] ?? null;
	}
	if (!id || !ID_RE.test(id)) return null;
	return { id, start: seconds(u.searchParams.get('t') ?? u.searchParams.get('start')), url };
}

const URL_RE = /\bhttps?:\/\/[^\s<>"'`)\]]+/gi;

/**
 * The YouTube videos a text links to, first mention first, each once.
 * Code (fenced blocks, `inline`, <pre>, <code>) is skipped: a link there is
 * an example, not something to watch.
 */
export function youtubeVideos(text: string): YouTubeVideo[] {
	const prose = text
		.replace(/```[\s\S]*?(```|$)/g, ' ')
		.replace(/`[^`\n]+`/g, ' ')
		.replace(/<(pre|code)\b[\s\S]*?<\/\1>/gi, ' ')
		.replace(/&amp;/g, '&');
	const out: YouTubeVideo[] = [];
	const seen = new Set<string>();
	for (const m of prose.matchAll(URL_RE)) {
		const v = youtubeVideo(m[0].replace(/[.,;:!?]+$/, ''));
		if (!v || seen.has(v.id)) continue;
		seen.add(v.id);
		out.push(v);
		if (out.length >= MAX_VIDEOS) break;
	}
	return out;
}

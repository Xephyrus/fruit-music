import { picUrlFromId, withPicParam } from './pic'

const BASE = import.meta.env.VITE_API_BASE || 'http://127.0.0.1:3000'

async function request<T = any>(path: string, params?: Record<string, string | number | boolean>): Promise<T> {
  const url = new URL(path.replace(/^\//, ''), BASE.endsWith('/') ? BASE : BASE + '/')
  if (params) {
    Object.entries(params).forEach(([k, v]) => {
      if (v !== undefined && v !== null && v !== '') url.searchParams.set(k, String(v))
    })
  }
  const res = await fetch(url.toString(), { credentials: 'include' })
  return res.json() as Promise<T>
}

export const api = {
  banner: () => request('/banner'),
  personalized: (limit = 12) => request('/personalized', { limit }),
  search: (keywords: string, limit = 30) => request('/search', { keywords, limit, type: 1 }),
  playlistDetail: (id: string | number) => request('/playlist/detail', { id }),
  songDetail: (ids: string) => request('/song/detail', { ids }),
  songUrl: (id: string | number, level = 'exhigh') => request('/song/url/v1', { id, level }),
  lyric: (id: string | number) => request('/lyric', { id }),
  loginQrKey: () => request('/login/qr/key'),
  loginQrCreate: (key: string, qrimg = true) => request('/login/qr/create', { key, qrimg: qrimg ? 'true' : 'false' }),
  loginQrCheck: (key: string) => request('/login/qr/check', { key }),
  loginStatus: () => request('/login/status'),
  logout: () => request('/logout'),
}

export type Song = {
  id: number
  name: string
  ar?: { name: string }[]
  artists?: { name: string }[]
  al?: { name: string; picUrl?: string; pic?: number; pic_str?: string; picId?: number | string }
  album?: { name: string; picUrl?: string; picId?: number | string; picId_str?: string }
  duration?: number
  dt?: number
}

export function artistName(s: Song) {
  const list = s.ar || s.artists || []
  return list.map((a) => a.name).filter(Boolean).join(' / ') || '未知艺人'
}

export function coverOf(s: Song, size = 200) {
  const direct = s.al?.picUrl || s.album?.picUrl
  if (direct && !isDefaultCover(direct)) return withPicParam(direct, size)

  const picId =
    (s.al as any)?.pic_str ||
    (s.al as any)?.picId_str ||
    s.album?.picId_str ||
    s.al?.picId ||
    (s.al as any)?.pic ||
    s.album?.picId

  const fromId = picUrlFromId(picId, size)
  if (fromId && !isDefaultCover(fromId)) return fromId
  return ''
}

/** NetEase default empty avatar/cover. */
function isDefaultCover(url: string) {
  return /5639395138885805\.jpg/i.test(url) || /6y-UleORITEDbvrOLV0Q8A==/i.test(url)
}

/** Prefer song/detail payloads which include reliable al.picUrl. */
export async function enrichSongsWithDetail(songs: Song[]): Promise<Song[]> {
  if (!songs.length) return songs
  const ids = songs.map((s) => s.id).filter(Boolean).join(',')
  if (!ids) return songs
  try {
    const detail = await api.songDetail(ids)
    const map = new Map<number, Song>()
    for (const s of detail?.songs || []) {
      map.set(s.id, s)
    }
    return songs.map((s) => {
      const full = map.get(s.id)
      if (!full) return s
      return {
        ...s,
        ...full,
        duration: full.dt || s.duration,
        // detail uses ar[]; keep artists fallback for search-shaped data
        artists: full.ar?.length ? undefined : s.artists,
      }
    })
  } catch {
    return songs
  }
}

import { loadJSON, removeKey, saveJSON } from '../utils/storage'
import { picUrlFromId, withPicParam } from './pic'

const COOKIE_KEY = 'ncm-cookie'

/**
 * Dev: same-origin Vite proxy.
 * Prod: same-origin Netlify proxy (see apps/web/public/_redirects), so the
 * browser never calls the HTTP API host directly and cookies stay same-site.
 */
function apiBase(): string {
  const fromEnv = import.meta.env.VITE_API_BASE
  if (fromEnv) return String(fromEnv).replace(/\/$/, '')
  return '/ncm'
}

export function getStoredCookie(): string {
  const v = loadJSON<string>(COOKIE_KEY, '')
  return typeof v === 'string' ? v : ''
}

export function setStoredCookie(cookie: string) {
  const trimmed = cookie.trim()
  if (!trimmed) return
  saveJSON(COOKIE_KEY, trimmed)
}

export function clearStoredCookie() {
  removeKey(COOKIE_KEY)
}

/** Auth / mutable endpoints: always bust intermediaries with a timestamp. */
function needsTimestamp(path: string): boolean {
  return (
    path.startsWith('/login') ||
    path.startsWith('/captcha') ||
    path === '/logout' ||
    path === '/register/anonimous'
  )
}

/** Public content that the API caches without binding to the user cookie. */
function isPublicCached(path: string): boolean {
  return (
    path === '/lyric' ||
    path.startsWith('/lyric/') ||
    path === '/song/detail' ||
    path === '/banner' ||
    path === '/search' ||
    path === '/cloudsearch'
  )
}

function buildUrl(path: string, params?: Record<string, string | number | boolean>): string {
  const base = apiBase()
  const normalized = path.replace(/^\//, '')
  let url: URL
  if (/^https?:\/\//i.test(base)) {
    url = new URL(normalized, base.endsWith('/') ? base : base + '/')
  } else {
    url = new URL(`${base}/${normalized}`, window.location.origin)
  }
  if (params) {
    Object.entries(params).forEach(([k, v]) => {
      if (v !== undefined && v !== null && v !== '') url.searchParams.set(k, String(v))
    })
  }
  const cookie = getStoredCookie()
  // Public long-cache routes share server entries; avoid unique cookie query keys.
  if (cookie && !url.searchParams.has('cookie') && !isPublicCached(path)) {
    url.searchParams.set('cookie', cookie)
  }
  if (needsTimestamp(path) && !url.searchParams.has('timestamp')) {
    url.searchParams.set('timestamp', String(Date.now()))
  }
  return url.toString()
}

async function request<T = any>(path: string, params?: Record<string, string | number | boolean>): Promise<T> {
  let res: Response
  try {
    res = await fetch(buildUrl(path, params), { credentials: 'include' })
  } catch {
    throw new Error('网络不可用，请检查连接或 API 服务')
  }
  const text = await res.text()
  let data: any = null
  if (text) {
    try {
      data = JSON.parse(text)
    } catch {
      if (!res.ok) throw new Error(`服务异常（HTTP ${res.status}）`)
      throw new Error('服务返回了无效数据')
    }
  }
  if (!res.ok) {
    const msg =
      data?.msg ||
      data?.message ||
      data?.data?.msg ||
      data?.data?.message ||
      `请求失败（HTTP ${res.status}）`
    throw new Error(String(msg))
  }
  return data as T
}

export const api = {
  banner: () => request('/banner'),
  personalized: (limit = 12) => request('/personalized', { limit }),
  search: (keywords: string, limit = 30) => request('/search', { keywords, limit, type: 1 }),
  playlistDetail: (id: string | number) => request('/playlist/detail', { id }),
  songDetail: (ids: string) => request('/song/detail', { ids }),
  songUrl: (id: string | number, level = 'exhigh') => request('/song/url/v1', { id, level }),
  lyric: (id: string | number) => request('/lyric', { id }),
  captchaSent: (phone: string, ctcode = 86) =>
    request('/captcha/sent', { phone, ctcode }),
  loginCellphone: (opts: { phone: string; captcha: string; countrycode?: string | number }) =>
    request('/login/cellphone', {
      phone: opts.phone,
      captcha: opts.captcha,
      countrycode: opts.countrycode ?? 86,
    }),
  loginStatus: () => request('/login/status'),
  logout: () => request('/logout'),
  userDetail: (uid: string | number) => request('/user/detail', { uid }),
  userLevel: () => request('/user/level'),
  userSubcount: () => request('/user/subcount'),
  /** Created + collected playlists for a user (includes「喜欢的音乐」). */
  userPlaylist: (uid: string | number, limit = 100, offset = 0) =>
    request('/user/playlist', { uid, limit, offset }),
  /** Liked song ids for a user. */
  likeList: (uid: string | number) => request('/likelist', { uid }),
  /** Users the account follows. */
  userFollows: (uid: string | number, limit = 30, offset = 0) =>
    request('/user/follows', { uid, limit, offset }),
  /** Users following the account (fans). */
  userFolloweds: (uid: string | number, limit = 30, offset = 0) =>
    request('/user/followeds', { uid, limit, offset }),
  /** The account's own moments feed (cursor paginated by lasttime). */
  userEvents: (uid: string | number, limit = 30, lasttime?: number) =>
    request('/user/event', {
      uid,
      limit,
      ...(lasttime !== undefined ? { lasttime } : {}),
    }),
}

export type FollowUser = {
  userId: number
  nickname?: string
  avatarUrl?: string
  signature?: string
  mutual?: boolean
  followeds?: number
  follows?: number
  gender?: number
  vipType?: number
}

export type EventPicture = {
  originUrl?: string
  pcSquareUrl?: string
  pcRectangleUrl?: string
  rectangleUrl?: string
  squareUrl?: string
  width?: number
  height?: number
}

export type EventPlaylist = {
  id: number
  name?: string
  coverImgUrl?: string
  trackCount?: number
  playCount?: number
}

export type EventSong = {
  id: number
  name?: string
  artists?: { name?: string }[]
  ar?: { name?: string }[]
  album?: { name?: string; picUrl?: string; picId?: number | string; picId_str?: string }
  al?: { name?: string; picUrl?: string; picId?: number | string; pic_str?: string }
  duration?: number
  dt?: number
}

export type UserEvent = {
  id: number | string
  eventTime?: number
  showTime?: number
  type?: number
  typeDesc?: string
  json?: string | Record<string, any>
  info?: { likedCount?: number; commentCount?: number; shareCount?: number }
  forwardCount?: number
  pics?: EventPicture[]
  user?: { userId?: number; nickname?: string; avatarUrl?: string }
  actName?: string | null
}

export type UserEventPage = {
  code?: number
  msg?: string
  message?: string
  events?: UserEvent[]
  more?: boolean
  lasttime?: number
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

/** Fetch song details in batches (NetEase rejects oversized id lists). */
export async function songDetailBatched(ids: Array<string | number>, batchSize = 200): Promise<Song[]> {
  const clean = ids.map(String).filter(Boolean)
  if (!clean.length) return []
  const out: Song[] = []
  for (let i = 0; i < clean.length; i += batchSize) {
    const chunk = clean.slice(i, i + batchSize).join(',')
    const detail = await api.songDetail(chunk)
    out.push(...(detail?.songs || []))
  }
  return out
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

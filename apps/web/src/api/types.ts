import { toHttpsUrl } from './pic'

export interface ApiResponse<T = unknown> {
  code: number
  message?: string
  data?: T
  result?: T
}

export interface Artist {
  id: number
  name: string
}

export interface Album {
  id: number
  name: string
  picUrl?: string
}

export interface Song {
  id: number
  name: string
  ar?: Artist[]
  al?: Album
  dt?: number
  alia?: string[]
}

export interface SongUrl {
  id: number
  url: string | null
  br?: number
}

export interface Playlist {
  id: number
  name: string
  coverImgUrl?: string
  description?: string
  trackCount?: number
  playCount?: number
  creator?: { nickname: string; avatarUrl?: string }
  tracks?: Song[]
}

export interface SearchResult {
  songs?: Song[]
  songCount?: number
}

export interface Banner {
  imageUrl: string
  targetId?: number
  targetType?: number
  titleColor?: string
  typeTitle?: string
}

export interface LoginStatus {
  data?: {
    account?: { id: number; userName: string; anonimousUser?: boolean; vipType?: number }
    profile?: {
      nickname: string
      avatarUrl: string
      userId: number
      signature?: string
      gender?: number
      vipType?: number
      follows?: number
      followeds?: number
      eventCount?: number
      playlistCount?: number
      createTime?: number
    }
  }
}

export interface UserPlaylistItem {
  id: number
  name: string
  coverImgUrl?: string
  trackCount?: number
  playCount?: number
  subscribed?: boolean | null
  specialType?: number
  userId?: number
  creator?: { userId?: number; nickname?: string }
}

export interface QrKeyData {
  unikey: string
}

export interface QrCreateData {
  qrurl?: string
  qrimg?: string
}

export interface TrackItem {
  id: number
  name: string
  ar?: Artist[]
  al?: Album
  dt?: number
}

export function formatArtists(song: { ar?: Artist[] }): string {
  return song.ar?.map((a) => a.name).join(' / ') ?? '未知艺术家'
}

export function formatDuration(ms?: number): string {
  if (!ms) return '0:00'
  const total = Math.floor(ms / 1000)
  const m = Math.floor(total / 60)
  const s = total % 60
  return `${m}:${s.toString().padStart(2, '0')}`
}

export function songCover(song: Song): string {
  return toHttpsUrl(song.al?.picUrl ?? '')
}

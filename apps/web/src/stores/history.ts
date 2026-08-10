import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { artistName, coverOf, type Song } from '../api/client'
import { loadJSON, saveJSON } from '../utils/storage'

export type SearchRecord = {
  keyword: string
  at: number
}

export type PlayRecord = {
  id: number
  name: string
  artist: string
  cover: string
  /** Song length in ms (NetEase dt). */
  duration: number
  /** Last listened position in seconds. */
  progress: number
  at: number
}

export type SessionSong = {
  id: number
  name: string
  artist: string
  cover: string
  duration: number
}

export type PlayerSession = {
  queue: SessionSong[]
  index: number
  currentTime: number
  volume: number
  muted: boolean
  updatedAt: number
}

const SEARCH_LIMIT = 20
const PLAY_LIMIT = 100

function slimSong(song: Song, progress = 0): PlayRecord {
  return {
    id: song.id,
    name: song.name,
    artist: artistName(song),
    cover: coverOf(song, 100),
    duration: song.dt || song.duration || 0,
    progress: Math.max(0, progress),
    at: Date.now(),
  }
}

function toSessionSong(song: Song): SessionSong {
  return {
    id: song.id,
    name: song.name,
    artist: artistName(song),
    cover: coverOf(song, 120),
    duration: song.dt || song.duration || 0,
  }
}

export const useHistoryStore = defineStore('history', () => {
  const searches = ref<SearchRecord[]>(loadJSON('search-history', []))
  const plays = ref<PlayRecord[]>(normalizePlays(loadJSON('play-history', [])))
  const session = ref<PlayerSession | null>(loadJSON<PlayerSession | null>('player-session', null))

  const recentSearches = computed(() => searches.value)
  const recentPlays = computed(() => plays.value)

  function persistSearches() {
    saveJSON('search-history', searches.value)
  }

  function persistPlays() {
    saveJSON('play-history', plays.value)
  }

  function persistSession() {
    saveJSON('player-session', session.value)
  }

  function addSearch(keyword: string) {
    const q = keyword.trim()
    if (!q) return
    searches.value = [
      { keyword: q, at: Date.now() },
      ...searches.value.filter((s) => s.keyword.toLowerCase() !== q.toLowerCase()),
    ].slice(0, SEARCH_LIMIT)
    persistSearches()
  }

  function removeSearch(keyword: string) {
    searches.value = searches.value.filter((s) => s.keyword !== keyword)
    persistSearches()
  }

  function clearSearches() {
    searches.value = []
    persistSearches()
  }

  function addPlay(song: Song, progress = 0) {
    if (!song?.id) return
    const prev = plays.value.find((p) => p.id === song.id)
    const item = slimSong(song, progress || prev?.progress || 0)
    plays.value = [item, ...plays.value.filter((p) => p.id !== song.id)].slice(0, PLAY_LIMIT)
    persistPlays()
  }

  function getProgress(songId: number): number {
    return plays.value.find((p) => p.id === songId)?.progress || 0
  }

  /** durationSec: audio duration in seconds */
  function updatePlayProgress(songId: number, progressSec: number, durationSec = 0) {
    const i = plays.value.findIndex((p) => p.id === songId)
    if (i < 0) return
    const dur = durationSec || (plays.value[i].duration || 0) / 1000
    let next = Math.max(0, progressSec)
    // Near end → treat as finished
    if (dur > 0 && next >= Math.max(0, dur - 5)) next = 0
    if (Math.abs((plays.value[i].progress || 0) - next) < 0.8 && next !== 0) return
    plays.value[i] = { ...plays.value[i], progress: next, at: Date.now() }
    persistPlays()
  }

  function clearSongProgress(songId: number) {
    const i = plays.value.findIndex((p) => p.id === songId)
    if (i < 0) return
    if (!plays.value[i].progress) return
    plays.value[i] = { ...plays.value[i], progress: 0 }
    persistPlays()
  }

  function removePlay(id: number) {
    plays.value = plays.value.filter((p) => p.id !== id)
    persistPlays()
  }

  function clearPlays() {
    plays.value = []
    persistPlays()
  }

  function saveSession(payload: {
    queue: Song[]
    index: number
    currentTime: number
    volume: number
    muted: boolean
  }) {
    if (!payload.queue.length) {
      session.value = null
      persistSession()
      return
    }
    session.value = {
      queue: payload.queue.map(toSessionSong),
      index: payload.index,
      currentTime: payload.currentTime,
      volume: payload.volume,
      muted: payload.muted,
      updatedAt: Date.now(),
    }
    persistSession()
  }

  function clearSession() {
    session.value = null
    persistSession()
  }

  function toSong(record: PlayRecord | SessionSong): Song {
    return {
      id: record.id,
      name: record.name,
      duration: record.duration,
      dt: record.duration,
      artists: record.artist
        ? record.artist.split(' / ').map((name) => ({ name }))
        : [],
      al: record.cover ? { name: '', picUrl: record.cover } : undefined,
    }
  }

  return {
    searches,
    plays,
    session,
    recentSearches,
    recentPlays,
    addSearch,
    removeSearch,
    clearSearches,
    addPlay,
    getProgress,
    updatePlayProgress,
    clearSongProgress,
    removePlay,
    clearPlays,
    saveSession,
    clearSession,
    toSong,
  }
})

function normalizePlays(raw: PlayRecord[]): PlayRecord[] {
  if (!Array.isArray(raw)) return []
  return raw.map((p) => ({
    ...p,
    progress: typeof p.progress === 'number' ? p.progress : 0,
  }))
}

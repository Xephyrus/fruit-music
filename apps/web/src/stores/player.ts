import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { api, artistName, coverOf, type Song } from '../api/client'
import { toHttpsUrl } from '../api/pic'
import { useHistoryStore, type PlayerSession } from './history'
import { useUserStore } from './user'
import { loadJSON, saveJSON } from '../utils/storage'
import {
  activeLyricIndex,
  mergeTranslation,
  parseLrc,
  type LyricLine,
} from '../utils/lrc'

const LOGIN_REQUIRED_MSG = '登录后才能播放该歌曲'

/** Prefer higher quality first; guests often get empty URL on exhigh but OK on standard. */
const PLAY_URL_LEVELS = ['exhigh', 'higher', 'standard'] as const

const DEFAULT_VOLUME = 0.8

export type PlayMode = 'loop' | 'single' | 'shuffle'

const PLAY_MODES: PlayMode[] = ['loop', 'single', 'shuffle']

export const PLAY_MODE_META: Record<PlayMode, { icon: string; label: string }> = {
  loop: { icon: 'ri-repeat-2-line', label: '列表循环' },
  single: { icon: 'ri-repeat-one-line', label: '单曲循环' },
  shuffle: { icon: 'ri-shuffle-line', label: '随机播放' },
}

function normalizePlayMode(v: unknown): PlayMode {
  return PLAY_MODES.includes(v as PlayMode) ? (v as PlayMode) : 'loop'
}

export const usePlayerStore = defineStore('player', () => {
  const history = useHistoryStore()
  const user = useUserStore()
  const savedSession = history.session

  const queue = ref<Song[]>([])
  const index = ref(0)
  const playing = ref(false)
  const audio = ref<HTMLAudioElement | null>(null)
  const progress = ref(0)
  const currentUrl = ref('')
  const currentTime = ref(0)
  const duration = ref(0)
  const muted = ref(Boolean(savedSession?.muted))
  const volume = ref(
    clampVolume(
      typeof savedSession?.volume === 'number'
        ? savedSession.volume
        : loadJSON('player-volume', DEFAULT_VOLUME),
    ),
  )
  const lastError = ref('')
  const lyricsOpen = ref(false)
  const lyricLines = ref<LyricLine[]>([])
  const lyricLoading = ref(false)
  const lyricError = ref('')
  const playMode = ref<PlayMode>(normalizePlayMode(loadJSON('play-mode', 'loop')))
  let lyricReq = 0
  let persistTimer = 0
  let resumeTo = 0
  let sessionRestored = false
  /** Shuffle back-stack for prev() */
  const shuffleStack: number[] = []

  const current = computed(() => queue.value[index.value] || null)
  const title = computed(() => current.value?.name || '未在播放')
  const artist = computed(() => (current.value ? artistName(current.value) : ''))
  const cover = computed(() => (current.value ? coverOf(current.value, 120) : ''))
  const lyricIndex = computed(() => activeLyricIndex(lyricLines.value, currentTime.value))
  const playModeMeta = computed(() => PLAY_MODE_META[playMode.value])
  const volumeIcon = computed(() => {
    if (muted.value || volume.value <= 0.001) return 'ri-volume-mute-line'
    if (volume.value < 0.4) return 'ri-volume-down-line'
    return 'ri-volume-up-line'
  })

  function applyAudioVolume() {
    if (!audio.value) return
    audio.value.volume = volume.value
    audio.value.muted = muted.value || volume.value <= 0.001
  }

  function persistNow() {
    const song = current.value
    if (song) {
      history.updatePlayProgress(song.id, currentTime.value, duration.value)
    }
    history.saveSession({
      queue: queue.value,
      index: index.value,
      currentTime: currentTime.value,
      volume: volume.value,
      muted: muted.value,
    })
    saveJSON('player-volume', volume.value)
    saveJSON('player-muted', muted.value)
  }

  function schedulePersist() {
    if (persistTimer) return
    persistTimer = window.setTimeout(() => {
      persistTimer = 0
      persistNow()
    }, 1500)
  }

  function ensureAudio() {
    if (!audio.value) {
      audio.value = new Audio()
      audio.value.addEventListener('timeupdate', () => {
        if (!audio.value) return
        currentTime.value = audio.value.currentTime || 0
        duration.value = audio.value.duration || 0
        if (!audio.value.duration) return
        progress.value = (audio.value.currentTime / audio.value.duration) * 100
        schedulePersist()
      })
      audio.value.addEventListener('ended', () => {
        const song = current.value
        if (song) history.clearSongProgress(song.id)
        currentTime.value = 0
        progress.value = 0
        persistNow()
        void advance('auto')
      })
      audio.value.addEventListener('error', () => {
        lastError.value = '音频加载失败'
        playing.value = false
      })
      audio.value.addEventListener('loadedmetadata', () => {
        if (!audio.value || resumeTo <= 0) return
        const cap = audio.value.duration || 0
        if (cap > 0 && resumeTo < cap - 2) {
          audio.value.currentTime = resumeTo
          currentTime.value = resumeTo
          progress.value = (resumeTo / cap) * 100
        }
        resumeTo = 0
      })
    }
    applyAudioVolume()
    return audio.value
  }

  function setVolume(v: number) {
    volume.value = clampVolume(v)
    if (volume.value > 0.001) muted.value = false
    saveJSON('player-volume', volume.value)
    saveJSON('player-muted', muted.value)
    applyAudioVolume()
    schedulePersist()
  }

  function seekRatio(ratio: number) {
    const el = ensureAudio()
    if (!el.duration) return
    el.currentTime = el.duration * ratio
    progress.value = ratio * 100
    currentTime.value = el.currentTime
    persistNow()
  }

  function seekTo(sec: number) {
    const el = ensureAudio()
    if (!el.duration) return
    const t = Math.min(el.duration, Math.max(0, sec))
    el.currentTime = t
    currentTime.value = t
    progress.value = el.duration ? (t / el.duration) * 100 : 0
    persistNow()
  }

  function toggleMute() {
    if (muted.value) {
      muted.value = false
      if (volume.value <= 0.001) setVolume(DEFAULT_VOLUME)
      else applyAudioVolume()
    } else {
      muted.value = true
      applyAudioVolume()
    }
    saveJSON('player-muted', muted.value)
    schedulePersist()
  }

  function toggleLyrics() {
    lyricsOpen.value = !lyricsOpen.value
  }

  function cyclePlayMode() {
    const i = PLAY_MODES.indexOf(playMode.value)
    playMode.value = PLAY_MODES[(i + 1) % PLAY_MODES.length]
    saveJSON('play-mode', playMode.value)
    if (playMode.value !== 'shuffle') shuffleStack.length = 0
  }

  function pickRandomIndex(except: number) {
    const n = queue.value.length
    if (n <= 1) return 0
    let next = Math.floor(Math.random() * n)
    if (next === except) next = (next + 1) % n
    return next
  }

  function pickNextIndex() {
    const n = queue.value.length
    if (n <= 1) return 0
    if (playMode.value === 'shuffle') {
      shuffleStack.push(index.value)
      if (shuffleStack.length > 64) shuffleStack.shift()
      return pickRandomIndex(index.value)
    }
    return (index.value + 1) % n
  }

  function pickPrevIndex() {
    const n = queue.value.length
    if (n <= 1) return 0
    if (playMode.value === 'shuffle') {
      if (shuffleStack.length) return shuffleStack.pop() as number
      return pickRandomIndex(index.value)
    }
    return (index.value - 1 + n) % n
  }

  async function advance(reason: 'auto' | 'next' | 'prev') {
    if (!queue.value.length) return
    try {
      if (reason === 'auto' && playMode.value === 'single') {
        await playAt(index.value, 0, { resume: false })
        return
      }
      if (reason === 'prev') {
        if (currentTime.value > 3) {
          seekTo(0)
          return
        }
        await playAt(pickPrevIndex(), 0, { resume: false })
        return
      }
      await playAt(pickNextIndex(), 0, { resume: false })
    } catch {
      /* lastError set */
    }
  }

  async function loadLyrics(songId: number) {
    const req = ++lyricReq
    lyricLoading.value = true
    lyricError.value = ''
    lyricLines.value = []
    try {
      const res = await api.lyric(songId)
      if (req !== lyricReq) return
      const primary = parseLrc(res?.lrc?.lyric)
      const translated = parseLrc(res?.tlyric?.lyric)
      const lines = mergeTranslation(primary, translated)
      if (!lines.length) {
        lyricError.value = res?.nolyric ? '纯音乐，暂无歌词' : '暂无歌词'
        lyricLines.value = []
      } else {
        lyricLines.value = lines
      }
    } catch (e: any) {
      if (req !== lyricReq) return
      lyricError.value = e?.message || '歌词加载失败'
      lyricLines.value = []
    } finally {
      if (req === lyricReq) lyricLoading.value = false
    }
  }

  function recordPlay(song: Song) {
    try {
      history.addPlay(song, currentTime.value)
    } catch {
      /* ignore */
    }
  }

  function pickResume(songId: number, prefer?: number) {
    if (typeof prefer === 'number' && prefer > 3) return prefer
    const saved = history.getProgress(songId)
    return saved > 3 ? saved : 0
  }

  /** Resolve a playable HTTPS URL, stepping down quality when a level returns empty. */
  async function resolvePlayUrl(songId: number): Promise<string> {
    for (const level of PLAY_URL_LEVELS) {
      const res = await api.songUrl(songId, level)
      const url = toHttpsUrl(res?.data?.[0]?.url as string | undefined)
      if (url) return url
    }
    return ''
  }

  async function playAt(
    i: number,
    attempted = 0,
    opts: { resumeAt?: number; resume?: boolean } = {},
  ): Promise<void> {
    if (!queue.value.length) return
    if (attempted >= queue.value.length) {
      playing.value = false
      lastError.value = user.isLoggedIn ? '暂无可用音源' : LOGIN_REQUIRED_MSG
      throw new Error(lastError.value)
    }
    const nextIndex = ((i % queue.value.length) + queue.value.length) % queue.value.length
    const switching = nextIndex !== index.value || attempted === 0
    index.value = nextIndex
    const song = queue.value[index.value]

    // Switching tracks always resets the progress UI first
    const shouldResume = opts.resume === true
    resumeTo = shouldResume ? pickResume(song.id, opts.resumeAt) : 0
    if (!shouldResume) {
      history.clearSongProgress(song.id)
    }
    currentTime.value = resumeTo
    progress.value = 0
    if (switching && resumeTo <= 0) {
      duration.value = songDurationSec(song)
    }

    void loadLyrics(song.id)
    const url = await resolvePlayUrl(song.id)
    if (!url) {
      // Only after quality fallbacks fail: guests → login hint; members → skip.
      if (!user.isLoggedIn) {
        playing.value = false
        lastError.value = LOGIN_REQUIRED_MSG
        throw new Error(LOGIN_REQUIRED_MSG)
      }
      return playAt(index.value + 1, attempted + 1, { ...opts, resume: false })
    }
    lastError.value = ''
    currentUrl.value = url
    const el = ensureAudio()
    el.src = url
    // Force start position before play when not resuming
    if (resumeTo <= 0) {
      el.currentTime = 0
    }
    try {
      await el.play()
      playing.value = true
      lastError.value = ''
      if (resumeTo <= 0) {
        currentTime.value = 0
        progress.value = 0
      }
      recordPlay(song)
      persistNow()
    } catch (e: any) {
      playing.value = false
      lastError.value = e?.message || '播放失败'
      throw e
    }
  }

  async function playSong(song: Song, list?: Song[], opts?: { resume?: boolean; resumeAt?: number }) {
    if (list?.length) {
      queue.value = list
      index.value = Math.max(0, list.findIndex((s) => s.id === song.id))
    } else {
      queue.value = [song]
      index.value = 0
    }
    shuffleStack.length = 0
    // Explicit track pick starts from 0 unless caller asks to resume
    await playAt(index.value, 0, {
      resume: opts?.resume === true,
      resumeAt: opts?.resumeAt,
    })
  }

  async function toggle() {
    const el = ensureAudio()
    const song = current.value
    // After refresh: metadata is restored but may still be warming URL
    if (!el.src || !currentUrl.value) {
      if (song) {
        await playSong(song, queue.value.length ? queue.value : undefined, {
          resume: true,
          resumeAt: currentTime.value || history.getProgress(song.id),
        })
      }
      return
    }
    if (playing.value) {
      el.pause()
      playing.value = false
      persistNow()
    } else {
      try {
        if (resumeTo > 0 && el.duration && Math.abs(el.currentTime - resumeTo) > 1) {
          el.currentTime = resumeTo
          resumeTo = 0
        }
        await el.play()
        playing.value = true
        lastError.value = ''
        if (song) recordPlay(song)
      } catch (e: any) {
        // URL expired — refetch and play
        if (song) {
          await playSong(song, queue.value, {
            resume: true,
            resumeAt: currentTime.value,
          })
        } else {
          lastError.value = e?.message || '播放失败'
        }
      }
    }
  }

  async function next() {
    await advance('next')
  }

  async function prev() {
    await advance('prev')
  }

  function songDurationSec(song: Song | null | undefined) {
    if (!song) return 0
    const raw = song.dt || song.duration || 0
    // NetEase dt is ms; guard if already seconds
    return raw > 10000 ? raw / 1000 : raw
  }

  function applyProgressUi(timeSec: number, durSec: number) {
    currentTime.value = Math.max(0, timeSec)
    duration.value = Math.max(0, durSec)
    progress.value = durSec > 0 ? Math.min(100, (currentTime.value / durSec) * 100) : 0
  }

  /** Soft-load last track URL while staying paused (NetEase-like). */
  async function warmCurrentAudio(resumeAt: number) {
    const song = current.value
    if (!song) return
    void loadLyrics(song.id)
    try {
      const url = await resolvePlayUrl(song.id)
      if (!url || current.value?.id !== song.id) return
      currentUrl.value = url
      resumeTo = resumeAt > 3 ? resumeAt : 0
      const el = ensureAudio()
      if (el.src !== url) el.src = url
      playing.value = false
    } catch {
      /* keep UI; play on demand */
    }
  }

  /**
   * Restore last playing song into the dock after refresh.
   * Shows cover/title/progress immediately; does not autoplay.
   */
  function restoreSession() {
    if (sessionRestored) return
    sessionRestored = true

    const snap =
      history.session ||
      loadJSON<PlayerSession | null>('player-session', null)

    muted.value = Boolean(
      snap?.muted ?? loadJSON('player-muted', false),
    )
    volume.value = clampVolume(
      typeof snap?.volume === 'number'
        ? snap.volume
        : loadJSON('player-volume', DEFAULT_VOLUME),
    )

    let restoredSongs: Song[] = []
    let restoredIndex = 0
    let restoredTime = 0

    if (snap?.queue?.length) {
      restoredSongs = snap.queue.map((s) => history.toSong(s))
      restoredIndex = Math.min(Math.max(0, snap.index | 0), restoredSongs.length - 1)
      restoredTime = Number(snap.currentTime) || 0
    } else if (history.plays.length) {
      // Fallback: last item in play history
      const last = history.plays[0]
      restoredSongs = [history.toSong(last)]
      restoredIndex = 0
      restoredTime = last.progress || 0
    }

    if (!restoredSongs.length) {
      applyAudioVolume()
      return
    }

    queue.value = restoredSongs
    index.value = restoredIndex
    playing.value = false
    lastError.value = ''

    const song = restoredSongs[restoredIndex]
    const durSec = songDurationSec(song)
    // Near end → show start (finished last time)
    if (durSec > 0 && restoredTime >= Math.max(0, durSec - 5)) restoredTime = 0
    applyProgressUi(restoredTime, durSec)
    applyAudioVolume()

    // Keep history.session in sync if we fell back from plays
    history.saveSession({
      queue: queue.value,
      index: index.value,
      currentTime: currentTime.value,
      volume: volume.value,
      muted: muted.value,
    })

    void warmCurrentAudio(currentTime.value)
  }

  // Hydrate dock on store create so first paint already shows last track
  restoreSession()

  if (typeof window !== 'undefined') {
    // Prefer pagehide / visibilitychange — `unload` / `beforeunload` trip
    // Permissions-Policy violations and break back/forward cache.
    const flush = () => persistNow()
    window.addEventListener('pagehide', flush)
    document.addEventListener('visibilitychange', () => {
      if (document.visibilityState === 'hidden') flush()
    })
  }

  return {
    queue,
    index,
    playing,
    progress,
    currentTime,
    duration,
    muted,
    volume,
    volumeIcon,
    lastError,
    lyricsOpen,
    lyricLines,
    lyricLoading,
    lyricError,
    lyricIndex,
    playMode,
    playModeMeta,
    current,
    title,
    artist,
    cover,
    playSong,
    toggle,
    next,
    prev,
    seekRatio,
    seekTo,
    setVolume,
    toggleMute,
    toggleLyrics,
    cyclePlayMode,
    restoreSession,
    persistNow,
  }
})

function clampVolume(v: number) {
  if (!Number.isFinite(v)) return DEFAULT_VOLUME
  return Math.min(1, Math.max(0, v))
}

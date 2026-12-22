import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { api, artistName, coverOf, type Song } from '../api/client'
import { toHttpsUrl } from '../api/pic'
import { useHistoryStore, type PlayerSession } from './history'
import { useNoticeStore } from './notice'
import { useUserStore } from './user'
import { loadJSON, saveJSON } from '../utils/storage'
import {
  activeLyricIndex,
  mergeTranslation,
  parseLrc,
  type LyricLine,
} from '../utils/lrc'

const LOGIN_REQUIRED_MSG = '登录后才能播放该歌曲'

/** Prefer higher quality first; fall back if a level returns empty. */
const PLAY_URL_LEVELS = ['exhigh', 'higher', 'standard'] as const

function looksLikeLoginWall(item: any): boolean {
  if (!item || typeof item !== 'object') return false
  const fee = Number(item.fee)
  const code = Number(item.code)
  // fee: 1 try/VIP, 4 digital album, 8 VIP-only; -110 often privilege denied
  if (fee === 1 || fee === 4 || fee === 8) return true
  if (code === -110) return true
  if (item.freeTrialInfo) return true
  return false
}

const DEFAULT_VOLUME = 0.8

export type PlayMode = 'loop' | 'once' | 'single' | 'shuffle'

const PLAY_MODES: PlayMode[] = ['loop', 'once', 'single', 'shuffle']

export const PLAY_MODE_META: Record<PlayMode, { icon: string; label: string }> = {
  loop: { icon: 'ri-repeat-2-line', label: '列表循环' },
  once: { icon: 'ri-order-play-line', label: '不连播' },
  single: { icon: 'ri-repeat-one-line', label: '单曲循环' },
  shuffle: { icon: 'ri-shuffle-line', label: '随机播放' },
}

function normalizePlayMode(v: unknown): PlayMode {
  return PLAY_MODES.includes(v as PlayMode) ? (v as PlayMode) : 'loop'
}

/** NetEase freeTrialInfo.end may be seconds or ms. */
function parseTrialEndSec(info: unknown): number {
  if (!info || typeof info !== 'object') return 0
  const end = Number((info as { end?: unknown }).end)
  if (!Number.isFinite(end) || end <= 0) return 0
  return end > 10000 ? end / 1000 : end
}

function songDurationSec(song: Song | null | undefined) {
  if (!song) return 0
  const raw = song.dt || song.duration || 0
  // NetEase dt is ms; guard if already seconds
  return raw > 10000 ? raw / 1000 : raw
}

export const usePlayerStore = defineStore('player', () => {
  const history = useHistoryStore()
  const notice = useNoticeStore()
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
  /** Playable end (sec); 0 = full track available (no VIP trial clip). */
  const playableEnd = ref(0)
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
  const queueOpen = ref(false)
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
  /** Remaining indices for shuffle-without-repeat until bag empties */
  let shuffleBag: number[] = []

  const current = computed(() => queue.value[index.value] || null)
  const title = computed(() => current.value?.name || '未在播放')
  const artist = computed(() => (current.value ? artistName(current.value) : ''))
  const cover = computed(() => (current.value ? coverOf(current.value, 120) : ''))
  const lyricIndex = computed(() => activeLyricIndex(lyricLines.value, currentTime.value))
  const playModeMeta = computed(() => PLAY_MODE_META[playMode.value])
  const trialMarkPct = computed(() => {
    const end = playableEnd.value
    const full = duration.value
    if (!(end > 0) || !(full > 0) || end >= full * 0.98) return 0
    return Math.min(100, Math.max(0, (end / full) * 100))
  })
  const volumeIcon = computed(() => {
    if (muted.value || volume.value <= 0.001) return 'ri-volume-mute-line'
    if (volume.value < 0.4) return 'ri-volume-down-line'
    return 'ri-volume-up-line'
  })

  function syncProgressFromAudio() {
    const el = audio.value
    if (!el) return
    const t = el.currentTime || 0
    const audioDur = Number.isFinite(el.duration) ? el.duration : 0
    const metaDur = songDurationSec(current.value)
    const full = Math.max(metaDur, playableEnd.value, audioDur > 0 ? audioDur : 0, duration.value)
    if (full > 0) duration.value = full
    currentTime.value = t
    progress.value = full > 0 ? Math.min(100, (t / full) * 100) : 0
  }

  function refinePlayableEndFromAudio() {
    const el = audio.value
    if (!el) return
    const audioDur = Number.isFinite(el.duration) ? el.duration : 0
    if (!(audioDur > 0)) return
    const metaDur = songDurationSec(current.value)
    if (metaDur > 0 && audioDur < metaDur * 0.95 && metaDur - audioDur > 2) {
      // Prefer API trial end when set; otherwise infer from short audio file.
      if (!(playableEnd.value > 0) || playableEnd.value > audioDur + 0.5) {
        playableEnd.value = audioDur
      }
      duration.value = Math.max(metaDur, duration.value)
    } else {
      // Full-length audio — clear trial mark (e.g. unblock replaced clip)
      playableEnd.value = 0
      duration.value = Math.max(metaDur, audioDur, duration.value)
    }
    syncProgressFromAudio()
  }

  function clampSeekSec(sec: number) {
    const el = audio.value
    const audioCap = el && Number.isFinite(el.duration) && el.duration > 0 ? el.duration : Infinity
    const trialCap = playableEnd.value > 0 ? playableEnd.value : Infinity
    const cap = Math.min(audioCap, trialCap)
    return Math.min(cap, Math.max(0, sec))
  }

  function applyAudioVolume() {
    if (!audio.value) return
    audio.value.volume = volume.value
    audio.value.muted = muted.value || volume.value <= 0.001
  }

  function stopAudio() {
    audio.value?.pause()
    currentUrl.value = ''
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
        syncProgressFromAudio()
        schedulePersist()
      })
      audio.value.addEventListener('ended', () => {
        const song = current.value
        if (song) history.clearSongProgress(song.id)
        if (playMode.value === 'once') {
          // Stay on this track; leave playhead at trial/full end.
          syncProgressFromAudio()
          playing.value = false
          persistNow()
          syncMediaSession()
          return
        }
        currentTime.value = 0
        progress.value = 0
        persistNow()
        void advance('auto')
      })
      audio.value.addEventListener('error', () => {
        const message = '音频加载失败，请稍后重试'
        lastError.value = message
        playing.value = false
        notice.show(message, 'error')
      })
      audio.value.addEventListener('loadedmetadata', () => {
        if (!audio.value) return
        refinePlayableEndFromAudio()
        if (resumeTo <= 0) return
        const cap = Math.min(
          audio.value.duration || 0,
          playableEnd.value > 0 ? playableEnd.value : Infinity,
        )
        if (cap > 0 && resumeTo < cap - 2) {
          audio.value.currentTime = resumeTo
          syncProgressFromAudio()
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
    const full = Math.max(duration.value, songDurationSec(current.value), el.duration || 0)
    if (!(full > 0)) return
    const t = clampSeekSec(full * Math.min(1, Math.max(0, ratio)))
    el.currentTime = t
    syncProgressFromAudio()
    persistNow()
  }

  function seekTo(sec: number) {
    const el = ensureAudio()
    if (!(el.duration > 0) && !(duration.value > 0)) return
    const t = clampSeekSec(sec)
    el.currentTime = t
    syncProgressFromAudio()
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
    if (lyricsOpen.value) queueOpen.value = false
  }

  function toggleQueue() {
    queueOpen.value = !queueOpen.value
    if (queueOpen.value) lyricsOpen.value = false
  }

  function cyclePlayMode() {
    const i = PLAY_MODES.indexOf(playMode.value)
    playMode.value = PLAY_MODES[(i + 1) % PLAY_MODES.length]
    saveJSON('play-mode', playMode.value)
    if (playMode.value !== 'shuffle') {
      shuffleStack.length = 0
      shuffleBag = []
    } else {
      refillShuffleBag(index.value)
    }
  }

  function refillShuffleBag(except?: number) {
    const n = queue.value.length
    shuffleBag = []
    for (let i = 0; i < n; i++) {
      if (i === except) continue
      shuffleBag.push(i)
    }
    for (let i = shuffleBag.length - 1; i > 0; i--) {
      const j = Math.floor(Math.random() * (i + 1))
      const tmp = shuffleBag[i]
      shuffleBag[i] = shuffleBag[j]
      shuffleBag[j] = tmp
    }
  }

  function pickNextIndex() {
    const n = queue.value.length
    if (n <= 1) return 0
    if (playMode.value === 'shuffle') {
      if (!shuffleBag.length) refillShuffleBag(index.value)
      const next = shuffleBag.pop()
      if (next === undefined) return (index.value + 1) % n
      shuffleStack.push(index.value)
      if (shuffleStack.length > 64) shuffleStack.shift()
      return next
    }
    return (index.value + 1) % n
  }

  function pickPrevIndex() {
    const n = queue.value.length
    if (n <= 1) return 0
    if (playMode.value === 'shuffle') {
      if (shuffleStack.length) return shuffleStack.pop() as number
      if (!shuffleBag.length) refillShuffleBag(index.value)
      return shuffleBag.pop() ?? (index.value - 1 + n) % n
    }
    return (index.value - 1 + n) % n
  }

  async function advance(reason: 'auto' | 'next' | 'prev') {
    if (!queue.value.length) return
    try {
      if (reason === 'auto' && playMode.value === 'once') {
        playing.value = false
        syncMediaSession()
        return
      }
      if (reason === 'auto' && playMode.value === 'single') {
        await playAt(index.value, { resume: false })
        return
      }
      if (reason === 'prev') {
        if (currentTime.value > 3) {
          seekTo(0)
          return
        }
        await playAt(pickPrevIndex(), { resume: false })
        return
      }
      await playAt(pickNextIndex(), { resume: false })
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
  async function resolvePlayUrl(
    songId: number,
  ): Promise<{ url: string; loginWall: boolean; trialEnd: number }> {
    let loginWall = false
    for (const level of PLAY_URL_LEVELS) {
      const res = await api.songUrl(songId, level)
      const item = res?.data?.[0]
      const url = toHttpsUrl(item?.url as string | undefined)
      if (url) {
        return {
          url,
          loginWall: false,
          trialEnd: parseTrialEndSec(item?.freeTrialInfo),
        }
      }
      if (looksLikeLoginWall(item)) loginWall = true
    }
    return { url: '', loginWall, trialEnd: 0 }
  }

  async function playAt(
    i: number,
    opts: { resumeAt?: number; resume?: boolean } = {},
  ): Promise<void> {
    if (!queue.value.length) return
    const nextIndex = ((i % queue.value.length) + queue.value.length) % queue.value.length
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
    playableEnd.value = 0
    if (resumeTo <= 0) {
      duration.value = songDurationSec(song)
    }

    void loadLyrics(song.id)
    let resolved: { url: string; loginWall: boolean; trialEnd: number }
    try {
      resolved = await resolvePlayUrl(song.id)
    } catch (e: any) {
      const message = e?.message || '音源获取失败，请稍后重试'
      stopAudio()
      playing.value = false
      lastError.value = message
      notice.show(message, 'error')
      syncMediaSession()
      return
    }
    const { url, loginWall, trialEnd } = resolved
    if (!url) {
      // Stay on this track. Never scan the rest of the queue on a failed
      // resolve: each miss can trigger 3 upstream requests and rate limits.
      const message =
        !user.isLoggedIn && loginWall
          ? LOGIN_REQUIRED_MSG
          : user.isLoggedIn && loginWall
            ? '暂无可用音源，可能需要会员'
            : '暂无可用音源，请稍后重试或切换歌曲'
      stopAudio()
      playing.value = false
      currentTime.value = 0
      progress.value = 0
      lastError.value = message
      notice.show(message, 'error', 4500)
      syncMediaSession()
      persistNow()
      return
    }
    lastError.value = ''
    notice.dismiss()
    playableEnd.value = trialEnd > 0 ? trialEnd : 0
    if (playableEnd.value > 0) {
      duration.value = Math.max(songDurationSec(song), duration.value, playableEnd.value)
    }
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
      syncProgressFromAudio()
      recordPlay(song)
      persistNow()
      syncMediaSession()
    } catch (e: any) {
      playing.value = false
      const message = e?.message || '播放失败，请稍后重试'
      lastError.value = message
      notice.show(message, 'error')
      throw e
    }
  }

  function syncMediaSession() {
    if (typeof navigator === 'undefined' || !('mediaSession' in navigator)) return
    const song = current.value
    try {
      navigator.mediaSession.metadata = song
        ? new MediaMetadata({
            title: song.name || 'Fruit Music',
            artist: artistName(song),
            album: 'Fruit Music',
            artwork: cover.value
              ? [{ src: cover.value, sizes: '300x300', type: 'image/jpeg' }]
              : [],
          })
        : null
      navigator.mediaSession.playbackState = playing.value ? 'playing' : 'paused'
    } catch {
      /* Media Session unsupported / rejected */
    }
  }

  function bindMediaSessionHandlers() {
    if (typeof navigator === 'undefined' || !('mediaSession' in navigator)) return
    const set = (action: MediaSessionAction, handler: () => void) => {
      try {
        navigator.mediaSession.setActionHandler(action, handler)
      } catch {
        /* action unsupported */
      }
    }
    set('play', () => {
      void toggle()
    })
    set('pause', () => {
      void toggle()
    })
    set('previoustrack', () => {
      void prev()
    })
    set('nexttrack', () => {
      void next()
    })
    set('seekbackward', () => {
      seekTo(currentTime.value - 5)
    })
    set('seekforward', () => {
      seekTo(currentTime.value + 5)
    })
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
    shuffleBag = []
    if (playMode.value === 'shuffle') refillShuffleBag(index.value)
    // Explicit track pick starts from 0 unless caller asks to resume
    await playAt(index.value, {
      resume: opts?.resume === true,
      resumeAt: opts?.resumeAt,
    })
  }

  async function playQueueIndex(i: number) {
    if (i < 0 || i >= queue.value.length) return
    await playAt(i, { resume: false })
  }

  function removeFromQueue(i: number) {
    if (i < 0 || i >= queue.value.length) return
    const wasCurrent = i === index.value
    queue.value = queue.value.filter((_, idx) => idx !== i)
    shuffleStack.length = 0
    shuffleBag = []
    if (!queue.value.length) {
      index.value = 0
      playing.value = false
      currentUrl.value = ''
      persistNow()
      syncMediaSession()
      return
    }
    if (i < index.value) index.value -= 1
    else if (wasCurrent) index.value = Math.min(index.value, queue.value.length - 1)
    if (playMode.value === 'shuffle') refillShuffleBag(index.value)
    persistNow()
    if (wasCurrent) void playAt(index.value, { resume: false })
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
      syncMediaSession()
    } else {
      try {
        if (resumeTo > 0 && el.duration && Math.abs(el.currentTime - resumeTo) > 1) {
          el.currentTime = resumeTo
          resumeTo = 0
        }
        await el.play()
        playing.value = true
        lastError.value = ''
        notice.dismiss()
        if (song) recordPlay(song)
        syncMediaSession()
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
      const { url, trialEnd } = await resolvePlayUrl(song.id)
      if (!url || current.value?.id !== song.id) return
      playableEnd.value = trialEnd > 0 ? trialEnd : 0
      if (playableEnd.value > 0) {
        duration.value = Math.max(songDurationSec(song), duration.value, playableEnd.value)
      }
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
  bindMediaSessionHandlers()
  syncMediaSession()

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
    playableEnd,
    trialMarkPct,
    muted,
    volume,
    volumeIcon,
    lastError,
    lyricsOpen,
    queueOpen,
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
    playQueueIndex,
    removeFromQueue,
    toggle,
    next,
    prev,
    seekRatio,
    seekTo,
    setVolume,
    toggleMute,
    toggleLyrics,
    toggleQueue,
    cyclePlayMode,
    restoreSession,
    persistNow,
  }
})

function clampVolume(v: number) {
  if (!Number.isFinite(v)) return DEFAULT_VOLUME
  return Math.min(1, Math.max(0, v))
}

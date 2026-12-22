<script setup lang="ts">
import { ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import {
  api,
  artistName,
  coverOf,
  type EventPlaylist,
  type EventSong,
  type Song,
  type UserEvent,
  type UserEventPage,
} from '../api/client'
import { withPicParam } from '../api/pic'
import EventListSkeleton from '../components/EventListSkeleton.vue'
import LoginIcon from '../components/icons/LoginIcon.vue'
import { usePlayerStore } from '../stores/player'
import { useUserStore } from '../stores/user'
import { withMinDuration } from '../utils/min-delay'

const PAGE_SIZE = 30
const SKELETON_MIN_MS = 320
const user = useUserStore()
const player = usePlayerStore()

type EventPlaylistCard = {
  id: number
  name: string
  cover: string
  trackCount: number
  playCount: number
}

type EventItem = {
  key: string
  id: string
  time: number
  topic: string
  author: string
  avatar: string
  title: string
  text: string
  pics: string[]
  playlist: EventPlaylistCard | null
  song: Song | null
  likes: number
  comments: number
  forwards: number
}

const events = ref<EventItem[]>([])
const loading = ref(false)
const loadingMore = ref(false)
const error = ref('')
const more = ref(false)
const cursor = ref<number | undefined>(undefined)
const expanded = ref<Set<string>>(new Set())
let loadGen = 0

function numberOrZero(value: unknown) {
  const n = Number(value)
  return Number.isFinite(n) ? n : 0
}

function parsePayload(raw: UserEvent): Record<string, any> {
  if (!raw.json) return {}
  if (typeof raw.json !== 'string') return raw.json
  try {
    const parsed = JSON.parse(raw.json)
    return parsed && typeof parsed === 'object' ? parsed : {}
  } catch {
    return {}
  }
}

function toPlaylist(raw: EventPlaylist | undefined): EventPlaylistCard | null {
  if (!raw?.id) return null
  return {
    id: Number(raw.id),
    name: String(raw.name || '歌单'),
    cover: withPicParam(String(raw.coverImgUrl || ''), 200),
    trackCount: numberOrZero(raw.trackCount),
    playCount: numberOrZero(raw.playCount),
  }
}

function toSong(raw: EventSong | undefined): Song | null {
  if (!raw?.id) return null
  const artists = (raw.artists || raw.ar || [])
    .map((artist) => String(artist?.name || '').trim())
    .filter(Boolean)
    .map((name) => ({ name }))
  const rawAlbum = raw.album || raw.al
  const album = rawAlbum
    ? {
        name: String(rawAlbum.name || ''),
        picUrl: rawAlbum.picUrl,
        picId: rawAlbum.picId,
        picId_str: (rawAlbum as any).picId_str,
        pic_str: (rawAlbum as any).pic_str,
      }
    : undefined
  const duration = numberOrZero(raw.duration ?? raw.dt)
  return {
    id: Number(raw.id),
    name: String(raw.name || '未知歌曲'),
    ar: artists.length ? artists : [{ name: '未知艺人' }],
    artists: artists.length ? artists : [{ name: '未知艺人' }],
    al: album,
    album,
    duration: duration || undefined,
    dt: duration || undefined,
  }
}

function normalizeEvent(raw: UserEvent): EventItem {
  const payload = parsePayload(raw)
  const time = numberOrZero(raw.eventTime ?? raw.showTime)
  const pics = (raw.pics || [])
    .map((pic) =>
      withPicParam(
        pic.pcSquareUrl || pic.rectangleUrl || pic.pcRectangleUrl || pic.originUrl || pic.squareUrl || '',
        360,
      ),
    )
    .filter(Boolean)
  return {
    key: String(raw.id ?? `${time}-${Math.random()}`),
    id: String(raw.id ?? ''),
    time,
    topic: String(raw.actName || '').trim(),
    author: String(raw.user?.nickname || user.displayName || '我'),
    avatar: withPicParam(String(raw.user?.avatarUrl || user.avatarUrl || ''), 80),
    title: String(payload.title || '').trim(),
    text: String(payload.msg ?? payload.text ?? '').trim(),
    pics,
    playlist: toPlaylist(payload.playlist),
    song: toSong(payload.song),
    likes: numberOrZero(raw.info?.likedCount),
    comments: numberOrZero(raw.info?.commentCount),
    forwards: numberOrZero(raw.forwardCount ?? raw.info?.shareCount),
  }
}

function formatCount(value: number) {
  const n = numberOrZero(value)
  if (n >= 10000) {
    return `${(n / 10000).toFixed(n >= 100000 ? 0 : 1).replace(/\.0$/, '')}万`
  }
  return String(n)
}

function pad2(n: number) {
  return String(n).padStart(2, '0')
}

function formatAbsoluteTime(ms: number) {
  if (!(ms > 0)) return ''
  const date = new Date(ms)
  return `${date.getFullYear()}-${pad2(date.getMonth() + 1)}-${pad2(date.getDate())} ${pad2(date.getHours())}:${pad2(date.getMinutes())}`
}

function formatRelativeTime(ms: number) {
  if (!(ms > 0)) return ''
  const diff = Date.now() - ms
  if (diff >= 0 && diff < 60_000) return '刚刚'
  if (diff >= 60_000 && diff < 3_600_000) return `${Math.floor(diff / 60_000)} 分钟前`
  if (diff >= 3_600_000 && diff < 86_400_000) return `${Math.floor(diff / 3_600_000)} 小时前`
  if (diff >= 86_400_000 && diff < 7 * 86_400_000) {
    return `${Math.floor(diff / 86_400_000)} 天前`
  }
  const date = new Date(ms)
  const now = new Date()
  const year = date.getFullYear() === now.getFullYear() ? '' : `${date.getFullYear()}年`
  return `${year}${date.getMonth() + 1}月${date.getDate()}日 ${pad2(date.getHours())}:${pad2(date.getMinutes())}`
}

function isLong(item: EventItem) {
  return item.text.length > 170 || item.text.split('\n').length > 5
}

function songCover(song: Song | null) {
  return song ? coverOf(song) : ''
}

function songArtist(song: Song | null) {
  return song ? artistName(song) : ''
}

function isExpanded(key: string) {
  return expanded.value.has(key)
}

function toggleText(key: string) {
  const next = new Set(expanded.value)
  if (next.has(key)) next.delete(key)
  else next.add(key)
  expanded.value = next
}

async function fetchPage(lasttime?: number): Promise<UserEventPage> {
  const uid = user.userId
  if (!uid) throw new Error('请先登录')
  const res = await api.userEvents(uid, PAGE_SIZE, lasttime)
  const code = Number(res?.code ?? NaN)
  if (code === 301 || code === 302) {
    throw new Error('登录已失效，请重新登录')
  }
  if (Number.isFinite(code) && code !== 200) {
    throw new Error(res?.msg || res?.message || '加载动态失败')
  }
  return res
}

function applyPage(page: UserEventPage, reset = false, previousCursor?: number) {
  const base = reset ? [] : events.value
  const seen = new Set(base.map((item) => item.key))
  const next = (page.events || [])
    .map(normalizeEvent)
    .filter((item) => !seen.has(item.key))
  events.value = base.concat(next)
  const nextCursor = numberOrZero(page.lasttime)
  more.value = Boolean(page.more) && nextCursor > 0
  if (previousCursor !== undefined && nextCursor >= previousCursor) {
    // Cursor must move backwards; stop if upstream repeats or returns a bad cursor.
    more.value = false
  }
  cursor.value = nextCursor > 0 ? nextCursor : undefined
}

async function loadInitial() {
  const gen = ++loadGen
  events.value = []
  more.value = false
  cursor.value = undefined
  error.value = ''
  expanded.value = new Set()
  if (!user.isLoggedIn || !user.userId) {
    loading.value = false
    loadingMore.value = false
    return
  }
  loading.value = true
  try {
    const page = await withMinDuration(fetchPage(), SKELETON_MIN_MS)
    if (gen !== loadGen) return
    applyPage(page, true)
  } catch (e: any) {
    if (gen !== loadGen) return
    error.value = e?.message || '加载动态失败'
  } finally {
    if (gen === loadGen) loading.value = false
  }
}

async function loadMore() {
  if (!more.value || loadingMore.value || loading.value || cursor.value === undefined) return
  const gen = loadGen
  const currentCursor = cursor.value
  loadingMore.value = true
  error.value = ''
  try {
    const page = await fetchPage(currentCursor)
    if (gen !== loadGen) return
    applyPage(page, false, currentCursor)
  } catch (e: any) {
    if (gen !== loadGen) return
    error.value = e?.message || '加载更多动态失败'
  } finally {
    if (gen === loadGen) loadingMore.value = false
  }
}

async function playSong(song: Song | null) {
  if (!song) return
  try {
    await player.playSong(song)
  } catch (e: any) {
    error.value = e?.message || '播放失败'
  }
}

watch(
  () => [user.isLoggedIn, user.userId] as const,
  () => {
    void loadInitial()
  },
  { immediate: true },
)
</script>

<template>
  <div>
    <div class="stage-tabs">
      <RouterLink to="/account">账户</RouterLink>
      <button class="stage-heading" type="button">动态</button>
    </div>

    <div class="section-head">
      <h2>我的动态</h2>
      <span v-if="loading" class="skel skel-chip" aria-hidden="true" />
      <span v-else-if="user.isLoggedIn">{{ events.length }} 条</span>
    </div>

    <div v-if="!user.isLoggedIn && !loading" class="library-empty glass">
      <p>登录后可查看自己发布的动态</p>
      <RouterLink class="pill-btn primary" to="/account">
        <LoginIcon />
        去登录
      </RouterLink>
    </div>

    <template v-else>
      <p v-if="error && !loading" class="status-line error">{{ error }}</p>
      <EventListSkeleton v-if="loading" :rows="4" label="正在加载动态" />
      <p v-else-if="!events.length && !error" class="status-line">还没有发布过动态</p>
      <div v-else-if="events.length" class="event-list">
        <article v-for="item in events" :key="item.key" class="event-card">
          <header class="event-head">
            <img
              v-if="item.avatar"
              class="event-avatar"
              :src="item.avatar"
              alt=""
              width="40"
              height="40"
              loading="lazy"
            />
            <span v-else class="event-avatar event-avatar-ph" aria-hidden="true">
              <i class="ri-user-line" />
            </span>
            <div class="event-author">
              <strong>{{ item.author }}</strong>
              <span :title="formatAbsoluteTime(item.time)">{{ formatRelativeTime(item.time) }}</span>
            </div>
            <span v-if="item.topic" class="event-topic" :title="item.topic">#{{ item.topic }}</span>
          </header>

          <h3 v-if="item.title" class="event-title">{{ item.title }}</h3>
          <template v-if="item.text">
            <p
              class="event-text"
              :class="{ 'is-collapsed': isLong(item) && !isExpanded(item.key) }"
            >
              {{ item.text }}
            </p>
            <button
              v-if="isLong(item)"
              class="event-more-btn"
              type="button"
              @click="toggleText(item.key)"
            >
              {{ isExpanded(item.key) ? '收起' : '展开全文' }}
              <i :class="isExpanded(item.key) ? 'ri-arrow-up-s-line' : 'ri-arrow-down-s-line'" />
            </button>
          </template>

          <div
            v-if="item.pics.length"
            class="event-pics"
            :class="`count-${Math.min(item.pics.length, 4)}`"
          >
            <img
              v-for="(pic, i) in item.pics"
              :key="`${item.key}-${i}`"
              :src="pic"
              alt=""
              loading="lazy"
            />
          </div>

          <RouterLink
            v-if="item.playlist"
            class="event-attach"
            :to="`/playlist/${item.playlist.id}`"
          >
            <img v-if="item.playlist.cover" :src="item.playlist.cover" alt="" loading="lazy" />
            <span v-else class="event-attach-ph" aria-hidden="true">
              <i class="ri-disc-line" />
            </span>
            <span class="event-attach-meta">
              <small><i class="ri-play-list-2-line" /> 分享歌单</small>
              <strong>{{ item.playlist.name }}</strong>
              <span>
                {{ item.playlist.trackCount }} 首
                <template v-if="item.playlist.playCount">
                  · {{ formatCount(item.playlist.playCount) }} 次播放
                </template>
              </span>
            </span>
            <i class="ri-arrow-right-s-line event-attach-arrow" aria-hidden="true" />
          </RouterLink>

          <button
            v-if="item.song"
            class="event-attach event-song"
            type="button"
            title="播放这首歌"
            @click="playSong(item.song)"
          >
            <img v-if="songCover(item.song)" :src="songCover(item.song)" alt="" loading="lazy" />
            <span v-else class="event-attach-ph" aria-hidden="true">
              <i class="ri-music-2-line" />
            </span>
            <span class="event-attach-meta">
              <small><i class="ri-music-2-line" /> 分享单曲</small>
              <strong>{{ item.song.name }}</strong>
              <span>{{ songArtist(item.song) }}</span>
            </span>
            <span class="event-song-play" aria-hidden="true">
              <i class="ri-play-fill" />
            </span>
          </button>

          <footer class="event-foot">
            <span class="event-stat" title="点赞">
              <i class="ri-thumb-up-line" aria-hidden="true" />
              {{ formatCount(item.likes) }}
            </span>
            <span class="event-stat" title="评论">
              <i class="ri-chat-3-line" aria-hidden="true" />
              {{ formatCount(item.comments) }}
            </span>
            <span class="event-stat" title="转发">
              <i class="ri-share-forward-line" aria-hidden="true" />
              {{ formatCount(item.forwards) }}
            </span>
          </footer>
        </article>
      </div>

      <div v-if="more && events.length && !loading" class="follow-more">
        <button class="pill-btn" type="button" :disabled="loadingMore" @click="loadMore">
          {{ loadingMore ? '加载中…' : '加载更多' }}
        </button>
      </div>
      <p v-else-if="events.length && !loading && !more" class="event-end">已经到底了</p>
    </template>
  </div>
</template>

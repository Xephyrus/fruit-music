<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { api, songDetailBatched, type Song } from '../api/client'
import { withPicParam } from '../api/pic'
import PlaylistGridSkeleton from '../components/PlaylistGridSkeleton.vue'
import LoginIcon from '../components/icons/LoginIcon.vue'
import SongList from '../components/SongList.vue'
import SongListSkeleton from '../components/SongListSkeleton.vue'
import { usePlayerStore } from '../stores/player'
import { useUserStore } from '../stores/user'

export type LibraryPlaylist = {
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

const user = useUserStore()
const player = usePlayerStore()
const loading = ref(false)
const error = ref('')
const playError = ref('')
const playlists = ref<LibraryPlaylist[]>([])
const likedSongs = ref<Song[]>([])
const likedTotal = ref(0)

/**
 * NetEase `/user/playlist`:
 * - `subscribed` is often null — do not rely on it alone
 * - own /「喜欢的音乐」→ playlist.userId === me
 * - collected from others → playlist.userId !== me
 */
const created = computed(() => {
  const uid = user.userId
  if (!uid) return []
  return playlists.value.filter((p) => Number(p.userId) === Number(uid))
})

const collected = computed(() => {
  const uid = user.userId
  if (!uid) return []
  return playlists.value.filter((p) => Number(p.userId) !== Number(uid))
})

function coverOf(p: LibraryPlaylist) {
  const url = p.coverImgUrl || ''
  return url ? withPicParam(url, 400) : ''
}

function trackLabel(p: LibraryPlaylist) {
  const n = Number(p.trackCount) || 0
  return n > 0 ? `${n} 首` : ''
}

function subLabel(p: LibraryPlaylist) {
  const nick = p.creator?.nickname?.trim()
  return nick ? `by ${nick}` : trackLabel(p)
}

async function loadLiked(uid: number) {
  const res = await api.likeList(uid)
  const ids = (res?.ids || []) as Array<string | number>
  likedTotal.value = ids.length
  if (!ids.length) {
    likedSongs.value = []
    return
  }
  // Cap first paint; 「喜欢的音乐」歌单仍可看全量
  likedSongs.value = await songDetailBatched(ids.slice(0, 100), 100)
}

async function loadLibrary() {
  error.value = ''
  playError.value = ''
  playlists.value = []
  likedSongs.value = []
  likedTotal.value = 0
  if (!user.isLoggedIn || !user.userId) {
    return
  }
  loading.value = true
  try {
    const uid = user.userId
    const [plRes] = await Promise.all([
      api.userPlaylist(uid, 1000, 0),
      loadLiked(uid).catch(() => {
        likedSongs.value = []
        likedTotal.value = 0
      }),
    ])
    const code = Number(plRes?.code ?? NaN)
    if (code === 301 || code === 302) {
      error.value = '登录已失效，请重新登录后再查看收藏'
      return
    }
    if (Number.isFinite(code) && code !== 200) {
      error.value = plRes?.msg || plRes?.message || `加载失败（${code}）`
      return
    }
    const list = (plRes?.playlist || plRes?.playlists || []) as LibraryPlaylist[]
    playlists.value = list.filter((p) => p?.id)
  } catch (e: any) {
    error.value = e?.message || '加载收藏失败'
  } finally {
    loading.value = false
  }
}

async function onPlayLiked(song: Song, list: Song[]) {
  playError.value = ''
  try {
    await player.playSong(song, list)
  } catch (e: any) {
    playError.value = e?.message || player.lastError || '播放失败'
  }
}

onMounted(async () => {
  if (!user.isLoggedIn) {
    await user.refreshStatus()
  }
  await loadLibrary()
})

watch(
  () => [user.isLoggedIn, user.userId] as const,
  async ([loggedIn, uid]) => {
    if (loggedIn && uid) await loadLibrary()
    else {
      playlists.value = []
      likedSongs.value = []
      likedTotal.value = 0
      error.value = ''
      playError.value = ''
    }
  },
)
</script>

<template>
  <div>
    <div class="stage-tabs">
      <button class="stage-heading" type="button">收藏</button>
    </div>

    <template v-if="!user.isLoggedIn">
      <div class="library-empty glass">
        <p>登录后可查看「喜欢的音乐」与收藏歌单</p>
        <RouterLink class="pill-btn primary" to="/account">
          <LoginIcon />
          去登录
        </RouterLink>
      </div>
    </template>

    <template v-else>
      <p v-if="error && !loading" class="status-line error">{{ error }}</p>
      <p v-if="playError" class="status-line error">{{ playError }}</p>

      <template v-if="loading">
        <div class="section-head">
          <h2>我喜欢的音乐</h2>
          <span class="skel skel-chip" aria-hidden="true" />
        </div>
        <SongListSkeleton :rows="6" label="正在加载喜欢的音乐" />

        <div class="section-head" style="margin-top: 1.35rem">
          <h2>创建的歌单</h2>
          <span class="skel skel-chip" aria-hidden="true" />
        </div>
        <PlaylistGridSkeleton :cards="6" label="正在加载创建的歌单" />

        <div class="section-head" style="margin-top: 1.35rem">
          <h2>收藏的歌单</h2>
          <span class="skel skel-chip" aria-hidden="true" />
        </div>
        <PlaylistGridSkeleton :cards="6" label="正在加载收藏的歌单" />
      </template>

      <template v-else-if="!error">
        <div class="section-head">
          <h2>我喜欢的音乐</h2>
          <span>
            {{
              likedTotal > likedSongs.length
                ? `${likedSongs.length} / ${likedTotal} 首`
                : `${likedSongs.length} 首`
            }}
          </span>
        </div>
        <SongList v-if="likedSongs.length" :songs="likedSongs" @play="onPlayLiked" />
        <p v-else class="status-line">还没有标记喜欢的歌曲</p>

        <div class="section-head" style="margin-top: 1.35rem">
          <h2>创建的歌单</h2>
          <span>{{ created.length }} 个</span>
        </div>
        <div v-if="created.length" class="playlist-grid">
          <RouterLink
            v-for="p in created"
            :key="p.id"
            class="playlist-card"
            :to="`/playlist/${p.id}`"
          >
            <img v-if="coverOf(p)" :src="coverOf(p)" :alt="p.name" loading="lazy" />
            <div v-else class="playlist-card-ph">
              <i :class="p.specialType === 5 ? 'ri-heart-3-fill' : 'ri-music-2-line'" />
            </div>
            <h3>{{ p.name }}</h3>
            <small v-if="trackLabel(p)">{{ trackLabel(p) }}</small>
          </RouterLink>
        </div>
        <p v-else class="status-line">暂无创建的歌单</p>

        <div class="section-head" style="margin-top: 1.35rem">
          <h2>收藏的歌单</h2>
          <span>{{ collected.length }} 个</span>
        </div>
        <div v-if="collected.length" class="playlist-grid">
          <RouterLink
            v-for="p in collected"
            :key="p.id"
            class="playlist-card"
            :to="`/playlist/${p.id}`"
          >
            <img v-if="coverOf(p)" :src="coverOf(p)" :alt="p.name" loading="lazy" />
            <div v-else class="playlist-card-ph"><i class="ri-folder-music-line" /></div>
            <h3>{{ p.name }}</h3>
            <small>{{ subLabel(p) }}</small>
          </RouterLink>
        </div>
        <p v-else class="status-line">还没有收藏别人的歌单</p>
      </template>
    </template>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { api, songDetailBatched, type Song } from '../api/client'
import { withPicParam } from '../api/pic'
import SongList from '../components/SongList.vue'
import SongListSkeleton from '../components/SongListSkeleton.vue'
import { usePlayerStore } from '../stores/player'

const route = useRoute()
const player = usePlayerStore()
const title = ref('')
const cover = ref('')
const desc = ref('')
const trackTotal = ref(0)
const songs = ref<Song[]>([])
const loading = ref(false)
const loadingMore = ref(false)
const error = ref('')
const pendingIds = ref<Array<string | number>>([])

const PAGE = 200
const FIRST_BATCH = 400
const needLogin = ref(false)
let loadGen = 0

async function loadPlaylist(id: string) {
  const gen = ++loadGen
  loading.value = true
  loadingMore.value = false
  error.value = ''
  needLogin.value = false
  songs.value = []
  pendingIds.value = []
  title.value = ''
  cover.value = ''
  desc.value = ''
  trackTotal.value = 0
  try {
    const res = await api.playlistDetail(id)
    if (gen !== loadGen) return
    const code = Number(res?.code ?? NaN)
    if (code === 301 || code === 302) {
      needLogin.value = true
      error.value = '需要登录后才能查看该歌单'
      return
    }
    if (Number.isFinite(code) && code !== 200) {
      error.value = res?.msg || res?.message || `加载失败（${code}）`
      return
    }
    const pl = res?.playlist
    title.value = pl?.name || '歌单'
    cover.value = pl?.coverImgUrl ? withPicParam(pl.coverImgUrl, 480) : ''
    desc.value = (pl?.description || '').slice(0, 160)
    const trackIds: any[] = pl?.trackIds || []
    trackTotal.value = trackIds.length || pl?.trackCount || pl?.tracks?.length || 0
    const ids = trackIds.map((t) => t.id).filter(Boolean)
    if (ids.length) {
      const first = ids.slice(0, FIRST_BATCH)
      pendingIds.value = ids.slice(FIRST_BATCH)
      const batch = await songDetailBatched(first, PAGE)
      if (gen !== loadGen) return
      songs.value = batch
    } else {
      songs.value = pl?.tracks || []
    }
  } catch (e: any) {
    if (gen !== loadGen) return
    error.value = e?.message || '加载失败'
  } finally {
    if (gen === loadGen) loading.value = false
  }
}

async function loadMore() {
  if (!pendingIds.value.length || loadingMore.value) return
  loadingMore.value = true
  error.value = ''
  try {
    const chunk = pendingIds.value.slice(0, FIRST_BATCH)
    pendingIds.value = pendingIds.value.slice(FIRST_BATCH)
    const more = await songDetailBatched(chunk, PAGE)
    songs.value = songs.value.concat(more)
  } catch (e: any) {
    error.value = e?.message || '加载更多失败'
  } finally {
    loadingMore.value = false
  }
}

onMounted(() => loadPlaylist(String(route.params.id)))
watch(
  () => route.params.id,
  (id) => {
    if (id) void loadPlaylist(String(id))
  },
)

async function playAll() {
  if (!songs.value.length) return
  try {
    await player.playSong(songs.value[0], songs.value)
  } catch (e: any) {
    error.value = e?.message || '播放失败'
  }
}

async function onPlay(song: Song, list: Song[]) {
  try {
    await player.playSong(song, list)
  } catch (e: any) {
    error.value = e?.message || '播放失败'
  }
}
</script>

<template>
  <div>
    <div class="stage-tabs">
      <RouterLink to="/library">收藏</RouterLink>
      <button class="stage-heading" type="button">歌单</button>
    </div>

    <!-- Skeleton: keep page geometry while playlist meta loads -->
    <template v-if="loading && !title && !songs.length">
      <section class="playlist-hero playlist-skeleton" aria-busy="true" aria-label="正在加载歌单">
        <div class="skel skel-cover" />
        <div class="skel-copy">
          <div class="skel skel-title" />
          <div class="skel skel-line" />
          <div class="skel skel-line short" />
          <div class="skel skel-btn" />
        </div>
      </section>
      <div class="section-head">
        <h2>曲目列表</h2>
        <span class="skel skel-chip" aria-hidden="true" />
      </div>
      <SongListSkeleton :rows="8" label="正在加载曲目" />
    </template>

    <template v-else>
      <section class="playlist-hero">
        <img v-if="cover" :src="cover" :alt="title" />
        <div v-else class="playlist-hero-ph" aria-hidden="true">
          <i class="ri-play-list-2-line" />
        </div>
        <div>
          <h1>{{ title || '歌单' }}</h1>
          <p>
            {{
              desc ||
              (trackTotal
                ? `共 ${trackTotal} 首 · 已加载 ${songs.length} 首`
                : `共 ${songs.length} 首曲目`)
            }}
          </p>
          <div class="hero-actions">
            <button
              class="pill-btn primary"
              type="button"
              :disabled="!songs.length"
              @click="playAll"
            >
              <i class="ri-play-fill" />
              全部播放
            </button>
          </div>
        </div>
      </section>

      <div class="section-head">
        <h2>曲目列表</h2>
        <span>{{ songs.length }}{{ trackTotal > songs.length ? ` / ${trackTotal}` : '' }} 首</span>
      </div>
      <p v-if="error" class="status-line error">
        {{ error }}
        <RouterLink v-if="needLogin" class="inline-login-link" to="/account">去登录</RouterLink>
      </p>
      <SongList v-if="songs.length" :songs="songs" @play="onPlay" />
      <p v-else-if="!error" class="status-line">暂无曲目</p>

      <div v-if="pendingIds.length" class="library-more">
        <button class="pill-btn" type="button" :disabled="loadingMore" @click="loadMore">
          <i :class="loadingMore ? 'ri-loader-4-line spin' : 'ri-add-line'" />
          {{ loadingMore ? '加载中' : `加载更多（剩余 ${pendingIds.length}）` }}
        </button>
      </div>
    </template>
  </div>
</template>

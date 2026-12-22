<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { api } from '../api/client'
import { withPicParam } from '../api/pic'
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
const loading = ref(false)
const error = ref('')
const playlists = ref<LibraryPlaylist[]>([])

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

async function loadLibrary() {
  error.value = ''
  playlists.value = []
  if (!user.isLoggedIn || !user.userId) {
    return
  }
  loading.value = true
  try {
    const res = await api.userPlaylist(user.userId, 1000, 0)
    const code = Number(res?.code ?? NaN)
    if (code === 301 || code === 302) {
      error.value = '登录已失效，请重新登录后再查看收藏'
      return
    }
    if (Number.isFinite(code) && code !== 200) {
      error.value = res?.msg || res?.message || `加载失败（${code}）`
      return
    }
    const list = (res?.playlist || res?.playlists || []) as LibraryPlaylist[]
    playlists.value = list.filter((p) => p?.id)
  } catch (e: any) {
    error.value = e?.message || '加载收藏失败'
  } finally {
    loading.value = false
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
      error.value = ''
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
          <i class="ri-login-box-line" />
          去登录
        </RouterLink>
      </div>
    </template>

    <template v-else>
      <p v-if="loading" class="status-line">正在同步歌单…</p>
      <p v-else-if="error" class="status-line error">{{ error }}</p>

      <template v-if="!loading && !error">
        <div class="section-head">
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

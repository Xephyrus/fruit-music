<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { api, type FollowUser } from '../api/client'
import { withPicParam } from '../api/pic'
import UserListSkeleton from '../components/UserListSkeleton.vue'
import { useUserStore } from '../stores/user'
import { withMinDuration } from '../utils/min-delay'

const PAGE_SIZE = 30
const SKELETON_MIN_MS = 320

const route = useRoute()
const router = useRouter()
const user = useUserStore()

const kind = computed(() => (route.name === 'followeds' ? 'followeds' : 'follows'))
const title = computed(() => (kind.value === 'followeds' ? '粉丝' : '关注'))

const users = ref<FollowUser[]>([])
const loading = ref(false)
const loadingMore = ref(false)
const error = ref('')
const more = ref(false)

function avatarOf(u: FollowUser) {
  const url = u.avatarUrl || ''
  return url ? withPicParam(url, 100) : ''
}

function metaOf(u: FollowUser) {
  const bits: string[] = []
  const fans = Number(u.followeds)
  if (Number.isFinite(fans) && fans > 0) {
    bits.push(`${fans.toLocaleString('zh-CN')} 粉丝`)
  }
  const sig = u.signature?.trim()
  if (sig) bits.push(sig)
  return bits.join(' · ')
}

async function fetchPage(offset: number) {
  const uid = user.userId
  if (!uid) throw new Error('请先登录')
  const res =
    kind.value === 'followeds'
      ? await api.userFolloweds(uid, PAGE_SIZE, offset)
      : await api.userFollows(uid, PAGE_SIZE, offset)
  const code = Number(res?.code ?? NaN)
  if (code === 301 || code === 302) {
    throw new Error('登录已失效，请重新登录')
  }
  if (Number.isFinite(code) && code !== 200) {
    throw new Error(res?.msg || res?.message || '加载失败')
  }
  const list = (
    kind.value === 'followeds' ? res?.followeds : res?.follow
  ) as FollowUser[] | undefined
  return {
    list: Array.isArray(list) ? list : [],
    more: Boolean(res?.more),
  }
}

async function loadInitial() {
  users.value = []
  more.value = false
  error.value = ''
  if (!user.isLoggedIn || !user.userId) {
    error.value = '登录后可查看关注与粉丝'
    return
  }
  loading.value = true
  try {
    const page = await withMinDuration(fetchPage(0), SKELETON_MIN_MS)
    users.value = page.list
    more.value = page.more
  } catch (e: any) {
    error.value = e?.message || '加载失败'
  } finally {
    loading.value = false
  }
}

async function loadMore() {
  if (!more.value || loadingMore.value || loading.value) return
  loadingMore.value = true
  error.value = ''
  try {
    const page = await fetchPage(users.value.length)
    users.value = users.value.concat(page.list)
    more.value = page.more
  } catch (e: any) {
    error.value = e?.message || '加载失败'
  } finally {
    loadingMore.value = false
  }
}

watch(
  () => [route.name, user.userId, user.isLoggedIn] as const,
  () => {
    void loadInitial()
  },
  { immediate: true },
)

watch(
  () => user.isLoggedIn,
  (ok) => {
    if (!ok) router.replace('/account')
  },
)
</script>

<template>
  <div>
    <div class="stage-tabs">
      <RouterLink
        to="/account/follows"
        :class="{ active: kind === 'follows' }"
        :aria-current="kind === 'follows' ? 'page' : undefined"
      >
        关注
      </RouterLink>
      <RouterLink
        to="/account/followeds"
        :class="{ active: kind === 'followeds' }"
        :aria-current="kind === 'followeds' ? 'page' : undefined"
      >
        粉丝
      </RouterLink>
      <RouterLink to="/account">账户</RouterLink>
    </div>

    <div class="section-head">
      <h2>{{ title }}</h2>
      <span v-if="loading" class="skel skel-chip" aria-hidden="true" />
      <span v-else>{{ users.length }} 人</span>
    </div>

    <p v-if="error && !loading" class="status-line error">{{ error }}</p>
    <UserListSkeleton v-if="loading" :rows="10" :label="`正在加载${title}`" />
    <p v-else-if="!users.length && !error" class="status-line">
      {{ kind === 'followeds' ? '还没有粉丝' : '还没有关注任何人' }}
    </p>
    <div v-else-if="users.length" class="user-table">
      <div v-for="(u, i) in users" :key="u.userId || i" class="user-row">
        <div class="user-avatar-wrap">
          <img
            v-if="avatarOf(u)"
            class="user-avatar"
            :src="avatarOf(u)"
            alt=""
            width="42"
            height="42"
            loading="lazy"
          />
          <span v-else class="user-avatar-ph" aria-hidden="true">
            <i class="ri-user-line" />
          </span>
        </div>
        <div class="user-meta">
          <strong>{{ u.nickname || `用户 ${u.userId}` }}</strong>
          <small v-if="metaOf(u)">{{ metaOf(u) }}</small>
        </div>
        <span v-if="u.mutual" class="user-tag">互关</span>
      </div>
    </div>

    <div v-if="more && !loading" class="follow-more">
      <button class="pill-btn" type="button" :disabled="loadingMore" @click="loadMore">
        {{ loadingMore ? '加载中…' : '加载更多' }}
      </button>
    </div>
  </div>
</template>

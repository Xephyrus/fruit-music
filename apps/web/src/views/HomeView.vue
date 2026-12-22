<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { api } from '../api/client'
import { toHttpsUrl } from '../api/pic'
import PlaylistGridSkeleton from '../components/PlaylistGridSkeleton.vue'

const lists = ref<any[]>([])
const banners = ref<any[]>([])
const err = ref('')
const loading = ref(true)

const heroCover = computed(() => {
  return toHttpsUrl(banners.value[0]?.imageUrl || lists.value[0]?.picUrl || '')
})

onMounted(async () => {
  loading.value = true
  err.value = ''
  try {
    const [p, b] = await Promise.all([api.personalized(12), api.banner().catch(() => null)])
    lists.value = p?.result || []
    banners.value = b?.banners || []
    if (!lists.value.length) err.value = '暂时没有推荐歌单'
  } catch (e: any) {
    err.value = e?.message || '加载失败'
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <div>
    <div class="stage-tabs">
      <RouterLink class="active" to="/" aria-current="page">首页</RouterLink>
      <RouterLink to="/search">发现</RouterLink>
      <RouterLink to="/account">账户</RouterLink>
    </div>

    <section class="hero-block">
      <div class="hero-copy">
        <h1 class="hero-title">
          <img class="hero-logo" src="/logo.png" alt="" width="48" height="48" />
          Fruit Music
        </h1>
        <p>玻璃面板中的本地听歌台。打开推荐歌单，或直接搜索你想听的旋律。</p>
        <div class="hero-actions">
          <RouterLink class="pill-btn primary" to="/search">
            <i class="ri-search-line" />
            开始搜索
          </RouterLink>
          <RouterLink
            v-if="lists[0]"
            class="pill-btn"
            :to="`/playlist/${lists[0].id}`"
          >
            <i class="ri-play-fill" />
            打开推荐
          </RouterLink>
          <span v-else-if="loading" class="skel skel-pill-btn" aria-hidden="true" />
        </div>
      </div>
      <div class="hero-visual" :aria-busy="loading && !heroCover">
        <img v-if="heroCover" :src="heroCover" alt="" />
        <div v-else-if="loading" class="skel skel-hero-visual" aria-hidden="true" />
      </div>
    </section>

    <div class="section-head">
      <h2>推荐歌单</h2>
      <span v-if="loading" class="skel skel-chip" aria-hidden="true" />
      <span v-else>{{ lists.length }} 个精选</span>
    </div>
    <p v-if="err && !loading" class="status-line error">{{ err }}</p>
    <PlaylistGridSkeleton v-if="loading" :cards="12" label="正在加载推荐歌单" />
    <div v-else-if="lists.length" class="playlist-grid">
      <RouterLink
        v-for="p in lists"
        :key="p.id"
        class="playlist-card"
        :to="`/playlist/${p.id}`"
      >
        <img :src="toHttpsUrl(p.picUrl)" :alt="p.name" loading="lazy" />
        <h3>{{ p.name }}</h3>
      </RouterLink>
    </div>
  </div>
</template>

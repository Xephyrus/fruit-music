<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { api } from '../api/client'
import { toHttpsUrl } from '../api/pic'

const lists = ref<any[]>([])
const banners = ref<any[]>([])
const err = ref('')

const heroCover = computed(() => {
  return toHttpsUrl(banners.value[0]?.imageUrl || lists.value[0]?.picUrl || '')
})

onMounted(async () => {
  try {
    const [p, b] = await Promise.all([api.personalized(12), api.banner().catch(() => null)])
    lists.value = p?.result || []
    banners.value = b?.banners || []
  } catch (e: any) {
    err.value = e?.message || '加载失败'
  }
})

</script>

<template>
  <div>
    <div class="stage-tabs">
      <button class="active" type="button">首页</button>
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
        </div>
      </div>
      <div class="hero-visual">
        <img v-if="heroCover" :src="heroCover" alt="" />
      </div>
    </section>

    <div class="section-head">
      <h2>推荐歌单</h2>
      <span>{{ lists.length }} 个精选</span>
    </div>
    <p v-if="err" class="status-line error">{{ err }}</p>
    <div class="playlist-grid">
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

<script setup lang="ts">
import { RouterLink } from 'vue-router'

defineProps<{ active: string }>()
</script>

<template>
  <nav class="side-rail glass" aria-label="主导航">
    <RouterLink class="logo" to="/" title="Fruit Music">
      <img src="/logo.png" alt="Fruit Music" width="42" height="42" />
    </RouterLink>
    <RouterLink class="rail-btn" :class="{ active: active === 'home' }" to="/" title="首页">
      <i class="ri-home-5-line" />
    </RouterLink>
    <RouterLink
      class="rail-btn"
      :class="{ active: active === 'search' || active === 'explore' }"
      to="/search"
      title="搜索"
    >
      <i class="ri-search-line" />
    </RouterLink>
    <RouterLink class="rail-btn" :class="{ active: active === 'library' }" to="/library" title="收藏">
      <i class="ri-heart-3-line" />
    </RouterLink>
    <RouterLink class="rail-btn" :class="{ active: active === 'history' }" to="/history" title="最近播放">
      <i class="ri-history-line" />
    </RouterLink>
    <div class="rail-spacer" />
    <RouterLink class="rail-btn" :class="{ active: active === 'account' }" to="/account" title="账户">
      <i class="ri-user-3-line" />
    </RouterLink>
  </nav>
</template>

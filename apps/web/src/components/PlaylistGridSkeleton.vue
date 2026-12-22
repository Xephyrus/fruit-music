<script setup lang="ts">
withDefaults(
  defineProps<{
    cards?: number
    label?: string
  }>(),
  { cards: 8, label: '正在加载歌单' },
)
</script>

<template>
  <div
    class="playlist-grid home-skel-grid"
    aria-busy="true"
    :aria-label="label"
  >
    <div v-for="n in cards" :key="n" class="playlist-card skel-card" aria-hidden="true">
      <div class="skel skel-card-cover" />
      <div class="skel skel-card-title" />
      <div class="skel skel-card-sub" />
    </div>
  </div>
</template>

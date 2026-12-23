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
  <!-- Reuse playlist-grid / playlist-card so column breakpoints stay in sync. -->
  <div class="playlist-grid" aria-busy="true" :aria-label="label">
    <div v-for="n in cards" :key="n" class="playlist-card is-skel" aria-hidden="true">
      <div class="skel skel-card-cover" />
      <h3><span class="skel skel-card-title" /></h3>
      <small><span class="skel skel-card-sub" /></small>
    </div>
  </div>
</template>

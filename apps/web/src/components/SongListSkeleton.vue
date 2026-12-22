<script setup lang="ts">
withDefaults(
  defineProps<{
    rows?: number
    label?: string
  }>(),
  { rows: 8, label: '正在加载曲目' },
)
</script>

<template>
  <div
    class="song-table playlist-skel-rows"
    aria-busy="true"
    :aria-label="label"
  >
    <div v-for="n in rows" :key="n" class="song-row skel-row" aria-hidden="true">
      <span class="skel skel-idx" />
      <span class="skel skel-thumb" />
      <span class="skel-meta">
        <span class="skel skel-line" />
        <span class="skel skel-line short" />
      </span>
      <span class="skel skel-dur" />
    </div>
  </div>
</template>

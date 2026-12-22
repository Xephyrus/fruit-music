<script setup lang="ts">
withDefaults(
  defineProps<{
    lines?: number
  }>(),
  { lines: 8 },
)

const widths = ['58%', '72%', '48%', '66%', '54%', '70%', '42%', '62%']
</script>

<template>
  <div class="lyric-skel" aria-busy="true" aria-label="正在加载歌词">
    <div
      v-for="n in lines"
      :key="n"
      class="skel lyric-skel-line"
      :style="{ width: widths[(n - 1) % widths.length] }"
      aria-hidden="true"
    />
  </div>
</template>

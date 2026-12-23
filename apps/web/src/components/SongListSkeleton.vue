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
  <!-- Mirror SongList DOM so .song-row media queries (dur hide, columns) apply. -->
  <div class="song-table" aria-busy="true" :aria-label="label">
    <div v-for="n in rows" :key="n" class="song-row is-skel" aria-hidden="true">
      <span class="idx">
        <span class="skel skel-idx" />
      </span>
      <span class="cover-wrap">
        <span class="skel cover" />
      </span>
      <span class="title">
        <span class="skel skel-line" />
        <span class="skel skel-line short" />
      </span>
      <span class="dur">
        <span class="skel skel-dur" />
      </span>
      <span class="ops" />
    </div>
  </div>
</template>

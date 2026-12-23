<script setup lang="ts">
withDefaults(
  defineProps<{
    rows?: number
    label?: string
  }>(),
  { rows: 4, label: '正在加载动态' },
)
</script>

<template>
  <div class="event-list" aria-busy="true" :aria-label="label">
    <div v-for="n in rows" :key="n" class="event-card is-skel" aria-hidden="true">
      <div class="event-head">
        <span class="skel event-avatar" />
        <div class="event-author">
          <span class="skel skel-line" />
          <span class="skel skel-line short" />
        </div>
      </div>
      <span class="skel event-skel-line wide" />
      <span class="skel event-skel-line mid" />
      <span class="skel event-skel-line wide" />
      <span v-if="n % 3 === 1" class="skel event-skel-media" />
    </div>
  </div>
</template>

<script setup lang="ts">
withDefaults(
  defineProps<{
    rows?: number
    label?: string
  }>(),
  { rows: 10, label: '正在加载用户列表' },
)
</script>

<template>
  <div class="user-table" aria-busy="true" :aria-label="label">
    <div v-for="n in rows" :key="n" class="user-row skel-row" aria-hidden="true">
      <span class="skel skel-avatar" />
      <span class="skel-meta">
        <span class="skel skel-line" />
        <span class="skel skel-line short" />
      </span>
    </div>
  </div>
</template>

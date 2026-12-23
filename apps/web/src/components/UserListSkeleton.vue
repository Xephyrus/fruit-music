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
    <div v-for="n in rows" :key="n" class="user-row is-skel" aria-hidden="true">
      <div class="user-avatar-wrap">
        <span class="skel user-avatar" />
      </div>
      <div class="user-meta">
        <span class="skel skel-line" />
        <span class="skel skel-line short" />
      </div>
    </div>
  </div>
</template>

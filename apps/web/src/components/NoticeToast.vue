<script setup lang="ts">
import { storeToRefs } from 'pinia'
import { useNoticeStore } from '../stores/notice'

const noticeStore = useNoticeStore()
const { notice } = storeToRefs(noticeStore)
</script>

<template>
  <Teleport to="body">
    <Transition name="notice-toast">
      <div
        v-if="notice"
        :key="notice.id"
        class="notice-toast"
        :class="`is-${notice.kind}`"
        :role="notice.kind === 'error' ? 'alert' : 'status'"
        :aria-live="notice.kind === 'error' ? 'assertive' : 'polite'"
        aria-atomic="true"
      >
        <i :class="notice.kind === 'error' ? 'ri-error-warning-line' : 'ri-information-line'" />
        <span>{{ notice.text }}</span>
        <button
          class="icon-btn notice-close"
          type="button"
          aria-label="关闭提示"
          title="关闭提示"
          @click="noticeStore.dismiss(notice.id)"
        >
          <i class="ri-close-line" />
        </button>
      </div>
    </Transition>
  </Teleport>
</template>

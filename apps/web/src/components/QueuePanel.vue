<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { storeToRefs } from 'pinia'
import { artistName } from '../api/client'
import { usePlayerStore } from '../stores/player'
import { trapTabKey } from '../utils/focus-trap'

const player = usePlayerStore()
const { queueOpen, queue, index, playing } = storeToRefs(player)
const panelRoot = ref<HTMLElement | null>(null)
const closeBtn = ref<HTMLButtonElement | null>(null)

function onKeydown(e: KeyboardEvent) {
  if (!queueOpen.value) return
  if (e.key === 'Escape') {
    e.preventDefault()
    player.toggleQueue()
    return
  }
  if (panelRoot.value) trapTabKey(panelRoot.value, e)
}

watch(queueOpen, async (open) => {
  if (open) {
    window.addEventListener('keydown', onKeydown)
    await nextTick()
    closeBtn.value?.focus()
    return
  }
  window.removeEventListener('keydown', onKeydown)
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKeydown)
})
</script>

<template>
  <Transition name="lyric-fade">
    <div
      v-if="queueOpen"
      ref="panelRoot"
      key="queue-panel"
      class="queue-panel"
      role="dialog"
      aria-modal="true"
      aria-label="播放队列"
    >
      <div class="queue-head">
        <div>
          <strong>播放队列</strong>
          <small>{{ queue.length }} 首</small>
        </div>
        <button
          ref="closeBtn"
          class="icon-btn"
          type="button"
          title="关闭队列"
          @click="player.toggleQueue()"
        >
          <i class="ri-close-line" />
        </button>
      </div>

      <div class="queue-scroll">
        <p v-if="!queue.length" class="queue-empty">队列为空</p>
        <div
          v-for="(s, i) in queue"
          :key="`${s.id}-${i}`"
          class="queue-row"
          :class="{ active: i === index }"
        >
          <button class="queue-main" type="button" @click="player.playQueueIndex(i)">
            <span class="queue-idx">
              <i v-if="i === index && playing" class="ri-volume-up-line" />
              <template v-else>{{ i + 1 }}</template>
            </span>
            <span class="queue-meta">
              <strong>{{ s.name }}</strong>
              <small>{{ artistName(s) }}</small>
            </span>
          </button>
          <button
            class="icon-btn"
            type="button"
            title="移出队列"
            @click="player.removeFromQueue(i)"
          >
            <i class="ri-close-line" />
          </button>
        </div>
      </div>
    </div>
  </Transition>
</template>

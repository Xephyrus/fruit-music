<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { storeToRefs } from 'pinia'
import { usePlayerStore } from '../stores/player'
import LyricLinesSkeleton from './LyricLinesSkeleton.vue'
import { trapTabKey } from '../utils/focus-trap'

const player = usePlayerStore()
const {
  lyricsOpen,
  lyricLines,
  lyricLoading,
  lyricError,
  lyricIndex,
  title,
  artist,
  cover,
} = storeToRefs(player)

const panelRoot = ref<HTMLElement | null>(null)
const scroller = ref<HTMLElement | null>(null)
const closeBtn = ref<HTMLButtonElement | null>(null)
const userLockedUntil = ref(0)

function onUserScroll() {
  userLockedUntil.value = Date.now() + 2800
}

function scrollActiveIntoView(smooth = true) {
  if (!scroller.value || lyricIndex.value < 0) return
  if (Date.now() < userLockedUntil.value) return
  const el = scroller.value.querySelector<HTMLElement>(`[data-lyric-i="${lyricIndex.value}"]`)
  if (!el) return
  const top = el.offsetTop - scroller.value.clientHeight / 2 + el.clientHeight / 2
  scroller.value.scrollTo({ top: Math.max(0, top), behavior: smooth ? 'smooth' : 'auto' })
}

function onKeydown(e: KeyboardEvent) {
  if (!lyricsOpen.value) return
  if (e.key === 'Escape') {
    e.preventDefault()
    player.toggleLyrics()
    return
  }
  if (panelRoot.value) trapTabKey(panelRoot.value, e)
}

watch(lyricIndex, async () => {
  await nextTick()
  scrollActiveIntoView(true)
})

watch(lyricsOpen, async (open) => {
  if (open) {
    userLockedUntil.value = 0
    window.addEventListener('keydown', onKeydown)
    await nextTick()
    closeBtn.value?.focus()
    scrollActiveIntoView(false)
    return
  }
  window.removeEventListener('keydown', onKeydown)
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKeydown)
})

function onLineClick(i: number) {
  const line = lyricLines.value[i]
  if (!line) return
  userLockedUntil.value = 0
  player.seekTo(line.time)
}
</script>

<template>
  <Transition name="lyric-fade">
    <div
      v-if="lyricsOpen"
      ref="panelRoot"
      key="lyric-panel"
      class="lyric-panel"
      role="dialog"
      aria-modal="true"
      aria-label="歌词"
    >
      <div class="lyric-head">
        <div class="lyric-now">
          <img v-if="cover" :src="cover" alt="" />
          <div v-else class="ph"><i class="ri-music-2-line" /></div>
          <div>
            <strong>{{ title }}</strong>
            <small>{{ artist }}</small>
          </div>
        </div>
        <button
          ref="closeBtn"
          class="icon-btn"
          type="button"
          title="关闭歌词"
          @click="player.toggleLyrics()"
        >
          <i class="ri-close-line" />
        </button>
      </div>

      <div ref="scroller" class="lyric-scroll" @wheel="onUserScroll" @touchmove="onUserScroll">
        <LyricLinesSkeleton v-if="lyricLoading" />
        <p v-else-if="lyricError" class="lyric-status">{{ lyricError }}</p>
        <p v-else-if="!lyricLines.length" class="lyric-status">暂无歌词</p>
        <template v-else>
          <button
            v-for="(line, i) in lyricLines"
            :key="`${line.time}-${i}`"
            type="button"
            class="lyric-line"
            :class="{ active: i === lyricIndex }"
            :data-lyric-i="i"
            @click="onLineClick(i)"
          >
            <span>{{ line.text }}</span>
            <small v-if="line.translation">{{ line.translation }}</small>
          </button>
        </template>
      </div>
    </div>
  </Transition>
</template>

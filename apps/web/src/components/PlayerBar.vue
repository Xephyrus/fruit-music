<script setup lang="ts">
import { storeToRefs } from 'pinia'
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import PauseCircleIcon from './icons/PauseCircleIcon.vue'
import PlayCircleIcon from './icons/PlayCircleIcon.vue'
import { usePlayerStore } from '../stores/player'

const SEEK_STEP_SEC = 5

const player = usePlayerStore()
const {
  title,
  artist,
  cover,
  playing,
  progress,
  currentTime,
  duration,
  muted,
  volume,
  volumeIcon,
  lastError,
  lyricsOpen,
  queueOpen,
  playModeMeta,
  trialMarkPct,
} = storeToRefs(player)

// Only show while idle — a sticky lastError must not cover a track that is playing.
const needsLogin = computed(
  () => !playing.value && lastError.value.includes('登录'),
)

const volumeOpen = ref(false)
const volumeRoot = ref<HTMLElement | null>(null)
let leaveTimer = 0

/** Desktop mouse: hover opens slider, click mutes. Touch: click toggles slider only. */
function volumeUsesHover() {
  return window.matchMedia('(hover: hover) and (pointer: fine)').matches
}

function closeVolume() {
  if (leaveTimer) {
    window.clearTimeout(leaveTimer)
    leaveTimer = 0
  }
  volumeOpen.value = false
}

function isTypingTarget(el: EventTarget | null): boolean {
  if (!(el instanceof HTMLElement)) return false
  const tag = el.tagName
  if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT') return true
  if (el.isContentEditable) return true
  return Boolean(el.closest('[contenteditable="true"], input, textarea, select'))
}

function onGlobalKeydown(e: KeyboardEvent) {
  if (e.defaultPrevented || e.ctrlKey || e.metaKey || e.altKey) return
  if (isTypingTarget(e.target) || isTypingTarget(document.activeElement)) return
  const key = e.key.length === 1 ? e.key.toLowerCase() : e.key

  // Overlays own Escape / Tab; only allow L/Q to toggle them closed.
  if (lyricsOpen.value || queueOpen.value) {
    if (key === 'l') {
      e.preventDefault()
      player.toggleLyrics()
    } else if (key === 'q') {
      e.preventDefault()
      player.toggleQueue()
    }
    return
  }

  if (e.code === 'Space' || key === ' ') {
    e.preventDefault()
    void player.toggle()
    return
  }
  if (key === 'ArrowLeft') {
    e.preventDefault()
    player.seekTo(currentTime.value - SEEK_STEP_SEC)
    return
  }
  if (key === 'ArrowRight') {
    e.preventDefault()
    player.seekTo(currentTime.value + SEEK_STEP_SEC)
    return
  }
  if (key === 'ArrowUp') {
    e.preventDefault()
    player.setVolume(volume.value + 0.05)
    return
  }
  if (key === 'ArrowDown') {
    e.preventDefault()
    player.setVolume(volume.value - 0.05)
    return
  }
  if (key === 'n') {
    e.preventDefault()
    void player.next()
    return
  }
  if (key === 'p') {
    e.preventDefault()
    void player.prev()
    return
  }
  if (key === 'm') {
    e.preventDefault()
    player.toggleMute()
    return
  }
  if (key === 'l') {
    e.preventDefault()
    player.toggleLyrics()
    return
  }
  if (key === 'q') {
    e.preventDefault()
    player.toggleQueue()
  }
}

function fmt(sec: number) {
  if (!sec || !Number.isFinite(sec)) return '0:00'
  const m = Math.floor(sec / 60)
  const s = Math.floor(sec % 60)
  return `${m}:${String(s).padStart(2, '0')}`
}

const curLabel = computed(() => fmt(currentTime.value))
const durLabel = computed(() => fmt(duration.value))
const volumePct = computed(() =>
  muted.value ? 0 : Math.round(Math.min(1, Math.max(0, volume.value)) * 100),
)

function seekFromClientX(clientX: number, track: HTMLElement) {
  const rect = track.getBoundingClientRect()
  const ratio = Math.min(1, Math.max(0, (clientX - rect.left) / rect.width))
  player.seekRatio(ratio)
}

function onProgressPointer(e: PointerEvent) {
  const track = e.currentTarget as HTMLElement
  track.setPointerCapture(e.pointerId)
  seekFromClientX(e.clientX, track)

  const onMove = (ev: PointerEvent) => seekFromClientX(ev.clientX, track)
  const onUp = () => {
    track.releasePointerCapture(e.pointerId)
    track.removeEventListener('pointermove', onMove)
    track.removeEventListener('pointerup', onUp)
    track.removeEventListener('pointercancel', onUp)
  }
  track.addEventListener('pointermove', onMove)
  track.addEventListener('pointerup', onUp)
  track.addEventListener('pointercancel', onUp)
}

function setVolumeFromClientY(clientY: number, track: HTMLElement) {
  const rect = track.getBoundingClientRect()
  const ratio = 1 - (clientY - rect.top) / rect.height
  player.setVolume(Math.min(1, Math.max(0, ratio)))
}

function onVolumeTrackPointer(e: PointerEvent) {
  const track = e.currentTarget as HTMLElement
  track.setPointerCapture(e.pointerId)
  setVolumeFromClientY(e.clientY, track)

  const onMove = (ev: PointerEvent) => setVolumeFromClientY(ev.clientY, track)
  const onUp = () => {
    track.releasePointerCapture(e.pointerId)
    track.removeEventListener('pointermove', onMove)
    track.removeEventListener('pointerup', onUp)
    track.removeEventListener('pointercancel', onUp)
  }
  track.addEventListener('pointermove', onMove)
  track.addEventListener('pointerup', onUp)
  track.addEventListener('pointercancel', onUp)
}

function openVolume() {
  // Touch browsers synthesize mouseenter before click; ignore or the click would toggle closed.
  if (!volumeUsesHover()) return
  if (leaveTimer) {
    window.clearTimeout(leaveTimer)
    leaveTimer = 0
  }
  volumeOpen.value = true
}

function scheduleCloseVolume() {
  if (!volumeUsesHover()) return
  if (leaveTimer) window.clearTimeout(leaveTimer)
  leaveTimer = window.setTimeout(() => {
    volumeOpen.value = false
    leaveTimer = 0
  }, 180)
}

function onVolumeIconClick(e: MouseEvent) {
  e.stopPropagation()
  if (volumeUsesHover()) {
    player.toggleMute()
    return
  }
  volumeOpen.value = !volumeOpen.value
}

/** Touch: dismiss volume popover when tapping outside. */
function onDocPointerDown(e: PointerEvent) {
  if (!volumeOpen.value || volumeUsesHover()) return
  const root = volumeRoot.value
  if (root && e.target instanceof Node && !root.contains(e.target)) {
    closeVolume()
  }
}

watch([lyricsOpen, queueOpen], ([lyrics, queue]) => {
  if (lyrics || queue) closeVolume()
})

onMounted(() => {
  window.addEventListener('keydown', onGlobalKeydown)
  document.addEventListener('pointerdown', onDocPointerDown, true)
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', onGlobalKeydown)
  document.removeEventListener('pointerdown', onDocPointerDown, true)
  if (leaveTimer) window.clearTimeout(leaveTimer)
})
</script>

<template>
  <footer class="player-dock glass">
    <div class="now-playing">
      <button class="cover-hit" type="button" title="歌词" @click="player.toggleLyrics()">
        <img v-if="cover" :src="cover" alt="" />
        <div v-else class="ph"><i class="ri-music-2-line" /></div>
      </button>
      <div class="meta">
        <strong>{{ title }}</strong>
        <small v-if="needsLogin" class="player-login-hint">
          <span>登录后才能播放</span>
          <span class="player-login-sep" aria-hidden="true">·</span>
          <RouterLink class="player-login-link" to="/account">去登录</RouterLink>
        </small>
        <small v-else>{{ lastError || artist || '选择一首歌开始' }}</small>
      </div>
    </div>

    <div class="player-controls">
      <div class="transport">
        <div class="btns">
          <button class="icon-btn transport-prev" type="button" title="上一首" @click="player.prev()">
            <i class="ri-skip-back-fill" />
          </button>
          <button
            class="play"
            type="button"
            :title="playing ? '暂停（空格）' : '播放（空格）'"
            @click="player.toggle()"
          >
            <PauseCircleIcon v-if="playing" />
            <PlayCircleIcon v-else />
          </button>
          <button class="icon-btn transport-next" type="button" title="下一首" @click="player.next()">
            <i class="ri-skip-forward-fill" />
          </button>
        </div>
      </div>

      <div class="player-tools">
        <button
          class="icon-btn tool-mode"
          type="button"
          :title="playModeMeta.label"
          @click="player.cyclePlayMode()"
        >
          <i :class="playModeMeta.icon" />
        </button>

        <button
          class="icon-btn tool-queue"
          type="button"
          :class="{ on: queueOpen }"
          title="播放队列"
          @click="player.toggleQueue()"
        >
          <i class="ri-play-list-2-line" />
        </button>

        <button
          class="icon-btn tool-lyrics"
          type="button"
          :class="{ on: lyricsOpen }"
          title="歌词"
          @click="player.toggleLyrics()"
        >
          <i class="ri-music-2-line" />
        </button>

        <div
          ref="volumeRoot"
          class="volume-ctl tool-volume"
          :class="{ open: volumeOpen }"
          @mouseenter="openVolume"
          @mouseleave="scheduleCloseVolume"
        >
          <div
            v-show="volumeOpen"
            id="volume-popover"
            class="volume-popover"
            role="slider"
            aria-label="音量"
            :aria-valuenow="volumePct"
            :aria-valuemin="0"
            :aria-valuemax="100"
            :aria-valuetext="`${volumePct}%`"
            title="↑ / ↓ 调节音量"
          >
            <div
              class="volume-track"
              :title="`音量 ${volumePct}%`"
              @pointerdown.prevent.stop="onVolumeTrackPointer"
            >
              <span class="volume-track-bg" aria-hidden="true" />
              <span class="volume-track-fg" aria-hidden="true" :style="{ height: volumePct + '%' }" />
              <b class="volume-thumb" aria-hidden="true" :style="{ bottom: volumePct + '%' }" />
            </div>
          </div>

          <button
            class="icon-btn"
            type="button"
            :title="muted || volume <= 0.001 ? '取消静音' : volumeOpen ? '收起音量' : '音量'"
            :aria-expanded="volumeOpen"
            aria-controls="volume-popover"
            @click="onVolumeIconClick"
          >
            <i :class="volumeIcon" />
          </button>
        </div>
      </div>
    </div>

    <div class="progress-wrap">
      <span>{{ curLabel }}</span>
      <div
        class="progress-track"
        role="slider"
        aria-label="播放进度"
        :aria-valuenow="Math.round(progress)"
        :aria-valuemin="0"
        :aria-valuemax="100"
        :aria-valuetext="`${curLabel} / ${durLabel}`"
        title="← / → 快退快进"
        @pointerdown.prevent="onProgressPointer"
      >
        <i :style="{ width: progress + '%' }" />
        <b
          v-if="trialMarkPct > 0"
          class="progress-trial-mark"
          :style="{ left: trialMarkPct + '%' }"
          title="试听终点"
          aria-hidden="true"
        />
        <b class="progress-thumb" :style="{ left: progress + '%' }" />
      </div>
      <span class="progress-dur">{{ durLabel }}</span>
    </div>
  </footer>
</template>

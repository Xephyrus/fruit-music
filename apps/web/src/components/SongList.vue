<script setup lang="ts">
import { artistName, coverOf, type Song } from '../api/client'
import { usePlayerStore } from '../stores/player'

const props = defineProps<{
  songs: Song[]
  /** Optional per-song resume position in seconds */
  progressMap?: Record<number, number>
  /** Show per-row remove control */
  removable?: boolean
}>()
const emit = defineEmits<{
  play: [song: Song, list: Song[]]
  remove: [song: Song]
}>()
const player = usePlayerStore()

function dur(s: Song) {
  const ms = s.dt || s.duration || 0
  if (!ms) return '--:--'
  const sec = Math.floor(ms / 1000)
  const m = Math.floor(sec / 60)
  const r = sec % 60
  return `${m}:${String(r).padStart(2, '0')}`
}

function progressLabel(s: Song) {
  const sec = props.progressMap?.[s.id] || 0
  if (sec < 4) return ''
  const m = Math.floor(sec / 60)
  const r = Math.floor(sec % 60)
  return `播至 ${m}:${String(r).padStart(2, '0')}`
}

function cover(s: Song) {
  return coverOf(s, 100)
}

function isCurrent(s: Song) {
  return player.current?.id === s.id
}

function onCoverError(e: Event) {
  const img = e.target as HTMLImageElement
  img.removeAttribute('src')
  img.hidden = true
  const wrap = img.parentElement
  const ph = wrap?.querySelector('.cover-ph') as HTMLElement | null
  if (ph) ph.hidden = false
}
</script>

<template>
  <div class="song-table">
    <button
      v-for="(s, i) in songs"
      :key="s.id"
      class="song-row"
      :class="{ 'is-current': isCurrent(s), 'is-playing': isCurrent(s) && player.playing }"
      type="button"
      :aria-current="isCurrent(s) ? 'true' : undefined"
      @click="emit('play', s, songs)"
    >
      <span class="idx">
        <i
          v-if="isCurrent(s)"
          :class="player.playing ? 'ri-volume-up-line' : 'ri-pause-line'"
          :title="player.playing ? '播放中' : '播放器已选中'"
        />
        <template v-else>{{ i + 1 }}</template>
      </span>
      <span class="cover-wrap">
        <img
          v-if="cover(s)"
          class="cover"
          :src="cover(s)"
          alt=""
          loading="lazy"
          @error="onCoverError"
        />
        <span class="cover-ph" :hidden="!!cover(s)">
          <i class="ri-music-2-line" />
        </span>
      </span>
      <span class="title">
        <strong>{{ s.name }}</strong>
        <small>
          {{ artistName(s) }}
          <em v-if="progressLabel(s)" class="prog-tag"> · {{ progressLabel(s) }}</em>
        </small>
      </span>
      <span class="dur">{{ dur(s) }}</span>
      <span class="ops" @click.stop>
        <button class="icon-btn" type="button" title="播放" @click="emit('play', s, songs)">
          <i class="ri-play-circle-line" />
        </button>
        <button
          v-if="removable"
          class="icon-btn"
          type="button"
          title="移除"
          @click="emit('remove', s)"
        >
          <i class="ri-delete-bin-line" />
        </button>
      </span>
    </button>
  </div>
</template>

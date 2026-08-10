<script setup lang="ts">
import { computed } from 'vue'
import SongList from '../components/SongList.vue'
import { useHistoryStore } from '../stores/history'
import { usePlayerStore } from '../stores/player'
import type { Song } from '../api/client'

const history = useHistoryStore()
const player = usePlayerStore()
const error = computed(() => player.lastError)

const songs = computed(() => history.recentPlays.map((p) => history.toSong(p)))
const progressMap = computed(() => {
  const map: Record<number, number> = {}
  for (const p of history.recentPlays) {
    if (p.progress > 3) map[p.id] = p.progress
  }
  return map
})

async function onPlay(song: Song, list: Song[]) {
  try {
    await player.playSong(song, list)
  } catch {
    /* lastError */
  }
}
</script>

<template>
  <div>
    <div class="stage-tabs">
      <button class="active" type="button">最近播放</button>
    </div>

    <div class="section-head">
      <h2>播放记录</h2>
      <button
        v-if="history.recentPlays.length"
        class="text-btn"
        type="button"
        @click="history.clearPlays()"
      >
        清空
      </button>
      <span v-else>本地保存</span>
    </div>

    <p v-if="error" class="status-line error">{{ error }}</p>
    <p v-if="!songs.length" class="status-line">还没有播放记录，去搜一首歌吧</p>
    <SongList v-else :songs="songs" :progress-map="progressMap" @play="onPlay" />
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { api, type Song } from '../api/client'
import SongList from '../components/SongList.vue'
import { usePlayerStore } from '../stores/player'

const route = useRoute()
const player = usePlayerStore()
const title = ref('')
const cover = ref('')
const desc = ref('')
const songs = ref<Song[]>([])
const error = ref('')

onMounted(async () => {
  try {
    const id = String(route.params.id)
    const res = await api.playlistDetail(id)
    const pl = res?.playlist
    title.value = pl?.name || '歌单'
    cover.value = pl?.coverImgUrl || ''
    desc.value = (pl?.description || '').slice(0, 120)
    const trackIds: any[] = pl?.trackIds || []
    const ids = trackIds.slice(0, 50).map((t) => t.id).join(',')
    if (ids) {
      const detail = await api.songDetail(ids)
      songs.value = detail?.songs || []
    } else {
      songs.value = pl?.tracks || []
    }
  } catch (e: any) {
    error.value = e?.message || '加载失败'
  }
})

async function playAll() {
  if (!songs.value.length) return
  try {
    await player.playSong(songs.value[0], songs.value)
  } catch (e: any) {
    error.value = e?.message || '播放失败'
  }
}

async function onPlay(song: Song, list: Song[]) {
  try {
    await player.playSong(song, list)
  } catch (e: any) {
    error.value = e?.message || '播放失败'
  }
}
</script>

<template>
  <div>
    <div class="stage-tabs">
      <button class="active" type="button">Overview</button>
      <button type="button">Tracks</button>
    </div>

    <section class="playlist-hero">
      <img v-if="cover" :src="cover" :alt="title" />
      <div>
        <h1>{{ title }}</h1>
        <p>{{ desc || `共 ${songs.length} 首曲目` }}</p>
        <div class="hero-actions">
          <button class="pill-btn primary" type="button" @click="playAll">
            <i class="ri-play-fill" />
            Play all
          </button>
          <button class="pill-btn" type="button">
            <i class="ri-heart-add-line" />
            收藏
          </button>
        </div>
      </div>
    </section>

    <div class="section-head">
      <h2>曲目列表</h2>
      <span>{{ songs.length }} tracks</span>
    </div>
    <p v-if="error" class="status-line error">{{ error }}</p>
    <SongList :songs="songs" @play="onPlay" />
  </div>
</template>

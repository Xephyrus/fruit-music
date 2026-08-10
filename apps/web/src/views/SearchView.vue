<script setup lang="ts">
import { ref } from 'vue'
import { api, enrichSongsWithDetail, type Song } from '../api/client'
import SongList from '../components/SongList.vue'
import { usePlayerStore } from '../stores/player'
import { useHistoryStore } from '../stores/history'

const keywords = ref('')
const songs = ref<Song[]>([])
const loading = ref(false)
const error = ref('')
const player = usePlayerStore()
const history = useHistoryStore()

async function doSearch(term?: string) {
  const q = (term ?? keywords.value).trim()
  if (!q) return
  keywords.value = q
  loading.value = true
  error.value = ''
  try {
    history.addSearch(q)
    const res = await api.search(q)
    const raw = (res?.result?.songs || []) as Song[]
    songs.value = await enrichSongsWithDetail(raw)
  } catch (e: any) {
    error.value = e?.message || '搜索失败'
  } finally {
    loading.value = false
  }
}

async function onPlay(song: Song, list: Song[]) {
  try {
    await player.playSong(song, list)
    error.value = ''
  } catch (e: any) {
    error.value = e?.message || player.lastError || '播放失败'
  }
}
</script>

<template>
  <div>
    <div class="stage-tabs">
      <button class="active" type="button">搜索</button>
    </div>

    <form class="search-bar" role="search" @submit.prevent="doSearch()">
      <i class="ri-search-2-line" aria-hidden="true" />
      <label class="sr-only" for="search-keywords">搜索</label>
      <input
        id="search-keywords"
        name="keywords"
        type="search"
        v-model="keywords"
        placeholder="搜索歌曲、艺人或专辑"
        autocomplete="off"
        autofocus
      />
      <button type="submit" title="搜索">
        <i class="ri-arrow-right-line" />
      </button>
    </form>

    <div v-if="history.recentSearches.length" class="history-block">
      <div class="section-head">
        <h2>搜索记录</h2>
        <button class="text-btn" type="button" @click="history.clearSearches()">清空</button>
      </div>
      <div class="chip-row">
        <button
          v-for="item in history.recentSearches"
          :key="item.keyword + item.at"
          class="history-chip"
          type="button"
          @click="doSearch(item.keyword)"
        >
          <i class="ri-history-line" />
          <span>{{ item.keyword }}</span>
          <i
            class="ri-close-line chip-x"
            title="删除"
            @click.stop="history.removeSearch(item.keyword)"
          />
        </button>
      </div>
    </div>

    <div class="section-head">
      <h2>搜索结果</h2>
      <span v-if="songs.length">{{ songs.length }} 首</span>
    </div>
    <p v-if="loading" class="status-line">搜索中…</p>
    <p v-if="error" class="status-line error">{{ error }}</p>
    <p v-if="!loading && !songs.length && !error" class="status-line">输入关键词开始搜索</p>
    <SongList :songs="songs" @play="onPlay" />
  </div>
</template>

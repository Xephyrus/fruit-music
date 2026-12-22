<script setup lang="ts">
import { ref } from 'vue'
import { api, enrichSongsWithDetail, type Song } from '../api/client'
import SongList from '../components/SongList.vue'
import SongListSkeleton from '../components/SongListSkeleton.vue'
import { usePlayerStore } from '../stores/player'
import { useHistoryStore } from '../stores/history'

const keywords = ref('')
const songs = ref<Song[]>([])
const loading = ref(false)
const error = ref('')
const searched = ref(false)
const player = usePlayerStore()
const history = useHistoryStore()
let searchReq = 0

async function doSearch(term?: string) {
  const q = (term ?? keywords.value).trim()
  if (!q) return
  keywords.value = q
  const req = ++searchReq
  loading.value = true
  error.value = ''
  searched.value = true
  try {
    history.addSearch(q)
    const res = await api.search(q)
    if (req !== searchReq) return
    const raw = (res?.result?.songs || []) as Song[]
    songs.value = await enrichSongsWithDetail(raw)
    if (req !== searchReq) return
  } catch (e: any) {
    if (req !== searchReq) return
    error.value = e?.message || '搜索失败'
    songs.value = []
  } finally {
    if (req === searchReq) loading.value = false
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

function removeChip(keyword: string, e: Event) {
  e.preventDefault()
  e.stopPropagation()
  history.removeSearch(keyword)
}
</script>

<template>
  <div>
    <div class="stage-tabs">
      <button class="stage-heading" type="button">搜索</button>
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
        <div
          v-for="item in history.recentSearches"
          :key="item.keyword + item.at"
          class="history-chip"
        >
          <button class="history-chip-main" type="button" @click="doSearch(item.keyword)">
            <i class="ri-history-line" />
            <span>{{ item.keyword }}</span>
          </button>
          <button
            class="history-chip-x"
            type="button"
            title="删除"
            :aria-label="`删除搜索 ${item.keyword}`"
            @click="removeChip(item.keyword, $event)"
          >
            <i class="ri-close-line" />
          </button>
        </div>
      </div>
    </div>

    <div class="section-head">
      <h2>搜索结果</h2>
      <span v-if="loading" class="skel skel-chip" aria-hidden="true" />
      <span v-else-if="songs.length">{{ songs.length }} 首</span>
    </div>
    <p v-if="error && !loading" class="status-line error">{{ error }}</p>
    <SongListSkeleton v-if="loading" :rows="8" label="正在搜索" />
    <template v-else>
      <p v-if="searched && !songs.length" class="status-line">没有找到相关歌曲</p>
      <p v-else-if="!searched" class="status-line">输入关键词开始搜索</p>
      <SongList v-if="songs.length" :songs="songs" @play="onPlay" />
    </template>
  </div>
</template>

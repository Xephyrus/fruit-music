<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { RouterView } from 'vue-router'
import SideRail from './components/SideRail.vue'
import TopChrome from './components/TopChrome.vue'
import PlayerBar from './components/PlayerBar.vue'
import LyricPanel from './components/LyricPanel.vue'
import QueuePanel from './components/QueuePanel.vue'
import NoticeToast from './components/NoticeToast.vue'
import { useUserStore } from './stores/user'
import { usePlayerStore } from './stores/player'

const user = useUserStore()
const player = usePlayerStore()
const router = useRouter()

const routeHint = computed(() => {
  const path = router.currentRoute.value.path
  if (path.startsWith('/search')) return 'search'
  if (path.startsWith('/library')) return 'library'
  if (path.startsWith('/history')) return 'history'
  if (path.startsWith('/account') || path.startsWith('/login')) return 'account'
  if (path.startsWith('/playlist')) return 'library'
  return 'home'
})

onMounted(() => {
  // Store already hydrates on create; keep call for HMR / late mount
  player.restoreSession()
  void user.refreshStatus()
})
</script>

<template>
  <div class="app-root">
    <div class="bg-scene" aria-hidden="true" />
    <div class="shell">
      <SideRail :active="routeHint" />
      <TopChrome />
      <main class="main-stage glass">
        <div class="stage-scroll">
          <RouterView />
        </div>
        <LyricPanel />
        <QueuePanel />
      </main>
      <PlayerBar />
    </div>
    <NoticeToast />
  </div>
</template>

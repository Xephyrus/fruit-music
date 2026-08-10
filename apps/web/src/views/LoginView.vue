<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { useUserStore } from '../stores/user'

const user = useUserStore()
const timer = ref<number | null>(null)
const error = ref('')

function stopPolling() {
  if (timer.value) {
    clearInterval(timer.value)
    timer.value = null
  }
}

async function refreshQr() {
  if (user.isLoggedIn) return
  error.value = ''
  try {
    await user.startQrLogin()
  } catch (e: any) {
    error.value = e?.message || '二维码获取失败'
  }
}

async function startPolling() {
  stopPolling()
  if (user.isLoggedIn) return
  timer.value = window.setInterval(async () => {
    if (user.isLoggedIn) {
      stopPolling()
      user.clearQr()
      return
    }
    const code = await user.pollQr()
    if (code === 800) await refreshQr()
    if (code === 803) {
      stopPolling()
      user.clearQr()
    }
  }, 2000)
}

async function onLogout() {
  stopPolling()
  await user.logout()
  await refreshQr()
  await startPolling()
}

onMounted(async () => {
  await user.refreshStatus()
  if (user.isLoggedIn) {
    user.clearQr()
    return
  }
  await refreshQr()
  await startPolling()
})

onUnmounted(() => {
  stopPolling()
})
</script>

<template>
  <div>
    <div class="stage-tabs">
      <button class="active" type="button">Account</button>
    </div>

    <div class="login-panel glass">
      <h1>Fruit Music</h1>
      <template v-if="user.isLoggedIn">
        <p style="color:var(--ink);font-weight:600;margin:0.4rem 0">{{ user.displayName }}</p>
        <p>已登录，可收藏与同步听歌偏好</p>
        <button class="pill-btn" type="button" style="margin-top:1rem" @click="onLogout">
          <i class="ri-logout-box-r-line" />
          退出登录
        </button>
      </template>
      <template v-else>
        <img v-if="user.qrimg" :src="user.qrimg" alt="login qr" />
        <p>{{ user.qrMessage || '准备二维码…' }}</p>
        <button class="pill-btn primary" type="button" style="margin-top:0.8rem" @click="refreshQr">
          <i class="ri-refresh-line" />
          刷新二维码
        </button>
      </template>
      <p v-if="error" class="status-line error">{{ error }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'
import { RouterLink } from 'vue-router'
import LoginIcon from './icons/LoginIcon.vue'
import { useUserStore } from '../stores/user'

const router = useRouter()
const user = useUserStore()

function goBack() {
  if (window.history.length > 1) router.back()
  else router.push('/')
}
function goForward() {
  router.forward()
}
function refresh() {
  window.location.reload()
}
</script>

<template>
  <header class="top-chrome glass">
    <div class="chrome-nav">
      <button class="icon-btn chrome-nav-dir" type="button" title="后退" @click="goBack">
        <i class="ri-arrow-left-s-line" />
      </button>
      <button class="icon-btn chrome-nav-dir" type="button" title="前进" @click="goForward">
        <i class="ri-arrow-right-s-line" />
      </button>
      <button class="icon-btn" type="button" title="刷新" @click="refresh">
        <i class="ri-refresh-line" />
      </button>
    </div>

    <div class="chrome-brand">
      <img class="brand-mark" src="/logo.png" alt="" width="22" height="22" />
      <strong>Fruit Music</strong>
      <span>· 本地听歌</span>
    </div>

    <div class="chrome-actions">
      <RouterLink
        v-if="user.isLoggedIn"
        class="user-chip"
        to="/account"
        :title="user.displayName"
      >
        <img
          v-if="user.avatarUrl"
          class="user-chip-avatar"
          :src="user.avatarUrl"
          alt=""
          width="22"
          height="22"
        />
        <i v-else class="ri-user-smile-line" />
        <em>{{ user.displayName }}</em>
      </RouterLink>
      <RouterLink v-else class="user-chip" to="/account" title="登录">
        <LoginIcon />
        <em>登录</em>
      </RouterLink>
    </div>
  </header>
</template>

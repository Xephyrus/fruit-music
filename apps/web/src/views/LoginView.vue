<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useUserStore } from '../stores/user'

const user = useUserStore()
const phone = ref('')
const captcha = ref('')
const error = ref('')
const info = ref('')
const sending = ref(false)
const loggingIn = ref(false)
const cooldown = ref(0)
let cooldownTimer: number | null = null

const metaBits = computed(() => {
  const bits: string[] = []
  if (user.userId) bits.push(`UID ${user.userId}`)
  if (user.genderLabel) bits.push(user.genderLabel)
  if (user.level != null && Number.isFinite(user.level)) bits.push(`Lv.${user.level}`)
  return bits
})

const extraBits = computed(() => {
  const bits: string[] = []
  if (user.listenSongs != null && Number.isFinite(user.listenSongs)) {
    bits.push(`听歌 ${user.listenSongs.toLocaleString('zh-CN')} 首`)
  }
  if (user.createDays != null && Number.isFinite(user.createDays)) {
    bits.push(`村龄 ${user.createDays} 天`)
  }
  if (user.vipLabel) bits.push(user.vipLabel)
  return bits
})

function clearCooldown() {
  if (cooldownTimer) {
    clearInterval(cooldownTimer)
    cooldownTimer = null
  }
  cooldown.value = 0
}

function startCooldown(seconds = 60) {
  clearCooldown()
  cooldown.value = seconds
  cooldownTimer = window.setInterval(() => {
    cooldown.value -= 1
    if (cooldown.value <= 0) clearCooldown()
  }, 1000)
}

async function onSendCaptcha() {
  error.value = ''
  info.value = ''
  if (sending.value || cooldown.value > 0) return
  sending.value = true
  try {
    await user.sendCaptcha(phone.value)
    info.value = '验证码已发送，请查收短信'
    startCooldown(60)
  } catch (e: any) {
    error.value = e?.message || '验证码发送失败'
  } finally {
    sending.value = false
  }
}

async function onLogin() {
  error.value = ''
  info.value = ''
  if (loggingIn.value) return
  loggingIn.value = true
  try {
    await user.loginWithCaptcha(phone.value, captcha.value)
    info.value = ''
    captcha.value = ''
  } catch (e: any) {
    error.value = e?.message || '登录失败'
  } finally {
    loggingIn.value = false
  }
}

async function onLogout() {
  error.value = ''
  info.value = ''
  await user.logout()
}

onMounted(async () => {
  await user.refreshStatus()
})

onUnmounted(() => {
  clearCooldown()
})
</script>

<template>
  <div>
    <div class="stage-tabs">
      <button class="stage-heading" type="button">账户</button>
    </div>

    <div class="login-panel glass" :class="{ 'is-profile': user.isLoggedIn }">
      <template v-if="user.isLoggedIn">
        <div class="profile-head">
          <img
            v-if="user.avatarUrl"
            class="login-avatar"
            :src="user.avatarUrl"
            alt=""
            width="64"
            height="64"
          />
          <div class="profile-head-text">
            <div class="profile-name-row">
              <h2 class="login-name">{{ user.displayName }}</h2>
              <span v-if="user.vipLabel" class="profile-badge">{{ user.vipLabel }}</span>
            </div>
            <p v-if="metaBits.length" class="profile-meta">{{ metaBits.join(' · ') }}</p>
          </div>
        </div>

        <p v-if="user.signature" class="profile-signature">{{ user.signature }}</p>
        <p v-else class="profile-signature is-empty">暂无个人签名</p>

        <div class="profile-stats" aria-label="账号数据">
          <div v-for="item in user.stats" :key="item.key" class="profile-stat">
            <strong>{{ item.value }}</strong>
            <span>{{ item.label }}</span>
          </div>
        </div>

        <p v-if="extraBits.length" class="profile-extra">{{ extraBits.join(' · ') }}</p>
        <p v-else-if="user.detailLoading" class="profile-extra">正在同步资料…</p>

        <button class="pill-btn profile-logout" type="button" @click="onLogout">
          <i class="ri-logout-box-r-line" />
          退出登录
        </button>
      </template>
      <template v-else>
        <h1>Fruit Music</h1>
        <p class="login-hint">使用手机号验证码登录网易云账号</p>
        <form class="login-form" @submit.prevent="onLogin">
          <label class="login-field" for="login-phone">
            <span>手机号</span>
            <input
              id="login-phone"
              name="phone"
              v-model="phone"
              type="tel"
              inputmode="numeric"
              maxlength="11"
              autocomplete="tel"
              placeholder="11 位手机号"
            />
          </label>
          <div class="login-field">
            <label for="login-captcha">验证码</label>
            <div class="login-captcha-row">
              <input
                id="login-captcha"
                name="captcha"
                v-model="captcha"
                type="text"
                inputmode="numeric"
                maxlength="8"
                autocomplete="one-time-code"
                placeholder="短信验证码"
              />
              <button
                class="pill-btn"
                type="button"
                :disabled="sending || cooldown > 0"
                @click="onSendCaptcha"
              >
                {{ cooldown > 0 ? `${cooldown}s` : sending ? '发送中…' : '获取验证码' }}
              </button>
            </div>
          </div>
          <button class="pill-btn primary login-submit" type="submit" :disabled="loggingIn">
            <i class="ri-login-box-line" />
            {{ loggingIn ? '登录中…' : '登录' }}
          </button>
        </form>
        <p v-if="info" class="status-line">{{ info }}</p>
      </template>
      <p v-if="error" class="status-line error">{{ error }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import LoginIcon from '../components/icons/LoginIcon.vue'
import LogoutIcon from '../components/icons/LogoutIcon.vue'
import { useUserStore } from '../stores/user'

const PHONE_RE = /^1[3-9]\d{9}$/
const CAPTCHA_RE = /^\d{4,8}$/

const user = useUserStore()
const phone = ref('')
const captcha = ref('')
const error = ref('')
const info = ref('')
const phoneTouched = ref(false)
const captchaTouched = ref(false)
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

const phoneValid = computed(() => PHONE_RE.test(phone.value))
const captchaValid = computed(() => CAPTCHA_RE.test(captcha.value))

const phoneError = computed(() => {
  if (!phoneTouched.value) return ''
  if (!phone.value) return '请输入手机号'
  if (!/^\d+$/.test(phone.value)) return '手机号仅支持数字'
  if (phone.value.length < 11) return '请输入 11 位手机号'
  if (!phoneValid.value) return '请输入有效的大陆手机号'
  return ''
})

const captchaError = computed(() => {
  if (!captchaTouched.value) return ''
  if (!captcha.value) return '请输入验证码'
  if (!/^\d+$/.test(captcha.value)) return '验证码仅支持数字'
  if (!captchaValid.value) return '请输入 4–8 位数字验证码'
  return ''
})

const canSendCaptcha = computed(
  () => phoneValid.value && !sending.value && cooldown.value <= 0,
)
const canSubmit = computed(
  () => phoneValid.value && captchaValid.value && !loggingIn.value,
)

/** Only link stats that have a real destination in the app. */
function statTo(key: string): string | null {
  if (key === 'follows') return '/account/follows'
  if (key === 'followeds') return '/account/followeds'
  if (key === 'event') return '/account/events'
  if (key === 'playlist') return '/library'
  return null
}


function digitsOnly(value: string, maxLen: number) {
  return value.replace(/\D/g, '').slice(0, maxLen)
}

function onPhoneInput(e: Event) {
  const el = e.target as HTMLInputElement
  phone.value = digitsOnly(el.value, 11)
  if (el.value !== phone.value) el.value = phone.value
}

function onCaptchaInput(e: Event) {
  const el = e.target as HTMLInputElement
  captcha.value = digitsOnly(el.value, 8)
  if (el.value !== captcha.value) el.value = captcha.value
}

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
  phoneTouched.value = true
  if (!phoneValid.value) {
    error.value = phoneError.value || '请输入有效的大陆手机号'
    return
  }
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
  phoneTouched.value = true
  captchaTouched.value = true
  if (!phoneValid.value || !captchaValid.value) {
    error.value =
      phoneError.value || captchaError.value || '请检查手机号与验证码格式'
    return
  }
  if (loggingIn.value) return
  loggingIn.value = true
  try {
    await user.loginWithCaptcha(phone.value, captcha.value)
    info.value = ''
    captcha.value = ''
    captchaTouched.value = false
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
          <template v-for="item in user.stats" :key="item.key">
            <RouterLink
              v-if="statTo(item.key)"
              class="profile-stat is-link"
              :to="statTo(item.key)!"
            >
              <strong>{{ item.value }}</strong>
              <span>{{ item.label }}</span>
            </RouterLink>
            <div v-else class="profile-stat">
              <strong>{{ item.value }}</strong>
              <span>{{ item.label }}</span>
            </div>
          </template>
        </div>

        <p v-if="extraBits.length" class="profile-extra">{{ extraBits.join(' · ') }}</p>
        <p v-else-if="user.detailLoading" class="profile-extra">正在同步资料…</p>

        <button class="pill-btn profile-logout" type="button" @click="onLogout">
          <LogoutIcon />
          退出登录
        </button>
      </template>
      <template v-else>
        <h1>Fruit Music</h1>
        <p class="login-hint">使用手机号验证码登录网易云账号</p>
        <form class="login-form" novalidate @submit.prevent="onLogin">
          <div class="login-field" :class="{ 'is-invalid': phoneError }">
            <label for="login-phone">手机号</label>
            <input
              id="login-phone"
              name="phone"
              :value="phone"
              type="tel"
              inputmode="numeric"
              pattern="[0-9]*"
              maxlength="11"
              autocomplete="tel"
              placeholder="11 位手机号"
              :aria-invalid="phoneError ? 'true' : 'false'"
              aria-describedby="login-phone-error"
              @input="onPhoneInput"
              @blur="phoneTouched = true"
            />
            <p v-if="phoneError" id="login-phone-error" class="login-field-error">
              {{ phoneError }}
            </p>
          </div>
          <div class="login-field" :class="{ 'is-invalid': captchaError }">
            <label for="login-captcha">验证码</label>
            <div class="login-captcha-row">
              <input
                id="login-captcha"
                name="captcha"
                :value="captcha"
                type="text"
                inputmode="numeric"
                pattern="[0-9]*"
                maxlength="8"
                autocomplete="one-time-code"
                placeholder="短信验证码"
                :aria-invalid="captchaError ? 'true' : 'false'"
                aria-describedby="login-captcha-error"
                @input="onCaptchaInput"
                @blur="captchaTouched = true"
              />
              <button
                class="pill-btn"
                type="button"
                :disabled="!canSendCaptcha"
                @click="onSendCaptcha"
              >
                {{ cooldown > 0 ? `${cooldown}s` : sending ? '发送中…' : '获取验证码' }}
              </button>
            </div>
            <p v-if="captchaError" id="login-captcha-error" class="login-field-error">
              {{ captchaError }}
            </p>
          </div>
          <button class="pill-btn primary login-submit" type="submit" :disabled="!canSubmit">
            <LoginIcon />
            {{ loggingIn ? '登录中…' : '登录' }}
          </button>
        </form>
        <p v-if="info" class="status-line">{{ info }}</p>
      </template>
      <p v-if="error" class="status-line error">{{ error }}</p>
    </div>
  </div>
</template>

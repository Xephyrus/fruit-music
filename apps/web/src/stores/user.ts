import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { api } from '../api/client'

export const useUserStore = defineStore('user', () => {
  const profile = ref<any>(null)
  const account = ref<any>(null)
  const qrimg = ref('')
  const qrKey = ref('')
  const qrMessage = ref('')

  const isLoggedIn = computed(() => !!(profile.value || account.value))
  const displayName = computed(() => {
    return (
      profile.value?.nickname ||
      profile.value?.name ||
      account.value?.userName ||
      account.value?.id ||
      profile.value?.userId ||
      profile.value?.id ||
      ''
    )
  })

  async function refreshStatus() {
    const res = await api.loginStatus()
    const payload = res?.data?.data ?? res?.data ?? res
    const nextProfile = payload?.profile ?? null
    const nextAccount = payload?.account ?? null
    // Some responses only nest under data once
    profile.value = nextProfile
    account.value = nextAccount
    if (!profile.value && !account.value && payload?.userId) {
      account.value = payload
    }
    return profile.value || account.value
  }

  function clearQr() {
    qrimg.value = ''
    qrKey.value = ''
    qrMessage.value = ''
  }

  async function startQrLogin() {
    const keyRes = await api.loginQrKey()
    const key = keyRes?.data?.unikey || keyRes?.unikey || keyRes?.data?.data?.unikey
    if (!key) throw new Error('无法获取二维码 key')
    qrKey.value = key
    const create = await api.loginQrCreate(key, true)
    const qrurl = create?.data?.qrurl || `https://music.163.com/login?codekey=${key}`
    qrimg.value =
      create?.data?.qrimg ||
      `https://api.qrserver.com/v1/create-qr-code/?size=220x220&data=${encodeURIComponent(qrurl)}`
    qrMessage.value = '请使用网易云 App 扫码'
    return key
  }

  async function pollQr() {
    if (!qrKey.value) return null
    const res = await api.loginQrCheck(qrKey.value)
    const code = res?.code ?? res?.data?.code
    if (code === 800) qrMessage.value = '二维码过期，请刷新'
    if (code === 801) qrMessage.value = '等待扫码'
    if (code === 802) qrMessage.value = '待确认'
    if (code === 803) {
      qrMessage.value = '登录成功'
      clearQr()
      await refreshStatus()
    }
    return code
  }

  async function logout() {
    try {
      await api.logout()
    } catch {
      /* ignore */
    }
    profile.value = null
    account.value = null
    clearQr()
  }

  return {
    profile,
    account,
    qrimg,
    qrKey,
    qrMessage,
    isLoggedIn,
    displayName,
    refreshStatus,
    startQrLogin,
    pollQr,
    clearQr,
    logout,
  }
})

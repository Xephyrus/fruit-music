import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { api, clearStoredCookie, setStoredCookie } from '../api/client'
import { toHttpsUrl } from '../api/pic'

/** NetEase anonymous sessions use userName like `1000_<hex>`. */
function isAnonymousAccount(account: any): boolean {
  if (!account) return false
  if (account.anonimousUser === true) return true
  const userName = String(account.userName ?? '')
  return /^1000_[0-9A-Fa-f]{16,}$/i.test(userName)
}

function looksTechnicalName(name: string): boolean {
  if (!name) return true
  if (/^1000_[0-9A-Fa-f]{16,}$/i.test(name)) return true
  if (/^[0-9A-Fa-f_-]{28,}$/i.test(name)) return true
  return false
}

function pickCookie(payload: any): string {
  const raw = payload?.cookie ?? payload?.data?.cookie ?? ''
  if (typeof raw === 'string') return raw.trim()
  if (Array.isArray(raw)) return raw.filter((x) => typeof x === 'string').join('; ')
  return ''
}

function apiMessage(res: any, fallback: string) {
  return (
    res?.msg ||
    res?.message ||
    res?.data?.msg ||
    res?.data?.message ||
    fallback
  )
}

function formatCount(n: unknown) {
  const v = Number(n)
  if (!Number.isFinite(v) || v < 0) return '—'
  if (v >= 10000) return `${(v / 10000).toFixed(v >= 100000 ? 0 : 1).replace(/\.0$/, '')}万`
  return String(Math.floor(v))
}

export const useUserStore = defineStore('user', () => {
  const profile = ref<any>(null)
  const account = ref<any>(null)
  const detail = ref<any>(null)
  const levelInfo = ref<any>(null)
  const subcount = ref<any>(null)
  const detailLoading = ref(false)

  const userId = computed(() => {
    const id = profile.value?.userId ?? account.value?.id
    return typeof id === 'number' && id > 0 ? id : null
  })

  const isLoggedIn = computed(() => {
    if (isAnonymousAccount(account.value)) return false
    if (profile.value?.nickname) return true
    if (typeof profile.value?.userId === 'number' && profile.value.userId > 0) return true
    return typeof account.value?.id === 'number' && account.value.id > 0
  })

  const displayName = computed(() => {
    const nick = String(profile.value?.nickname ?? '').trim()
    if (nick && !looksTechnicalName(nick)) return nick
    if (!isLoggedIn.value) return ''
    return '网易云用户'
  })

  const avatarUrl = computed(() => {
    const url = String(profile.value?.avatarUrl ?? '').trim()
    return toHttpsUrl(url)
  })

  const signature = computed(() => String(profile.value?.signature ?? '').trim())

  const genderLabel = computed(() => {
    const g = Number(profile.value?.gender)
    if (g === 1) return '男'
    if (g === 2) return '女'
    return ''
  })

  const vipLabel = computed(() => {
    const vip = Number(profile.value?.vipType ?? account.value?.vipType ?? 0)
    if (vip > 0) return 'VIP'
    return ''
  })

  const level = computed(() => {
    const fromLevel = levelInfo.value?.level ?? levelInfo.value?.data?.level
    if (fromLevel != null) return Number(fromLevel)
    if (detail.value?.level != null) return Number(detail.value.level)
    return null
  })

  const listenSongs = computed(() => {
    const n = detail.value?.listenSongs
    return n == null ? null : Number(n)
  })

  const createDays = computed(() => {
    const t = Number(profile.value?.createTime || detail.value?.createDays)
    if (detail.value?.createDays != null && Number.isFinite(Number(detail.value.createDays))) {
      return Number(detail.value.createDays)
    }
    if (!Number.isFinite(t) || t <= 0) return null
    // createTime is ms timestamp when from profile
    if (t > 1e11) {
      return Math.max(0, Math.floor((Date.now() - t) / 86400000))
    }
    return Math.floor(t)
  })

  const stats = computed(() => {
    const p = profile.value || {}
    const s = subcount.value || {}
    return [
      { key: 'follows', label: '关注', value: formatCount(p.follows ?? s.artistCount) },
      { key: 'followeds', label: '粉丝', value: formatCount(p.followeds) },
      { key: 'event', label: '动态', value: formatCount(p.eventCount) },
      {
        key: 'playlist',
        label: '歌单',
        value: formatCount(
          p.playlistCount ??
            (Number(s.createdPlaylistCount) || 0) + (Number(s.subPlaylistCount) || 0),
        ),
      },
    ]
  })

  function clearProfileState() {
    profile.value = null
    account.value = null
    detail.value = null
    levelInfo.value = null
    subcount.value = null
  }

  async function loadExtraProfile() {
    const uid = userId.value
    if (!uid) return
    detailLoading.value = true
    try {
      const [detailRes, levelRes, subRes] = await Promise.allSettled([
        api.userDetail(uid),
        api.userLevel(),
        api.userSubcount(),
      ])

      if (detailRes.status === 'fulfilled') {
        const body = detailRes.value
        detail.value = body
        if (body?.profile) {
          profile.value = { ...profile.value, ...body.profile }
        }
      }
      if (levelRes.status === 'fulfilled') {
        levelInfo.value = levelRes.value?.data ?? levelRes.value
      }
      if (subRes.status === 'fulfilled') {
        subcount.value = subRes.value
      }
    } finally {
      detailLoading.value = false
    }
  }

  async function refreshStatus() {
    const res = await api.loginStatus()
    const payload = res?.data?.data ?? res?.data ?? res
    let nextProfile = payload?.profile ?? null
    let nextAccount = payload?.account ?? null

    // Anonymous MUSIC_A / visitor sessions must not look "logged in".
    if (isAnonymousAccount(nextAccount)) {
      clearProfileState()
      return null
    }
    if (!nextProfile && !nextAccount && payload?.userId) {
      nextAccount = payload
    }

    // Cellphone login often returns profile at the top level.
    if (!nextProfile && payload?.nickname) {
      nextProfile = payload
    }
    if (!nextAccount && typeof payload?.id === 'number') {
      nextAccount = payload?.account ?? { id: payload.id }
    }

    profile.value = nextProfile
    account.value = nextAccount

    if (isLoggedIn.value) {
      void loadExtraProfile()
      return profile.value || account.value
    }

    detail.value = null
    levelInfo.value = null
    subcount.value = null
    return null
  }

  async function sendCaptcha(phone: string, countrycode = '86') {
    const trimmed = phone.trim()
    if (!/^1[3-9]\d{9}$/.test(trimmed)) {
      throw new Error('请输入有效的大陆手机号')
    }
    const res = await api.captchaSent(trimmed, Number(countrycode) || 86)
    const code = Number(res?.code ?? res?.data?.code ?? NaN)
    if (code !== 200) {
      throw new Error(apiMessage(res, '验证码发送失败'))
    }
    return res
  }

  async function loginWithCaptcha(phone: string, captcha: string, countrycode = '86') {
    const trimmedPhone = phone.trim()
    const trimmedCaptcha = captcha.trim()
    if (!/^1[3-9]\d{9}$/.test(trimmedPhone)) {
      throw new Error('请输入有效的大陆手机号')
    }
    if (!/^\d{4,8}$/.test(trimmedCaptcha)) {
      throw new Error('请输入 4–8 位数字验证码')
    }
    const res = await api.loginCellphone({
      phone: trimmedPhone,
      captcha: trimmedCaptcha,
      countrycode,
    })
    const code = Number(res?.code ?? res?.data?.code ?? NaN)
    if (code !== 200) {
      throw new Error(apiMessage(res, '登录失败'))
    }

    const cookie = pickCookie(res)
    if (cookie) setStoredCookie(cookie)

    // Prefer profile from login response when present.
    const body = res?.data ?? res
    if (body?.profile) profile.value = body.profile
    if (body?.account) account.value = body.account

    const ok = await refreshStatus()
    if (!ok && !(profile.value || account.value)) {
      throw new Error('登录成功，但资料同步失败，请刷新页面')
    }
    return res
  }

  async function logout() {
    try {
      await api.logout()
    } catch {
      /* ignore */
    }
    clearStoredCookie()
    clearProfileState()
  }

  return {
    profile,
    account,
    detail,
    levelInfo,
    subcount,
    detailLoading,
    userId,
    isLoggedIn,
    displayName,
    avatarUrl,
    signature,
    genderLabel,
    vipLabel,
    level,
    listenSongs,
    createDays,
    stats,
    refreshStatus,
    loadExtraProfile,
    sendCaptcha,
    loginWithCaptcha,
    logout,
  }
})

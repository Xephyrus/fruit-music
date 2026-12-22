import { defineStore } from 'pinia'
import { ref } from 'vue'

export type NoticeKind = 'info' | 'error'

export type Notice = {
  id: number
  text: string
  kind: NoticeKind
}

export const useNoticeStore = defineStore('notice', () => {
  const notice = ref<Notice | null>(null)
  let seq = 0
  let timer = 0

  function dismiss(id?: number) {
    if (id !== undefined && notice.value?.id !== id) return
    notice.value = null
    if (timer) {
      window.clearTimeout(timer)
      timer = 0
    }
  }

  function show(text: string, kind: NoticeKind = 'info', duration = 4200) {
    const message = text.trim()
    if (!message) return
    const id = ++seq
    notice.value = { id, text: message, kind }
    if (timer) window.clearTimeout(timer)
    timer = window.setTimeout(() => {
      if (notice.value?.id === id) dismiss()
    }, duration)
  }

  return { notice, show, dismiss }
})

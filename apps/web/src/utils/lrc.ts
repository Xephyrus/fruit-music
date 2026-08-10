/** Parse NetEase LRC text into timed lines. */
export type LyricLine = {
  time: number
  text: string
  translation?: string
}

function parseTimeTag(m: string, s: string, frac?: string): number {
  const fraction = frac ? Number(frac) / 10 ** frac.length : 0
  return Number(m) * 60 + Number(s) + fraction
}

export function parseLrc(raw?: string | null): LyricLine[] {
  if (!raw || typeof raw !== 'string') return []
  const tagRe = /\[(\d{1,2}):(\d{1,2})(?:\.(\d{1,3}))?\]/g
  const out: LyricLine[] = []

  for (const row of raw.split(/\r?\n/)) {
    const times: number[] = []
    tagRe.lastIndex = 0
    let match: RegExpExecArray | null
    while ((match = tagRe.exec(row)) !== null) {
      times.push(parseTimeTag(match[1], match[2], match[3]))
    }
    const text = row.replace(/\[\d{1,2}:\d{1,2}(?:\.\d{1,3})?\]/g, '').trim()
    if (!times.length) continue
    if (!text) continue
    for (const time of times) {
      out.push({ time, text })
    }
  }

  return out.sort((a, b) => a.time - b.time)
}

/** Merge translated LRC onto primary lines by nearest timestamp. */
export function mergeTranslation(primary: LyricLine[], translated: LyricLine[]): LyricLine[] {
  if (!translated.length) return primary
  return primary.map((line) => {
    let best: LyricLine | null = null
    let bestDiff = Infinity
    for (const t of translated) {
      const d = Math.abs(t.time - line.time)
      if (d < bestDiff) {
        bestDiff = d
        best = t
      }
    }
    if (best && bestDiff <= 0.35) {
      return { ...line, translation: best.text }
    }
    return line
  })
}

export function activeLyricIndex(lines: LyricLine[], time: number): number {
  if (!lines.length) return -1
  let lo = 0
  let hi = lines.length - 1
  let ans = -1
  while (lo <= hi) {
    const mid = (lo + hi) >> 1
    if (lines[mid].time <= time + 0.05) {
      ans = mid
      lo = mid + 1
    } else {
      hi = mid - 1
    }
  }
  return ans
}

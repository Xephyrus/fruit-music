/** Compact MD5 (hex/base64) for NetEase picId encryption. */
const K = new Uint32Array([
  0xd76aa478, 0xe8c7b756, 0x242070db, 0xc1bdceee, 0xf57c0faf, 0x4787c62a, 0xa8304613, 0xfd469501,
  0x698098d8, 0x8b44f7af, 0xffff5bb1, 0x895cd7be, 0x6b901122, 0xfd987193, 0xa679438e, 0x49b40821,
  0xf61e2562, 0xc040b340, 0x265e5a51, 0xe9b6c7aa, 0xd62f105d, 0x02441453, 0xd8a1e681, 0xe7d3fbc8,
  0x21e1cde6, 0xc33707d6, 0xf4d50d87, 0x455a14ed, 0xa9e3e905, 0xfcefa3f8, 0x676f02d9, 0x8d2a4c8a,
  0xfffa3942, 0x8771f681, 0x6d9d6122, 0xfde5380c, 0xa4beea44, 0x4bdecfa9, 0xf6bb4b60, 0xbebfbc70,
  0x289b7ec6, 0xeaa127fa, 0xd4ef3085, 0x04881d05, 0xd9d4d039, 0xe6db99e5, 0x1fa27cf8, 0xc4ac5665,
  0xf4292244, 0x432aff97, 0xab9423a7, 0xfc93a039, 0x655b59c3, 0x8f0ccc92, 0xffeff47d, 0x85845dd1,
  0x6fa87e4f, 0xfe2ce6e0, 0xa3014314, 0x4e0811a1, 0xf7537e82, 0xbd3af235, 0x2ad7d2bb, 0xeb86d391,
])

function cmn(q: number, a: number, b: number, x: number, s: number, t: number) {
  a = (a + q + x + t) | 0
  return (((a << s) | (a >>> (32 - s))) + b) | 0
}

function md5bytes(bytes: Uint8Array): Uint8Array {
  const n = bytes.length
  const words: number[] = []
  for (let i = 0; i < n; i++) {
    words[i >> 2] |= bytes[i] << ((i % 4) * 8)
  }
  words[n >> 2] |= 0x80 << ((n % 4) * 8)
  const bitLen = n * 8
  const size = (((n + 8) >> 6) + 1) * 16
  while (words.length < size) words.push(0)
  words[size - 2] = bitLen
  words[size - 1] = 0

  let a0 = 0x67452301
  let b0 = 0xefcdab89
  let c0 = 0x98badcfe
  let d0 = 0x10325476

  for (let i = 0; i < words.length; i += 16) {
    let a = a0, b = b0, c = c0, d = d0
    const w = words.slice(i, i + 16)
    const ff = (a: number, b: number, c: number, d: number, x: number, s: number, t: number) =>
      cmn((b & c) | (~b & d), a, b, x, s, t)
    const gg = (a: number, b: number, c: number, d: number, x: number, s: number, t: number) =>
      cmn((b & d) | (c & ~d), a, b, x, s, t)
    const hh = (a: number, b: number, c: number, d: number, x: number, s: number, t: number) =>
      cmn(b ^ c ^ d, a, b, x, s, t)
    const ii = (a: number, b: number, c: number, d: number, x: number, s: number, t: number) =>
      cmn(c ^ (b | ~d), a, b, x, s, t)

    a = ff(a, b, c, d, w[0], 7, K[0]); d = ff(d, a, b, c, w[1], 12, K[1]); c = ff(c, d, a, b, w[2], 17, K[2]); b = ff(b, c, d, a, w[3], 22, K[3])
    a = ff(a, b, c, d, w[4], 7, K[4]); d = ff(d, a, b, c, w[5], 12, K[5]); c = ff(c, d, a, b, w[6], 17, K[6]); b = ff(b, c, d, a, w[7], 22, K[7])
    a = ff(a, b, c, d, w[8], 7, K[8]); d = ff(d, a, b, c, w[9], 12, K[9]); c = ff(c, d, a, b, w[10], 17, K[10]); b = ff(b, c, d, a, w[11], 22, K[11])
    a = ff(a, b, c, d, w[12], 7, K[12]); d = ff(d, a, b, c, w[13], 12, K[13]); c = ff(c, d, a, b, w[14], 17, K[14]); b = ff(b, c, d, a, w[15], 22, K[15])

    a = gg(a, b, c, d, w[1], 5, K[16]); d = gg(d, a, b, c, w[6], 9, K[17]); c = gg(c, d, a, b, w[11], 14, K[18]); b = gg(b, c, d, a, w[0], 20, K[19])
    a = gg(a, b, c, d, w[5], 5, K[20]); d = gg(d, a, b, c, w[10], 9, K[21]); c = gg(c, d, a, b, w[15], 14, K[22]); b = gg(b, c, d, a, w[4], 20, K[23])
    a = gg(a, b, c, d, w[9], 5, K[24]); d = gg(d, a, b, c, w[14], 9, K[25]); c = gg(c, d, a, b, w[3], 14, K[26]); b = gg(b, c, d, a, w[8], 20, K[27])
    a = gg(a, b, c, d, w[13], 5, K[28]); d = gg(d, a, b, c, w[2], 9, K[29]); c = gg(c, d, a, b, w[7], 14, K[30]); b = gg(b, c, d, a, w[12], 20, K[31])

    a = hh(a, b, c, d, w[5], 4, K[32]); d = hh(d, a, b, c, w[8], 11, K[33]); c = hh(c, d, a, b, w[11], 16, K[34]); b = hh(b, c, d, a, w[14], 23, K[35])
    a = hh(a, b, c, d, w[1], 4, K[36]); d = hh(d, a, b, c, w[4], 11, K[37]); c = hh(c, d, a, b, w[7], 16, K[38]); b = hh(b, c, d, a, w[10], 23, K[39])
    a = hh(a, b, c, d, w[13], 4, K[40]); d = hh(d, a, b, c, w[0], 11, K[41]); c = hh(c, d, a, b, w[3], 16, K[42]); b = hh(b, c, d, a, w[6], 23, K[43])
    a = hh(a, b, c, d, w[9], 4, K[44]); d = hh(d, a, b, c, w[12], 11, K[45]); c = hh(c, d, a, b, w[15], 16, K[46]); b = hh(b, c, d, a, w[2], 23, K[47])

    a = ii(a, b, c, d, w[0], 6, K[48]); d = ii(d, a, b, c, w[7], 10, K[49]); c = ii(c, d, a, b, w[14], 15, K[50]); b = ii(b, c, d, a, w[5], 21, K[51])
    a = ii(a, b, c, d, w[12], 6, K[52]); d = ii(d, a, b, c, w[3], 10, K[53]); c = ii(c, d, a, b, w[10], 15, K[54]); b = ii(b, c, d, a, w[1], 21, K[55])
    a = ii(a, b, c, d, w[8], 6, K[56]); d = ii(d, a, b, c, w[15], 10, K[57]); c = ii(c, d, a, b, w[6], 15, K[58]); b = ii(b, c, d, a, w[13], 21, K[59])
    a = ii(a, b, c, d, w[4], 6, K[60]); d = ii(d, a, b, c, w[11], 10, K[61]); c = ii(c, d, a, b, w[2], 15, K[62]); b = ii(b, c, d, a, w[9], 21, K[63])

    a0 = (a0 + a) | 0
    b0 = (b0 + b) | 0
    c0 = (c0 + c) | 0
    d0 = (d0 + d) | 0
  }

  const out = new Uint8Array(16)
  const write = (v: number, o: number) => {
    out[o] = v & 0xff
    out[o + 1] = (v >>> 8) & 0xff
    out[o + 2] = (v >>> 16) & 0xff
    out[o + 3] = (v >>> 24) & 0xff
  }
  write(a0, 0); write(b0, 4); write(c0, 8); write(d0, 12)
  return out
}

function b64url(bytes: Uint8Array): string {
  let s = ''
  for (let i = 0; i < bytes.length; i++) s += String.fromCharCode(bytes[i])
  return btoa(s).replace(/\//g, '_').replace(/\+/g, '-')
}

const MAGIC = '3go8&$8*3*3h0k(2)2'

/** Encrypt NetEase image id segment used in CDN path. */
export function encryptPicId(id: string): string {
  const bytes = new Uint8Array(id.length)
  for (let i = 0; i < id.length; i++) {
    bytes[i] = id.charCodeAt(i) ^ MAGIC.charCodeAt(i % MAGIC.length)
  }
  return b64url(md5bytes(bytes))
}

/**
 * Build NetEase CDN cover URL.
 * Official pages always append `?param={w}y{h}`.
 */
export function picUrlFromId(picId: string | number | null | undefined, size = 200): string {
  if (picId === null || picId === undefined || picId === '' || picId === 0 || picId === '0') return ''
  let id = String(picId)
  // Recover unsigned 64-bit when JSON number became negative
  if (id.startsWith('-')) {
    try {
      id = (BigInt(id) + 18446744073709551616n).toString()
    } catch {
      return ''
    }
  }
  const key = encryptPicId(id)
  return `https://p1.music.126.net/${key}/${id}.jpg?param=${size}y${size}`
}

/**
 * NetEase still returns some CDN cover/audio URLs as plain HTTP. The site is
 * HTTPS-only, so those would be mixed content (and Chrome marks it "not
 * secure" / auto-upgrades audio). Normalize media URLs before use.
 */
export function toHttpsUrl(url?: string | null): string {
  return String(url ?? '').trim().replace(/^http:\/\//i, 'https://')
}

/** Ensure music.126.net URLs carry size param. */
export function withPicParam(url: string, size = 200): string {
  if (!url) return ''
  const secure = toHttpsUrl(url)
  if (!/music\.126\.net/i.test(secure)) return secure
  if (/[?&]param=/.test(secure)) return secure
  return secure + (secure.includes('?') ? '&' : '?') + `param=${size}y${size}`
}

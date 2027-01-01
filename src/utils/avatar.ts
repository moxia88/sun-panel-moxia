// Per-account avatar fallback: initial letter on a colour derived from the
// username hash, so different accounts are distinguishable at a glance.
const palette = [
  '#e53935', '#d81b60', '#8e24aa', '#5e35b1', '#3949ab', '#1e88e5',
  '#039be5', '#00acc1', '#00897b', '#43a047', '#7cb342', '#c0ca33',
  '#fdd835', '#ffb300', '#fb8c00', '#f4511e', '#6d4c41', '#757575',
  '#546e7a',
]

export function avatarColor(seed?: string) {
  const s = seed || '?'
  let hash = 0
  for (let i = 0; i < s.length; i++)
    hash = ((hash << 5) - hash + s.charCodeAt(i)) | 0
  return palette[Math.abs(hash) % palette.length]
}

export function avatarInitial(name?: string, username?: string) {
  const s = (name || username || '?').trim()
  return (Array.from(s)[0] || '?').toUpperCase()
}

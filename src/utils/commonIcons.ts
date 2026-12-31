// Bundled copies of the common picker icons so selecting and previewing them
// works even when the Iconify API is unreachable from the browser.
const modules = import.meta.glob('../assets/common-icons/*.svg', {
  eager: true,
  query: '?url',
  import: 'default',
}) as Record<string, string>

const byName: Record<string, string> = {}
for (const [path, url] of Object.entries(modules)) {
  const name = path.split('/').pop()?.replace(/\.svg$/, '')
  if (name)
    byName[`mdi:${name}`] = url
}

export function commonIconUrl(icon?: string | null): string {
  return (icon && byName[icon.trim()]) || ''
}

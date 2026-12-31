// Icon tile background colour helpers. Opacity is expressed as a percentage:
// 0 = fully transparent, 100 = fully opaque. The default tile is
// #2a2a2a6b, i.e. about 42% opaque.
export const DEFAULT_ICON_BACKGROUND = '#2a2a2a6b'
export const DEFAULT_ICON_OPACITY = 42

interface Rgba { r: number, g: number, b: number, a: number }

export function parseColor(color?: string | null): Rgba | null {
  if (!color)
    return null
  const value = color.trim().toLowerCase()
  if (value === 'transparent')
    return { r: 0, g: 0, b: 0, a: 0 }
  const hex = value.match(/^#([0-9a-f]{3,8})$/)
  if (hex) {
    const h = hex[1]
    if (h.length === 3 || h.length === 4) {
      return {
        r: parseInt(h[0] + h[0], 16),
        g: parseInt(h[1] + h[1], 16),
        b: parseInt(h[2] + h[2], 16),
        a: h.length === 4 ? parseInt(h[3] + h[3], 16) / 255 : 1,
      }
    }
    if (h.length === 6 || h.length === 8) {
      return {
        r: parseInt(h.slice(0, 2), 16),
        g: parseInt(h.slice(2, 4), 16),
        b: parseInt(h.slice(4, 6), 16),
        a: h.length === 8 ? parseInt(h.slice(6, 8), 16) / 255 : 1,
      }
    }
    return null
  }
  const rgb = value.match(/^rgba?\(\s*(\d+)[,\s]+(\d+)[,\s]+(\d+)(?:[,/\s]+([\d.]+%?))?\s*\)$/)
  if (rgb) {
    let a = rgb[4] === undefined ? 1 : parseFloat(rgb[4])
    if (rgb[4]?.endsWith('%'))
      a /= 100
    return { r: +rgb[1], g: +rgb[2], b: +rgb[3], a }
  }
  return null
}

export function colorOpacityPercent(color?: string | null): number {
  const parsed = parseColor(color) || parseColor(DEFAULT_ICON_BACKGROUND)!
  return Math.round(parsed.a * 100)
}

export function withOpacity(color: string | null | undefined, percent: number): string {
  const parsed = parseColor(color) || parseColor(DEFAULT_ICON_BACKGROUND)!
  const alpha = Math.max(0, Math.min(100, Math.round(percent))) / 100
  return `rgba(${parsed.r}, ${parsed.g}, ${parsed.b}, ${alpha})`
}

// The global opacity slider in Style settings applies to icons still using
// the default tile colour; an icon with its own colour/opacity keeps it.
export function resolveIconBackground(color?: string | null, globalOpacity?: number, globalColor?: string): string {
  const normalized = (color || '').trim().toLowerCase()
  if (!normalized || normalized === DEFAULT_ICON_BACKGROUND) {
    const percent = globalOpacity === undefined ? DEFAULT_ICON_OPACITY : globalOpacity
    return withOpacity(globalColor || DEFAULT_ICON_BACKGROUND, percent)
  }
  return color as string
}

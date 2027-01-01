const ext = globalThis.browser || globalThis.chrome
// Shared API helpers for the Sun-Panel bookmark extension.
async function getConfig() {
  const { server = '', token = '', lastGroupId = null } = await ext.storage.local.get(['server', 'token', 'lastGroupId'])
  return { server: server.replace(/\/+$/, ''), token, lastGroupId }
}

async function ensureHostPermission(server) {
  try {
    if (ext.permissions?.request) {
      const u = new URL(server)
      await ext.permissions.request({ origins: [`${u.protocol}//${u.hostname}/*`] })
    }
  }
  catch { /* already granted or unsupported */ }
}

async function api(path, data, token) {
  const { server } = await getConfig()
  if (!server)
    throw new Error('请先填写 Sun-Panel 地址')
  await ensureHostPermission(server)
  try {
    const res = await fetch(`${server}/api${path}`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', ...(token ? { token } : {}) },
      body: JSON.stringify(data || {}),
    })
    const json = await res.json().catch(() => ({}))
    if (json.code !== 0)
      throw new Error(json.msg || `请求失败 HTTP ${res.status}`)
    return json.data
  }
  catch (e) {
    if (!/NetworkError|Failed to fetch|Load failed/i.test(e.message))
      throw e
    return apiViaTab(server, path, data, token)
  }
}
// Firefox may block extension-origin fetches to LAN addresses. Fallback:
// run the same request inside a tab opened on the panel origin (same-origin).
async function apiViaTab(server, path, data, token) {
  const origin = new URL(server).origin
  const tabs = await ext.tabs.query({})
  let tab = tabs.find(t => t.url && t.url.startsWith(origin))
  if (!tab) {
    tab = await ext.tabs.create({ url: `${origin}/`, active: false })
    await new Promise(r => setTimeout(r, 2500))
  }
  const results = await ext.scripting.executeScript({
    target: { tabId: tab.id },
    func: async (p, d, tk) => {
      const res = await fetch(`/api${p}`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', ...(tk ? { token: tk } : {}) },
        body: JSON.stringify(d || {}),
      })
      return { status: res.status, json: await res.json().catch(() => ({})) }
    },
    args: [path, data || {}, token || ''],
  })
  const out = results?.[0]?.result
  if (!out)
    throw new Error('通过面板页面请求无响应')
  if (out.json.code !== 0)
    throw new Error(out.json.msg || `请求失败 HTTP ${out.status}`)
  return out.json.data
}


async function login(server, username, password) {
  await ext.storage.local.set({ server: server.replace(/\/+$/, '') })
  const data = await api('/login', { username, password })
  if (!data?.token)
    throw new Error('登录失败：未返回 token')
  await ext.storage.local.set({ token: data.token })
  return data.token
}

async function fetchGroups(token) {
  const data = await api('/panel/itemIconGroup/getList', {}, token)
  return data?.list || []
}

async function addBookmark(token, { title, url, description, groupId }) {
  // Ask the server for the site's own favicon first; fall back to no icon
  // (the panel then shows a letter avatar / browser favicon fallback).
  let icon = null
  try {
    const fav = await api('/panel/itemIcon/getSiteFavicon', { url }, token)
    if (fav?.iconUrl)
      icon = { itemType: 2, src: fav.iconUrl }
  }
  catch { /* icon is optional */ }
  return api('/panel/itemIcon/edit', {
    title,
    url,
    description: description || '',
    itemIconGroupId: groupId,
    openMethod: 2,
    icon,
  }, token)
}

async function checkDuplicate(token, url) {
  try {
    const data = await api('/panel/itemIcon/checkDuplicate', { url }, token)
    return data?.list || []
  }
  catch { return [] }
}

async function mergeAsAlternate(token, dup, { title, url }) {
  const data = await api('/panel/itemIcon/getListByGroupId', { itemIconGroupId: dup.itemIconGroupId }, token)
  const existing = (data?.list || []).find(i => i.id === dup.id)
  if (!existing)
    throw new Error('已有卡片不存在')
  const norm = s => String(s || '').trim().toLowerCase().replace(/\/$/, '')
  if (norm(existing.url) === norm(url))
    throw new Error('这个地址和已有卡片的主链接完全相同，无需合并（想保留两张就选「仍然添加」）')
  existing.urls = existing.urls || []
  if (existing.urls.some(u => norm(u.url) === norm(url)))
    throw new Error('这个地址已经在备用链接里了')
  existing.urls.push({ name: title || '备用链接', url, lanUrl: '' })
  delete existing.user
  const saved = await api('/panel/itemIcon/edit', existing, token)
  if (!(saved?.urls || []).some(u => norm(u.url) === norm(url)))
    throw new Error('服务器未保存备用链接')
  return saved
}

// Detect a Sun-Panel instance on the current tab: verify the API answers
// (or the panel's own AUTH_TOKEN exists in localStorage), then reuse the
// logged-in token so no password entry is needed.
async function detectCurrentTab() {
  const [tab] = await ext.tabs.query({ active: true, currentWindow: true })
  if (!tab?.url || !/^https?:/.test(tab.url))
    throw new Error('当前页不是 http(s) 页面')
  const origin = new URL(tab.url).origin
  // Firefox grants host access on demand; ask for this origin explicitly.
  try {
    if (ext.permissions?.request) {
      const ou = new URL(origin)
      await ext.permissions.request({ origins: [`${ou.protocol}//${ou.hostname}/*`] })
    }
  }
  catch { /* already granted or unsupported */ }
  let auth = null
  try {
    const [injected] = await ext.scripting.executeScript({
      target: { tabId: tab.id },
      func: () => localStorage.getItem('AUTH_TOKEN'),
    })
    auth = JSON.parse(injected?.result || 'null')?.data || null
  }
  catch { /* token read is best-effort */ }
  let apiOk = false
  let detail = ''
  for (const path of ['/api/openness/getAboutDescription', '/api/openness/getDisclaimer', '/api/openness/loginConfig']) {
    try {
      const res = await fetch(`${origin}${path}`)
      const json = await res.json().catch(() => null)
      detail = `HTTP ${res.status}${json ? ` code=${json.code}` : ''}`
      if (json && (json.code === 0 || json.msg))
        apiOk = true
      if (apiOk)
        break
    }
    catch (e) {
      detail = e.message || String(e)
    }
  }
  if (!apiOk && !auth?.token)
    throw new Error(`接口无响应（${detail}），请确认面板已更新到最新版且地址可达`)
  return { origin, token: auth?.token || '', username: auth?.userInfo?.username || auth?.userInfo?.name || '' }
}

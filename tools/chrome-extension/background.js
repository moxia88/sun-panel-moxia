importScripts('common.js')

chrome.runtime.onInstalled.addListener(() => {
  chrome.contextMenus.create({
    id: 'add-page',
    title: '添加到 Sun-Panel',
    contexts: ['page'],
  })
  chrome.contextMenus.create({
    id: 'add-link',
    title: '把链接添加到 Sun-Panel',
    contexts: ['link'],
  })
})

function notify(title, message) {
  chrome.notifications.create({ type: 'basic', iconUrl: 'icons/icon48.png', title, message })
}

chrome.contextMenus.onClicked.addListener(async (info, tab) => {
  const url = info.menuItemId === 'add-link' ? info.linkUrl : (info.pageUrl || tab?.url)
  const title = info.menuItemId === 'add-link' ? (info.selectionText || url) : (tab?.title || url)
  if (!url || !/^https?:/.test(url))
    return
  try {
    const { token, lastGroupId } = await getConfig()
    if (!token)
      throw new Error('请先点扩展图标登录 Sun-Panel')
    const groups = await fetchGroups(token)
    const group = groups.find(g => g.id === lastGroupId) || groups[0]
    if (!group)
      throw new Error('Sun-Panel 里还没有分组')
    await addBookmark(token, { title: String(title).slice(0, 255), url, groupId: group.id })
    notify('已添加到 Sun-Panel', `${title} → ${group.title}`)
  }
  catch (e) {
    notify('添加失败', e.message || String(e))
  }
})

const $ = id => document.getElementById(id)
let pendingAdd = null
const msg = (text, ok) => { $('msg').textContent = text; $('msg').className = ok ? 'ok' : 'err' }

async function init() {
  const { server, token, lastGroupId } = await getConfig()
  $('server').value = server
  $('server2').value = server
  const [tab] = await ext.tabs.query({ active: true, currentWindow: true })
  if (tab) {
    $('title').value = tab.title || ''
    $('url').value = tab.url || ''
  }
  if (!token) {
    $('loginBox').hidden = false
    return
  }
  try {
    const groups = await fetchGroups(token)
    $('group').innerHTML = groups.map(g => `<option value="${g.id}">${g.title}</option>`).join('')
    if (lastGroupId && groups.some(g => g.id === lastGroupId))
      $('group').value = String(lastGroupId)
    $('addBox').hidden = false
    $('detectBtn').hidden = true
  }
  catch (e) {
    $('loginBox').hidden = false
    msg(`连接服务器失败（${e.message}）。若弹出权限确认请点允许；地址没变不用重新登录，关掉弹窗再打开试试`)
  }
}

async function doLogin(suffix) {
  const server = $(`server${suffix}`).value.trim()
  const username = $(`username${suffix}`).value.trim()
  const password = $(`password${suffix}`).value
  if (!server || !username || !password)
    return msg('地址、账号、密码都要填')
  msg('登录中…', true)
  try {
    await login(server, username, password)
    $('loginBox').hidden = true
    await init()
    msg('登录成功', true)
  }
  catch (e) {
    msg(`登录失败：${e.message}`)
  }
}

$('loginBtn').onclick = () => doLogin('')
$('loginBtn2').onclick = () => doLogin('2')
$('addBtn').onclick = async () => {
  const title = $('title').value.trim()
  const url = $('url').value.trim()
  const groupId = Number($('group').value)
  if (!title || !url)
    return msg('标题和地址不能为空')
  $('addBtn').disabled = true
  msg('添加中…', true)
  try {
    const { token } = await getConfig()
    const dups = await checkDuplicate(token, url)
    if (dups.length) {
      pendingAdd = { token, title, url, groupId, dup: dups[0] }
      $('dupText').innerHTML = `⚠️ 相同域名已存在 ${dups.length} 张卡片：<br>${dups.map(d => `· ${d.title}${d.exact ? '（地址完全相同）' : ''}`).join('<br>')}`
      $('dupBox').hidden = false
      msg('')
      return
    }
    await addBookmark(token, { title, url, description: $('desc').value.trim(), groupId })
    await ext.storage.local.set({ lastGroupId: groupId })
    msg('✅ 已添加到 Sun-Panel', true)
    setTimeout(() => window.close(), 900)
  }
  catch (e) {
    msg(`添加失败：${e.message}`)
  }
  finally {
    $('addBtn').disabled = false
  }
}

init()

$('mergeBtn').onclick = async () => {
  if (!pendingAdd) return
  try {
    await mergeAsAlternate(pendingAdd.token, pendingAdd.dup, pendingAdd)
    $('dupBox').hidden = true
    msg(`✅ 已合并到「${pendingAdd.dup.title}」的备用链接`, true)
    setTimeout(() => window.close(), 900)
  }
  catch (e) { msg(`合并失败：${e.message}`) }
}
$('stillBtn').onclick = async () => {
  if (!pendingAdd) return
  try {
    await addBookmark(pendingAdd.token, { title: pendingAdd.title, url: pendingAdd.url, description: $('desc').value.trim(), groupId: pendingAdd.groupId })
    $('dupBox').hidden = true
    msg('✅ 已添加', true)
    setTimeout(() => window.close(), 900)
  }
  catch (e) { msg(`添加失败：${e.message}`) }
}
$('cancelBtn').onclick = () => { $('dupBox').hidden = true; pendingAdd = null; msg('已取消') }

$('detectBtn').onclick = async () => {
  msg('检测中…', true)
  try {
    const { origin, token, username } = await detectCurrentTab()
    $('server').value = origin
    $('server2').value = origin
    if (username) { $('username').value = username; $('username2').value = username }
    if (token) {
      await ext.storage.local.set({ server: origin, token })
      $('loginBox').hidden = true
      $('detectBtn').hidden = true
      await init()
      msg(`✅ 已检测到 Sun-Panel 并自动登录${username ? `（${username}）` : ''}`, true)
    }
    else {
      $('loginBox').hidden = false
      msg('检测到 Sun-Panel 地址已填好，但当前页未登录，请输入账号密码')
    }
  }
  catch (e) { msg(`检测失败：${e.message}`) }
}

$('grantBtn').onclick = async () => {
  const server = $('server').value.trim()
  if (!server) return msg('先填 Sun-Panel 地址')
  try {
    const su = new URL(server)
    const granted = await ext.permissions.request({ origins: [`${su.protocol}//${su.hostname}/*`] })
    msg(granted ? '✅ 已授权，正在重新连接…' : '未授权，请在弹窗里点允许', granted)
    if (granted) { $('loginBox').hidden = true; await init() }
  }
  catch (e) { msg(`授权失败：${e.message}`) }
}

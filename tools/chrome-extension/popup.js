const $ = id => document.getElementById(id)
const msg = (text, ok) => { $('msg').textContent = text; $('msg').className = ok ? 'ok' : 'err' }

async function init() {
  const { server, token, lastGroupId } = await getConfig()
  $('server').value = server
  $('server2').value = server
  const [tab] = await chrome.tabs.query({ active: true, currentWindow: true })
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
  }
  catch (e) {
    $('loginBox').hidden = false
    msg(`登录已失效，请重新登录（${e.message}）`)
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
    if (dups.length && !confirm(`相同域名已存在 ${dups.length} 张卡片：\n${dups.map(d => `· ${d.title}${d.exact ? '（地址完全相同）' : ''}`).join('\n')}\n\n仍然添加吗？`)) {
      msg('已取消（重复域名）')
      return
    }
    await addBookmark(token, { title, url, description: $('desc').value.trim(), groupId })
    await chrome.storage.local.set({ lastGroupId: groupId })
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

const { apiBase } = require('../config')

const storageKey = 'auction.session:' + apiBase
let session = null

function validProfile(data) {
  return data && typeof data.nickname === 'string' && data.nickname.trim() &&
    typeof data.avatar_url === 'string'
}

function restore() {
  session = null
  try {
    const cached = wx.getStorageSync(storageKey)
    if (validProfile(cached) && typeof cached.access_token === 'string' && cached.access_token.trim()) {
      session = cached
    }
  } catch (err) {
    // 缓存不可用时仍然允许游客进入。
  }
}

// 只将展示字段传给页面，JWT 不进入 setData。
function currentUser() {
  if (!session) return null
  return { nickname: session.nickname, avatar_url: session.avatar_url }
}

function saveSession(token, data) {
  session = { access_token: token, nickname: data.nickname, avatar_url: data.avatar_url }
  try {
    wx.setStorageSync(storageKey, session)
  } catch (err) {
    wx.showToast({ title: '缓存失败，下次打开请重新登录', icon: 'none' })
  }
}

function logout() {
  try {
    wx.removeStorageSync(storageKey)
  } catch (err) {
    wx.showToast({ title: '本地登录信息清除失败，请重试', icon: 'none' })
  }
  session = null
}

function getCode() {
  return new Promise((resolve, reject) => {
    const fail = () => reject(new Error('微信登录失败，请重试'))
    wx.login({
      timeout: 10000,
      success: res => res.code ? resolve(res.code) : fail(),
      fail
    })
  })
}

// wx.request 返回 JSON 对象，wx.uploadFile 返回 JSON 字符串。
async function post(path, data, { token, filePath, multipart = false } = {}) {
  const header = token ? { Authorization: 'Bearer ' + token } : {}
  let requestData = data
  if (multipart && !filePath) {
    const boundary = '----MiniProgramBoundary' + Date.now() + Math.random().toString(36).slice(2)
    const fields = Object.keys(data).map(key =>
      `--${boundary}\r\nContent-Disposition: form-data; name="${key}"\r\n\r\n${data[key]}\r\n`
    )
    requestData = fields.join('') + `--${boundary}--\r\n`
    header['content-type'] = `multipart/form-data; boundary=${boundary}`
  }
  const res = await new Promise((resolve, reject) => {
    const options = {
      url: apiBase + path,
      header,
      timeout: 15000,
      success: resolve,
      fail: () => reject(new Error('连接失败，请检查网络后重试'))
    }
    if (filePath) {
      wx.uploadFile({ ...options, filePath, name: 'avatar', formData: data })
    } else {
      if (!multipart) header['content-type'] = 'application/json'
      wx.request({ ...options, method: 'POST', data: requestData })
    }
  })

  if (res.statusCode === 401 && token) {
    if (session && token === session.access_token) logout()
    throw new Error('登录已过期，请重新登录')
  }
  if (res.statusCode < 200 || res.statusCode >= 300) {
    if (res.statusCode === 413) throw new Error('头像过大，请换一张图片')
    throw new Error(`${token ? '保存' : '登录'}失败（${res.statusCode}），请重试`)
  }
  try {
    return typeof res.data === 'string' ? JSON.parse(res.data) : res.data
  } catch (err) {
    throw new Error('服务器返回的数据格式有误')
  }
}

async function login() {
  const code = await getCode()
  const data = await post('/login', { code })
  if (!validProfile(data) || typeof data.is_new_user !== 'boolean' ||
      typeof data.access_token !== 'string' || !data.access_token.trim()) {
    throw new Error('登录响应不完整，请重试')
  }
  saveSession(data.access_token, data)
  return data.is_new_user
}

async function updateProfile(changes, filePath) {
  const account = session
  if (!account) throw new Error('请先登录')
  if (!changes || (!changes.nickname && !filePath)) throw new Error('没有需要保存的资料')
  const data = await post('/user/profile', changes, {
    token: account.access_token,
    filePath,
    multipart: true
  })
  if (session !== account) throw new Error('登录状态已变化，请重试')
  if (!validProfile(data)) throw new Error('资料响应不完整，请重试')
  saveSession(account.access_token, data)
}

module.exports = { restore, currentUser, login, logout, updateProfile }

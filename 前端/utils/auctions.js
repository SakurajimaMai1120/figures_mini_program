const { apiBase } = require('../config')

function getAuctions(status, page = 1, pageSize = 20) {
  const query = `?status=${encodeURIComponent(status)}&page=${page}&page_size=${pageSize}`

  return new Promise((resolve, reject) => {
    wx.request({
      url: apiBase + '/auctions' + query,
      method: 'GET',
      timeout: 15000,
      success: res => {
        if (res.statusCode < 200 || res.statusCode >= 300) {
          reject(new Error(`拍卖列表加载失败（${res.statusCode}）`))
          return
        }

        const data = typeof res.data === 'string' ? safeParse(res.data) : res.data
        if (!data) {
          reject(new Error('拍卖列表响应格式有误'))
          return
        }
        resolve(data)
      },
      fail: () => reject(new Error('拍卖列表连接失败，请稍后重试'))
    })
  })
}

function safeParse(value) {
  try {
    return JSON.parse(value)
  } catch (err) {
    return null
  }
}

module.exports = { getAuctions }

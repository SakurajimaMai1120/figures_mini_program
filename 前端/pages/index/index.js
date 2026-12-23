const auth = require('../../utils/auth')
const auctionApi = require('../../utils/auctions')

const tabs = [
  { key: 'PUBLIC', label: '公示中', note: '即将开始' },
  { key: 'ACTIVE', label: '拍卖中', note: '正在进行' },
  { key: 'ENDED', label: '已结束', note: '查看结果' }
]

const emptyList = () => tabs.map(tab => ({
  ...tab,
  active: tab.key === 'ACTIVE'
}))

Page({
  data: {
    tabs: emptyList(),
    activeStatus: 'ACTIVE',
    auctions: [],
    loading: false,
    refreshing: false,
    loaded: false,
    error: '',
    hasMore: false,
    page: 1,
    pageSize: 20,
    user: null,
    sheet: '',
    busy: false,
    profileError: '',
    avatarFailed: false,
    avatarPath: '',
    nicknameLength: 0,
    nowTick: 0
  },

  onLoad() {
    this.setData({ user: auth.currentUser() })
    this.loadAuctions('ACTIVE', 1)
  },

  onShow() {
    this.startCountdown()
  },

  onHide() {
    this.stopCountdown()
  },

  onUnload() {
    this.stopCountdown()
  },

  onPullDownRefresh() {
    this.setData({ refreshing: true })
    this.loadAuctions(this.data.activeStatus, 1, true)
  },

  onReachBottom() {
    if (this.data.hasMore && !this.data.loading) {
      this.loadAuctions(this.data.activeStatus, this.data.page + 1)
    }
  },

  startCountdown() {
    this.stopCountdown()
    this.countdownTimer = setInterval(() => {
      this.setData({
        nowTick: Date.now(),
        auctions: this.data.auctions.map(item => ({
          ...item,
          countdown_text: this.countdownText(item, Date.now())
        }))
      })
    }, 1000)
  },

  stopCountdown() {
    if (this.countdownTimer) {
      clearInterval(this.countdownTimer)
      this.countdownTimer = null
    }
  },

  async selectTab(event) {
    const status = event.currentTarget.dataset.status
    if (!status || status === this.data.activeStatus) return
    this.setData({
      activeStatus: status,
      tabs: tabs.map(tab => ({ ...tab, active: tab.key === status })),
      auctions: [],
      error: ''
    })
    await this.loadAuctions(status, 1)
  },

  async loadAuctions(status = this.data.activeStatus, page = 1, refreshing = false) {
    const requestId = (this.listRequestId || 0) + 1
    this.listRequestId = requestId
    this.setData({ loading: true, error: '', refreshing })
    try {
      const response = await auctionApi.getAuctions(status, page, this.data.pageSize)
      if (requestId !== this.listRequestId || status !== this.data.activeStatus) return
      const items = (response.items || []).map(item => this.normalizeAuction(item))
      const serverTime = Date.parse(response.server_time)
      this.serverTimeOffset = Number.isNaN(serverTime) ? 0 : serverTime - Date.now()
      const auctions = page === 1 ? items : this.data.auctions.concat(items)
      this.setData({
        auctions: this.withCountdown(auctions),
        page,
        hasMore: Boolean(response.has_more),
        loaded: true
      })
    } catch (err) {
      if (requestId !== this.listRequestId || status !== this.data.activeStatus) return
      this.setData({
        error: err.message,
        loaded: page !== 1 ? this.data.loaded : true
      })
    } finally {
      if (requestId === this.listRequestId) {
        this.setData({ loading: false, refreshing: false })
        wx.stopPullDownRefresh()
      }
    }
  },

  normalizeAuction(item) {
    const status = item.status || 'ACTIVE'
    const groupStatus = status === 'PREVIEW' || status === 'SCHEDULED'
      ? 'PUBLIC'
      : status === 'BIDDING' || status === 'EXTENDED_BIDDING'
        ? 'ACTIVE'
        : status
    const stageLabels = {
      PREVIEW: '公示中 · 可修改',
      SCHEDULED: '即将开拍 · 信息已锁定',
      BIDDING: '竞价中',
      EXTENDED_BIDDING: '延时竞价中',
      ENDED: '已结束'
    }
    const result = item.result || null
    const price = this.priceText(item, groupStatus, result)
    return {
      ...item,
      group_status: groupStatus,
      stage_label: stageLabels[status] || '拍卖',
      price_label: price.label,
      price_text: price.text,
      time_label: groupStatus === 'ENDED' ? '结束时间' : groupStatus === 'PUBLIC' ? '距离开拍' : '距离结束',
      cover_image_url: item.cover_image_url || '',
      seller: item.seller || {},
      tags: Array.isArray(item.tags) ? item.tags.slice(0, 3) : [],
      countdown_text: '--'
    }
  },

  priceText(item, status, result) {
    if (status === 'PUBLIC') {
      return { label: '起拍价', text: this.formatMoney(item.starting_price_cents) }
    }
    if (status === 'ACTIVE') {
      return item.current_price_cents === null || item.current_price_cents === undefined
        ? { label: '当前竞价', text: '无人出价' }
        : { label: '当前竞价', text: this.formatMoney(item.current_price_cents) }
    }
    if (result === 'UNSOLD') return { label: '拍卖结果', text: '流拍' }
    const finalPrice = item.final_price_cents ?? item.current_price_cents
    return finalPrice === null || finalPrice === undefined
      ? { label: '拍卖结果', text: '流拍' }
      : { label: '成交价', text: this.formatMoney(finalPrice) }
  },

  formatMoney(cents) {
    if (cents === null || cents === undefined || cents === '') return '--'
    const yuan = (Number(cents) / 100).toFixed(2)
    const parts = yuan.split('.')
    parts[0] = parts[0].replace(/\B(?=(\d{3})+(?!\d))/g, ',')
    return '¥' + parts.join('.')
  },

  withCountdown(items) {
    const now = Date.now() + (this.serverTimeOffset || 0)
    return items.map(item => ({
      ...item,
      countdown_text: this.countdownText(item, now)
    }))
  },

  countdownText(item, now) {
    if (item.group_status === 'ENDED') {
      return this.formatDate(item.ends_at)
    }
    const target = Date.parse(item.group_status === 'PUBLIC' ? item.starts_at : item.ends_at)
    if (Number.isNaN(target)) return '--'
    const seconds = Math.max(0, Math.floor((target - now) / 1000))
    const days = Math.floor(seconds / 86400)
    const hours = Math.floor((seconds % 86400) / 3600)
    const minutes = Math.floor((seconds % 3600) / 60)
    const remainSeconds = seconds % 60
    return days > 0
      ? `${days}天 ${this.pad(hours)}:${this.pad(minutes)}:${this.pad(remainSeconds)}`
      : `${this.pad(hours)}:${this.pad(minutes)}:${this.pad(remainSeconds)}`
  },

  pad(value) {
    return String(value).padStart(2, '0')
  },

  formatDate(value) {
    const timestamp = Date.parse(value)
    if (Number.isNaN(timestamp)) return '--'
    const date = new Date(timestamp)
    return `${date.getMonth() + 1}月${date.getDate()}日 ${this.pad(date.getHours())}:${this.pad(date.getMinutes())}`
  },

  onAuctionTap(event) {
    wx.showToast({ title: '详情页即将开放', icon: 'none' })
  },

  refreshAuctions() {
    this.loadAuctions(this.data.activeStatus, 1, true)
  },

  onImageError(event) {
    const index = event.currentTarget.dataset.index
    this.setData({ [`auctions[${index}].image_failed`]: true })
  },

  onSellerImageError(event) {
    const index = event.currentTarget.dataset.index
    this.setData({ [`auctions[${index}].seller.avatar_failed`]: true })
  },

  openAccount() {
    const user = auth.currentUser()
    this.setData({
      user,
      sheet: user ? 'edit' : 'login',
      profileError: '',
      avatarPath: '',
      nicknameLength: user ? Array.from(user.nickname).length : 0
    })
  },

  closeSheet() {
    if (this.data.busy) return
    this.setData({ sheet: '', avatarPath: '', profileError: '' })
  },

  async login() {
    if (this.data.busy) return
    this.setData({ busy: true, profileError: '' })
    try {
      const isNew = await auth.login()
      const user = auth.currentUser()
      this.setData({
        user,
        sheet: isNew ? 'welcome' : '',
        nicknameLength: Array.from(user.nickname).length,
        avatarFailed: false
      })
    } catch (err) {
      this.setData({ profileError: err.message })
    } finally {
      this.setData({ busy: false })
    }
  },

  onProfileAvatarError() {
    this.setData({ avatarFailed: true })
  },

  onChooseAvatar(event) {
    const avatarPath = event.detail.avatarUrl
    if (avatarPath) this.setData({ avatarPath, profileError: '' })
  },

  onNicknameInput(event) {
    this.setData({
      nicknameLength: Array.from(event.detail.value.trim()).length,
      profileError: ''
    })
  },

  async saveProfile(event) {
    if (this.data.busy) return
    const nickname = (event.detail.value.nickname || '').trim()
    const length = Array.from(nickname).length
    const { avatarPath, user } = this.data
    const nicknameChanged = nickname !== user.nickname
    if (nicknameChanged && (length < 1 || length > 16)) {
      this.setData({ nicknameLength: length, profileError: '昵称需要 1～16 个字符' })
      return
    }
    if (!avatarPath && !nicknameChanged) {
      this.closeSheet()
      return
    }

    const changes = {}
    if (nicknameChanged) changes.nickname = nickname
    this.setData({ busy: true, profileError: '' })
    try {
      await auth.updateProfile(changes, avatarPath)
      this.setData({
        user: auth.currentUser(),
        sheet: '',
        avatarPath: '',
        avatarFailed: false
      })
    } catch (err) {
      if (!auth.currentUser()) {
        this.setData({ user: null, sheet: 'login', avatarPath: '' })
      }
      this.setData({ profileError: err.message })
    } finally {
      this.setData({ busy: false })
    }
  },

  logout() {
    wx.showModal({
      title: '退出登录？',
      content: '退出后仍可以游客身份浏览。',
      confirmText: '退出登录',
      success: ({ confirm }) => {
        if (!confirm) return
        auth.logout()
        this.setData({ user: null, avatarFailed: false })
      }
    })
  }
})

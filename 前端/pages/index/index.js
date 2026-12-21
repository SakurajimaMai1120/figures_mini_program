const auth = require('../../utils/auth')

Page({
  data: {
    user: null,
    sheet: '',
    busy: false,
    error: '',
    avatarFailed: false,
    avatarPath: '',
    nicknameLength: 0
  },

  onLoad() {
    this.setData({ user: auth.currentUser() })
  },

  openAccount() {
    const user = auth.currentUser()
    this.setData({
      user,
      sheet: user ? 'edit' : 'login',
      error: '',
      nicknameLength: user ? Array.from(user.nickname).length : 0
    })
  },

  closeSheet() {
    if (this.data.busy) return
    this.setData({ sheet: '', avatarPath: '', error: '' })
  },

  async login() {
    if (this.data.busy) return
    this.setData({ busy: true, error: '' })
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
      this.setData({ error: err.message })
    } finally {
      this.setData({ busy: false })
    }
  },

  onAvatarError() {
    this.setData({ avatarFailed: true })
  },

  onChooseAvatar(event) {
    const avatarPath = event.detail.avatarUrl
    if (avatarPath) this.setData({ avatarPath, error: '' })
  },

  onNicknameInput(event) {
    this.setData({ nicknameLength: Array.from(event.detail.value.trim()).length, error: '' })
  },

  async saveProfile(event) {
    if (this.data.busy) return
    // 微信昵称可能在失焦后被原生组件清空，提交以表单实际值为准。
    const nickname = (event.detail.value.nickname || '').trim()
    const length = Array.from(nickname).length
    const { avatarPath, user } = this.data
    const nicknameChanged = nickname !== user.nickname
    if (nicknameChanged && (length < 1 || length > 16)) {
      this.setData({ nicknameLength: length, error: '昵称需要 1～16 个字符' })
      return
    }
    if (!avatarPath && !nicknameChanged) {
      this.closeSheet()
      return
    }

    const changes = {}
    if (nicknameChanged) changes.nickname = nickname
    this.setData({ busy: true, error: '' })
    try {
      await auth.updateProfile(changes, avatarPath)
      this.setData({
        user: auth.currentUser(), sheet: '', avatarPath: '', avatarFailed: false
      })
    } catch (err) {
      if (!auth.currentUser()) {
        this.setData({ user: null, sheet: 'login', avatarPath: '' })
      }
      this.setData({ error: err.message })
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

const auth = require('./utils/auth')

App({
  onLaunch() {
    // 游客启动只恢复本地会话，不主动申请微信登录凭证。
    auth.restore()
  }
})

App({
  globalData: {
    apiBase: 'http://localhost:8080/api/v1',
    userInfo: null,
    token: wx.getStorageSync('token') || null
  },
  onLaunch() {
    const token = wx.getStorageSync('token')
    if (token) {
      this.globalData.token = token
      this.fetchUserInfo()
    }
  },
  fetchUserInfo() {
    wx.request({
      url: this.globalData.apiBase + '/user/me',
      header: { Authorization: 'Bearer ' + this.globalData.token },
      success: (res) => {
        if (res.data && res.data.code === 0) {
          this.globalData.userInfo = res.data.data
        }
      }
    })
  },
  login(code, userInfo, cb) {
    wx.request({
      url: this.globalData.apiBase + '/auth/login',
      method: 'POST',
      data: {
        code,
        nickname: userInfo.nickName || '',
        avatar: userInfo.avatarUrl || ''
      },
      success: (res) => {
        if (res.data && res.data.code === 0) {
          const token = res.data.data.token
          wx.setStorageSync('token', token)
          this.globalData.token = token
          this.globalData.userInfo = res.data.data.user
          cb && cb(null, res.data.data)
        } else {
          cb && cb(res.data.message || '登录失败')
        }
      },
      fail: (err) => cb && cb(err.errMsg)
    })
  }
})

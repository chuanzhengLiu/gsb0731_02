const app = getApp()

Page({
  data: {
    userInfo: null,
    logged: false
  },
  onShow() {
    this.setData({
      logged: !!app.globalData.token,
      userInfo: app.globalData.userInfo
    })
  },
  login() {
    // 注意：wx.getUserProfile 必须由用户点击手势直接触发，
    // 不能放在 wx.login 的异步回调里，否则会报 “can only be invoked by user TAP gesture” 而静默失败。
    wx.getUserProfile({
      desc: '用于展示用户头像昵称',
      complete: (profile) => {
        const userInfo = (profile && profile.userInfo) || {}
        wx.login({
          success: (res) => {
            if (!res.code) {
              wx.showToast({ title: '获取登录凭证失败', icon: 'none' })
              return
            }
            app.login(res.code, userInfo, (err, data) => {
              if (err) {
                wx.showToast({ title: (err && err.message) || err || '登录失败', icon: 'none' })
                return
              }
              this.setData({ logged: true, userInfo: data.user })
            })
          },
          fail: () => wx.showToast({ title: '登录失败，请重试', icon: 'none' })
        })
      }
    })
  },
  goPlants() {
    wx.switchTab({ url: '/pages/plants/plants' })
  },
  goPropagation() {
    wx.navigateTo({ url: '/pages/propagation/propagation' })
  },
  goDiagnosis() {
    wx.navigateTo({ url: '/pages/diagnosis/diagnosis' })
  }
})

const api = require('../../utils/api')
const util = require('../../utils/util')
const app = getApp()

Page({
  data: {
    plants: [],
    todayTasks: [],
    posts: [],
    logged: false,
    userInfo: null
  },
  onLoad() {
    this.checkLogin()
  },
  onShow() {
    if (app.globalData.token) {
      this.setData({ logged: true, userInfo: app.globalData.userInfo })
      this.loadPlants()
      this.loadTasks()
      this.loadPosts()
    }
  },
  checkLogin() {
    if (!app.globalData.token) {
      wx.showModal({
        title: '提示',
        content: '登录后可管理您的多肉',
        success: (res) => {
          if (res.confirm) this.login()
        }
      })
    }
  },
  login() {
    // wx.getUserProfile 必须由点击手势直接触发，不能嵌在 wx.login 的异步回调里，
    // 否则会因失去用户手势上下文而静默失败（点击无反应）。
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
              this.onShow()
            })
          },
          fail: () => wx.showToast({ title: '登录失败，请重试', icon: 'none' })
        })
      }
    })
  },
  async loadPlants() {
    try {
      const list = await api.getPlants()
      this.setData({ plants: list.slice(0, 4) })
    } catch (e) {}
  },
  async loadTasks() {
    try {
      const today = util.formatTime(new Date())
      const tasks = await api.getTasks({ start: today, end: today })
      this.setData({ todayTasks: tasks.map(t => ({ ...t, type_text: util.taskTypeText(t.type) })) })
    } catch (e) {}
  },
  async loadPosts() {
    try {
      const posts = await api.getPosts(1)
      this.setData({ posts: posts.slice(0, 3).map(p => ({ ...p, created_at: util.formatTime(p.created_at) })) })
    } catch (e) {}
  },
  goPlantDetail(e) {
    wx.navigateTo({ url: '/pages/plant-detail/plant-detail?id=' + e.currentTarget.dataset.id })
  },
  goAddPlant() {
    wx.navigateTo({ url: '/pages/add-plant/add-plant' })
  },
  goCalendar() {
    wx.switchTab({ url: '/pages/calendar/calendar' })
  },
  goCommunity() {
    wx.switchTab({ url: '/pages/community/community' })
  },
  completeTask(e) {
    const id = e.currentTarget.dataset.id
    api.completeTask(id).then(() => this.loadTasks())
  }
})

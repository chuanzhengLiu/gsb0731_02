const api = require('../../utils/api')

Page({
  data: {
    plants: [],
    status: ''
  },
  onShow() {
    this.load()
  },
  async load() {
    try {
      const list = await api.getPlants(this.data.status)
      this.setData({ plants: list })
    } catch (e) {}
  },
  changeStatus(e) {
    this.setData({ status: e.currentTarget.dataset.status })
    this.load()
  },
  goDetail(e) {
    wx.navigateTo({ url: '/pages/plant-detail/plant-detail?id=' + e.currentTarget.dataset.id })
  },
  goAdd() {
    wx.navigateTo({ url: '/pages/add-plant/add-plant' })
  }
})

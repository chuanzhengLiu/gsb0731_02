const api = require('../../utils/api')
const util = require('../../utils/util')

Page({
  data: {
    plantId: null,
    recordAt: util.formatTime(new Date()),
    images: [],
    height: '',
    width: '',
    note: ''
  },
  onLoad(options) {
    this.setData({ plantId: options.plant_id })
  },
  async chooseImages() {
    const res = await wx.chooseMedia({ count: 9, mediaType: ['image'] })
    const urls = []
    wx.showLoading({ title: '上传中' })
    for (const file of res.tempFiles) {
      const url = await api.uploadImage(file.tempFilePath)
      urls.push(url)
    }
    wx.hideLoading()
    this.setData({ images: this.data.images.concat(urls) })
  },
  inputChange(e) {
    const key = e.currentTarget.dataset.key
    this.setData({ [key]: e.detail.value })
  },
  async submit() {
    try {
      await api.createRecord({
        plant_id: Number(this.data.plantId),
        record_at: this.data.recordAt,
        images: JSON.stringify(this.data.images),
        height: parseFloat(this.data.height) || 0,
        width: parseFloat(this.data.width) || 0,
        note: this.data.note
      })
      wx.showToast({ title: '记录成功', icon: 'success' })
      setTimeout(() => wx.navigateBack(), 1000)
    } catch (e) {}
  }
})

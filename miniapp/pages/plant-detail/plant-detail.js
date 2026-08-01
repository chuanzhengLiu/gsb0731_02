const api = require('../../utils/api')
const util = require('../../utils/util')

Page({
  data: {
    plant: {},
    records: [],
    tasks: []
  },
  onLoad(options) {
    this.plantId = options.id
  },
  onShow() {
    // 每次显示都刷新，从记录页返回后能看到新增的生长记录
    if (this.plantId) this.load()
  },
  async load() {
    try {
      const [plant, records, tasks] = await Promise.all([
        api.getPlant(this.plantId),
        api.getRecords(this.plantId),
        api.getTasks({ type: '' })
      ])
      this.setData({
        plant,
        records: records.map(r => ({
          ...r,
          record_at: util.formatTime(r.record_at),
          images_list: r.images ? JSON.parse(r.images) : []
        })),
        tasks: tasks.filter(t => t.plant_id == this.plantId).slice(0, 5).map(t => ({ ...t, type_text: util.taskTypeText(t.type) }))
      })
    } catch (e) {}
  },
  goRecord() {
    wx.navigateTo({ url: '/pages/record/record?plant_id=' + this.plantId })
  },
  goDiagnosis() {
    wx.navigateTo({ url: '/pages/diagnosis/diagnosis' })
  },
  goEdit() {
    wx.navigateTo({ url: '/pages/add-plant/add-plant?id=' + this.plantId })
  },
  previewImage(e) {
    const urls = e.detail.urls
    wx.previewImage({ urls, current: urls[0] })
  }
})

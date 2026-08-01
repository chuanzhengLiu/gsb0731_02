const api = require('../../utils/api')

const util = require('../../utils/util')

Page({
  data: {
    speciesList: [],
    form: {
      species_id: null,
      name: '',
      species_name: '',
      pot_size: '',
      acquired_at: '',
      status: 'healthy',
      location: '',
      note: '',
      avatar: ''
    },
    statusOptions: ['healthy', 'sick', 'dormant'],
    customSpecies: false,
    search: ''
  },
  onLoad(options) {
    if (options.id) {
      this.loadPlant(options.id)
    }
    this.loadSpecies()
  },
  async loadSpecies() {
    const list = await api.getSpecies({ search: this.data.search, size: 50 })
    this.setData({ speciesList: list })
  },
  async loadPlant(id) {
    const p = await api.getPlant(id)
    this.setData({
      form: {
        id: p.id,
        species_id: p.species_id,
        name: p.name,
        species_name: p.species_name,
        pot_size: p.pot_size,
        acquired_at: p.acquired_at ? util.formatTime(p.acquired_at) : '',
        status: p.status,
        location: p.location,
        note: p.note,
        avatar: p.avatar
      }
    })
  },
  onSearch(e) {
    this.setData({ search: e.detail.value })
    this.loadSpecies()
  },
  pickSpecies(e) {
    const sp = e.currentTarget.dataset.item
    this.setData({
      'form.species_id': sp.id,
      'form.species_name': sp.name,
      customSpecies: false,
      speciesList: []
    })
  },
  toggleCustom() {
    this.setData({
      customSpecies: !this.data.customSpecies,
      'form.species_id': null,
      'form.species_name': '',
      speciesList: []
    })
  },
  inputChange(e) {
    const key = e.currentTarget.dataset.key
    this.setData({ ['form.' + key]: e.detail.value })
  },
  async chooseAvatar() {
    const res = await wx.chooseMedia({ count: 1, mediaType: ['image'] })
    const url = await api.uploadImage(res.tempFiles[0].tempFilePath)
    this.setData({ 'form.avatar': url })
  },
  async submit() {
    try {
      if (this.data.form.id) {
        await api.updatePlant(this.data.form.id, this.data.form)
      } else {
        await api.createPlant(this.data.form)
      }
      wx.showToast({ title: '保存成功', icon: 'success' })
      setTimeout(() => wx.navigateBack(), 1000)
    } catch (e) {}
  }
})

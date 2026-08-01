const api = require('../../utils/api')

Page({
  data: {
    list: [],
    form: { method: 'leaf', species_name: '', note: '', status: '进行中' },
    showForm: false,
    methodOptions: ['leaf', 'cutting'],
    methodLabels: ['叶插', '砍头']
  },
  onShow() {
    this.load()
  },
  async load() {
    try {
      const list = await api.getPropagations()
      this.setData({ list })
    } catch (e) {}
  },
  toggleForm() {
    this.setData({ showForm: !this.data.showForm })
  },
  inputChange(e) {
    const key = e.currentTarget.dataset.key
    let value = e.detail.value
    if (key === 'method') {
      value = this.data.methodOptions[value]
    }
    this.setData({ ['form.' + key]: value })
  },
  async submit() {
    try {
      await api.createPropagation(this.data.form)
      this.setData({ showForm: false, form: { method: 'leaf', species_name: '', note: '', status: '进行中' } })
      this.load()
    } catch (e) {}
  }
})

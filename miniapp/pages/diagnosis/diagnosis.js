const api = require('../../utils/api')

Page({
  data: {
    symptoms: ['叶片化水', '徒长', '黑腐', '叶片发皱', '叶片掉落', '烟煤病', '蚧壳虫'].map(name => ({ name, checked: false })),
    selected: [],
    results: []
  },
  toggleSymptom(e) {
    const idx = e.currentTarget.dataset.index
    const symptoms = this.data.symptoms
    symptoms[idx].checked = !symptoms[idx].checked
    const selected = symptoms.filter(s => s.checked).map(s => s.name)
    this.setData({ symptoms, selected })
  },
  async diagnose() {
    try {
      const res = await api.getDiagnosis(this.data.selected)
      this.setData({ results: res })
    } catch (e) {}
  }
})

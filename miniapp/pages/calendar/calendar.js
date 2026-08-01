const api = require('../../utils/api')
const util = require('../../utils/util')

Page({
  data: {
    year: new Date().getFullYear(),
    month: new Date().getMonth() + 1,
    weekDays: ['日', '一', '二', '三', '四', '五', '六'],
    days: [],
    tasks: {}
  },
  onShow() {
    this.loadCalendar()
  },
  changeMonth(e) {
    const delta = e.currentTarget.dataset.delta
    const d = new Date(this.data.year, this.data.month - 1 + parseInt(delta), 1)
    this.setData({ year: d.getFullYear(), month: d.getMonth() + 1 })
    this.loadCalendar()
  },
  async loadCalendar() {
    try {
      const raw = await api.getCalendar(this.data.year, this.data.month)
      const tasks = {}
      for (const day in raw) {
        tasks[day] = raw[day].map(t => ({ ...t, type_text: util.taskTypeText(t.type) }))
      }
      this.setData({ tasks })
      this.renderDays()
    } catch (e) {}
  },
  renderDays() {
    const { year, month } = this.data
    const firstDay = new Date(year, month - 1, 1).getDay()
    const total = new Date(year, month, 0).getDate()
    const today = new Date()
    const todayKey = `${today.getFullYear()}-${String(today.getMonth() + 1).padStart(2, '0')}-${String(today.getDate()).padStart(2, '0')}`
    const days = []
    for (let i = 0; i < firstDay; i++) days.push({})
    for (let d = 1; d <= total; d++) {
      const key = `${year}-${String(month).padStart(2, '0')}-${String(d).padStart(2, '0')}`
      days.push({ day: d, key, tasks: this.data.tasks[key] || [], today: key === todayKey })
    }
    this.setData({ days })
  },
  completeTask(e) {
    const id = e.currentTarget.dataset.id
    api.completeTask(id).then(() => this.loadCalendar())
  }
})

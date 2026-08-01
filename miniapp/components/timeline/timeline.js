Component({
  properties: {
    records: { type: Array, value: [] }
  },
  methods: {
    preview(e) {
      const urls = e.currentTarget.dataset.urls
      this.triggerEvent('preview', { urls })
    }
  }
})

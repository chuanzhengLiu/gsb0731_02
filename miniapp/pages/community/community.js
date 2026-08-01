const api = require('../../utils/api')
const app = getApp()

const util = require('../../utils/util')

Page({
  data: {
    posts: [],
    page: 1,
    content: '',
    images: []
  },
  onShow() {
    this.setData({ page: 1 })
    this.load()
  },
  async load() {
    try {
      const posts = await api.getPosts(this.data.page)
      const formatted = posts.map(p => ({
        ...p,
        images_list: p.images ? JSON.parse(p.images) : [],
        created_at: util.formatTime(p.created_at)
      }))
      this.setData({ posts: this.data.page === 1 ? formatted : this.data.posts.concat(formatted) })
    } catch (e) {}
  },
  onReachBottom() {
    this.setData({ page: this.data.page + 1 })
    this.load()
  },
  async chooseImages() {
    const res = await wx.chooseMedia({ count: 9, mediaType: ['image'] })
    const urls = []
    wx.showLoading({ title: '上传中' })
    for (const f of res.tempFiles) {
      urls.push(await api.uploadImage(f.tempFilePath))
    }
    wx.hideLoading()
    this.setData({ images: urls })
  },
  inputChange(e) {
    this.setData({ content: e.detail.value })
  },
  async submitPost() {
    try {
      await api.createPost({ content: this.data.content, images: JSON.stringify(this.data.images), is_public: true })
      this.setData({ content: '', images: [] })
      this.load()
    } catch (e) {}
  },
  async like(e) {
    const id = e.currentTarget.dataset.id
    const idx = e.currentTarget.dataset.index
    const res = await api.toggleLike(id)
    const posts = this.data.posts
    posts[idx].liked = res.liked
    posts[idx].like_count += res.liked ? 1 : -1
    this.setData({ posts })
  },
  async toggleComments(e) {
    const idx = e.currentTarget.dataset.index
    const id = e.currentTarget.dataset.id
    if (this.data.posts[idx].showComments) {
      this.setData({ ['posts[' + idx + '].showComments']: false })
      return
    }
    try {
      const comments = await api.getComments(id)
      this.setData({
        ['posts[' + idx + '].comments']: comments || [],
        ['posts[' + idx + '].showComments']: true
      })
    } catch (e) {}
  },
  commentInput(e) {
    const idx = e.currentTarget.dataset.index
    // 只更新对应项，避免整列表重渲染导致输入框失焦
    this.setData({ ['posts[' + idx + '].commentText']: e.detail.value })
  },
  async submitComment(e) {
    const idx = e.currentTarget.dataset.index
    const id = e.currentTarget.dataset.id
    const text = (this.data.posts[idx].commentText || '').trim()
    if (!text) {
      wx.showToast({ title: '请输入评论内容', icon: 'none' })
      return
    }
    try {
      await api.createComment(id, text)
      // 重新拉取以获得昵称/头像
      const comments = await api.getComments(id)
      this.setData({
        ['posts[' + idx + '].comments']: comments || [],
        ['posts[' + idx + '].comment_count']: (this.data.posts[idx].comment_count || 0) + 1,
        ['posts[' + idx + '].commentText']: '',
        ['posts[' + idx + '].showComments']: true
      })
    } catch (e) {}
  }
})

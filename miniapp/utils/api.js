const app = getApp()

const request = (options) => {
  return new Promise((resolve, reject) => {
    wx.request({
      url: app.globalData.apiBase + options.url,
      method: options.method || 'GET',
      data: options.data || {},
      header: {
        'Content-Type': 'application/json',
        Authorization: 'Bearer ' + (app.globalData.token || '')
      },
      success: (res) => {
        if (res.statusCode === 401) {
          wx.removeStorageSync('token')
          app.globalData.token = null
          wx.showToast({ title: '请重新登录', icon: 'none' })
          return reject(new Error('unauthorized'))
        }
        const data = res.data || {}
        if (data.code === 0) {
          resolve(data.data)
        } else {
          const msg = data.message || '请求失败'
          wx.showToast({ title: msg, icon: 'none' })
          reject(new Error(msg))
        }
      },
      fail: reject
    })
  })
}

module.exports = {
  request,
  login: (code, userInfo) => request({ url: '/auth/login', method: 'POST', data: { code, nickname: userInfo.nickName, avatar: userInfo.avatarUrl } }),
  getMe: () => request({ url: '/user/me' }),
  getPlants: (status) => request({ url: '/plants', data: { status } }),
  getPlant: (id) => request({ url: '/plants/' + id }),
  createPlant: (data) => request({ url: '/plants', method: 'POST', data }),
  updatePlant: (id, data) => request({ url: '/plants/' + id, method: 'PUT', data }),
  deletePlant: (id) => request({ url: '/plants/' + id, method: 'DELETE' }),
  getSpecies: (params) => request({ url: '/species', data: params }),
  getCalendar: (year, month) => request({ url: '/care-tasks/calendar', data: { year, month } }),
  getTasks: (params) => request({ url: '/care-tasks', data: params }),
  completeTask: (id, note) => request({ url: '/care-tasks/' + id + '/complete', method: 'POST', data: { note } }),
  getRecords: (plantId) => request({ url: '/growth-records/plant/' + plantId }),
  createRecord: (data) => request({ url: '/growth-records', method: 'POST', data }),
  getPropagations: () => request({ url: '/propagations' }),
  createPropagation: (data) => request({ url: '/propagations', method: 'POST', data }),
  getDiagnosis: (symptoms) => request({ url: '/diagnosis', method: 'POST', data: { symptoms } }),
  getPosts: (page) => request({ url: '/posts', data: { page } }),
  createPost: (data) => request({ url: '/posts', method: 'POST', data }),
  toggleLike: (id) => request({ url: '/posts/' + id + '/like', method: 'POST' }),
  getComments: (id) => request({ url: '/posts/' + id + '/comments' }),
  createComment: (id, content) => request({ url: '/posts/' + id + '/comments', method: 'POST', data: { content } }),
  uploadImage: (filePath) => {
    return new Promise((resolve, reject) => {
      wx.uploadFile({
        url: app.globalData.apiBase + '/upload/image',
        filePath,
        name: 'file',
        header: { Authorization: 'Bearer ' + (app.globalData.token || '') },
        success: (res) => {
          const data = JSON.parse(res.data)
          if (data.code === 0) {
            resolve(data.data.url)
          } else {
            reject(new Error(data.message))
          }
        },
        fail: reject
      })
    })
  }
}

// pages/borrow/index.js
import {borrowBook} from '../../api/book'
Page({

  /**
   * 页面的初始数据
   */
  data: {
    book:{}
  },

  /**
   * 生命周期函数--监听页面加载
   */
  onLoad(options) {
    var book = JSON.parse(options.book)
    this.setData({
      book: book
    })
  },

  /**
   * 生命周期函数--监听页面初次渲染完成
   */
  onReady() {

  },

  /**
   * 生命周期函数--监听页面显示
   */
  onShow() {

  },

  /**
   * 生命周期函数--监听页面隐藏
   */
  onHide() {

  },

  /**
   * 生命周期函数--监听页面卸载
   */
  onUnload() {

  },

  /**
   * 页面相关事件处理函数--监听用户下拉动作
   */
  onPullDownRefresh() {

  },

  /**
   * 页面上拉触底事件的处理函数
   */
  onReachBottom() {

  },

  /**
   * 用户点击右上角分享
   */
  onShareAppMessage() {

  },
  onConfirm: function () {
    borrowBook(this.data.book.isbn).then(() =>{
      wx.navigateBack({
        delta: 1 // 返回上一级页面，默认就是 1
      })
    }).catch(()=> {
      wx.showModal({
        title: '提示',
        content: '借书失败',
      })
    })
    
  },
  onCancel: function() {
    wx.navigateBack({
      delta: 1 // 返回上一级页面，默认就是 1
    })
  }
})
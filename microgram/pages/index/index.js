import { bookInfo } from "../../api/book"

// pages/index/index.js
Page({

  /**
   * 页面的初始数据
   */
  data: {

  },

  /**
   * 生命周期函数--监听页面加载
   */
  onLoad(options) {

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

  onBorrow: function() {
        //测试
        var book
        // bookInfo("9787576354232").then(res=>{
        //     book = res.data
        //     wx.navigateTo({
        //       url: `/pages/borrow/index?book=${JSON.stringify(book)}`
        //     })
        // })

    wx.scanCode({
      onlyFromCamera: true, // 只允许从相机扫码
      success(res) {
        // console.log(res.result) // 这里就是扫描到的ISBN码
        //跳转借书页面
        bookInfo(res.result).then(res=>{
            book = res.data
            wx.navigateTo({
              url: `/pages/borrow/index?book=${JSON.stringify(book)}`
            })
        })
      }
    })
  },
  onReturn: function() {
      //测试
      var book
    wx.scanCode({
      onlyFromCamera: true, // 只允许从相机扫码
      success(res) {
        //跳转还书页面
        book = bookInfo(res.result).then(res=>{
          book = res.data
          wx.navigateTo({
            url: `/pages/return/index?book=${JSON.stringify(book)}`
          })
        })
        
      }
    })
  }
})


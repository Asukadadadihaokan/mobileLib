// app.js
import config from './config';
import Mock from './mock/index';
import createBus from './utils/eventBus';
import { jscode2session }  from './api/jscode2seesion'

if (config.isMock) {
  Mock();
}

App({
  onLaunch() {
    const updateManager = wx.getUpdateManager();

    updateManager.onCheckForUpdate((res) => {
      // console.log(res.hasUpdate)
    });

    updateManager.onUpdateReady(() => {
      wx.showModal({
        title: '更新提示',
        content: '新版本已经准备好，是否重启应用？',
        success(res) {
          if (res.confirm) {
            updateManager.applyUpdate();
          }
        },
      });
    });

    wx.startLocalServiceDiscovery({
      // 当前手机所连的局域网下有一个 _http._tcp. 类型的服务
      serviceType: '_http._tcp.local.',
      success: (res) => {
        console.log(res)
      } ,
      fail: (res) => {
        console.log(res)
      } 
    })

    wx.login({
        success: (res) => {
          jscode2session(res.code).then( (res) => {
            var jwt = res.token
            wx.setStorageSync('access_token', jwt)
            
          }).catch(()=>{
            wx.showModal({
              title: '登录提示',
              content: '登陆失败',
              showCancel: false,
            })
          })
        },
      })

      // 判断jwt是否存在
      //测试
      // wx.setStorageSync('access_token', "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3NjAzMjYzNzgsIm9wZW5pZCI6Im8xbFhLNkVXa2h3VG4zTzQ5aWliVU1kdnFIWmsiLCJvcmlnX2lhdCI6MTc2MDMyMjc3OH0._bn97BMvOAsBhgrLH80cvoQvHbu7dNpfEzafnvVaGNk")
      
      // if (!wx.getStorageSync('access_token')) {
      //   wx.showModal({
      //     title: '登录提示',
      //     content: '请先登录',
      //     showCancel: false,
      //   })
      // } 
  },
  /** 全局事件总线 */
  eventBus: createBus(),
});

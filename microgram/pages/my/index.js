import { updateUsername, userInfo } from '~/api/user'
Page({
  data: {
    isLoad: false,
    service: [],
    personalInfo: {},
    gridList: [
      {
        name: '管理员录入',
        icon: 'add',
        url: '/pages/my/add/index',
      },
      {
        name: '借阅记录',
        icon: 'root-list',
        url: '/pages/my/record/index',
      },
      {
        name: '我的在借',
        icon: 'search',
        url: '/pages/my/borrowing/index',
      }
    ],
    user: {},
    visible: false,
    username: "",
    showName: ""
  },

  onLoad(options) {
  },

  async onShow() {
    const Token = wx.getStorageSync('access_token');
    // const personalInfo = await this.getPersonalInfo();

    if (Token) {
      this.setData({
        isLoad: true,
      });
    }

    userInfo().then(res=>{
      this.setData({
        user: res.data,
        showName: res.data.username
      })
    })
  },

  onLogin(e) {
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
  },

  onEleClick(e) {
    const { name, url } = e.currentTarget.dataset.data;
    
    switch (url) {
      case '/pages/my/add/index':
        wx.scanCode({
          onlyFromCamera: true, // 只允许从相机扫码
          success(res) {
            wx.navigateTo({
              url: `/pages/my/add/index?isbn=${res.result}`})
            }
          }
        )
        //9787010018331

        // wx.navigateTo({
        //   url: `/pages/my/add/index?isbn=9787512669956`})
        break
      case '/pages/my/record/index':
        wx.navigateTo({ url: url });
        break
      case '/pages/my/borrowing/index':
        wx.navigateTo({ url: url });
        break
    }
  },
  
  onClickUpdateUsername() {
    this.setData({
      visible: true
    })
    console.log(111)
  },
  onVisibleChange(e) {
    this.setData({
      visible: e.detail.visible,
      username: ""
    });
  },
  onUpdateUsername() {
    updateUsername(this.data.username).then(res=>{
      this.setData({
        visible: false,
        showName: this.data.username
      })
    })
  }
});

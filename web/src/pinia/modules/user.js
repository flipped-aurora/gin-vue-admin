import { login, exchangeSsoTicket, getUserInfo } from '@/api/user'
import { jsonInBlacklist } from '@/api/jwt'
import router from '@/router/index'
import { ElLoading, ElMessage } from 'element-plus'
import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { useRouterStore } from './router'
import { useCookies } from '@vueuse/integrations/useCookies'
import { useStorage } from '@vueuse/core'

import { useAppStore } from '@/pinia'

export const useUserStore = defineStore('user', () => {
  const appStore = useAppStore()
  const loadingInstance = ref(null)

  const userInfo = ref({
    uuid: '',
    nickName: '',
    headerImg: '',
    authority: {}
  })
  const token = useStorage('token', '')
  const xToken = useCookies()
  const currentToken = computed(() => token.value || xToken.get('x-token') || '')

  const setUserInfo = (val) => {
    userInfo.value = val
    if (val.originSetting) {
      Object.keys(appStore.config).forEach((key) => {
        if (val.originSetting[key] !== undefined) {
          appStore.config[key] = val.originSetting[key]
        }
      })
    }
  }

  const setToken = (val) => {
    token.value = val
    xToken.value = val
  }

  const NeedInit = async () => {
    await ClearStorage()
    await router.push({ name: 'Init', replace: true })
  }

  const ResetUserInfo = (value = {}) => {
    userInfo.value = {
      ...userInfo.value,
      ...value
    }
  }
  /* 获取用户信息*/
  const GetUserInfo = async () => {
    const res = await getUserInfo()
    if (res.code === 0) {
      setUserInfo(res.data.userInfo)
    }
    return res
  }
  /* 写入登录态并初始化路由（密码登录与一次性免登票据复用） */
  const completeLoginSession = async (data) => {
    setUserInfo(data.user)
    setToken(data.token)

    // 初始化路由信息
    const routerStore = useRouterStore()
    await routerStore.SetAsyncRouter()
    const asyncRouters = routerStore.asyncRouters

    // 注册到路由表里
    asyncRouters.forEach((asyncRouter) => {
      router.addRoute(asyncRouter)
    })

    if (router.currentRoute.value.query.redirect) {
      await router.replace(router.currentRoute.value.query.redirect)
      return true
    }

    if (!router.hasRoute(userInfo.value.authority.defaultRouter)) {
      ElMessage.error('不存在可以登陆的首页，请联系管理员进行配置')
    } else {
      await router.replace({ name: userInfo.value.authority.defaultRouter })
    }

    const isWindows = /windows/i.test(navigator.userAgent)
    window.localStorage.setItem('osType', isWindows ? 'WIN' : 'MAC')
    return true
  }

  /* 登录*/
  const LoginIn = async (loginInfo) => {
    try {
      loadingInstance.value = ElLoading.service({
        fullscreen: true,
        text: '登录中，请稍候...'
      })

      const res = await login(loginInfo)

      if (res.code !== 0) {
        return false
      }
      return await completeLoginSession(res.data)
    } catch (error) {
      console.error('LoginIn error:', error)
      return false
    } finally {
      loadingInstance.value?.close()
    }
  }

  /* 通过桌面端签发的一次性票据一键免登 */
  const LoginBySsoTicket = async (ticket) => {
    try {
      const res = await exchangeSsoTicket({ ticket })
      if (res.code !== 0 || !res.data?.token) {
        return {
          ok: false,
          msg: res.msg || '免登票据无效或已过期'
        }
      }
      await completeLoginSession(res.data)
      return { ok: true, msg: '' }
    } catch (error) {
      return {
        ok: false,
        msg: error?.message || '一键登录失败，请重试'
      }
    }
  }
  /* 登出*/
  const LoginOut = async () => {
    const res = await jsonInBlacklist()

    // 登出失败
    if (res.code !== 0) {
      return
    }

    await ClearStorage()

    // 把路由定向到登录页，无需等待直接reload
    router.push({ name: 'Login', replace: true })
    window.location.reload()
  }
  /* 清理数据 */
  const ClearStorage = async () => {
    token.value = ''
    // 使用remove方法正确删除cookie
    xToken.remove()
    sessionStorage.clear()
    // 清理所有相关的localStorage项
    localStorage.removeItem('originSetting')
    localStorage.removeItem('token')
  }

  return {
    userInfo,
    token: currentToken,
    NeedInit,
    ResetUserInfo,
    GetUserInfo,
    LoginIn,
    LoginBySsoTicket,
    LoginOut,
    setToken,
    loadingInstance,
    ClearStorage
  }
})

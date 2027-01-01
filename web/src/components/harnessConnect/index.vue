<template>
  <el-dialog
    v-model="visible"
    :title="dialogTitle"
    width="560px"
    destroy-on-close
    append-to-body
  >
    <div class="space-y-4">
      <div class="rounded border border-gray-200 bg-gray-50 p-3 text-xs leading-relaxed text-gray-600 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300 space-y-1">
        <div>已自动识别当前部署环境的真实路由，无需记忆或手填 <code>/api</code>、<code>/mcp</code> 等反代路径：</div>
        <div>
          <strong>后台网页：</strong>
          <code class="ml-1 break-all">{{ desktopConnectInfo.adminWebUrl }}</code>
        </div>
        <div>
          <strong>后端 API：</strong>
          <code class="ml-1 break-all">{{ desktopConnectInfo.serverUrl }}</code>
        </div>
        <div v-if="isLoggedIn && currentAccountLabel">
          <strong>当前账号：</strong>
          <span class="ml-1">{{ currentAccountLabel }}</span>
          <span class="ml-1.5 text-gray-500 dark:text-slate-400">（将签发 45 秒一次性免登票据，唤起后自动配置环境并登录）</span>
        </div>
      </div>

      <div class="space-y-2">
        <div class="text-xs font-medium">
          {{
            isLoggedIn
              ? '方式一：直接唤起本机已安装的 GVA Harness 桌面端并自动登录（推荐）'
              : '方式一：直接唤起本机已安装的 GVA Harness 桌面端（推荐）'
          }}
        </div>
        <el-button
          type="primary"
          class="w-full"
          :loading="launching"
          @click="launchHarnessDesktop"
        >
          {{ launchButtonText }}
        </el-button>
        <div class="flex flex-wrap items-center justify-between gap-2 rounded border border-dashed border-gray-200 bg-gray-50 px-3 py-2 text-xs text-gray-500 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-400">
          <span>尚未安装 GVA Harness 桌面端？</span>
          <a
            :href="HARNESS_DOWNLOAD_URL"
            target="_blank"
            rel="noopener noreferrer"
            class="font-medium text-blue-600 hover:underline dark:text-blue-400"
            @click.prevent="handleDirectDownloadClick"
          >
            前往官网下载 →
          </a>
        </div>
      </div>

      <div class="space-y-2">
        <div class="text-xs font-medium">
          方式二：复制连接码发给团队成员（不含个人登录凭证，粘贴到客户端「后台地址或连接码」框即自动完成配置）
        </div>
        <el-input
          :model-value="desktopConnectCode"
          type="textarea"
          :rows="3"
          readonly
        />
        <div class="flex justify-end gap-2">
          <el-button
            class="!ml-0"
            @click="copyDesktopValue(desktopConnectInfo.serverUrl, '后端 API 地址')"
          >
            仅复制 API 地址
          </el-button>
          <el-button
            type="primary"
            plain
            class="!ml-0"
            @click="copyDesktopValue(desktopConnectCode, '一键连接码')"
          >
            复制连接码
          </el-button>
        </div>
      </div>
    </div>
  </el-dialog>
</template>

<script setup>
import { computed, onBeforeUnmount, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { createSsoTicket } from '@/api/user'
import { useUserStore } from '@/pinia/modules/user'

defineOptions({
  name: 'HarnessConnectDialog'
})

const HARNESS_DOWNLOAD_URL = 'https://gin-vue-admin.com/gva-harness.html'
const LAUNCH_FALLBACK_DELAY_MS = 1800

const visible = defineModel({
  type: Boolean,
  default: false
})

const props = defineProps({
  username: {
    type: String,
    default: ''
  },
  mode: {
    type: String,
    default: 'connect',
    validator: (value) => ['connect', 'login'].includes(value)
  }
})

const userStore = useUserStore()
const launching = ref(false)
let fallbackTimer = null
let cleanupListeners = null

const isLoggedIn = computed(() => {
  return (
    props.mode !== 'login' &&
    Boolean(userStore.token) &&
    Boolean(userStore.userInfo?.uuid || userStore.userInfo?.userName)
  )
})

const currentAccountLabel = computed(() => {
  const nick = String(userStore.userInfo?.nickName || '').trim()
  const uname = String(userStore.userInfo?.userName || '').trim()
  if (nick && uname && nick !== uname) {
    return `${nick}（${uname}）`
  }
  return nick || uname
})

const dialogTitle = computed(() => {
  return isLoggedIn.value
    ? '一键登录 GVA Harness 桌面端'
    : '一键打开 GVA Harness 桌面端'
})

const launchButtonText = computed(() => {
  if (launching.value) {
    return isLoggedIn.value
      ? '正在签发一次性票据并唤起...'
      : '正在唤起 GVA Harness...'
  }
  return isLoggedIn.value
    ? '一键登录 GVA Harness（自动配置环境并登录）'
    : '一键打开 GVA Harness 并自动填好连接信息'
})

const desktopConnectInfo = computed(() => {
  const origin = typeof window !== 'undefined' ? window.location.origin : ''
  const rawBaseApi = String(import.meta.env.VITE_BASE_API || '/api').trim()
  let serverUrl = rawBaseApi
  if (!/^https?:\/\//i.test(rawBaseApi)) {
    const cleanPath = rawBaseApi.startsWith('/') ? rawBaseApi : `/${rawBaseApi}`
    serverUrl = `${origin}${cleanPath}`.replace(/\/+$/, '')
  } else {
    serverUrl = rawBaseApi.replace(/\/+$/, '')
  }
  const hostname = typeof window !== 'undefined' ? window.location.hostname : ''
  const isLocal = hostname === 'localhost' || hostname === '127.0.0.1'
  return {
    name: isLocal ? '本机开发环境' : hostname || 'GVA 后台',
    envTag: isLocal ? 'dev' : 'prod',
    serverUrl,
    adminWebUrl: origin,
    username: String(props.username || userStore.userInfo?.userName || '').trim()
  }
})

const encodeBase64Url = (obj) => {
  const json = JSON.stringify(obj)
  const bytes = new TextEncoder().encode(json)
  let bin = ''
  bytes.forEach((b) => {
    bin += String.fromCharCode(b)
  })
  return btoa(bin).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/g, '')
}

const buildDeepLinkUrl = (payload) => {
  return `gva-harness://connect?code=${encodeURIComponent(encodeBase64Url(payload))}`
}

const buildClipboardHandoffCode = (payload) => {
  return `GVA-HANDOFF:${encodeBase64Url(payload)}`
}

const desktopConnectCode = computed(() => {
  return `GVA-CONNECT:${encodeBase64Url(desktopConnectInfo.value)}`
})

const clearFallbackMonitor = () => {
  if (fallbackTimer) {
    window.clearTimeout(fallbackTimer)
    fallbackTimer = null
  }
  if (cleanupListeners) {
    cleanupListeners()
    cleanupListeners = null
  }
}

const openDownloadPage = () => {
  const win = window.open(HARNESS_DOWNLOAD_URL, '_blank', 'noopener,noreferrer')
  return Boolean(win)
}

const writeClipboardText = async (text) => {
  try {
    await navigator.clipboard.writeText(text)
    return true
  } catch {
    return false
  }
}

const prepareInstallHandoffClipboard = async () => {
  const payload = {
    ...desktopConnectInfo.value
  }
  if (isLoggedIn.value) {
    try {
      const res = await createSsoTicket({ scene: 'install_handoff' })
      const ticket = String(res?.data?.ticket || '').trim()
      if (res?.code === 0 && ticket) {
        payload.ssoTicket = ticket
      }
    } catch {
      // 票据签发失败时仍保留环境连接信息，安装后可免填地址
    }
  }
  const handoffCode = buildClipboardHandoffCode(payload)
  const copied = await writeClipboardText(handoffCode)
  return {
    copied,
    hasTicket: Boolean(payload.ssoTicket),
    handoffCode
  }
}

const handleDirectDownloadClick = async () => {
  const handoff = await prepareInstallHandoffClipboard()
  openDownloadPage()
  if (handoff.copied && handoff.hasTicket) {
    ElMessage.success('已打开官网下载页；15 分钟内安装并打开 GVA Harness 即可一键确认登录')
  } else if (handoff.copied) {
    ElMessage.info('已打开官网下载页；安装并打开 GVA Harness 后可自动带入当前连接信息')
  }
}

const launchHarnessDesktop = async () => {
  if (launching.value) {
    return
  }
  clearFallbackMonitor()

  const payload = {
    ...desktopConnectInfo.value
  }

  if (isLoggedIn.value) {
    launching.value = true
    try {
      const res = await createSsoTicket({ scene: 'instant' })
      const ticket = String(res?.data?.ticket || '').trim()
      if (res?.code === 0 && ticket) {
        payload.ssoTicket = ticket
      } else {
        ElMessage.warning(res?.msg || '签发一次性免登票据失败，已改为仅带入连接信息打开')
      }
    } catch {
      ElMessage.warning('签发一次性免登票据失败，已改为仅带入连接信息打开')
    } finally {
      launching.value = false
    }
  }

  let appOpened = false
  const markOpened = () => {
    appOpened = true
    clearFallbackMonitor()
  }
  const handleVisibilityChange = () => {
    if (document.hidden) {
      markOpened()
    }
  }

  window.addEventListener('blur', markOpened, { once: true })
  document.addEventListener('visibilitychange', handleVisibilityChange)
  cleanupListeners = () => {
    window.removeEventListener('blur', markOpened)
    document.removeEventListener('visibilitychange', handleVisibilityChange)
  }

  window.location.href = buildDeepLinkUrl(payload)

  fallbackTimer = window.setTimeout(async () => {
    clearFallbackMonitor()
    if (appOpened || document.hidden) {
      return
    }
    const handoff = await prepareInstallHandoffClipboard()
    const opened = openDownloadPage()
    if (opened) {
      if (handoff.copied && handoff.hasTicket) {
        ElMessage.success('未检测到本机桌面端，已打开官网下载页；15 分钟内安装并打开 Harness 即可一键确认登录')
      } else if (handoff.copied) {
        ElMessage.info('未检测到本机桌面端，已打开官网下载页；安装并打开 Harness 后可自动带入当前连接信息')
      } else {
        ElMessage.info('未检测到本机已安装 GVA Harness 桌面端，已为您打开官网下载页')
      }
      return
    }
    try {
      await ElMessageBox.confirm(
        handoff.hasTicket
          ? '未检测到本机已安装 GVA Harness 桌面端。点击前往下载后，15 分钟内安装并打开桌面端即可自动识别并一键确认登录。'
          : '未检测到本机已安装 GVA Harness 桌面端。点击前往下载后，安装并打开桌面端可自动识别当前环境连接信息。',
        '未检测到 GVA Harness 桌面端',
        {
          confirmButtonText: '前往下载',
          cancelButtonText: '留在当前页',
          type: 'info'
        }
      )
      if (!handoff.copied) {
        await writeClipboardText(handoff.handoffCode)
      }
      openDownloadPage()
    } catch {
      // 用户选择留在当前页
    }
  }, LAUNCH_FALLBACK_DELAY_MS)
}

const copyDesktopValue = async (val, label) => {
  try {
    await navigator.clipboard.writeText(val)
    ElMessage.success(`已复制${label}`)
  } catch {
    ElMessage.warning('浏览器限制了自动复制，请手动全选复制')
  }
}

onBeforeUnmount(() => {
  clearFallbackMonitor()
})
</script>

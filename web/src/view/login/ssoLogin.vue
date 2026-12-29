<template>
  <div class="min-h-screen flex items-center justify-center bg-slate-50 dark:bg-slate-950 p-6">
    <div class="w-full max-w-sm rounded-xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-7 text-center shadow-sm">
      <div class="text-base font-semibold text-slate-900 dark:text-slate-100">
        {{ errorMsg ? '一键登录失败' : '正在安全验证登录态...' }}
      </div>
      <div class="mt-2 text-xs leading-relaxed text-slate-500 dark:text-slate-400">
        {{ errorMsg || '正在通过一次性免登票据为您加载后台工作台，请稍候。' }}
      </div>
      <div
        v-if="errorMsg"
        class="mt-5"
      >
        <el-button
          type="primary"
          @click="goLogin"
        >
          前往登录页
        </el-button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useUserStore } from '@/pinia/modules/user'

defineOptions({
  name: 'SsoLogin'
})

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()
const errorMsg = ref('')
const exchanging = ref(false)
let lastHandledTicket = ''

const goLogin = () => {
  router.replace({ name: 'Login' })
}

const handleTicket = async (rawTicket) => {
  const ticket = Array.isArray(rawTicket) ? rawTicket[0] : String(rawTicket || '').trim()
  if (!ticket) {
    if (!exchanging.value && !lastHandledTicket) {
      errorMsg.value = '缺少有效的一次性登录票据，请重新从桌面端发起一键登录。'
    }
    return
  }
  if (exchanging.value || ticket === lastHandledTicket) {
    return
  }

  exchanging.value = true
  lastHandledTicket = ticket
  errorMsg.value = ''

  try {
    window.history.replaceState(null, '', `${window.location.pathname}#/ssoLogin`)
  } catch {
    // ignore
  }

  try {
    const res = await userStore.LoginBySsoTicket(ticket)
    if (!res.ok) {
      errorMsg.value = res.msg || '免登票据无效或已过期，请重新从桌面端发起一键登录。'
    }
  } finally {
    exchanging.value = false
  }
}

onMounted(() => {
  void handleTicket(route.query.ticket)
})

watch(
  () => route.query.ticket,
  (nextTicket) => {
    if (nextTicket) {
      void handleTicket(nextTicket)
    }
  }
)
</script>

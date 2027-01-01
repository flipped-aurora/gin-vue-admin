<template>
  <div class="p-2">
    <el-card class="mb-2">
      <template #header>
        <div class="flex flex-wrap items-center justify-between gap-3 font-bold">
          <span>MCP 服务器配置示例</span>
          <div class="flex flex-wrap items-center gap-2">
            <el-button
              size="small"
              type="primary"
              plain
              class="!ml-0"
              @click="desktopConnectVisible = true"
            >
              连接桌面端
            </el-button>
            <el-button
              size="small"
              type="primary"
              class="!ml-0"
              :loading="actionLoading.start"
              :disabled="disableStart"
              @click="handleStartMcp"
            >
              启动
            </el-button>
            <el-button
              size="small"
              class="!ml-0"
              :loading="actionLoading.stop"
              :disabled="disableStop"
              @click="handleStopMcp"
            >
              停用
            </el-button>
            <el-button
              size="small"
              class="!ml-0"
              :icon="RefreshRight"
              :loading="statusLoading"
              @click="refreshMcpOverview"
            >
              刷新
            </el-button>
            <el-tooltip content="复制配置" placement="top">
              <el-button
                class="!ml-0"
                :icon="DocumentCopy"
                circle
                @click="copyMcpConfig"
              />
            </el-tooltip>
          </div>
        </div>
      </template>

      <div class="mb-3 flex flex-wrap items-center gap-2">
        <el-tag :type="statusTagType">{{ statusText }}</el-tag>
        <span class="text-xs text-gray-500">{{ statusHint }}</span>
      </div>

      <div
        class="mb-3 rounded border border-dashed border-gray-200 bg-gray-50 px-3 py-2 text-xs text-gray-500 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-400"
      >
        <div>
          服务地址：
          <span class="break-all font-mono text-gray-700 dark:text-slate-300">{{
            mcpServiceStatus.baseURL
          }}</span>
        </div>
        <div class="mt-1">
          健康检查：
          <span class="break-all font-mono text-gray-700 dark:text-slate-300">{{
            mcpServiceStatus.healthURL
          }}</span>
        </div>
        <div v-if="mcpServiceStatus.startedAt" class="mt-1">
          启动时间：
          <span class="font-mono text-gray-700 dark:text-slate-300">{{
            formatTime(mcpServiceStatus.startedAt)
          }}</span>
        </div>
        <div v-if="mcpServiceStatus.lastError" class="mt-1">
          最近错误：
          <span class="break-all text-red-600 dark:text-red-400">{{
            mcpServiceStatus.lastError
          }}</span>
        </div>
      </div>

      <pre
        class="font-mono whitespace-pre-wrap break-words rounded bg-gray-100 p-2.5 text-gray-700 dark:bg-slate-800 dark:text-slate-300"
      >{{ mcpServerConfig }}</pre>
    </el-card>

    <el-card
      v-if="staticToolsLoaded"
      class="mb-4"
    >
      <template #header>
        <div class="flex flex-wrap items-center justify-between gap-2 font-bold">
          <div class="flex flex-wrap items-center gap-2">
            <span>静态工具管控（按环境 / 角色 / 运行时开关）</span>
            <el-tag
              size="small"
              :type="staticToolsOverview.productionLocked ? 'warning' : 'success'"
            >
              {{
                staticToolsOverview.productionLocked
                  ? '非 dev/test 环境（请注意生产风险）'
                  : `开发测试环境（${staticToolsOverview.env || 'dev'}）`
              }}
            </el-tag>
          </div>
          <div class="flex flex-wrap items-center gap-3 text-xs font-normal">
            <div class="flex items-center gap-2">
              <span>开发向静态工具</span>
              <el-switch
                :model-value="staticToolsOverview.exposeDevToolsEffective"
                :disabled="staticPolicySaving"
                @change="handleToggleExposeDevTools"
              />
            </div>
            <el-button
              size="small"
              class="!ml-0"
              :loading="staticPolicySaving"
              @click="handleResetStaticPolicy"
            >
              恢复配置默认
            </el-button>
          </div>
        </div>
      </template>

      <el-alert
        v-if="staticToolsOverview.productionLocked"
        type="warning"
        :closable="false"
        show-icon
        class="mb-3"
        title="当前未显式声明为 dev/test 运行环境（未设置 GVA_ENV 或处于生产模式）。开发向静态工具默认关闭，如确需开放，请确认仅在开发调试或受控内网中使用。"
      />

      <div class="mb-3 text-xs text-gray-500">
        开发向（dev）静态工具默认关闭，业务向（business）静态工具可按角色与运行时开关灵活控制；下方所有开关均支持按需实时切换，无需重启 MCP 服务。
      </div>

      <el-table
        :data="staticToolsOverview.tools"
        size="small"
        border
        max-height="320"
      >
        <el-table-column
          label="工具名"
          prop="name"
          min-width="180"
        >
          <template #default="{ row }">
            <span class="font-mono text-xs">{{ row.name }}</span>
          </template>
        </el-table-column>
        <el-table-column
          label="分类"
          width="110"
        >
          <template #default="{ row }">
            <el-tag
              size="small"
              :type="row.category === 'business' ? 'success' : 'warning'"
            >
              {{ row.category === 'business' ? '业务向' : '开发向' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column
          label="风险"
          width="100"
        >
          <template #default="{ row }">
            <el-tag
              v-if="row.destructive"
              size="small"
              type="danger"
            >
              破坏性
            </el-tag>
            <el-tag
              v-else-if="row.readOnly"
              size="small"
              type="success"
            >
              只读
            </el-tag>
            <el-tag
              v-else
              size="small"
              type="warning"
            >
              写操作
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column
          label="允许角色 ID"
          min-width="170"
        >
          <template #default="{ row }">
            <div class="flex flex-wrap items-center gap-1">
              <template v-if="row.effectiveAuthorityIds && row.effectiveAuthorityIds.length">
                <el-tag
                  v-for="roleId in row.effectiveAuthorityIds"
                  :key="roleId"
                  size="small"
                  type="info"
                >
                  {{ roleId }}
                </el-tag>
              </template>
              <span
                v-else
                class="text-xs text-gray-400"
              >
                所有登录用户
              </span>
              <el-button
                link
                type="primary"
                size="small"
                :disabled="staticPolicySaving"
                @click="handleEditToolRoles(row)"
              >
                调整
              </el-button>
            </div>
          </template>
        </el-table-column>
        <el-table-column
          label="当前状态"
          min-width="220"
        >
          <template #default="{ row }">
            <div class="flex flex-wrap items-center gap-1.5">
              <el-tag
                size="small"
                :type="row.effectiveEnabled ? 'success' : 'info'"
              >
                {{ row.effectiveEnabled ? '已启用' : '已禁用' }}
              </el-tag>
              <span
                v-if="!row.effectiveEnabled && row.disabledReason"
                class="text-xs text-gray-500"
              >
                {{ row.disabledReason }}
              </span>
            </div>
          </template>
        </el-table-column>
        <el-table-column
          label="运行时开关"
          width="110"
          align="center"
        >
          <template #default="{ row }">
            <el-switch
              :model-value="row.effectiveEnabled"
              :disabled="isStaticToolSwitchDisabled(row)"
              @change="(val) => handleToggleStaticTool(row, val)"
            />
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-empty
      v-if="!mcpTools.length && !serviceReachable && !statusLoading"
      class="mb-4"
      description="MCP 服务未启动，点击上方“启动”后可加载工具列表。"
    />

    <el-row :gutter="8">
      <el-col
        v-for="tool in mcpTools"
        :key="tool.name"
        :xs="24"
        :sm="12"
        :md="12"
        :lg="8"
      >
        <el-card class="mb-5 min-h-[150px] flex flex-col overflow-hidden">
          <template #header>
            <div class="flex items-center justify-between font-bold">
              <span>{{ tool.name }}</span>
              <el-tooltip content="测试工具" placement="top">
                <el-button
                  :icon="VideoPlay"
                  circle
                  @click="openTestDialog(tool)"
                />
              </el-tooltip>
            </div>
          </template>

          <div class="mb-1 text-sm">{{ tool.description }}</div>

          <div
            v-if="
              tool.inputSchema &&
              tool.inputSchema.properties &&
              Object.keys(tool.inputSchema.properties).length > 0
            "
            class="mt-1 max-h-[100px] overflow-y-auto rounded-b border-t border-gray-200 bg-gray-50 p-2 text-xs"
          >
            <p class="my-2 flex items-center font-semibold text-gray-700">
              <span class="mr-1">参数列表</span>
              <span class="text-xs text-gray-500"
                >({{ Object.keys(tool.inputSchema.properties).length }})</span
              >
            </p>
            <div class="space-y-2">
              <div
                v-for="(propDetails, propName) in tool.inputSchema.properties"
                :key="propName"
                class="flex flex-col rounded border border-gray-100 bg-white p-1.5 transition-colors hover:border-gray-300"
              >
                <div class="flex items-center justify-between">
                  <div class="flex items-center">
                    <span class="font-medium text-gray-800">{{ propName }}</span>
                    <span
                      v-if="
                        tool.inputSchema.required &&
                        tool.inputSchema.required.includes(propName)
                      "
                      class="ml-1 text-xs text-red-500"
                    >
                      *
                    </span>
                  </div>
                  <span
                    class="rounded bg-blue-100 px-1.5 py-0.5 text-xs text-blue-700"
                  >
                    {{ propDetails.type }}
                  </span>
                </div>
                <div
                  class="mt-0.5 line-clamp-2 text-xs text-gray-500"
                  :title="propDetails.description || '无描述'"
                >
                  {{ propDetails.description || '无描述' }}
                </div>
              </div>
            </div>
          </div>

          <div
            v-else
            class="mt-1 flex items-center justify-center rounded-b border-t border-gray-200 bg-gray-50 p-2 text-xs"
          >
            <span class="py-3 italic text-gray-500">无输入参数</span>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-dialog
      v-model="testDialogVisible"
      :title="currentTestingTool ? `${currentTestingTool.name} - 参数测试` : '参数测试'"
      width="60%"
      :before-close="handleCloseDialog"
    >
      <el-form
        v-if="currentTestingTool"
        ref="testParamsFormRef"
        :model="testParamsForm"
        label-width="120px"
        label-position="top"
        class="max-h-[calc(60vh-120px)] overflow-y-auto"
      >
        <el-form-item
          v-for="(propDetails, propName) in currentTestingTool.inputSchema.properties"
          :key="propName"
          :label="propDetails.description || propName"
          :prop="propName"
          :rules="
            currentTestingTool.inputSchema.required &&
            currentTestingTool.inputSchema.required.includes(propName)
              ? [
                  {
                    required: true,
                    message: '请输入' + (propDetails.description || propName),
                    trigger: 'blur'
                  }
                ]
              : []
          "
        >
          <el-input
            v-if="propDetails.type === 'string' && !propDetails.enum"
            v-model="testParamsForm[propName]"
            :placeholder="propDetails.description || `请输入 ${propName}`"
          />
          <el-input
            v-else-if="propDetails.type === 'number'"
            v-model.number="testParamsForm[propName]"
            type="number"
            :placeholder="propDetails.description || `请输入数字 ${propName}`"
          />
          <el-select
            v-else-if="propDetails.type === 'boolean'"
            v-model="testParamsForm[propName]"
            :placeholder="propDetails.description || '请选择'"
          >
            <el-option label="True" :value="true" />
            <el-option label="False" :value="false" />
          </el-select>
          <el-select
            v-else-if="propDetails.type === 'string' && propDetails.enum"
            v-model="testParamsForm[propName]"
            :placeholder="propDetails.description || `请选择 ${propName}`"
          >
            <el-option
              v-for="enumValue in propDetails.enum"
              :key="enumValue"
              :label="enumValue"
              :value="enumValue"
            />
          </el-select>
          <el-input
            v-else
            v-model="testParamsForm[propName]"
            type="textarea"
            :placeholder="`${propDetails.description || propName}（请输入 JSON 格式）`"
            :autosize="{ minRows: 2, maxRows: 6 }"
          />
        </el-form-item>
      </el-form>

      <div
        v-if="apiDialogResponse"
        class="mt-5 rounded border border-gray-200 bg-gray-50 p-[15px]"
      >
        <h4 class="mb-2.5 mt-0 text-base">API 返回结果:</h4>
        <div v-if="typeof apiDialogResponse === 'string'">
          <pre
            class="overflow-y-auto whitespace-pre-wrap break-words rounded bg-gray-100 p-2.5"
          >{{ apiDialogResponse }}</pre>
        </div>
        <div
          v-else-if="apiDialogResponse.type === 'image' && apiDialogResponse.content"
        >
          <el-image
            class="max-h-[300px] max-w-full"
            :src="apiDialogResponse.content"
            :preview-src-list="[apiDialogResponse.content]"
            fit="contain"
          />
        </div>
        <div
          v-else-if="apiDialogResponse.type === 'text' && apiDialogResponse.content"
        >
          <pre
            class="overflow-y-auto whitespace-pre-wrap break-words rounded bg-gray-100 p-2.5"
          >{{ apiDialogResponse.content }}</pre>
        </div>
        <div v-else>
          <pre
            class="overflow-y-auto whitespace-pre-wrap break-words rounded bg-gray-100 p-2.5"
          >{{ JSON.stringify(apiDialogResponse, null, 2) }}</pre>
        </div>
      </div>

      <template #footer>
        <span class="dialog-footer">
          <el-button @click="testDialogVisible = false">取消</el-button>
          <el-button type="primary" @click="handleDialogTestTool">
            测试
          </el-button>
        </span>
      </template>
    </el-dialog>

    <HarnessConnectDialog v-model="desktopConnectVisible" />
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  DocumentCopy,
  RefreshRight,
  VideoPlay
} from '@element-plus/icons-vue'
import {
  mcpList,
  mcpStart,
  mcpStaticTools,
  mcpStaticToolsPolicy,
  mcpStatus,
  mcpStop,
  mcpTest
} from '@/api/autoCode'
import { useUserStore } from '@/pinia/modules/user'
import HarnessConnectDialog from '@/components/harnessConnect/index.vue'

defineOptions({
  name: 'MCPTest'
})

const userStore = useUserStore()
const desktopConnectVisible = ref(false)

const emptyStatus = () => ({
  state: 'stopped',
  managed: false,
  reachable: false,
  starting: false,
  baseURL: 'http://127.0.0.1:8889/mcp',
  healthURL: 'http://127.0.0.1:8889/health',
  listenAddr: ':8889',
  path: '/mcp',
  authHeader: 'x-token',
  startedAt: '',
  lastError: '',
  message: 'MCP 独立服务未启动'
})

const defaultServerConfig = {
  mcpServers: {
    gva: {
      url: 'http://127.0.0.1:8889/mcp',
      headers: {
        'x-token': ''
      }
    }
  }
}

const mcpTools = ref([])
const staticToolsLoaded = ref(false)
const staticPolicySaving = ref(false)
const staticToolsOverview = ref({
  env: '',
  productionLocked: true,
  exposeDevToolsConfig: false,
  exposeDevToolsEffective: false,
  devAuthorityIds: [888],
  configEnabledTools: [],
  configDisabledTools: [],
  policy: {},
  tools: []
})
const testDialogVisible = ref(false)
const currentTestingTool = ref(null)
const testParamsForm = reactive({})
const testParamsFormRef = ref(null)
const apiDialogResponse = ref(null)
const statusLoading = ref(false)
const actionLoading = reactive({ start: false, stop: false })
const mcpServiceStatus = ref(emptyStatus())

const buildMcpServerConfig = (config) => {
  const nextConfig = JSON.parse(
    JSON.stringify(config || defaultServerConfig)
  )
  const serverName = Object.keys(nextConfig.mcpServers || {})[0]

  if (serverName) {
    const headers = nextConfig.mcpServers[serverName].headers || {}
    const headerKeys = Object.keys(headers).length ? Object.keys(headers) : ['x-token']
    nextConfig.mcpServers[serverName].headers = Object.fromEntries(
      headerKeys.map((key) => [key, userStore.token || ''])
    )
  }

  return JSON.stringify(nextConfig, null, 2)
}

const mcpServerConfig = ref(buildMcpServerConfig(defaultServerConfig))

const serviceReachable = computed(() => Boolean(mcpServiceStatus.value.reachable))
const disableStart = computed(
  () =>
    statusLoading.value ||
    actionLoading.stop ||
    actionLoading.start ||
    mcpServiceStatus.value.starting ||
    serviceReachable.value
)
const disableStop = computed(
  () =>
    statusLoading.value ||
    actionLoading.start ||
    actionLoading.stop ||
    !mcpServiceStatus.value.managed
)

const statusTagType = computed(() => {
  switch (mcpServiceStatus.value.state) {
    case 'running':
      return 'success'
    case 'starting':
      return 'warning'
    case 'external':
      return 'primary'
    case 'error':
      return 'danger'
    default:
      return 'info'
  }
})

const statusText = computed(() => {
  switch (mcpServiceStatus.value.state) {
    case 'running':
      return '页面托管运行中'
    case 'starting':
      return '启动中'
    case 'external':
      return '外部服务运行中'
    case 'error':
      return '启动异常'
    default:
      return '未启动'
  }
})

const statusHint = computed(
  () => mcpServiceStatus.value.message || 'MCP 独立服务未启动'
)

const applyMcpOverview = (payload = {}) => {
  if (payload.status) {
    mcpServiceStatus.value = {
      ...emptyStatus(),
      ...payload.status
    }
  }
  if (payload.mcpServerConfig) {
    mcpServerConfig.value = buildMcpServerConfig(payload.mcpServerConfig)
  }
}

const fetchMcpTools = async ({ silent = false } = {}) => {
  if (!serviceReachable.value) {
    mcpTools.value = []
    return
  }

  const res = await mcpList()
  if (res.code === 0 && res.data?.list?.tools) {
    applyMcpOverview(res.data)
    mcpTools.value = res.data.list.tools
    return
  }

  mcpTools.value = []
  await refreshMcpOverview({ silent: true, loadTools: false })
  if (!silent) {
    ElMessage.error(res.msg || '获取工具列表失败')
  }
}

const applyStaticToolsOverview = (data) => {
  if (!data) {
    return
  }
  staticToolsOverview.value = {
    env: data.env || '',
    productionLocked: Boolean(data.productionLocked),
    exposeDevToolsConfig: Boolean(data.exposeDevToolsConfig),
    exposeDevToolsEffective: Boolean(data.exposeDevToolsEffective),
    devAuthorityIds: data.devAuthorityIds || [],
    configEnabledTools: data.configEnabledTools || [],
    configDisabledTools: data.configDisabledTools || [],
    policy: data.policy || {},
    tools: data.tools || []
  }
  staticToolsLoaded.value = true
}

const fetchStaticToolsOverview = async () => {
  try {
    const res = await mcpStaticTools()
    if (res.code === 0 && res.data) {
      applyStaticToolsOverview(res.data)
    }
  } catch {
    staticToolsLoaded.value = false
  }
}

const cloneCurrentPolicy = () => {
  const current = staticToolsOverview.value.policy || {}
  return {
    exposeDevTools: current.exposeDevTools,
    enabledTools: [...(current.enabledTools || [])],
    disabledTools: [...(current.disabledTools || [])],
    toolOverrides: { ...(current.toolOverrides || {}) },
    toolRoles: Object.fromEntries(
      Object.entries(current.toolRoles || {}).map(([k, v]) => [k, [...(v || [])]])
    )
  }
}

const submitStaticToolsPolicy = async (nextPolicy, successMsg = '静态工具策略已实时生效') => {
  staticPolicySaving.value = true
  try {
    const res = await mcpStaticToolsPolicy(nextPolicy)
    if (res.code !== 0) {
      ElMessage.error(res.msg || '更新静态工具策略失败')
      return
    }
    applyStaticToolsOverview(res.data)
    ElMessage.success(successMsg)
    if (serviceReachable.value) {
      await fetchMcpTools({ silent: true })
    }
  } finally {
    staticPolicySaving.value = false
  }
}

const isStaticToolSwitchDisabled = () => {
  return staticPolicySaving.value
}

const handleToggleExposeDevTools = async (enabled) => {
  const nextEnabled = Boolean(enabled)
  if (nextEnabled && staticToolsOverview.value.productionLocked) {
    try {
      await ElMessageBox.confirm(
        '当前未显式声明为 dev/test 运行环境（可能是生产环境）。开启开发向静态工具将向授权角色暴露代码生成及 API/菜单/角色变更等高危能力，确认要开启吗？',
        '风险提示',
        {
          confirmButtonText: '确认开启',
          cancelButtonText: '取消',
          type: 'warning'
        }
      )
    } catch {
      return
    }
  }
  const nextPolicy = cloneCurrentPolicy()
  nextPolicy.exposeDevTools = nextEnabled
  await submitStaticToolsPolicy(
    nextPolicy,
    nextEnabled ? '已实时开启开发向静态工具' : '已实时关闭开发向静态工具'
  )
}

const handleToggleStaticTool = async (row, enabled) => {
  const nextEnabled = Boolean(enabled)
  const nextPolicy = cloneCurrentPolicy()

  if (nextEnabled && row.category === 'dev' && !staticToolsOverview.value.exposeDevToolsEffective) {
    const warnPrefix = staticToolsOverview.value.productionLocked
      ? '当前未显式声明为 dev/test 环境，且「开发向静态工具」总开关未开启。'
      : '当前「开发向静态工具」总开关未开启。'
    try {
      await ElMessageBox.confirm(
        `${warnPrefix}启用 ${row.name} 需要同时开启「开发向静态工具」总开关，是否一并开启？`,
        '确认开启开发向静态工具',
        {
          confirmButtonText: '一并开启',
          cancelButtonText: '取消',
          type: 'warning'
        }
      )
    } catch {
      return
    }
    nextPolicy.exposeDevTools = true
  }

  nextPolicy.toolOverrides[row.name] = nextEnabled
  await submitStaticToolsPolicy(
    nextPolicy,
    `${row.name} 已实时${nextEnabled ? '启用' : '禁用'}`
  )
}

const handleEditToolRoles = async (row) => {
  const currentRoles = (staticToolsOverview.value.policy?.toolRoles?.[row.name] || row.effectiveAuthorityIds || []).join(',')
  try {
    const { value } = await ElMessageBox.prompt(
      '请输入允许调用该静态工具的角色 ID（多个用英文逗号分隔，留空恢复默认策略）',
      `配置角色白名单 - ${row.name}`,
      {
        confirmButtonText: '保存',
        cancelButtonText: '取消',
        inputValue: currentRoles,
        inputPlaceholder: '例如：888,9528'
      }
    )
    const parsed = String(value || '')
      .split(',')
      .map((item) => Number(item.trim()))
      .filter((num) => Number.isInteger(num) && num > 0)
    const nextPolicy = cloneCurrentPolicy()
    if (parsed.length > 0) {
      nextPolicy.toolRoles[row.name] = Array.from(new Set(parsed))
    } else {
      delete nextPolicy.toolRoles[row.name]
    }
    await submitStaticToolsPolicy(nextPolicy, `${row.name} 角色策略已实时更新`)
  } catch {
    // 用户取消
  }
}

const handleResetStaticPolicy = async () => {
  await submitStaticToolsPolicy({}, '已清除运行时覆盖并恢复配置文件默认策略')
}

const refreshMcpOverview = async ({ silent = false, loadTools = true } = {}) => {
  statusLoading.value = true
  try {
    const res = await mcpStatus()
    if (res.code !== 0) {
      if (!silent) {
        ElMessage.error(res.msg || '获取 MCP 状态失败')
      }
      return
    }

    applyMcpOverview(res.data)
    if (mcpServiceStatus.value.reachable && loadTools) {
      await fetchMcpTools({ silent: true })
    } else if (!mcpServiceStatus.value.reachable) {
      mcpTools.value = []
    }
    await fetchStaticToolsOverview()
  } finally {
    statusLoading.value = false
  }
}

onMounted(() => {
  refreshMcpOverview({ silent: true, loadTools: true })
})

const handleStartMcp = async () => {
  actionLoading.start = true
  try {
    const res = await mcpStart()
    if (res.data) {
      applyMcpOverview(res.data)
    }
    if (res.code !== 0) {
      ElMessage.error(res.msg || '启动 MCP 失败')
      return
    }
    ElMessage.success(res.msg || 'MCP 独立服务已启动')
    await refreshMcpOverview({ silent: true, loadTools: true })
  } finally {
    actionLoading.start = false
  }
}

const handleStopMcp = async () => {
  actionLoading.stop = true
  try {
    const res = await mcpStop()
    if (res.data) {
      applyMcpOverview(res.data)
    }
    if (res.code !== 0) {
      ElMessage.error(res.msg || '停用 MCP 失败')
      return
    }
    ElMessage.success(res.msg || 'MCP 独立服务已停用')
    mcpTools.value = []
    await refreshMcpOverview({ silent: true, loadTools: false })
  } finally {
    actionLoading.stop = false
  }
}

const copyMcpConfig = async () => {
  try {
    await navigator.clipboard.writeText(mcpServerConfig.value)
    ElMessage.success('配置已复制')
  } catch (error) {
    ElMessage.error(`复制失败: ${error}`)
  }
}

const openTestDialog = (tool) => {
  currentTestingTool.value = tool
  apiDialogResponse.value = null

  for (const key in testParamsForm) {
    delete testParamsForm[key]
  }

  if (tool.inputSchema?.properties) {
    Object.keys(tool.inputSchema.properties).forEach((propName) => {
      const propDetails = tool.inputSchema.properties[propName]
      if (typeof propDetails.default !== 'undefined') {
        testParamsForm[propName] = propDetails.default
      } else if (propDetails.type === 'boolean') {
        testParamsForm[propName] = false
      } else if (propDetails.type === 'number') {
        testParamsForm[propName] = null
      } else {
        testParamsForm[propName] = ''
      }
    })
  }

  testDialogVisible.value = true
  testParamsFormRef.value?.clearValidate()
}

const handleCloseDialog = (done) => {
  apiDialogResponse.value = null
  done()
}

const normalizeToolPayload = (tool, payload) => {
  if (!tool?.inputSchema?.properties) return payload

  Object.keys(tool.inputSchema.properties).forEach((propName) => {
    const propDetails = tool.inputSchema.properties[propName]
    const value = payload[propName]

    if (
      (propDetails.type === 'object' || propDetails.type === 'array') &&
      value &&
      typeof value === 'string'
    ) {
      payload[propName] = JSON.parse(value)
    }
  })

  return payload
}

const handleDialogTestTool = async () => {
  if (!currentTestingTool.value) {
    ElMessage.warning('没有选中的测试工具')
    return
  }

  if (!serviceReachable.value) {
    ElMessage.warning('MCP 服务未启动，请先启动服务')
    return
  }

  try {
    if (testParamsFormRef.value) {
      await testParamsFormRef.value.validate()
    }

    const payload = normalizeToolPayload(currentTestingTool.value, {
      ...testParamsForm
    })

    const res = await mcpTest({
      name: currentTestingTool.value.name,
      arguments: payload
    })

    if (res.code !== 0) {
      ElMessage.error(res.msg || '工具调用失败')
      return
    }

    apiDialogResponse.value = res.data
    ElMessage.success('API 调用成功')
  } catch (error) {
    if (error?.message) {
      ElMessage.error(error.message)
    }
  }
}

const formatTime = (value) => {
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? String(value || '-') : date.toLocaleString()
}
</script>

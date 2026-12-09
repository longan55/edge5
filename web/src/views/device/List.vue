<template>
  <div class="device-list">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>设备列表</span>
          <el-button type="primary" @click="handleAdd">新增设备</el-button>
        </div>
      </template>

      <el-form inline @submit.prevent>
        <el-form-item label="设备类型">
          <el-select v-model="filters.deviceType" placeholder="全部" clearable style="width: 200px">
            <el-option
              v-for="dt in deviceOptions.deviceTypes"
              :key="dt.value"
              :label="dt.label"
              :value="dt.value"
            />
          </el-select>
        </el-form-item>

        <el-form-item label="品牌">
          <el-select v-model="filters.brand" placeholder="全部" clearable style="width: 200px">
            <el-option
              v-for="b in allBrandOptions"
              :key="b.value"
              :label="b.label"
              :value="b.value"
            />
          </el-select>
        </el-form-item>

        <el-form-item>
          <el-button @click="handleFilter">筛选</el-button>
          <el-button @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>

      <el-table :data="deviceList" v-loading="loading" @row-click="handleRowClick">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="device_sn" label="设备SN" width="160" />
        <el-table-column prop="device_name" label="设备名称" width="200" />
        <el-table-column prop="device_type" label="类型" width="100">
          <template #default="{ row }">
            <el-tag>{{ row.device_type?.toUpperCase() }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="brand" label="品牌" width="100" />
        <el-table-column prop="protocol" label="协议" width="120" />
        <el-table-column label="状态" width="120">
          <template #default="{ row }">
            <el-tag :type="row.online ? 'success' : 'danger'" size="small">
              {{ row.online ? '正常' : '异常' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="320" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click.stop="handleDetail(row)">详情</el-button>
            <el-button link type="primary" @click.stop="handleEdit(row)">编辑</el-button>
            <el-button link type="warning" @click.stop="handleDebug(row)">调试</el-button>
            <el-button link type="danger" @click.stop="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <el-pagination
        v-model:current-page="pagination.page"
        v-model:page-size="pagination.pageSize"
        :total="pagination.total"
        @current-change="fetchDevices"
        @size-change="fetchDevices"
        layout="total, sizes, prev, pager, next"
        style="margin-top: 20px; justify-content: flex-end"
      />
    </el-card>

    <!-- 新增/编辑设备弹窗 -->
    <el-dialog v-model="dialogVisible" :title="dialogTitle" width="860px" destroy-on-close>
      <el-form :model="deviceForm" :rules="formRules" ref="formRef" label-width="120px">
        <el-form-item label="设备SN" prop="device_sn">
          <el-input v-model="deviceForm.device_sn" placeholder="请输入设备SN" />
        </el-form-item>

        <el-form-item label="设备名称" prop="device_name">
          <el-input v-model="deviceForm.device_name" />
        </el-form-item>

        <el-divider />

        <el-form-item label="设备类型" prop="device_type">
          <el-select
            v-model="deviceForm.device_type"
            placeholder="请选择"
            @change="handleDeviceTypeChange"
          >
            <el-option v-for="dt in deviceOptions.deviceTypes" :key="dt.value" :label="dt.label" :value="dt.value" />
          </el-select>
        </el-form-item>

        <el-form-item label="品牌" prop="brand">
          <el-select
            v-model="deviceForm.brand"
            placeholder="请选择"
            :disabled="brandOptions.length === 0"
            @change="handleBrandChange"
          >
            <el-option v-for="b in brandOptions" :key="b.value" :label="b.label" :value="b.value" />
          </el-select>
        </el-form-item>

        <el-form-item label="协议" prop="protocol">
          <el-select
            v-model="deviceForm.protocol"
            placeholder="请选择"
            :disabled="protocolOptions.length === 0"
            @change="handleProtocolChange"
          >
            <el-option v-for="p in protocolOptions" :key="p.value" :label="p.label" :value="p.value" />
          </el-select>
        </el-form-item>

        <el-form-item v-if="modelRelated" label="型号" prop="model">
          <el-select v-model="deviceForm.model" placeholder="请选择" :disabled="modelOptions.length === 0" @change="handleModelChange">
            <el-option v-for="m in modelOptions" :key="m" :label="m" :value="m" />
          </el-select>
        </el-form-item>

        <el-divider />

        <el-card shadow="never" style="margin-bottom: 12px">
          <template #header>
            <div>连接参数（设备侧）</div>
          </template>

          <el-alert v-if="!deviceForm.protocol" title="请选择协议后显示连接参数" type="info" show-icon />
          <template v-else>
            <el-row :gutter="12">
              <el-col
                v-for="opt in protocolConnParams"
                :key="opt.name"
                :span="12"
                style="margin-bottom: 10px"
              >
                <el-form-item :label="opt.cName" :required="opt.required">
                  <el-select
                    v-if="opt.choices && opt.choices.length > 0"
                    v-model="deviceForm.config[opt.name]"
                    style="width: 100%"
                  >
                    <el-option
                      v-for="c in opt.choices"
                      :key="String(c)"
                      :label="String(c)"
                      :value="c"
                    />
                  </el-select>

                  <el-input
                    v-else-if="opt.type === 'string'"
                    v-model="deviceForm.config[opt.name]"
                    :placeholder="typeof opt.default !== 'undefined' ? String(opt.default) : ''"
                  />
                  <el-input-number
                    v-else-if="opt.type === 'int'"
                    v-model="deviceForm.config[opt.name]"
                    :min="1"
                    :max="2147483647"
                    :step="1"
                  />
                  <el-input-number
                    v-else-if="opt.type === 'float'"
                    v-model="deviceForm.config[opt.name]"
                    :step="0.1"
                  />
                  <el-input v-else v-model="deviceForm.config[opt.name]" />
                </el-form-item>
              </el-col>
            </el-row>
          </template>
        </el-card>
      </el-form>

      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>

    <!-- 详情弹窗 -->
    <el-dialog v-model="detailDialogVisible" title="设备详情" width="600px" destroy-on-close>
      <el-form :model="detailForm" label-width="120px">
        <el-form-item label="设备SN">
          <el-input v-model="detailForm.device_sn" readonly />
        </el-form-item>
        <el-form-item label="设备名称">
          <el-input v-model="detailForm.device_name" readonly />
        </el-form-item>
        <el-form-item label="设备类型">
          <el-input v-model="detailForm.device_type" readonly />
        </el-form-item>
        <el-form-item label="品牌">
          <el-input v-model="detailForm.brand" readonly />
        </el-form-item>
        <el-form-item label="协议">
          <el-input v-model="detailForm.protocol" readonly />
        </el-form-item>
        <el-form-item label="型号">
          <el-input v-model="detailForm.model" readonly />
        </el-form-item>
        <el-form-item label="状态">
          <el-tag :type="detailForm.online ? 'success' : 'danger'">
            {{ detailForm.online ? '正常' : '异常' }}
          </el-tag>
        </el-form-item>
        
        <el-divider />
        <div style="font-weight: bold; margin-bottom: 10px;">连接参数（设备侧）</div>
        <el-row :gutter="12">
          <el-col
            v-for="opt in detailConnParams"
            :key="opt.name"
            :span="12"
            style="margin-bottom: 10px"
          >
            <el-form-item :label="opt.cName">
              <el-input
                v-model="detailForm.config[opt.name]"
                readonly
                :type="opt.type === 'int' || opt.type === 'float' ? 'number' : 'text'"
              />
            </el-form-item>
          </el-col>
        </el-row>
      </el-form>
      <template #footer>
        <el-button @click="detailDialogVisible = false">关闭</el-button>
      </template>
    </el-dialog>

    <!-- 调试弹窗 -->
    <el-dialog v-model="debugDialogVisible" title="设备调试" width="1100px" destroy-on-close @opened="handleDebugDialogOpened">
      <template v-if="debugLoading">
        <div style="text-align: center; padding: 40px;">
          <el-icon class="is-loading" :size="32"><Loading /></el-icon>
          <p style="margin-top: 12px; color: #999;">加载调试信息...</p>
        </div>
      </template>
      <template v-else-if="!debugInfo.supportDebug">
        <el-alert title="该设备协议不支持调试功能" type="warning" show-icon :closable="false" />
      </template>
      <template v-else>
        <div class="read-panel">
          <h4>读取配置</h4>
          <div class="read-controls">
            <el-button type="primary" @click="addDebugParam">添加参数</el-button>
            <el-button type="success" @click="handleDebugRead">读取</el-button>
            <el-checkbox v-model="isLoopReading">循环读取</el-checkbox>
            <el-input-number v-model="loopInterval" :min="100" :max="5000" :step="100" />
            <span>ms</span>
            <span v-if="lastReadTime" style="margin-left: 10px; color: #666; font-size: 12px;">
              最新读取: {{ lastReadTime }}
            </span>
            <el-button type="warning" @click="handleDebugWrite">写入</el-button>
            <div style="margin-left: auto; display: flex; gap: 8px;">
              <el-button type="info" @click="handleExportPoints">导出点位</el-button>
              <el-button type="info" @click="handleImportPoints">导入点位</el-button>
            </div>
          </div>
          <input ref="importFileInput" type="file" accept=".json" style="display: none" @change="handleFileChange" />

          <div class="params-table-wrapper">
            <el-table :data="debugParams" border class="params-table" style="width: 100%">
              <!-- 固定列：参数名 -->
              <el-table-column label="参数名" prop="name" width="120">
                <template #default="{ row }">
                  <el-input v-model="row.name" placeholder="参数名" />
                </template>
              </el-table-column>
              <!-- 动态列：根据采集参数生成 -->
              <el-table-column
                v-for="col in debugSchemaColumns"
                :key="col.name"
                :label="col.cName"
                :prop="col.name"
                :width="col.width"
              >
                <template #default="{ row }">
                  <!-- 字符串类型 -->
                  <el-input v-if="col.type === 'string'" v-model="row[col.name]" :placeholder="col.placeholder || col.cName" />
                  <!-- 整数类型 -->
                  <el-input-number v-else-if="col.type === 'int'" v-model="row[col.name]" :min="0" :max="10000" />
                  <!-- 选择类型 -->
                  <el-select v-else-if="col.type === 'select'" v-model="row[col.name]">
                    <el-option v-for="opt in col.choices" :key="opt" :label="opt" :value="opt" />
                  </el-select>
                  <!-- 其他类型 -->
                  <el-input v-else v-model="row[col.name]" :placeholder="col.placeholder || col.cName" />
                </template>
              </el-table-column>
              <!-- 固定列：读取结果 -->
              <el-table-column label="读取结果" prop="_result" width="150">
                <template #default="{ row }">
                  <el-input v-model="row._result" readonly />
                </template>
              </el-table-column>
              <!-- 固定列：写入值 -->
              <el-table-column label="写入值" prop="_writeValue" width="150">
                <template #default="{ row }">
                  <el-input v-model="row._writeValue" />
                </template>
              </el-table-column>
              <!-- 固定列：操作 -->
              <el-table-column label="操作" width="80">
                <template #default="{ $index }">
                  <el-button type="danger" size="small" @click="removeDebugParam($index)">删除</el-button>
                </template>
              </el-table-column>
            </el-table>
          </div>

          <!-- 底层通信报文（十六进制） -->
          <div v-if="debugFrames.length" class="frame-panel">
            <div class="frame-panel-header">
              <h4 style="margin: 0;">通信报文（HEX）</h4>
              <span class="frame-tip">报文均为 16 进制（含站号、功能码、CRC）；连续地址合并为一次通信</span>
            </div>
            <div v-for="(f, i) in debugFrames" :key="i" class="frame-item">
              <div class="frame-meta">
                <el-tag size="small" :type="f.op === 'write' ? 'warning' : 'primary'">
                  {{ f.op === 'write' ? '写入' : '读取' }}
                </el-tag>
                <span class="frame-meta-text">
                  站号 {{ f.slaveHex }}({{ f.slaveId }}) · 功能码 {{ f.funcHex }}({{ f.funcCode }}) · 地址 {{ f.addressHex }}({{ f.address }}) · 数量 {{ f.countHex }}({{ f.count }})
                </span>
                <el-tag v-if="f.timeout" size="small" type="danger">无响应/超时</el-tag>
              </div>
              <div class="frame-line frame-tx">
                <span class="frame-dir">下发 TX</span>
                <code>{{ f.tx || '-' }}</code>
              </div>
              <div class="frame-line frame-rx" :class="{ 'frame-timeout': !f.rx }">
                <span class="frame-dir">接收 RX</span>
                <code>{{ f.rx || '未收到任何返回字节' }}</code>
              </div>
            </div>
          </div>
        </div>
      </template>

      <template #footer>
        <el-button @click="debugDialogVisible = false">关闭</el-button>
        <el-button v-if="isLoopReading" type="danger" @click="stopLoopReading">停止循环</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import request from '@/utils/request'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Loading } from '@element-plus/icons-vue'
import { exportPoints, importPoints, validateAndMapPoints } from '@/utils/pointIO'

const loading = ref(false)
const deviceList = ref([])
const dialogVisible = ref(false)
const detailDialogVisible = ref(false)
const formRef = ref(null)

const detailForm = reactive({
  device_sn: '',
  device_name: '',
  device_type: '',
  brand: '',
  protocol: '',
  model: '',
  online: false,
  config: {}
})

const deviceOptions = reactive({
  deviceTypes: [],
  protocolOptions: {}
})

const optionsLoading = ref(false)

const filters = reactive({
  deviceType: '',
  brand: ''
})

const pagination = reactive({
  page: 1,
  pageSize: 10,
  total: 0
})

const deviceForm = reactive({
  id: null,
  device_sn: '',
  device_name: '',
  device_type: '',
  brand: '',
  protocol: '',
  model: '',
  config: {}
})

const dialogTitle = computed(() => (deviceForm.id ? '编辑设备' : '新增设备'))

const formRules = {
  device_sn: [{ required: true, message: '请输入设备SN', trigger: 'blur' }],
  device_name: [{ required: true, message: '请输入设备名称', trigger: 'blur' }],
  device_type: [{ required: true, message: '请选择设备类型', trigger: 'change' }],
  brand: [{ required: true, message: '请选择品牌', trigger: 'change' }],
  protocol: [{ required: true, message: '请选择协议', trigger: 'change' }]
}

const deepClone = obj => JSON.parse(JSON.stringify(obj || {}))

const selectedDeviceType = computed(() => {
  if (!deviceForm.device_type) return null
  return deviceOptions.deviceTypes.find(d => d.value === deviceForm.device_type) || null
})

const brandOptions = computed(() => selectedDeviceType.value?.brands || [])

const protocolOptions = computed(() => {
  if (!deviceForm.brand) return []
  const brand = brandOptions.value.find(b => b.value === deviceForm.brand)
  return brand?.protocols || []
})

const modelRelated = computed(() => {
  const p = protocolOptions.value.find(p => p.value === deviceForm.protocol)
  return !!p?.modelRelated
})

const modelOptions = computed(() => {
  const p = protocolOptions.value.find(p => p.value === deviceForm.protocol)
  return p?.models || []
})

const protocolConnParams = computed(() => {
  if (!deviceForm.protocol) return []
  const group = deviceOptions.protocolOptions?.[deviceForm.protocol]
  if (!group) return []
  
  const scope = group.connectionParamsScope
  if (scope === 'model' && deviceForm.model) {
    return group.connectionParamsByModel?.[deviceForm.model] || group.options || []
  }
  return group.options || []
})

const detailConnParams = computed(() => {
  if (!detailForm.protocol) return []
  const group = deviceOptions.protocolOptions?.[detailForm.protocol]
  if (!group) return []
  
  const scope = group.connectionParamsScope
  if (scope === 'model' && detailForm.model) {
    return group.connectionParamsByModel?.[detailForm.model] || group.options || []
  }
  return group.options || []
})

const allBrandOptions = computed(() => {
  const map = new Map()
  for (const dt of deviceOptions.deviceTypes) {
    for (const b of dt.brands || []) {
      if (!map.has(b.value)) map.set(b.value, b)
    }
  }
  return Array.from(map.values())
})

// 构建协议支持调试的快速查找 Map
const supportDebugMap = computed(() => {
  const map = {}
  for (const dt of deviceOptions.deviceTypes) {
    for (const b of dt.brands || []) {
      for (const p of b.protocols || []) {
        map[p.value] = p.supportDebug
      }
    }
  }
  return map
})

const normalizeDeviceType = v => {
  if (!v) return ''
  const s = String(v).toLowerCase()
  if (s === 'plc') return 'PLC'
  if (s === 'cnc') return 'CNC'
  if (v === 'PLC' || v === 'CNC') return v
  return v
}

const normalizeBrand = v => {
  if (!v) return ''
  const s = String(v).toLowerCase()
  if (s === 'mitsubishi') return 'Mitsubishi'
  if (s === 'siemens') return 'Siemens'
  if (s === 'fanuc') return 'Fanuc'
  return v
}

const normalizeProtocol = (v, deviceType) => {
  if (!v) return ''
  const s = String(v)
  const lower = s.toLowerCase()
  if (lower === 'tcp') {
    if (deviceType === 'PLC') return 'MC-3E'
    if (deviceType === 'CNC') return 'Melsec-CNC'
  }
  if (lower === 'serial') {
    if (deviceType === 'PLC') return 'FX-Serial'
  }
  return s
}

const ensureConfigShape = () => {
  if (!deviceForm.config || typeof deviceForm.config !== 'object') {
    deviceForm.config = {}
  }
}

const clearProtocolRuntimeParams = () => {
  if (!deviceForm.config || typeof deviceForm.config !== 'object') return
  const allowed = new Set(protocolConnParams.value.map(p => p.name))
  allowed.add('model')

  for (const k of Object.keys(deviceForm.config)) {
    if (!allowed.has(k)) delete deviceForm.config[k]
  }
}

const applyProtocolDefaults = () => {
  ensureConfigShape()
  const params = protocolConnParams.value

  const allowed = new Set(params.map(p => p.name))
  allowed.add('model')

  // 只删除已知无效的旧格式字段，保留其他字段
  // 避免因为协议选项未正确加载而删除有效配置
  // 注意：serial_port / baud_rate 是串口协议的正式连接参数，不能在此删除，
  // 否则编辑设备时会被重置为默认串口/波特率。
  const knownInvalidFields = new Set(['runtime', 'extra', 'pluginHost', 'pluginPort'])
  
  for (const k of Object.keys(deviceForm.config)) {
    // 只删除已知无效的字段，不删除未知字段
    if (knownInvalidFields.has(k)) {
      delete deviceForm.config[k]
    }
  }

  for (const opt of params) {
    const curr = deviceForm.config[opt.name]
    // 如果字段不存在，设置默认值
    if (curr === undefined) {
      if (opt.default !== undefined) {
        deviceForm.config[opt.name] = deepClone(opt.default)
      } else if (opt.type === 'int' || opt.type === 'float') {
        deviceForm.config[opt.name] = 0
      } else {
        deviceForm.config[opt.name] = ''
      }
    } else if (opt.type === 'int' && typeof curr === 'string') {
      // 类型转换：字符串转整数
      const numValue = parseInt(curr, 10)
      if (!isNaN(numValue)) {
        deviceForm.config[opt.name] = numValue
      }
    } else if (opt.type === 'float' && typeof curr === 'string') {
      // 类型转换：字符串转浮点数
      const floatValue = parseFloat(curr)
      if (!isNaN(floatValue)) {
        deviceForm.config[opt.name] = floatValue
      }
    }
  }

  if (modelRelated.value) {
    if (!deviceForm.config.model && deviceForm.model) deviceForm.config.model = deviceForm.model
    if (!deviceForm.config.model && modelOptions.value.length > 0) {
      deviceForm.config.model = modelOptions.value[0]
      deviceForm.model = modelOptions.value[0]
    }
  } else {
    delete deviceForm.config.model
  }
}

const migrateExistingConfigForProtocol = () => {
  ensureConfigShape()
  const cfg = deviceForm.config

  // flatten old {runtime:{extra:{host,port}, ...}}
  const oldRuntime = cfg.runtime
  if (oldRuntime && typeof oldRuntime === 'object') {
    for (const k of Object.keys(oldRuntime)) {
      if (k === 'extra') continue
      if (cfg[k] === undefined) cfg[k] = oldRuntime[k]
    }
    delete cfg.runtime
  }

  // migrate old serial field names
  if (deviceForm.device_type === 'PLC' && deviceForm.protocol === 'FX-Serial') {
    if (cfg.serial_port !== undefined && cfg.serialPort === undefined) cfg.serialPort = cfg.serial_port
    if (cfg.baud_rate !== undefined && cfg.baudRate === undefined) cfg.baudRate = cfg.baud_rate
  }

  applyProtocolDefaults()
}

const handleDeviceTypeChange = () => {
  deviceForm.brand = ''
  deviceForm.protocol = ''
  deviceForm.model = ''
  ensureConfigShape()
  clearProtocolRuntimeParams()
}

const handleBrandChange = () => {
  deviceForm.protocol = ''
  deviceForm.model = ''
  ensureConfigShape()
  clearProtocolRuntimeParams()
}

const handleProtocolChange = () => {
  deviceForm.model = ''
  ensureConfigShape()
  applyProtocolDefaults()
  if (modelRelated.value && modelOptions.value.length > 0) {
    deviceForm.model = modelOptions.value[0]
    deviceForm.config.model = deviceForm.model
  }
}

const handleModelChange = () => {
  ensureConfigShape()
  if (deviceForm.model) {
    deviceForm.config.model = deviceForm.model
    applyProtocolDefaults()
  }
}

const fetchDeviceOptions = async () => {
  optionsLoading.value = true
  try {
    const res = await request.get('/device/options')
    deviceOptions.deviceTypes = res.data?.deviceTypes || []
    deviceOptions.protocolOptions = res.data?.protocolOptions || {}
  } catch (e) {
    console.error('获取设备选项失败:', e)
    ElMessage.error('获取设备选项失败')
  } finally {
    optionsLoading.value = false
  }
}

const initFormForAdd = () => {
  deviceForm.id = null
  deviceForm.device_sn = ''
  deviceForm.device_name = ''
  deviceForm.device_type = ''
  deviceForm.brand = ''
  deviceForm.protocol = ''
  deviceForm.model = ''
  deviceForm.config = {}
}

const handleAdd = async () => {
  initFormForAdd()
  if (!deviceOptions.deviceTypes.length) {
    await fetchDeviceOptions()
  }
  dialogVisible.value = true
}

const handleDetail = (row) => {
  detailForm.device_sn = row.device_sn || ''
  detailForm.device_name = row.device_name || ''
  detailForm.device_type = (row.device_type || '').toUpperCase()
  detailForm.brand = row.brand || ''
  detailForm.protocol = normalizeProtocol(row.protocol, detailForm.device_type)
  detailForm.online = row.online || false
  
  // 清空旧配置
  for (const key of Object.keys(detailForm.config)) {
    delete detailForm.config[key]
  }
  
  // 解析配置
  try {
    let config = row.config
    if (typeof config === 'string') {
      config = JSON.parse(config || '{}')
    } else if (typeof config !== 'object' || config === null) {
      config = {}
    }
    Object.assign(detailForm.config, config)
    
    // 型号从config中获取
    detailForm.model = config.model || ''
  } catch {
    detailForm.model = ''
  }
  
  detailDialogVisible.value = true
}

const handleEdit = async row => {
  deviceForm.id = row.id
  deviceForm.device_sn = row.device_sn
  deviceForm.device_name = row.device_name
  deviceForm.device_type = normalizeDeviceType(row.device_type)
  deviceForm.brand = normalizeBrand(row.brand)
  deviceForm.protocol = normalizeProtocol(row.protocol, deviceForm.device_type)
  deviceForm.model = ''

  try {
    // row.config 可能已经是解析后的对象（Proxy），也可能是 JSON 字符串
    let parsed = row.config
    if (typeof parsed === 'string') {
      parsed = JSON.parse(parsed || '{}')
    } else if (typeof parsed !== 'object' || parsed === null) {
      parsed = {}
    }
    
    // 清空旧配置，然后合并新配置
    for (const key of Object.keys(deviceForm.config)) {
      delete deviceForm.config[key]
    }
    Object.assign(deviceForm.config, parsed)
  } catch {
    deviceForm.config = {}
  }

  // 确保必要字段存在
  ensureConfigShape()

  // 确保协议选项已加载（包括 protocolOptions）
  if (!deviceOptions.deviceTypes.length || !Object.keys(deviceOptions.protocolOptions).length) {
    await fetchDeviceOptions()
  }

  // 迁移旧格式配置
  migrateExistingConfigForProtocol()

  if (modelRelated.value && modelOptions.value.length > 0) {
    deviceForm.model = deviceForm.config.model || modelOptions.value[0]
    deviceForm.config.model = deviceForm.model
  }

  dialogVisible.value = true
}

const handleSubmit = async () => {
  await formRef.value.validate()
  ensureConfigShape()

  if (modelRelated.value) {
    deviceForm.config.model = deviceForm.model || deviceForm.config.model
  }

  const data = {
    device_sn: deviceForm.device_sn,
    device_name: deviceForm.device_name,
    device_type: deviceForm.device_type,
    brand: deviceForm.brand,
    protocol: deviceForm.protocol,
    config: JSON.stringify(deviceForm.config)
  }

  try {
    if (deviceForm.id) {
      await request.put(`/device/${deviceForm.id}`, data)
      ElMessage.success('更新成功')
    } else {
      await request.post('/device', data)
      ElMessage.success('创建成功')
    }
    dialogVisible.value = false
    fetchDevices()
  } catch (error) {
    console.error('保存失败:', error)
  }
}

const fetchDevices = async () => {
  loading.value = true
  try {
    const res = await request.get('/device/list', {
      params: {
        page: pagination.page,
        page_size: pagination.pageSize,
        device_type: filters.deviceType,
        brand: filters.brand
      }
    })
    const list = res.data?.list || []
    // 标记每个设备是否支持调试
    for (const device of list) {
      device._supportDebug = supportDebugMap.value[device.protocol] || false
    }
    deviceList.value = list
    pagination.total = res.data?.total || 0
  } catch (error) {
    console.error('获取设备列表失败:', error)
  } finally {
    loading.value = false
  }
}

const handleFilter = () => {
  pagination.page = 1
  fetchDevices()
}

const handleReset = () => {
  filters.deviceType = ''
  filters.brand = ''
  handleFilter()
}

const handleRowClick = () => {}

const handleStart = async row => {
  const action = row.status === 1 ? 'stop' : 'start'
  try {
    await request.post(`/device/${row.id}/${action}`)
    ElMessage.success(row.status === 1 ? '设备已停用' : '设备已启用')
    fetchDevices()
  } catch (error) {
    console.error('操作失败:', error)
  }
}

const handleDelete = async row => {
  await ElMessageBox.confirm('确定要删除该设备吗？', '提示', { type: 'warning' })
  try {
    await request.delete(`/device/${row.id}`)
    ElMessage.success('删除成功')
    fetchDevices()
  } catch (error) {
    console.error('删除失败:', error)
  }
}

// ==================== 调试功能 ====================
const debugDialogVisible = ref(false)
const debugLoading = ref(false)
const debugDeviceId = ref(null)
const debugInfo = reactive({
  supportDebug: false,
  protocol: '',
  readParamsSchema: []
})

const debugSchema = computed(() => debugInfo.readParamsSchema || [])

// 根据采集参数生成动态表头配置
const debugSchemaColumns = computed(() => {
  const schema = debugSchema.value || []
  
  // 如果后端没有返回采集参数，使用最小化的默认配置（没有默认值）
  if (schema.length === 0) {
    return [
      { name: 'address', cName: '地址', type: 'string', width: 120 },
      { name: 'offset', cName: '偏移', type: 'int', width: 100 },
      { name: 'parseType', cName: '类型', type: 'select', width: 120, choices: ['bool', 'short', 'ushort', 'int', 'uint', 'long', 'ulong', 'float', 'double', 'string'] }
    ]
  }
  
  // 完全从后端返回的采集参数生成表头配置
  return schema.map(param => {
    const col = {
      name: param.name || param.fieldName || '',
      cName: param.cName || param.name || '',
      type: param.type || 'string',
      width: 178,
      default: param.default  // 使用后端返回的默认值
    }
    // 如果有 choices 选项
    if (param.choices && Array.isArray(param.choices)) {
      col.choices = param.choices
    }
    return col
  })
})

const debugParams = ref([])
const debugFrames = ref([]) // 底层收发帧（HEX）
const isLoopReading = ref(false)
const loopInterval = ref(1000)
const lastReadTime = ref('')
const paramTypes = ['int', 'float', 'string', 'bool']
const importFileInput = ref(null)
let loopTimer = null

// 功能码补两位十六进制
const padHex = (n) => Number(n || 0).toString(16).toUpperCase().padStart(2, '0')

const handleDebug = async (row) => {
  debugDeviceId.value = row.id
  // 直接使用设备列表中已有的支持调试标记
  debugInfo.supportDebug = row._supportDebug || true
  debugDialogVisible.value = true
}

const handleDebugDialogOpened = async () => {
  if (!debugDeviceId.value) return

  debugLoading.value = true
  debugParams.value = []
  debugFrames.value = []
  debugInfo.protocol = ''
  debugInfo.readParamsSchema = []
  isLoopReading.value = false
  lastReadTime.value = ''
  stopLoop()

  try {
    const res = await request.get(`/device/${debugDeviceId.value}/debug/info`)
    if (res.code === 0) {
      // 使用后端返回的 supportDebug，如果为空则默认支持
      if (res.data.supportDebug !== undefined) {
        debugInfo.supportDebug = res.data.supportDebug
      }
      debugInfo.protocol = res.data.protocol || ''
      debugInfo.readParamsSchema = res.data.readParamsSchema || res.data.paramsSchema || []
      // 默认添加一行空参数
      if (debugInfo.supportDebug) {
        addDebugParam()
      }
    }
  } catch (e) {
    console.error('获取调试信息失败:', e)
    // 如果API调用失败，仍然允许调试（使用默认参数）
    debugInfo.supportDebug = true
    ElMessage.warning('获取调试信息失败，使用默认参数')
    addDebugParam()
  } finally {
    debugLoading.value = false
  }
}

const addDebugParam = () => {
  // 添加一行空行，参数名等字段都是空的，让用户手动输入
  const newRow = {
    name: '',  // 参数名手动输入
    _result: '',
    _writeValue: ''
  }
  // 根据动态表头配置初始化默认值
  debugSchemaColumns.value.forEach(col => {
    if (col.name && col.name !== 'name') {
      // 优先使用后端返回的 default 值
      if (col.default !== undefined && col.default !== null && col.default !== '') {
        newRow[col.name] = col.default
      } else if (col.type === 'select' && col.choices && col.choices.length > 0) {
        newRow[col.name] = col.choices[0] // 下拉框设置默认值
      } else if (col.type === 'int') {
        newRow[col.name] = 0
      } else {
        newRow[col.name] = ''
      }
    }
  })
  debugParams.value.push(newRow)
}

const removeDebugParam = (index) => {
  debugParams.value.splice(index, 1)
}

const handleDebugRead = async () => {
  if (!debugParams.value.length) {
    ElMessage.warning('请至少添加一个参数')
    return
  }

  // 构造读取参数 - 根据动态表头配置获取参数
  const readParams = debugParams.value.map(p => {
    const param = { name: p.name }
    // 获取所有动态列的值
    debugSchemaColumns.value.forEach(col => {
      if (col.name && col.name !== 'name' && p[col.name] !== undefined) {
        param[col.name] = p[col.name]
      }
    })
    return param
  })

  try {
    const res = await request.post(`/device/${debugDeviceId.value}/debug/read`, { params: readParams })
    if (res.code === 0) {
      const results = res.data?.results || []
      for (let i = 0; i < debugParams.value.length; i++) {
        const r = results[i]
        if (r) {
          debugParams.value[i]._result = r.error || JSON.stringify(r.value)
          debugParams.value[i]._quality = r.quality
        }
      }
      // 底层收发帧（HEX），随每次读取刷新
      debugFrames.value = res.data?.frames || []
      lastReadTime.value = new Date().toLocaleTimeString()

      // 如果循环读取，继续
      if (isLoopReading.value) {
        startLoop()
      }
    }
  } catch (e) {
    console.error('读取失败:', e)
    ElMessage.error('读取失败')
  }
}

const handleDebugWrite = async () => {
  if (!debugParams.value.length) {
    ElMessage.warning('请至少添加一个参数')
    return
  }

  const writeParams = []
  for (const p of debugParams.value) {
    const writeValue = p._writeValue
    if (writeValue === undefined || writeValue === null || writeValue === '') {
      ElMessage.warning(`参数 "${p.name}" 未填写写入值`)
      return
    }
    // 根据动态表头配置获取参数
    const param = {
      name: p.name,
      writeValue: writeValue
    }
    debugSchemaColumns.value.forEach(col => {
      if (col.name && col.name !== 'name' && p[col.name] !== undefined) {
        param[col.name] = p[col.name]
      }
    })
    writeParams.push(param)
  }

  try {
    const res = await request.post(`/device/${debugDeviceId.value}/debug/write`, { params: writeParams })
    // 展示写入交互的底层收发帧（HEX）
    debugFrames.value = res.data?.frames || []
    ElMessage.success('写入成功')
  } catch (e) {
    console.error('写入失败:', e)
    ElMessage.error('写入失败')
  }
}

const startLoop = () => {
  stopLoop()
  loopTimer = setTimeout(() => {
    handleDebugRead()
  }, loopInterval.value)
}

const stopLoop = () => {
  if (loopTimer) {
    clearTimeout(loopTimer)
    loopTimer = null
  }
}

// 监听循环读取状态变化
const stopLoopReading = () => {
  isLoopReading.value = false
  stopLoop()
}

const handleExportPoints = () => {
  if (!debugParams.value.length) {
    ElMessage.warning('暂无点位数据')
    return
  }
  const success = exportPoints(debugParams.value, debugSchemaColumns.value, 'debug_points.json')
  if (success) {
    ElMessage.success('导出成功')
  }
}

const handleImportPoints = () => {
  importFileInput.value?.click()
}

const handleFileChange = async (event) => {
  const file = event.target.files?.[0]
  if (!file) return

  try {
    const importedData = await importPoints(file)
    
    const { points, warnings } = validateAndMapPoints(importedData, debugSchemaColumns.value)
    
    const action = debugParams.value.length > 0 ? 'append' : 'replace'
    
    if (action === 'append') {
      debugParams.value = [...debugParams.value, ...points]
    } else {
      debugParams.value = points
    }
    
    ElMessage.success(`成功导入 ${points.length} 个点位`)
    
    if (warnings.length > 0) {
      ElMessageBox.alert(warnings.join('\n'), '导入提示', {
        type: 'warning',
        confirmButtonText: '知道了'
      })
    }
  } catch (e) {
    ElMessage.error(e.message || '导入失败')
  }
  
  event.target.value = ''
}

onMounted(() => {
  fetchDevices()
  fetchDeviceOptions()
})
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.read-panel {
  border: 1px solid #e4e7ed;
  border-radius: 4px;
  padding: 15px;
  background-color: #fafafa;
}

.read-controls {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  margin-bottom: 15px;
}

.params-table-wrapper {
  margin-top: 10px;
}

.params-table {
  width: 100%;
}

/* 通信报文区 */
.frame-panel {
  margin-top: 14px;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  padding: 10px 12px;
  background: #fff;
}

.frame-panel-header {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 8px;
}

.frame-tip {
  color: #909399;
  font-size: 12px;
}

.frame-item {
  border: 1px solid #ebeef5;
  border-radius: 4px;
  padding: 8px 10px;
  margin-bottom: 8px;
  background: #fafafa;
}

.frame-item:last-child {
  margin-bottom: 0;
}

.frame-meta {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 6px;
}

.frame-meta-text {
  color: #606266;
  font-size: 12px;
}

.frame-line {
  display: flex;
  align-items: center;
  gap: 8px;
  line-height: 1.8;
  font-size: 13px;
}

.frame-dir {
  flex-shrink: 0;
  width: 70px;
  font-weight: 600;
}

.frame-tx .frame-dir {
  color: #409eff;
}

.frame-rx .frame-dir {
  color: #67c23a;
}

.frame-rx.frame-timeout .frame-dir {
  color: #f56c6c;
}

.frame-line code {
  font-family: Consolas, Monaco, 'Courier New', monospace;
  word-break: break-all;
  white-space: pre-wrap;
}

.frame-timeout code {
  color: #f56c6c;
}
</style>

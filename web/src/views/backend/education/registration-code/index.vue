<template>
  <div class="p-4">
    <!-- 搜索区域 -->
    <ArtSearchBar v-model="filterForm" :items="searchItems" @search="handleSearch" @reset="handleReset" />

    <!-- 操作按钮区域 -->
    <div class="flex justify-between items-center mb-4">
      <div class="text-lg font-bold">许可码管理</div>
      <div class="flex gap-3">
        <el-button type="primary" @click="showGenerateDialog = true">
          <el-icon><Plus /></el-icon>
          生成许可码
        </el-button>
        <el-button type="primary" @click="showBatchDialog = true">
          <el-icon><DocumentAdd /></el-icon>
          批量生成
        </el-button>
      </div>
    </div>

    <!-- 表格区域 -->
    <el-table :data="tableData" v-loading="loading" border style="width: 100%">
      <el-table-column prop="code" label="许可码" width="120" />
      <el-table-column prop="status" label="状态" width="100">
        <template #default="{ row }">
          <el-tag :type="getStatusTagType(row.status)">{{ getStatusText(row.status) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="expireTime" label="有效期截止" width="180">
        <template #default="{ row }">
          {{ formatTime(row.expireTime) }}
        </template>
      </el-table-column>
      <el-table-column prop="usedByChildId" label="使用人ID" width="100">
        <template #default="{ row }">
          {{ row.usedByChildId > 0 ? row.usedByChildId : '-' }}
        </template>
      </el-table-column>
      <el-table-column prop="usedAt" label="使用时间" width="180">
        <template #default="{ row }">
          {{ row.usedAt > 0 ? formatTime(row.usedAt) : '-' }}
        </template>
      </el-table-column>
      <el-table-column prop="createTime" label="生成时间" width="180">
        <template #default="{ row }">
          {{ formatTime(row.createTime) }}
        </template>
      </el-table-column>
      <el-table-column label="操作" width="100" fixed="right">
        <template #default="{ row }">
          <el-button
            v-if="row.status === 'unused'"
            type="danger"
            size="small"
            link
            @click="handleRevoke(row)"
          >
            作废
          </el-button>
          <span v-else class="text-gray-400">-</span>
        </template>
      </el-table-column>
    </el-table>

    <!-- 分页 -->
    <div class="flex justify-end mt-4">
      <el-pagination
        v-model:current-page="pagination.page"
        v-model:page-size="pagination.pageSize"
        :total="pagination.total"
        :page-sizes="[20, 50, 100]"
        layout="total, sizes, prev, pager, next"
        @size-change="handleSizeChange"
        @current-change="handlePageChange"
      />
    </div>

    <!-- 生成许可码对话框 -->
    <el-dialog v-model="showGenerateDialog" title="生成许可码" width="400px">
      <el-form label-width="100px">
        <el-form-item label="有效期天数">
          <el-input-number v-model="generateForm.expireDays" :min="1" :max="365" :default-value="30" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showGenerateDialog = false">取消</el-button>
        <el-button type="primary" :loading="generateLoading" @click="handleGenerate">确认生成</el-button>
      </template>
    </el-dialog>

    <!-- 批量生成对话框 -->
    <el-dialog v-model="showBatchDialog" title="批量生成许可码" width="400px">
      <el-form label-width="100px">
        <el-form-item label="生成数量">
          <el-input-number v-model="batchForm.count" :min="1" :max="100" />
        </el-form-item>
        <el-form-item label="有效期天数">
          <el-input-number v-model="batchForm.expireDays" :min="1" :max="365" :default-value="30" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showBatchDialog = false">取消</el-button>
        <el-button type="primary" :loading="batchLoading" @click="handleBatchGenerate">确认生成</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import ArtSearchBar from '@/components/core/forms/art-search-bar/index.vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, DocumentAdd } from '@element-plus/icons-vue'
import {
  fetchGenerateCode,
  fetchBatchGenerateCode,
  fetchGetCodeList,
  fetchRevokeCode,
  type RegistrationCodeListItem
} from '@/api/backend/education/registration-code'

defineOptions({ name: 'RegistrationCode' })

const filterForm = reactive({
  status: 'all'
})

const statusOptions = [
  { label: '全部', value: 'all' },
  { label: '未使用', value: 'unused' },
  { label: '已使用', value: 'used' },
  { label: '已作废', value: 'revoked' },
  { label: '已过期', value: 'expired' }
]

const searchItems = [
  {
    label: '状态',
    key: 'status',
    type: 'select',
    props: { placeholder: '全部', clearable: true, options: statusOptions }
  }
]

const loading = ref(false)
const tableData = ref<RegistrationCodeListItem[]>([])
const pagination = reactive({
  page: 1,
  pageSize: 20,
  total: 0
})

const showGenerateDialog = ref(false)
const generateForm = reactive({ expireDays: 30 })
const generateLoading = ref(false)

const showBatchDialog = ref(false)
const batchForm = reactive({ count: 10, expireDays: 30 })
const batchLoading = ref(false)

const getStatusTagType = (status: string): 'success' | 'info' | 'danger' | 'warning' => {
  const map: Record<string, 'success' | 'info' | 'danger' | 'warning'> = {
    unused: 'success',
    used: 'info',
    revoked: 'danger',
    expired: 'warning'
  }
  return map[status] || 'info'
}

const getStatusText = (status: string) => {
  const map: Record<string, string> = {
    unused: '未使用',
    used: '已使用',
    revoked: '已作废',
    expired: '已过期'
  }
  return map[status] || status
}

const formatTime = (timestamp: number) => {
  if (!timestamp) return '-'
  return new Date(timestamp * 1000).toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit'
  })
}

const loadData = async () => {
  loading.value = true
  try {
    const res = await fetchGetCodeList({
      status: filterForm.status,
      page: pagination.page,
      pageSize: pagination.pageSize
    })
    tableData.value = res.list || []
    pagination.total = res.total || 0
  } catch {
    // 拦截器已处理
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {
  pagination.page = 1
  loadData()
}

const handleReset = () => {
  filterForm.status = 'all'
  pagination.page = 1
  loadData()
}

const handlePageChange = () => {
  loadData()
}

const handleSizeChange = () => {
  pagination.page = 1
  loadData()
}

const handleGenerate = async () => {
  generateLoading.value = true
  try {
    const res = await fetchGenerateCode({ expireDays: generateForm.expireDays })
    ElMessage.success(`许可码 ${res.code} 生成成功`)
    showGenerateDialog.value = false
    loadData()
  } catch {
    // 拦截器已处理
  } finally {
    generateLoading.value = false
  }
}

const handleBatchGenerate = async () => {
  batchLoading.value = true
  try {
    const res = await fetchBatchGenerateCode({
      count: batchForm.count,
      expireDays: batchForm.expireDays
    })
    ElMessage.success(`成功生成 ${res.codes?.length || 0} 个许可码`)
    showBatchDialog.value = false
    loadData()
  } catch {
    // 拦截器已处理
  } finally {
    batchLoading.value = false
  }
}

const handleRevoke = async (row: RegistrationCodeListItem) => {
  try {
    await ElMessageBox.confirm(`确定要作废许可码 ${row.code} 吗？`, '作废确认', {
      confirmButtonText: '确定作废',
      cancelButtonText: '取消',
      type: 'warning'
    })
    await fetchRevokeCode({ codeId: row.id })
    ElMessage.success('许可码已作废')
    loadData()
  } catch {
    // 用户取消或拦截器已处理
  }
}

onMounted(() => {
  loadData()
})
</script>

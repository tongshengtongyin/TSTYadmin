<template>
  <div class="registration-code-page art-full-height">
    <ArtSearchBar
      v-model="searchForm"
      :items="searchItems"
      @search="handleSearch"
      @reset="handleReset"
    />
    <ElCard class="art-table-card" shadow="never">
      <ArtTableHeader v-model:columns="columnChecks" :loading="loading" @refresh="refreshData">
        <template #left>
          <ElSpace wrap>
            <ElButton v-ripple type="primary" @click="showGenerateDialog = true">
              <ElIcon class="mr-1"><Plus /></ElIcon>
              生成许可码
            </ElButton>
            <ElButton type="primary" plain @click="showBatchDialog = true">
              <ElIcon class="mr-1"><DocumentAdd /></ElIcon>
              批量生成
            </ElButton>
          </ElSpace>
        </template>
      </ArtTableHeader>

      <ArtTable
        :loading="loading"
        :data="data"
        :columns="columns"
        :pagination="pagination"
        @pagination:size-change="handleSizeChange"
        @pagination:current-change="handleCurrentChange"
      />
    </ElCard>

    <!-- 生成许可码对话框 -->
    <el-dialog v-model="showGenerateDialog" title="生成许可码" width="400px">
      <el-form label-width="100px">
        <el-form-item label="有效期天数">
          <el-input-number
            v-model="generateForm.expireDays"
            :min="1"
            :max="365"
            :default-value="30"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showGenerateDialog = false">取消</el-button>
        <el-button type="primary" :loading="generateLoading" @click="handleGenerate"
          >确认生成</el-button
        >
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
        <el-button type="primary" :loading="batchLoading" @click="handleBatchGenerate"
          >确认生成</el-button
        >
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
  import ArtButtonTable from '@/components/core/forms/art-button-table/index.vue'
  import { ElMessage, ElMessageBox, ElTag } from 'element-plus'
  import { Plus, DocumentAdd } from '@element-plus/icons-vue'
  import { useTable } from '@/hooks/core/useTable'
  import {
    fetchGenerateCode,
    fetchBatchGenerateCode,
    fetchGetCodeList,
    fetchRevokeCode,
    type RegistrationCodeListItem
  } from '@/api/backend/education/registration-code'

  defineOptions({ name: 'RegistrationCode' })

  const searchForm = ref({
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

  const handleRevoke = async (row: RegistrationCodeListItem) => {
    try {
      await ElMessageBox.confirm(`确定要作废许可码 ${row.code} 吗？`, '作废确认', {
        confirmButtonText: '确定作废',
        cancelButtonText: '取消',
        type: 'warning'
      })
      await fetchRevokeCode({ codeId: row.id })
      ElMessage.success('许可码已作废')
      getData()
    } catch {
      // 用户取消或拦截器已处理
    }
  }

  const showGenerateDialog = ref(false)
  const generateForm = reactive({ expireDays: 30 })
  const generateLoading = ref(false)

  const showBatchDialog = ref(false)
  const batchForm = reactive({ count: 10, expireDays: 30 })
  const batchLoading = ref(false)

  const {
    columns,
    columnChecks,
    data,
    loading,
    pagination,
    getData,
    searchParams,
    resetSearchParams,
    handleSizeChange,
    handleCurrentChange,
    refreshData
  } = useTable({
    core: {
      apiFn: async (params: any) => {
        const res = (await fetchGetCodeList({
          status: params.status || 'all',
          page: params.page,
          pageSize: params.pageSize
        })) as any
        return { list: res.list || [], total: res.total || 0 }
      },
      apiParams: {
        page: 1,
        pageSize: 20,
        ...searchForm.value
      },
      paginationKey: { current: 'page', size: 'pageSize' },
      columnsFactory: () => [
        { prop: 'code', label: '许可码', minWidth: 140 },
        {
          prop: 'status',
          label: '状态',
          width: 100,
          formatter: (row: RegistrationCodeListItem) =>
            h(ElTag, { type: getStatusTagType(row.status) }, () => getStatusText(row.status))
        },
        {
          prop: 'expireTime',
          label: '有效期截止',
          width: 170,
          formatter: (row: RegistrationCodeListItem) => formatTime(row.expireTime)
        },
        {
          prop: 'usedByChildId',
          label: '使用人ID',
          width: 100,
          formatter: (row: RegistrationCodeListItem) =>
            row.usedByChildId > 0 ? row.usedByChildId : '-'
        },
        {
          prop: 'usedAt',
          label: '使用时间',
          width: 170,
          formatter: (row: RegistrationCodeListItem) =>
            row.usedAt > 0 ? formatTime(row.usedAt) : '-'
        },
        {
          prop: 'createTime',
          label: '生成时间',
          width: 170,
          formatter: (row: RegistrationCodeListItem) => formatTime(row.createTime)
        },
        {
          prop: 'operation',
          label: '操作',
          width: 100,
          fixed: 'right',
          formatter: (row: RegistrationCodeListItem) =>
            row.status === 'unused'
              ? h(ArtButtonTable, { type: 'delete', onClick: () => handleRevoke(row) })
              : h('span', { class: 'text-gray-400' }, () => '-')
        }
      ]
    }
  })

  const handleSearch = () => {
    // ArtSearchBar 的 search 事件不带参数，需从 v-model 的表单里取值
    Object.assign(searchParams, searchForm.value)
    getData()
  }

  const handleReset = () => {
    searchForm.value.status = 'all'
    resetSearchParams()
  }

  const handleGenerate = async () => {
    generateLoading.value = true
    try {
      const res = await fetchGenerateCode({ expireDays: generateForm.expireDays })
      ElMessage.success(`许可码 ${res.code} 生成成功`)
      showGenerateDialog.value = false
      getData()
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
      getData()
    } catch {
      // 拦截器已处理
    } finally {
      batchLoading.value = false
    }
  }

  onMounted(() => {
    getData()
  })
</script>

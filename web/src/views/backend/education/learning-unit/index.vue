<template>
  <div class="learning-unit-page art-full-height">
    <LearningUnitSearch v-model="searchForm" @search="handleSearch" @reset="resetSearchParams" />
    <ElCard class="art-table-card" shadow="never">
      <ArtTableHeader v-model:columns="columnChecks" :loading="loading" @refresh="refreshData">
        <template #left>
          <ElSpace wrap>
            <ElButton v-auth="'add'" @click="showDialog('add')" v-ripple>新增学习单元</ElButton>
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
      <LearningUnitDialog
        v-model:visible="dialogVisible"
        :type="dialogType"
        :data="currentData"
        @submit="handleDialogSubmit"
      />
    </ElCard>
  </div>
</template>

<script setup lang="ts">
  import ArtButtonTable from '@/components/core/forms/art-button-table/index.vue'
  import { useTable } from '@/hooks/core/useTable'
  import { useAuth } from '@/hooks/core/useAuth'
  import { fetchGetLearningUnitList, fetchSaveLearningUnit, fetchDeleteLearningUnit, type LearningUnitListItem } from '@/api/backend/education/learning-unit'
  import LearningUnitSearch from './modules/learning-unit-search.vue'
  import LearningUnitDialog from './modules/learning-unit-dialog.vue'
  import { ElTag, ElMessageBox } from 'element-plus'
  import { DialogType } from '@/types'
  import { formatTimestamp } from '@/utils/time'

  defineOptions({ name: 'LearningUnit' })
  const { hasAuth } = useAuth()

  const dialogType = ref<DialogType>('add')
  const dialogVisible = ref(false)
  const currentData = ref<Partial<LearningUnitListItem>>({})

  const searchForm = ref({
    unitName: undefined,
    unitType: undefined,
    status: undefined
  })

  const unitTypeMap: Record<string, string> = {
    normal: '普通单元',
    pinyin: '拼音单元',
    literacy: '识字单元',
    voice: '语音单元'
  }

  const difficultyMap: Record<number, string> = { 1: '简单', 2: '中等', 3: '困难' }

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
      apiFn: fetchGetLearningUnitList,
      apiParams: {
        page: 1,
        pageSize: 20,
        ...searchForm.value
      },
      paginationKey: { current: 'page', size: 'pageSize' },
      columnsFactory: () => [
        { type: 'index', width: 60, label: '序号' },
        { prop: 'unitName', label: '单元名称', minWidth: 150 },
        {
          prop: 'unitType',
          label: '单元类型',
          width: 100,
          formatter: (row: LearningUnitListItem) => unitTypeMap[row.unitType] || row.unitType
        },
        {
          prop: 'difficultyLevel',
          label: '难度',
          width: 80,
          formatter: (row: LearningUnitListItem) => difficultyMap[row.difficultyLevel] || '-'
        },
        { prop: 'sequenceNumber', label: '排序', width: 70 },
        { prop: 'levelCount', label: '关卡数', width: 80 },
        { prop: 'description', label: '描述', minWidth: 150 },
        {
          prop: 'status',
          label: '状态',
          width: 80,
          formatter: (row: LearningUnitListItem) =>
            h(ElTag, { type: row.status === 1 ? 'success' : 'danger' }, () =>
              row.status === 1 ? '启用' : '禁用'
            )
        },
        {
          prop: 'createTime',
          label: '创建时间',
          width: 160,
          formatter: (row: LearningUnitListItem) => formatTimestamp(row.createTime)
        },
        {
          prop: 'operation',
          label: '操作',
          width: 150,
          fixed: 'right',
          formatter: (row: LearningUnitListItem) =>
            h('div', { class: 'flex items-center gap-1' }, [
              hasAuth('edit') ? h(ArtButtonTable, { type: 'edit', onClick: () => showDialog('edit', row) }) : null,
              hasAuth('delete') ? h(ArtButtonTable, { type: 'delete', onClick: () => deleteUnit(row) }) : null
            ].filter(Boolean))
        }
      ]
    }
  })

  const handleSearch = (params: Record<string, any>) => {
    Object.assign(searchParams, params)
    getData()
  }

  const showDialog = (type: DialogType, row?: LearningUnitListItem) => {
    dialogType.value = type
    currentData.value = row || {}
    nextTick(() => { dialogVisible.value = true })
  }

  const deleteUnit = async (row: LearningUnitListItem) => {
    try {
      await ElMessageBox.confirm(`确定要删除学习单元"${row.unitName}"吗？`, '删除学习单元', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      })
      await fetchDeleteLearningUnit(row.id)
      ElMessage.success('删除成功')
      refreshData()
    } catch (error) {
      if (error !== 'cancel') console.error('删除学习单元失败:', error)
    }
  }

  const handleDialogSubmit = async (formData: any) => {
    try {
      await fetchSaveLearningUnit(formData)
      ElMessage.success(formData.id ? '编辑成功' : '添加成功')
      dialogVisible.value = false
      currentData.value = {}
      refreshData()
    } catch (error) {
      console.error('保存学习单元失败:', error)
    }
  }
</script>

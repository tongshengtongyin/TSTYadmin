<template>
  <div class="learning-level-page art-full-height">
    <LearningLevelSearch v-model="searchForm" @search="handleSearch" @reset="resetSearchParams" />
    <ElCard class="art-table-card" shadow="never">
      <ArtTableHeader v-model:columns="columnChecks" :loading="loading" @refresh="refreshData">
        <template #left>
          <ElSpace wrap>
            <ElButton v-auth="'add'" @click="showDialog('add')" v-ripple>新增学习关卡</ElButton>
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
      <LearningLevelDialog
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
  import { fetchGetLearningLevelList, fetchSaveLearningLevel, fetchDeleteLearningLevel, type LearningLevelListItem } from '@/api/backend/education/learning-level'
  import LearningLevelSearch from './modules/learning-level-search.vue'
  import LearningLevelDialog from './modules/learning-level-dialog.vue'
  import { ElTag, ElMessageBox } from 'element-plus'
  import { DialogType } from '@/types'
  import { formatTimestamp } from '@/utils/time'

  defineOptions({ name: 'LearningLevel' })
  const { hasAuth } = useAuth()

  const dialogType = ref<DialogType>('add')
  const dialogVisible = ref(false)
  const currentData = ref<Partial<LearningLevelListItem>>({})

  const searchForm = ref({
    levelName: undefined,
    unitId: undefined,
    status: undefined
  })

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
      apiFn: fetchGetLearningLevelList,
      apiParams: {
        page: 1,
        pageSize: 20,
        ...searchForm.value
      },
      paginationKey: { current: 'page', size: 'pageSize' },
      columnsFactory: () => [
        { type: 'index', width: 60, label: '序号' },
        { prop: 'levelName', label: '关卡名称', minWidth: 150 },
        { prop: 'unitName', label: '所属单元', width: 150 },
        { prop: 'sequenceNumber', label: '排序', width: 70 },
        { prop: 'minScoreToPass', label: '通关分数', width: 90 },
        { prop: 'timeLimitSeconds', label: '时间限制', width: 90 },
        { prop: 'lessonCount', label: '课程数', width: 80 },
        { prop: 'description', label: '描述', minWidth: 150 },
        {
          prop: 'status',
          label: '状态',
          width: 80,
          formatter: (row: LearningLevelListItem) =>
            h(ElTag, { type: row.status === 1 ? 'success' : 'danger' }, () =>
              row.status === 1 ? '启用' : '禁用'
            )
        },
        {
          prop: 'createTime',
          label: '创建时间',
          width: 160,
          formatter: (row: LearningLevelListItem) => formatTimestamp(row.createTime)
        },
        {
          prop: 'operation',
          label: '操作',
          width: 150,
          fixed: 'right',
          formatter: (row: LearningLevelListItem) =>
            h('div', { class: 'flex items-center gap-1' }, [
              hasAuth('edit') ? h(ArtButtonTable, { type: 'edit', onClick: () => showDialog('edit', row) }) : null,
              hasAuth('delete') ? h(ArtButtonTable, { type: 'delete', onClick: () => deleteLevel(row) }) : null
            ].filter(Boolean))
        }
      ]
    }
  })

  const handleSearch = (params: Record<string, any>) => {
    Object.assign(searchParams, params)
    getData()
  }

  const showDialog = (type: DialogType, row?: LearningLevelListItem) => {
    dialogType.value = type
    currentData.value = row || {}
    nextTick(() => { dialogVisible.value = true })
  }

  const deleteLevel = async (row: LearningLevelListItem) => {
    try {
      await ElMessageBox.confirm(`确定要删除学习关卡"${row.levelName}"吗？`, '删除学习关卡', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      })
      await fetchDeleteLearningLevel(row.id)
      ElMessage.success('删除成功')
      refreshData()
    } catch (error) {
      if (error !== 'cancel') console.error('删除学习关卡失败:', error)
    }
  }

  const handleDialogSubmit = async (formData: any) => {
    try {
      await fetchSaveLearningLevel(formData)
      ElMessage.success(formData.id ? '编辑成功' : '添加成功')
      dialogVisible.value = false
      currentData.value = {}
      refreshData()
    } catch (error) {
      console.error('保存学习关卡失败:', error)
    }
  }
</script>

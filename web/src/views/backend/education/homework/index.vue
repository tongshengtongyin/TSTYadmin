<template>
  <div class="homework-page art-full-height">
    <HomeworkSearch v-model="searchForm" @search="handleSearch" @reset="resetSearchParams" />
    <ElCard class="art-table-card" shadow="never">
      <ArtTableHeader v-model:columns="columnChecks" :loading="loading" @refresh="refreshData">
        <template #left>
          <ElSpace wrap>
            <ElButton v-auth="'add'" @click="showDialog('add')" v-ripple>新增作业</ElButton>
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
      <HomeworkDialog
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
  import { fetchGetHomeworkList, fetchSaveHomework, fetchDeleteHomework, fetchPublishHomework, fetchWithdrawHomework, type HomeworkListItem } from '@/api/backend/education/homework'
  import HomeworkSearch from './modules/homework-search.vue'
  import HomeworkDialog from './modules/homework-dialog.vue'
  import { ElTag, ElMessageBox, ElButton } from 'element-plus'
  import { DialogType } from '@/types'
  import { formatTimestamp } from '@/utils/time'

  defineOptions({ name: 'Homework' })
  const { hasAuth } = useAuth()

  const dialogType = ref<DialogType>('add')
  const dialogVisible = ref(false)
  const currentData = ref<Partial<HomeworkListItem>>({})

  const searchForm = ref({
    title: undefined,
    classId: undefined,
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
      apiFn: fetchGetHomeworkList,
      apiParams: {
        page: 1,
        pageSize: 20,
        ...searchForm.value
      },
      paginationKey: { current: 'page', size: 'pageSize' },
      columnsFactory: () => [
        { type: 'index', width: 60, label: '序号' },
        { prop: 'title', label: '作业标题', minWidth: 150 },
        { prop: 'className', label: '班级', width: 120 },
        { prop: 'content', label: '作业内容', minWidth: 200 },
        { prop: 'deadline', label: '截止时间', width: 120 },
        {
          prop: 'status',
          label: '状态',
          width: 80,
          formatter: (row: HomeworkListItem) =>
            h(ElTag, { type: row.status === 1 ? 'success' : 'info' }, () =>
              row.status === 1 ? '已发布' : '草稿'
            )
        },
        {
          prop: 'createTime',
          label: '创建时间',
          width: 160,
          formatter: (row: HomeworkListItem) => formatTimestamp(row.createTime)
        },
        {
          prop: 'operation',
          label: '操作',
          width: 200,
          fixed: 'right',
          formatter: (row: HomeworkListItem) =>
            h('div', { class: 'flex items-center gap-1' }, [
              row.status === 0
                ? h(ElButton, { size: 'small', type: 'success', link: true, onClick: () => publishHomework(row) }, () => '发布')
                : h(ElButton, { size: 'small', type: 'warning', link: true, onClick: () => withdrawHomework(row) }, () => '撤回'),
              hasAuth('edit') ? h(ArtButtonTable, { type: 'edit', onClick: () => showDialog('edit', row) }) : null,
              hasAuth('delete') ? h(ArtButtonTable, { type: 'delete', onClick: () => deleteHomework(row) }) : null
            ].filter(Boolean))
        }
      ]
    }
  })

  const handleSearch = (params: Record<string, any>) => {
    Object.assign(searchParams, params)
    getData()
  }

  const showDialog = (type: DialogType, row?: HomeworkListItem) => {
    dialogType.value = type
    currentData.value = row || {}
    nextTick(() => { dialogVisible.value = true })
  }

  const deleteHomework = async (row: HomeworkListItem) => {
    try {
      await ElMessageBox.confirm(`确定要删除作业"${row.title}"吗？`, '删除作业', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      })
      await fetchDeleteHomework(row.id)
      ElMessage.success('删除成功')
      refreshData()
    } catch (error) {
      if (error !== 'cancel') console.error('删除作业失败:', error)
    }
  }

  const publishHomework = async (row: HomeworkListItem) => {
    try {
      await fetchPublishHomework(row.id)
      ElMessage.success('发布成功')
      refreshData()
    } catch (error) {
      console.error('发布作业失败:', error)
    }
  }

  const withdrawHomework = async (row: HomeworkListItem) => {
    try {
      await fetchWithdrawHomework(row.id)
      ElMessage.success('撤回成功')
      refreshData()
    } catch (error) {
      console.error('撤回作业失败:', error)
    }
  }

  const handleDialogSubmit = async (formData: any) => {
    try {
      await fetchSaveHomework(formData)
      ElMessage.success(formData.id ? '编辑成功' : '添加成功')
      dialogVisible.value = false
      currentData.value = {}
      refreshData()
    } catch (error) {
      console.error('保存作业失败:', error)
    }
  }
</script>

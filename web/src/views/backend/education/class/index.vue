<template>
  <div class="class-page art-full-height">
    <ClassSearch v-model="searchForm" @search="handleSearch" @reset="resetSearchParams" />
    <ElCard class="art-table-card" shadow="never">
      <ArtTableHeader v-model:columns="columnChecks" :loading="loading" @refresh="refreshData">
        <template #left>
          <ElSpace wrap>
            <ElButton v-auth="'add'" @click="showDialog('add')" v-ripple>新增班级</ElButton>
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
      <ClassDialog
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
  import { fetchGetClassList, fetchSaveClass, fetchDeleteClass, type ClassListItem } from '@/api/backend/education/class'
  import ClassSearch from './modules/class-search.vue'
  import ClassDialog from './modules/class-dialog.vue'
  import { ElTag, ElMessageBox } from 'element-plus'
  import { DialogType } from '@/types'
  import { formatTimestamp } from '@/utils/time'

  defineOptions({ name: 'Class' })
  const { hasAuth } = useAuth()

  const dialogType = ref<DialogType>('add')
  const dialogVisible = ref(false)
  const currentData = ref<Partial<ClassListItem>>({})

  const searchForm = ref({
    schoolDeptId: undefined,
    gradeDeptId: undefined,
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
      apiFn: fetchGetClassList,
      apiParams: {
        page: 1,
        pageSize: 20,
        ...searchForm.value
      },
      paginationKey: { current: 'page', size: 'pageSize' },
      columnsFactory: () => [
        { type: 'index', width: 60, label: '序号' },
        { prop: 'deptName', label: '班级名称', minWidth: 150 },
        { prop: 'teacherName', label: '班主任', width: 100 },
        { prop: 'maxStudents', label: '最大人数', width: 90 },
        { prop: 'currentStudents', label: '当前人数', width: 90 },
        { prop: 'description', label: '班级描述', minWidth: 150 },
        {
          prop: 'status',
          label: '状态',
          width: 80,
          formatter: (row: ClassListItem) =>
            h(ElTag, { type: row.status === 1 ? 'success' : 'danger' }, () =>
              row.status === 1 ? '启用' : '禁用'
            )
        },
        {
          prop: 'createTime',
          label: '创建时间',
          width: 160,
          formatter: (row: ClassListItem) => formatTimestamp(row.createTime)
        },
        {
          prop: 'operation',
          label: '操作',
          width: 150,
          fixed: 'right',
          formatter: (row: ClassListItem) =>
            h('div', { class: 'flex items-center gap-1' }, [
              hasAuth('edit') ? h(ArtButtonTable, { type: 'edit', onClick: () => showDialog('edit', row) }) : null,
              hasAuth('delete') ? h(ArtButtonTable, { type: 'delete', onClick: () => deleteClass(row) }) : null
            ].filter(Boolean))
        }
      ]
    }
  })

  const handleSearch = (params: Record<string, any>) => {
    Object.assign(searchParams, params)
    getData()
  }

  const showDialog = (type: DialogType, row?: ClassListItem) => {
    dialogType.value = type
    currentData.value = row || {}
    nextTick(() => { dialogVisible.value = true })
  }

  const deleteClass = async (row: ClassListItem) => {
    try {
      await ElMessageBox.confirm(`确定要删除班级"${row.deptName}"吗？`, '删除班级', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      })
      await fetchDeleteClass(row.id)
      ElMessage.success('删除成功')
      refreshData()
    } catch (error) {
      if (error !== 'cancel') console.error('删除班级失败:', error)
    }
  }

  const handleDialogSubmit = async (formData: any) => {
    try {
      await fetchSaveClass(formData)
      ElMessage.success(formData.id ? '编辑成功' : '添加成功')
      dialogVisible.value = false
      currentData.value = {}
      refreshData()
    } catch (error) {
      console.error('保存班级失败:', error)
    }
  }
</script>

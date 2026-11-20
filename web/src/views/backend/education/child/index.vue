<template>
  <div class="child-page art-full-height">
    <ChildSearch v-model="searchForm" @search="handleSearch" @reset="resetSearchParams" />
    <ElCard class="art-table-card" shadow="never">
      <ArtTableHeader v-model:columns="columnChecks" :loading="loading" @refresh="refreshData">
        <template #left>
          <ElSpace wrap>
            <ElButton v-auth="'add'" @click="showDialog('add')" v-ripple>新增幼儿</ElButton>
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
      <ChildDialog
        v-model:visible="dialogVisible"
        :type="dialogType"
        :data="currentData"
        @submit="handleDialogSubmit"
      />
      <ChildProgressDrawer
        v-model="progressDrawerVisible"
        :child-id="progressChildId"
      />
    </ElCard>
  </div>
</template>

<script setup lang="ts">
  import ArtButtonTable from '@/components/core/forms/art-button-table/index.vue'
  import { useTable } from '@/hooks/core/useTable'
  import { useAuth } from '@/hooks/core/useAuth'
  import { fetchGetChildList, fetchSaveChild, fetchDeleteChild, type ChildListItem } from '@/api/backend/education/child'
  import ChildSearch from './modules/child-search.vue'
  import ChildDialog from './modules/child-dialog.vue'
  import ChildProgressDrawer from './modules/child-progress-drawer.vue'
  import { ElTag, ElMessageBox, ElImage, ElButton } from 'element-plus'
  import { DialogType } from '@/types'
  import { formatTimestamp } from '@/utils/time'

  defineOptions({ name: 'Child' })
  const { hasAuth } = useAuth()

  const dialogType = ref<DialogType>('add')
  const dialogVisible = ref(false)
  const currentData = ref<Partial<ChildListItem>>({})
  const progressDrawerVisible = ref(false)
  const progressChildId = ref<number>(0)

  const searchForm = ref({
    fullName: undefined,
    gender: undefined,
    schoolDeptId: undefined,
    classDeptId: undefined,
    status: undefined
  })

  const genderMap: Record<number, string> = { 0: '未知', 1: '男', 2: '女' }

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
      apiFn: fetchGetChildList,
      apiParams: {
        page: 1,
        pageSize: 20,
        ...searchForm.value
      },
      paginationKey: { current: 'page', size: 'pageSize' },
      columnsFactory: () => [
        { type: 'index', width: 60, label: '序号' },
        {
          prop: 'avatarUrl',
          label: '头像',
          width: 70,
          formatter: (row: ChildListItem) =>
            h(ElImage, {
              class: 'size-8 rounded-full',
              src: row.avatarUrl,
              previewSrcList: row.avatarUrl ? [row.avatarUrl] : [],
              previewTeleported: true
            })
        },
        { prop: 'fullName', label: '姓名', width: 100 },
        { prop: 'nickname', label: '昵称', width: 100 },
        {
          prop: 'gender',
          label: '性别',
          width: 70,
          formatter: (row: ChildListItem) => genderMap[row.gender] || '未知'
        },
        { prop: 'childNo', label: '幼儿编号', width: 120 },
        { prop: 'schoolName', label: '所属学校', minWidth: 150 },
        { prop: 'className', label: '所属班级', width: 120 },
        { prop: 'birthDate', label: '出生日期', width: 110 },
        {
          prop: 'status',
          label: '状态',
          width: 80,
          formatter: (row: ChildListItem) =>
            h(ElTag, { type: row.status === 1 ? 'success' : 'danger' }, () =>
              row.status === 1 ? '启用' : '禁用'
            )
        },
        {
          prop: 'createTime',
          label: '创建时间',
          width: 160,
          formatter: (row: ChildListItem) => formatTimestamp(row.createTime)
        },
        {
          prop: 'operation',
          label: '操作',
          width: 210,
          fixed: 'right',
          formatter: (row: ChildListItem) =>
            h('div', { class: 'flex items-center gap-1' }, [
              h(ElButton, {
                size: 'small',
                type: 'primary',
                link: true,
                onClick: () => showProgress(row)
              }, () => '学习进度'),
              hasAuth('edit') ? h(ArtButtonTable, { type: 'edit', onClick: () => showDialog('edit', row) }) : null,
              hasAuth('delete') ? h(ArtButtonTable, { type: 'delete', onClick: () => deleteChild(row) }) : null
            ].filter(Boolean))
        }
      ]
    }
  })

  const showProgress = (row: ChildListItem) => {
    progressChildId.value = row.id
    progressDrawerVisible.value = true
  }

  const handleSearch = (params: Record<string, any>) => {
    Object.assign(searchParams, params)
    getData()
  }

  const showDialog = (type: DialogType, row?: ChildListItem) => {
    dialogType.value = type
    currentData.value = row || {}
    nextTick(() => { dialogVisible.value = true })
  }

  const deleteChild = async (row: ChildListItem) => {
    try {
      await ElMessageBox.confirm(`确定要删除幼儿"${row.fullName}"吗？`, '删除幼儿', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      })
      await fetchDeleteChild(row.id)
      ElMessage.success('删除成功')
      refreshData()
    } catch (error) {
      if (error !== 'cancel') console.error('删除幼儿失败:', error)
    }
  }

  const handleDialogSubmit = async (formData: any) => {
    try {
      await fetchSaveChild(formData)
      ElMessage.success(formData.id ? '编辑成功' : '添加成功')
      dialogVisible.value = false
      currentData.value = {}
      refreshData()
    } catch (error) {
      console.error('保存幼儿失败:', error)
    }
  }
</script>

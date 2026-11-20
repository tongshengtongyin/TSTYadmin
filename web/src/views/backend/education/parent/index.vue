<template>
  <div class="parent-page art-full-height">
    <ParentSearch v-model="searchForm" @search="handleSearch" @reset="resetSearchParams" />
    <ElCard class="art-table-card" shadow="never">
      <ArtTableHeader v-model:columns="columnChecks" :loading="loading" @refresh="refreshData">
        <template #left>
          <ElSpace wrap>
            <ElButton v-auth="'add'" @click="showDialog('add')" v-ripple>新增家长</ElButton>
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
      <ParentDialog
        v-model:visible="dialogVisible"
        :type="dialogType"
        :data="currentData"
        @submit="handleDialogSubmit"
      />
      <ParentChildDrawer
        v-model="childDrawerVisible"
        :child-id="childDrawerId"
      />
    </ElCard>
  </div>
</template>

<script setup lang="ts">
  import ArtButtonTable from '@/components/core/forms/art-button-table/index.vue'
  import { useTable } from '@/hooks/core/useTable'
  import { useAuth } from '@/hooks/core/useAuth'
  import { fetchGetParentList, fetchSaveParent, fetchDeleteParent, type ParentListItem } from '@/api/backend/education/parent'
  import ParentSearch from './modules/parent-search.vue'
  import ParentDialog from './modules/parent-dialog.vue'
  import ParentChildDrawer from './modules/parent-child-drawer.vue'
  import { ElTag, ElMessageBox, ElButton } from 'element-plus'
  import { DialogType } from '@/types'
  import { formatTimestamp } from '@/utils/time'

  defineOptions({ name: 'Parent' })
  const { hasAuth } = useAuth()

  const dialogType = ref<DialogType>('add')
  const dialogVisible = ref(false)
  const currentData = ref<Partial<ParentListItem>>({})
  const childDrawerVisible = ref(false)
  const childDrawerId = ref<number>(0)

  const searchForm = ref({
    fullName: undefined,
    phone: undefined,
    relationship: undefined,
    childId: undefined,
    status: undefined
  })

  const relationshipMap: Record<string, string> = {
    father: '父亲',
    mother: '母亲',
    grandfather: '爷爷',
    grandmother: '奶奶',
    other: '其他'
  }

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
      apiFn: fetchGetParentList,
      apiParams: {
        page: 1,
        pageSize: 20,
        ...searchForm.value
      },
      paginationKey: { current: 'page', size: 'pageSize' },
      columnsFactory: () => [
        { type: 'index', width: 60, label: '序号' },
        { prop: 'fullName', label: '家长姓名', width: 100 },
        { prop: 'childName', label: '幼儿姓名', width: 100 },
        {
          prop: 'relationship',
          label: '关系',
          width: 80,
          formatter: (row: ParentListItem) => relationshipMap[row.relationship] || row.relationship
        },
        { prop: 'phone', label: '手机号', width: 120 },
        {
          prop: 'status',
          label: '状态',
          width: 80,
          formatter: (row: ParentListItem) =>
            h(ElTag, { type: row.status === 1 ? 'success' : 'danger' }, () =>
              row.status === 1 ? '启用' : '禁用'
            )
        },
        {
          prop: 'lastLoginTime',
          label: '最后登录',
          width: 160,
          formatter: (row: ParentListItem) => row.lastLoginTime ? formatTimestamp(row.lastLoginTime) : '-'
        },
        {
          prop: 'createTime',
          label: '创建时间',
          width: 160,
          formatter: (row: ParentListItem) => formatTimestamp(row.createTime)
        },
        {
          prop: 'operation',
          label: '操作',
          width: 210,
          fixed: 'right',
          formatter: (row: ParentListItem) =>
            h('div', { class: 'flex items-center gap-1' }, [
              h(ElButton, {
                size: 'small',
                type: 'primary',
                link: true,
                onClick: () => showChildDrawer(row)
              }, () => '查看幼儿'),
              hasAuth('edit') ? h(ArtButtonTable, { type: 'edit', onClick: () => showDialog('edit', row) }) : null,
              hasAuth('delete') ? h(ArtButtonTable, { type: 'delete', onClick: () => deleteParent(row) }) : null
            ].filter(Boolean))
        }
      ]
    }
  })

  const showChildDrawer = (row: ParentListItem) => {
    childDrawerId.value = row.childId
    childDrawerVisible.value = true
  }

  const handleSearch = (params: Record<string, any>) => {
    Object.assign(searchParams, params)
    getData()
  }

  const showDialog = (type: DialogType, row?: ParentListItem) => {
    dialogType.value = type
    currentData.value = row || {}
    nextTick(() => { dialogVisible.value = true })
  }

  const deleteParent = async (row: ParentListItem) => {
    try {
      await ElMessageBox.confirm(`确定要删除家长"${row.fullName}"吗？`, '删除家长', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      })
      await fetchDeleteParent(row.id)
      ElMessage.success('删除成功')
      refreshData()
    } catch (error) {
      if (error !== 'cancel') console.error('删除家长失败:', error)
    }
  }

  const handleDialogSubmit = async (formData: any) => {
    try {
      await fetchSaveParent(formData)
      ElMessage.success(formData.id ? '编辑成功' : '添加成功')
      dialogVisible.value = false
      currentData.value = {}
      refreshData()
    } catch (error) {
      console.error('保存家长失败:', error)
    }
  }
</script>

<template>
  <div class="school-page art-full-height flex gap-4">
    <ElCard class="dept-tree-card" shadow="never" style="width: 280px; flex-shrink: 0">
      <template #header>
        <div class="flex items-center justify-between">
          <span class="font-medium">组织层级</span>
          <ElButton size="small" text @click="handleTreeRefresh">
            <ArtSvgIcon icon="ri:refresh-line" />
          </ElButton>
        </div>
      </template>
      <ElInput
        v-model="treeFilter"
        placeholder="搜索部门..."
        clearable
        size="small"
        class="mb-2"
      />
      <ElTree
        ref="deptTreeRef"
        :data="deptTree"
        :props="{ label: 'name', children: 'children' }"
        :filter-node-method="filterNode"
        node-key="id"
        highlight-current
        default-expand-all
        @node-click="handleNodeClick"
        style="height: calc(100% - 40px); overflow-y: auto"
      >
        <template #default="{ node, data }">
          <div class="flex items-center gap-1 w-full">
            <ArtSvgIcon :icon="deptTypeIcon(data.deptType)" class="text-base" />
            <span class="truncate">{{ node.label }}</span>
            <ElTag v-if="data.deptType" size="small" type="info" class="ml-1">
              {{ deptTypeLabel(data.deptType) }}
            </ElTag>
          </div>
        </template>
      </ElTree>
    </ElCard>

    <div class="flex-1 flex flex-col gap-4">
      <SchoolSearch v-model="searchForm" @search="handleSearch" @reset="resetSearchParams" />
      <ElCard class="art-table-card" shadow="never">
        <ArtTableHeader v-model:columns="columnChecks" :loading="loading" @refresh="refreshData">
          <template #left>
            <ElSpace wrap>
              <ElButton v-auth="'add'" @click="showDialog('add')" v-ripple>新增学校</ElButton>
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
        <SchoolDialog
          v-model:visible="dialogVisible"
          :type="dialogType"
          :data="currentData"
          @submit="handleDialogSubmit"
        />
      </ElCard>
    </div>
  </div>
</template>

<script setup lang="ts">
  import ArtButtonTable from '@/components/core/forms/art-button-table/index.vue'
  import ArtSvgIcon from '@/components/core/base/art-svg-icon/index.vue'
  import { useTable } from '@/hooks/core/useTable'
  import { useAuth } from '@/hooks/core/useAuth'
  import { fetchGetSchoolList, fetchSaveSchool, fetchDeleteSchool, type SchoolListItem } from '@/api/backend/education/school'
  import { fetchGetDeptList } from '@/api/backend/system/dept'
  import SchoolSearch from './modules/school-search.vue'
  import SchoolDialog from './modules/school-dialog.vue'
  import { ElTag, ElMessageBox, ElTree } from 'element-plus'
  import { DialogType } from '@/types'
  import { formatTimestamp } from '@/utils/time'

  defineOptions({ name: 'School' })
  const { hasAuth } = useAuth()

  const deptTreeRef = ref<InstanceType<typeof ElTree>>()
  const deptTree = ref<any[]>([])
  const treeFilter = ref('')
  const selectedDeptId = ref<number | undefined>()

  const dialogType = ref<DialogType>('add')
  const dialogVisible = ref(false)
  const currentData = ref<Partial<SchoolListItem>>({})

  const searchForm = ref({
    schoolCode: undefined,
    schoolType: undefined,
    status: undefined,
    deptId: undefined
  })

  const schoolTypeMap: Record<string, string> = {
    kindergarten: '幼儿园',
    nursery: '托育机构',
    preschool: '学前班'
  }

  const deptTypeLabel = (type: number): string => {
    const labels: Record<number, string> = { 0: '部门', 1: '国家', 2: '省', 3: '市', 4: '区', 5: '社区', 6: '学校', 7: '年级', 8: '班级' }
    return labels[type] || ''
  }

  const deptTypeIcon = (type: number): string => {
    const icons: Record<number, string> = {
      0: 'ri:folder-line',
      1: 'ri:global-line',
      2: 'ri:map-2-line',
      3: 'ri:building-line',
      4: 'ri:community-line',
      5: 'ri:home-heart-line',
      6: 'ri:school-line',
      7: 'ri:calendar-line',
      8: 'ri:class-line'
    }
    return icons[type] || 'ri:folder-line'
  }

  const filterNode = (value: string, data: any) => {
    if (!value) return true
    return data.name?.includes(value)
  }

  watch(treeFilter, (val) => {
    deptTreeRef.value?.filter(val)
  })

  const loadDeptTree = async () => {
    try {
      deptTree.value = await fetchGetDeptList({})
    } catch { /* ignore */ }
  }

  const handleNodeClick = (data: any) => {
    selectedDeptId.value = data.id
    searchForm.value.deptId = data.id
    Object.assign(searchParams, { deptId: data.id })
    getData()
  }

  const handleTreeRefresh = () => {
    loadDeptTree()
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
      apiFn: fetchGetSchoolList,
      apiParams: {
        page: 1,
        pageSize: 20,
        ...searchForm.value
      },
      paginationKey: { current: 'page', size: 'pageSize' },
      columnsFactory: () => [
        { type: 'index', width: 60, label: '序号' },
        { prop: 'deptName', label: '学校名称', minWidth: 180 },
        { prop: 'schoolCode', label: '学校编码', width: 120 },
        {
          prop: 'schoolType',
          label: '学校类型',
          width: 100,
          formatter: (row: SchoolListItem) => schoolTypeMap[row.schoolType] || row.schoolType
        },
        { prop: 'contactPerson', label: '联系人', width: 100 },
        { prop: 'contactPhone', label: '联系电话', width: 120 },
        { prop: 'address', label: '详细地址', minWidth: 200 },
        {
          prop: 'status',
          label: '状态',
          width: 80,
          formatter: (row: SchoolListItem) =>
            h(ElTag, { type: row.status === 1 ? 'success' : 'danger' }, () =>
              row.status === 1 ? '启用' : '禁用'
            )
        },
        {
          prop: 'createTime',
          label: '创建时间',
          width: 160,
          formatter: (row: SchoolListItem) => formatTimestamp(row.createTime)
        },
        {
          prop: 'operation',
          label: '操作',
          width: 150,
          fixed: 'right',
          formatter: (row: SchoolListItem) =>
            h('div', { class: 'flex items-center gap-1' }, [
              hasAuth('edit') ? h(ArtButtonTable, { type: 'edit', onClick: () => showDialog('edit', row) }) : null,
              hasAuth('delete') ? h(ArtButtonTable, { type: 'delete', onClick: () => deleteSchool(row) }) : null
            ].filter(Boolean))
        }
      ]
    }
  })

  const handleSearch = (params: Record<string, any>) => {
    Object.assign(searchParams, params)
    getData()
  }

  const showDialog = (type: DialogType, row?: SchoolListItem) => {
    dialogType.value = type
    currentData.value = row || {}
    nextTick(() => { dialogVisible.value = true })
  }

  const deleteSchool = async (row: SchoolListItem) => {
    try {
      await ElMessageBox.confirm(`确定要删除学校"${row.deptName}"吗？`, '删除学校', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      })
      await fetchDeleteSchool(row.id)
      ElMessage.success('删除成功')
      refreshData()
    } catch (error) {
      if (error !== 'cancel') console.error('删除学校失败:', error)
    }
  }

  const handleDialogSubmit = async (formData: any) => {
    try {
      await fetchSaveSchool(formData)
      ElMessage.success(formData.id ? '编辑成功' : '添加成功')
      dialogVisible.value = false
      currentData.value = {}
      refreshData()
      loadDeptTree()
    } catch (error) {
      console.error('保存学校失败:', error)
    }
  }

  onMounted(() => {
    loadDeptTree()
  })
</script>

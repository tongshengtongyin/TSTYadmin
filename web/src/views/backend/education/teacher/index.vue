<template>
  <div class="teacher-page art-full-height">
    <TeacherSearch v-model="searchForm" @search="handleSearch" @reset="resetSearchParams" />
    <ElCard class="art-table-card" shadow="never">
      <ArtTableHeader v-model:columns="columnChecks" :loading="loading" @refresh="refreshData">
        <template #left>
          <ElSpace wrap>
            <ElButton v-auth="'add'" @click="showDialog('add')" v-ripple>新增教师</ElButton>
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
      <TeacherDialog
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
  import {
    fetchGetTeacherList,
    fetchSaveTeacher,
    fetchDeleteTeacher,
    type TeacherListItem
  } from '@/api/backend/education/teacher'
  import TeacherSearch from './modules/teacher-search.vue'
  import TeacherDialog from './modules/teacher-dialog.vue'
  import { ElTag, ElMessageBox, ElImage } from 'element-plus'
  import { DialogType } from '@/types'
  import { formatTimestamp } from '@/utils/time'

  defineOptions({ name: 'Teacher' })
  const { hasAuth } = useAuth()

  const dialogType = ref<DialogType>('add')
  const dialogVisible = ref(false)
  const currentData = ref<Partial<TeacherListItem>>({})

  const searchForm = ref({
    fullName: undefined,
    phone: undefined,
    schoolDeptId: undefined,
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
      apiFn: fetchGetTeacherList,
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
          formatter: (row: TeacherListItem) => {
            if (row.avatarUrl) {
              return h(ElImage, {
                class: 'size-8 rounded-full',
                src: row.avatarUrl,
                previewSrcList: [row.avatarUrl],
                previewTeleported: true
              })
            }
            // 无头像：用"名"生成文字头像（姓除外，两字取末字，三字及以上取末两字）
            const name = row.fullName || ''
            const given = name.length > 2 ? name.slice(-2) : name.slice(1)
            return h(
              'div',
              {
                class:
                  'size-8 rounded-full bg-blue-100 text-blue-600 flex items-center justify-center text-xs select-none'
              },
              () => given || '?'
            )
          }
        },
        { prop: 'fullName', label: '姓名', width: 100 },
        { prop: 'teacherNo', label: '教师编号', width: 120 },
        { prop: 'schoolName', label: '所属学校', minWidth: 150 },
        { prop: 'phone', label: '手机号', width: 120 },
        { prop: 'email', label: '邮箱', minWidth: 150 },
        {
          prop: 'status',
          label: '状态',
          width: 80,
          formatter: (row: TeacherListItem) =>
            h(ElTag, { type: row.status === 1 ? 'success' : 'danger' }, () =>
              row.status === 1 ? '启用' : '禁用'
            )
        },
        {
          prop: 'createTime',
          label: '创建时间',
          width: 160,
          formatter: (row: TeacherListItem) => formatTimestamp(row.createTime)
        },
        {
          prop: 'operation',
          label: '操作',
          width: 150,
          fixed: 'right',
          formatter: (row: TeacherListItem) =>
            h(
              'div',
              { class: 'flex items-center gap-1' },
              [
                hasAuth('edit')
                  ? h(ArtButtonTable, { type: 'edit', onClick: () => showDialog('edit', row) })
                  : null,
                hasAuth('delete')
                  ? h(ArtButtonTable, { type: 'delete', onClick: () => deleteTeacher(row) })
                  : null
              ].filter(Boolean)
            )
        }
      ]
    }
  })

  const handleSearch = (params: Record<string, any>) => {
    Object.assign(searchParams, params)
    getData()
  }

  const showDialog = (type: DialogType, row?: TeacherListItem) => {
    dialogType.value = type
    currentData.value = row || {}
    nextTick(() => {
      dialogVisible.value = true
    })
  }

  const deleteTeacher = async (row: TeacherListItem) => {
    try {
      await ElMessageBox.confirm(`确定要删除教师"${row.fullName}"吗？`, '删除教师', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      })
      await fetchDeleteTeacher(row.id)
      ElMessage.success('删除成功')
      refreshData()
    } catch (error) {
      if (error !== 'cancel') console.error('删除教师失败:', error)
    }
  }

  const handleDialogSubmit = async (formData: any) => {
    try {
      await fetchSaveTeacher(formData)
      ElMessage.success(formData.id ? '编辑成功' : '添加成功')
      dialogVisible.value = false
      currentData.value = {}
      refreshData()
    } catch (error) {
      console.error('保存教师失败:', error)
    }
  }
</script>

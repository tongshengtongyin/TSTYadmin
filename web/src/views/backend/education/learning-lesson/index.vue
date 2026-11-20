<template>
  <div class="learning-lesson-page art-full-height">
    <LearningLessonSearch v-model="searchForm" @search="handleSearch" @reset="resetSearchParams" />
    <ElCard class="art-table-card" shadow="never">
      <ArtTableHeader v-model:columns="columnChecks" :loading="loading" @refresh="refreshData">
        <template #left>
          <ElSpace wrap>
            <ElButton v-auth="'add'" @click="showDialog('add')" v-ripple>新增学习课程</ElButton>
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
      <LearningLessonDialog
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
  import { fetchGetLearningLessonList, fetchSaveLearningLesson, fetchDeleteLearningLesson, type LearningLessonListItem } from '@/api/backend/education/learning-lesson'
  import LearningLessonSearch from './modules/learning-lesson-search.vue'
  import LearningLessonDialog from './modules/learning-lesson-dialog.vue'
  import { ElTag, ElMessageBox } from 'element-plus'
  import { DialogType } from '@/types'
  import { formatTimestamp } from '@/utils/time'

  defineOptions({ name: 'LearningLesson' })
  const { hasAuth } = useAuth()

  const dialogType = ref<DialogType>('add')
  const dialogVisible = ref(false)
  const currentData = ref<Partial<LearningLessonListItem>>({})

  const searchForm = ref({
    levelId: undefined,
    contentType: undefined,
    status: undefined
  })

  const contentTypeMap: Record<string, string> = {
    pinyin: '拼音',
    character: '汉字',
    word: '词语',
    sentence: '句子',
    story: '故事'
  }

  const toneMap: Record<number, string> = { 0: '轻声', 1: '一声', 2: '二声', 3: '三声', 4: '四声' }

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
      apiFn: fetchGetLearningLessonList,
      apiParams: {
        page: 1,
        pageSize: 20,
        ...searchForm.value
      },
      paginationKey: { current: 'page', size: 'pageSize' },
      columnsFactory: () => [
        { type: 'index', width: 60, label: '序号' },
        { prop: 'levelName', label: '所属关卡', width: 150 },
        {
          prop: 'contentType',
          label: '内容类型',
          width: 90,
          formatter: (row: LearningLessonListItem) => contentTypeMap[row.contentType] || row.contentType
        },
        { prop: 'contentValue', label: '内容值', minWidth: 120 },
        { prop: 'pinyin', label: '拼音', width: 100 },
        {
          prop: 'tone',
          label: '声调',
          width: 70,
          formatter: (row: LearningLessonListItem) => toneMap[row.tone] || '-'
        },
        { prop: 'exampleWord', label: '示例词语', width: 120 },
        { prop: 'exampleSentence', label: '示例句子', minWidth: 150 },
        {
          prop: 'status',
          label: '状态',
          width: 80,
          formatter: (row: LearningLessonListItem) =>
            h(ElTag, { type: row.status === 1 ? 'success' : 'danger' }, () =>
              row.status === 1 ? '启用' : '禁用'
            )
        },
        {
          prop: 'createTime',
          label: '创建时间',
          width: 160,
          formatter: (row: LearningLessonListItem) => formatTimestamp(row.createTime)
        },
        {
          prop: 'operation',
          label: '操作',
          width: 150,
          fixed: 'right',
          formatter: (row: LearningLessonListItem) =>
            h('div', { class: 'flex items-center gap-1' }, [
              hasAuth('edit') ? h(ArtButtonTable, { type: 'edit', onClick: () => showDialog('edit', row) }) : null,
              hasAuth('delete') ? h(ArtButtonTable, { type: 'delete', onClick: () => deleteLesson(row) }) : null
            ].filter(Boolean))
        }
      ]
    }
  })

  const handleSearch = (params: Record<string, any>) => {
    Object.assign(searchParams, params)
    getData()
  }

  const showDialog = (type: DialogType, row?: LearningLessonListItem) => {
    dialogType.value = type
    currentData.value = row || {}
    nextTick(() => { dialogVisible.value = true })
  }

  const deleteLesson = async (row: LearningLessonListItem) => {
    try {
      await ElMessageBox.confirm(`确定要删除学习课程"${row.contentValue}"吗？`, '删除学习课程', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      })
      await fetchDeleteLearningLesson(row.id)
      ElMessage.success('删除成功')
      refreshData()
    } catch (error) {
      if (error !== 'cancel') console.error('删除学习课程失败:', error)
    }
  }

  const handleDialogSubmit = async (formData: any) => {
    try {
      await fetchSaveLearningLesson(formData)
      ElMessage.success(formData.id ? '编辑成功' : '添加成功')
      dialogVisible.value = false
      currentData.value = {}
      refreshData()
    } catch (error) {
      console.error('保存学习课程失败:', error)
    }
  }
</script>

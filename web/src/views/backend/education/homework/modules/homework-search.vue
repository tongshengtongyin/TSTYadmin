<template>
  <ElCard shadow="never" class="art-search-card mb-4">
    <ElForm :model="searchForm" inline>
      <ElFormItem label="作业标题">
        <ElInput v-model="searchForm.title" placeholder="请输入作业标题" clearable style="width: 200px" />
      </ElFormItem>
      <ElFormItem label="班级">
        <ElSelect v-model="searchForm.classId" placeholder="请选择班级" clearable style="width: 180px">
          <ElOption v-for="item in classList" :key="item.id" :label="item.className" :value="item.id" />
        </ElSelect>
      </ElFormItem>
      <ElFormItem label="状态">
        <ElSelect v-model="searchForm.status" placeholder="请选择状态" clearable style="width: 120px">
          <ElOption label="草稿" :value="0" />
          <ElOption label="已发布" :value="1" />
        </ElSelect>
      </ElFormItem>
      <ElFormItem>
        <ElButton type="primary" @click="handleSearch">搜索</ElButton>
        <ElButton @click="handleReset">重置</ElButton>
      </ElFormItem>
    </ElForm>
  </ElCard>
</template>

<script setup lang="ts">
  import { fetchGetClassList } from '@/api/backend/education/class'

  const searchForm = defineModel<any>({ default: {} })

  const emit = defineEmits<{
    search: [params: Record<string, any>]
    reset: []
  }>()

  const classList = ref<any[]>([])

  const handleSearch = () => {
    emit('search', { ...searchForm.value })
  }

  const handleReset = () => {
    searchForm.value = { title: undefined, classId: undefined, status: undefined }
    emit('reset')
  }

  const loadClassList = async () => {
    try {
      const res = await fetchGetClassList({ page: 1, pageSize: 100 }) as any
      classList.value = res?.list || []
    } catch {
      classList.value = []
    }
  }

  onMounted(() => {
    loadClassList()
  })
</script>

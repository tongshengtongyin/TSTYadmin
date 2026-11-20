<template>
  <div class="experience-scene">
    <ElCard shadow="never" class="art-table-card">
      <template #header>
        <div class="flex items-center justify-between">
          <span class="font-medium">体验模块场景配置</span>
          <ElButton type="primary" size="small" v-auth="'add'" @click="handleAdd">新增场景</ElButton>
        </div>
      </template>
      <ArtTableHeader :columns="columns" :show-search="true" @search="handleSearch" @reset="handleReset" />
      <ArtTable :data="tableData" :loading="loading" :columns="columns" :pagination="pagination" @page-change="handlePageChange" />
    </ElCard>

    <ElDialog v-model="dialogVisible" :title="dialogType === 'add' ? '新增场景' : '编辑场景'" width="500px">
      <ElForm :model="sceneForm" label-width="100px">
        <ElFormItem label="场景名称" required>
          <ElInput v-model="sceneForm.sceneName" placeholder="请输入场景名称" />
        </ElFormItem>
        <ElFormItem label="场景类型">
          <ElInput v-model="sceneForm.sceneType" placeholder="请输入场景类型" />
        </ElFormItem>
        <ElFormItem label="配置(JSON)">
          <ElInput v-model="sceneForm.config" type="textarea" :rows="4" placeholder='{"key":"value"}' />
        </ElFormItem>
        <ElFormItem label="状态">
          <ElSwitch v-model="sceneForm.status" :active-value="1" :inactive-value="0" active-text="启用" inactive-text="禁用" />
        </ElFormItem>
      </ElForm>
      <template #footer>
        <ElButton @click="dialogVisible = false">取消</ElButton>
        <ElButton type="primary" @click="handleSave">保存</ElButton>
      </template>
    </ElDialog>
  </div>
</template>

<script setup lang="ts">
  import { ElButton, ElMessageBox } from 'element-plus'
  import { h } from 'vue'

  defineOptions({ name: 'ExperienceScene' })

  const loading = ref(false)
  const tableData = ref<any[]>([])
  const pagination = reactive({ current: 1, size: 20, total: 0 })
  const dialogVisible = ref(false)
  const dialogType = ref<'add' | 'edit'>('add')
  const sceneForm = reactive({
    id: 0,
    sceneName: '',
    sceneType: '',
    config: '',
    status: 1
  })

  const columns = [
    { prop: 'sceneName', label: '场景名称', minWidth: 120 },
    { prop: 'sceneType', label: '场景类型', width: 100 },
    { prop: 'status', label: '状态', width: 80, formatter: (row: any) => row.status === 1 ? '启用' : '禁用' },
    { prop: 'createTime', label: '创建时间', width: 160 },
    { label: '操作', width: 150, fixed: 'right' as const, formatter: (row: any) => {
      return h('div', { class: 'flex gap-2' }, [
        h(ElButton, { size: 'small', type: 'primary', link: true, onClick: () => handleEdit(row) }, () => '编辑'),
        h(ElButton, { size: 'small', type: 'danger', link: true, onClick: () => handleDelete(row) }, () => '删除')
      ])
    }}
  ]

  const loadData = async () => {
    loading.value = true
    try {
      // TODO: 接入体验场景列表API
      tableData.value = []
      pagination.total = 0
    } catch { /* ignore */ }
    finally { loading.value = false }
  }

  const handleSearch = () => loadData()
  const handleReset = () => { loadData() }
  const handlePageChange = (current: number, size: number) => {
    pagination.current = current
    pagination.size = size
    loadData()
  }

  const handleAdd = () => {
    dialogType.value = 'add'
    Object.assign(sceneForm, { id: 0, sceneName: '', sceneType: '', config: '', status: 1 })
    dialogVisible.value = true
  }

  const handleEdit = (row: any) => {
    dialogType.value = 'edit'
    Object.assign(sceneForm, row)
    dialogVisible.value = true
  }

  const handleSave = async () => {
    // TODO: 接入体验场景保存API
    dialogVisible.value = false
    loadData()
  }

  const handleDelete = (row: any) => {
    ElMessageBox.confirm('确认删除该场景？', '提示', { type: 'warning' })
      .then(() => {
        // TODO: 接入体验场景删除API
        loadData()
      })
      .catch(() => {})
  }

  onMounted(() => loadData())
</script>

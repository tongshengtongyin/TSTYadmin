<template>
  <div class="report-export">
    <ElCard shadow="never" class="art-table-card">
      <template #header>
        <span class="font-medium">报表导出</span>
      </template>
      <ElForm :inline="true" :model="exportForm">
        <ElFormItem label="报表类型">
          <ElSelect v-model="exportForm.reportType" placeholder="选择报表类型" style="width: 160px">
            <ElOption label="幼儿学习报表" value="child" />
            <ElOption label="班级报表" value="class" />
            <ElOption label="学校报表" value="school" />
          </ElSelect>
        </ElFormItem>
        <ElFormItem label="部门ID">
          <ElInput v-model="exportForm.deptId" placeholder="可选" style="width: 120px" />
        </ElFormItem>
        <ElFormItem>
          <ElButton type="primary" :loading="exporting" @click="handleExport">导出CSV</ElButton>
        </ElFormItem>
      </ElForm>

      <div v-if="exportResult" class="mt-4">
        <ElAlert :title="`导出成功: ${exportResult.fileName}`" type="success" :closable="false" />
        <div class="mt-2 p-3 bg-gray-50 rounded text-sm overflow-auto max-h-400">
          <pre>{{ exportResult.content }}</pre>
        </div>
      </div>
    </ElCard>
  </div>
</template>

<script setup lang="ts">
  import { fetchGetReportExport, type ReportExportData } from '@/api/backend/education/report-export'

  defineOptions({ name: 'ReportExport' })

  const exportForm = reactive({
    reportType: 'child',
    deptId: ''
  })

  const exporting = ref(false)
  const exportResult = ref<ReportExportData | null>(null)

  const handleExport = async () => {
    exporting.value = true
    try {
      const data = await fetchGetReportExport({
        reportType: exportForm.reportType,
        deptId: exportForm.deptId ? Number(exportForm.deptId) : undefined
      }) as any
      if (data) {
        exportResult.value = data
      }
    } catch {
      ElMessage.error('导出失败')
    } finally {
      exporting.value = false
    }
  }
</script>

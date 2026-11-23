<template>
  <div class="report-page art-full-height">
    <ElCard shadow="never" class="art-table-card">
      <ArtTableHeader v-model:columns="columnChecks" :loading="loading" @refresh="refreshData">
        <template #left>
          <ElSpace wrap>
            <ElSelect v-model="selectedClassDeptId" placeholder="选择班级" clearable style="width: 200px" @change="handleClassChange">
              <ElOption v-for="item in classList" :key="item.id" :label="item.deptName || item.className || `班级${item.id}`" :value="item.deptId" />
            </ElSelect>
          </ElSpace>
        </template>
      </ArtTableHeader>

      <div v-if="selectedClassDeptId" class="report-overview">
        <ElRow :gutter="20" class="mb-4">
          <ElCol :span="6">
            <div class="art-card p-4">
              <p class="text-sm text-gray-500">班级人数</p>
              <p class="text-2xl font-bold mt-2">{{ overview.childCount }}</p>
            </div>
          </ElCol>
          <ElCol :span="6">
            <div class="art-card p-4">
              <p class="text-sm text-gray-500">总星星数</p>
              <p class="text-2xl font-bold mt-2 text-warning">{{ overview.totalStars }}</p>
            </div>
          </ElCol>
          <ElCol :span="6">
            <div class="art-card p-4">
              <p class="text-sm text-gray-500">平均分</p>
              <p class="text-2xl font-bold mt-2 text-theme">{{ overview.avgScore }}</p>
            </div>
          </ElCol>
          <ElCol :span="6">
            <div class="art-card p-4">
              <p class="text-sm text-gray-500">活跃幼儿</p>
              <p class="text-2xl font-bold mt-2 text-success">{{ overview.activeChildren }}</p>
            </div>
          </ElCol>
        </ElRow>

        <ElCard shadow="never" class="mb-4">
          <template #header>
            <span class="font-medium">学员排行榜</span>
          </template>
          <ArtTable :data="rankingData" :loading="rankingLoading" size="small">
            <ElTableColumn type="index" label="排名" width="70" />
            <ElTableColumn prop="childName" label="姓名" width="120" />
            <ElTableColumn prop="totalStars" label="星星数" width="100" sortable />
            <ElTableColumn prop="avgScore" label="平均分" width="100" sortable />
            <ElTableColumn prop="totalLessons" label="学习课时" width="120" sortable />
            <ElTableColumn prop="totalMinutes" label="学习时长(分)" width="120" sortable />
            <ElTableColumn prop="consecutiveDays" label="连续天数" width="100" sortable />
            <ElTableColumn label="操作" width="150" fixed="right">
              <template #default="{ row }">
                <ElButton size="small" type="primary" link @click="viewChildReport(row)">学习报告</ElButton>
                <ElButton size="small" type="warning" link @click="viewDiagnosis(row)">学习诊断</ElButton>
              </template>
            </ElTableColumn>
          </ArtTable>
        </ElCard>
      </div>

      <ElEmpty v-else description="请选择班级查看学习报告" />
    </ElCard>
  </div>
</template>

<script setup lang="ts">
  import { fetchGetClassReport, type ChildReportItem } from '@/api/backend/education/report'
  import { fetchGetClassList } from '@/api/backend/education/class'

  defineOptions({ name: 'Report' })

  const selectedClassDeptId = ref<number | undefined>(undefined)
  const classList = ref<any[]>([])
  const loading = ref(false)
  const rankingLoading = ref(false)
  const columnChecks = ref([])
  const rankingData = ref<ChildReportItem[]>([])

  const overview = ref({
    childCount: 0,
    totalStars: 0,
    avgScore: 0,
    activeChildren: 0
  })

  const loadClassList = async () => {
    try {
      const res = await fetchGetClassList({ page: 1, pageSize: 100 }) as any
      classList.value = res?.list || []
    } catch {
      classList.value = []
    }
  }

  const handleClassChange = async (classDeptId: number | undefined) => {
    if (!classDeptId) {
      overview.value = { childCount: 0, totalStars: 0, avgScore: 0, activeChildren: 0 }
      rankingData.value = []
      return
    }
    rankingLoading.value = true
    try {
      const res = await fetchGetClassReport(classDeptId) as any
      overview.value = {
        childCount: res?.totalChildren || 0,
        totalStars: res?.totalStars || 0,
        avgScore: res?.avgScore || 0,
        activeChildren: res?.activeChildren || 0
      }
      rankingData.value = res?.childReports || []
    } catch {
      overview.value = { childCount: 0, totalStars: 0, avgScore: 0, activeChildren: 0 }
      rankingData.value = []
    }
    rankingLoading.value = false
  }

  const refreshData = () => {
    if (selectedClassDeptId.value) handleClassChange(selectedClassDeptId.value)
  }

  const viewChildReport = (row: ChildReportItem) => {
    window.open(`#/education/report/child-report?childId=${row.childId}&childName=${row.childName}&classDeptId=${selectedClassDeptId.value}`, '_self')
  }

  const viewDiagnosis = (row: ChildReportItem) => {
    window.open(`#/education/report/analysis?childId=${row.childId}&childName=${row.childName}&classDeptId=${selectedClassDeptId.value}`, '_self')
  }

  onMounted(() => {
    loadClassList()
  })
</script>

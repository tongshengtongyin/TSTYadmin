<template>
  <div class="report-page art-full-height">
    <ElCard shadow="never" class="art-table-card">
      <ArtTableHeader v-model:columns="columnChecks" :loading="loading" @refresh="refreshData">
        <template #left>
          <ElSpace wrap>
            <ElSelect v-model="selectedClassId" placeholder="选择班级" clearable style="width: 200px" @change="handleClassChange">
              <ElOption v-for="item in classList" :key="item.id" :label="item.className" :value="item.id" />
            </ElSelect>
          </ElSpace>
        </template>
      </ArtTableHeader>

      <div v-if="selectedClassId" class="report-overview">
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
              <p class="text-sm text-gray-500">最后学习时间</p>
              <p class="text-sm font-medium mt-2">{{ overview.lastLearnTime || '-' }}</p>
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
            <ElTableColumn prop="practiceCount" label="练习次数" width="120" sortable />
            <ElTableColumn prop="passCount" label="通过次数" width="120" sortable />
            <ElTableColumn prop="lastLearnTime" label="最后学习" min-width="150" />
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
  import { fetchGetClassReportList, fetchGetClassReport, type ClassReportItem, type ChildReportItem } from '@/api/backend/education/report'
  import { fetchGetClassList } from '@/api/backend/education/class'

  defineOptions({ name: 'Report' })

  const selectedClassId = ref<number | undefined>(undefined)
  const classList = ref<any[]>([])
  const loading = ref(false)
  const rankingLoading = ref(false)
  const columnChecks = ref([])
  const rankingData = ref<ChildReportItem[]>([])

  const overview = ref({
    childCount: 0,
    totalStars: 0,
    avgScore: 0,
    lastLearnTime: ''
  })

  const loadClassList = async () => {
    try {
      const res = await fetchGetClassList({ page: 1, pageSize: 100 }) as any
      classList.value = res?.list || []
    } catch {
      classList.value = []
    }
  }

  const handleClassChange = async (classId: number | undefined) => {
    if (!classId) {
      overview.value = { childCount: 0, totalStars: 0, avgScore: 0, lastLearnTime: '' }
      rankingData.value = []
      return
    }
    rankingLoading.value = true
    try {
      const res = await fetchGetClassReport(classId) as any
      overview.value = {
        childCount: res?.childRanking?.length || 0,
        totalStars: res?.childRanking?.reduce((sum: number, c: ChildReportItem) => sum + c.totalStars, 0) || 0,
        avgScore: res?.avgScore || 0,
        lastLearnTime: res?.childRanking?.[0]?.lastLearnTime || ''
      }
      rankingData.value = res?.childRanking || []
    } catch {
      overview.value = { childCount: 0, totalStars: 0, avgScore: 0, lastLearnTime: '' }
      rankingData.value = []
    }
    rankingLoading.value = false
  }

  const refreshData = () => {
    if (selectedClassId.value) handleClassChange(selectedClassId.value)
  }

  const viewChildReport = (row: ChildReportItem) => {
    window.open(`#/education/report/child-report?childId=${row.childId}&childName=${row.childName}`, '_self')
  }

  const viewDiagnosis = (row: ChildReportItem) => {
    window.open(`#/education/report/analysis?childId=${row.childId}&childName=${row.childName}`, '_self')
  }

  onMounted(() => {
    loadClassList()
  })
</script>

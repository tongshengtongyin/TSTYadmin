<template>
  <div class="child-report-page art-full-height">
    <ElPageHeader @back="goBack" class="mb-4">
      <template #content>
        <span class="font-medium">{{ childName }} - 学习报告</span>
      </template>
    </ElPageHeader>

    <ElRow :gutter="20" class="mb-4">
      <ElCol :span="6">
        <div class="art-card p-4">
          <p class="text-sm text-gray-500">总星星数</p>
          <p class="text-2xl font-bold mt-2 text-warning">{{ report.totalStars }}</p>
        </div>
      </ElCol>
      <ElCol :span="6">
        <div class="art-card p-4">
          <p class="text-sm text-gray-500">平均分</p>
          <p class="text-2xl font-bold mt-2 text-theme">{{ report.avgScore }}</p>
        </div>
      </ElCol>
      <ElCol :span="6">
        <div class="art-card p-4">
          <p class="text-sm text-gray-500">学习课时</p>
          <p class="text-2xl font-bold mt-2">{{ report.totalLessons }}</p>
        </div>
      </ElCol>
      <ElCol :span="6">
        <div class="art-card p-4">
          <p class="text-sm text-gray-500">学习时长(分)</p>
          <p class="text-2xl font-bold mt-2 text-success">{{ report.totalMinutes }}</p>
        </div>
      </ElCol>
    </ElRow>

    <ElRow :gutter="20" class="mb-4">
      <ElCol :span="6">
        <div class="art-card p-4">
          <p class="text-sm text-gray-500">连续学习天数</p>
          <p class="text-2xl font-bold mt-2">{{ report.consecutiveDays }}</p>
        </div>
      </ElCol>
      <ElCol :span="6">
        <div class="art-card p-4">
          <p class="text-sm text-gray-500">最长连续天数</p>
          <p class="text-2xl font-bold mt-2">{{ report.longestStreakDays }}</p>
        </div>
      </ElCol>
      <ElCol :span="6">
        <div class="art-card p-4">
          <p class="text-sm text-gray-500">完成关卡数</p>
          <p class="text-2xl font-bold mt-2 text-theme">{{ report.totalLevelsCompleted }}</p>
        </div>
      </ElCol>
      <ElCol :span="6">
        <div class="art-card p-4">
          <p class="text-sm text-gray-500">完成单元数</p>
          <p class="text-2xl font-bold mt-2 text-success">{{ report.totalUnitsCompleted }}</p>
        </div>
      </ElCol>
    </ElRow>

    <ElCard shadow="never">
      <template #header>
        <span class="font-medium">关卡学习进度</span>
      </template>
      <ArtTable :data="report.levelProgress" size="small" max-height="24rem">
        <ElTableColumn prop="unitName" label="单元" min-width="120" />
        <ElTableColumn prop="levelName" label="关卡" min-width="120" />
        <ElTableColumn prop="status" label="状态" width="100">
          <template #default="{ row }">
            <ElTag size="small" :type="row.status === 'completed' ? 'success' : row.status === 'in_progress' ? 'warning' : 'info'">
              {{ row.status === 'completed' ? '已完成' : row.status === 'in_progress' ? '进行中' : '未开始' }}
            </ElTag>
          </template>
        </ElTableColumn>
        <ElTableColumn prop="bestScore" label="最高分" width="100" sortable />
        <ElTableColumn prop="bestStars" label="星星" width="80">
          <template #default="{ row }">
            <span v-for="i in row.bestStars" :key="i" class="text-warning">★</span>
          </template>
        </ElTableColumn>
      </ArtTable>
    </ElCard>
  </div>
</template>

<script setup lang="ts">
  import { fetchGetChildReport, type ReportLevelProgressItem } from '@/api/backend/education/report'
  import { useRoute } from 'vue-router'

  defineOptions({ name: 'ChildReport' })

  const route = useRoute()
  const childId = Number(route.query.childId || 0)
  const childName = route.query.childName as string || ''

  const report = ref({
    totalStars: 0,
    avgScore: 0,
    totalLessons: 0,
    totalMinutes: 0,
    consecutiveDays: 0,
    longestStreakDays: 0,
    totalLevelsCompleted: 0,
    totalUnitsCompleted: 0,
    levelProgress: [] as ReportLevelProgressItem[]
  })

  const goBack = () => {
    window.history.back()
  }

  const loadReport = async () => {
    if (!childId) return
    try {
      const res = await fetchGetChildReport(childId) as any
      report.value = {
        totalStars: res?.totalStars || 0,
        avgScore: res?.avgScore || 0,
        totalLessons: res?.totalLessons || 0,
        totalMinutes: res?.totalMinutes || 0,
        consecutiveDays: res?.consecutiveDays || 0,
        longestStreakDays: res?.longestStreakDays || 0,
        totalLevelsCompleted: res?.totalLevelsCompleted || 0,
        totalUnitsCompleted: res?.totalUnitsCompleted || 0,
        levelProgress: res?.levelProgress || []
      }
    } catch {
    }
  }

  onMounted(() => {
    loadReport()
  })
</script>

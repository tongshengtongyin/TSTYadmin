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
          <p class="text-sm text-gray-500">练习次数</p>
          <p class="text-2xl font-bold mt-2">{{ report.practiceCount }}</p>
        </div>
      </ElCol>
      <ElCol :span="6">
        <div class="art-card p-4">
          <p class="text-sm text-gray-500">通过次数</p>
          <p class="text-2xl font-bold mt-2 text-success">{{ report.passCount }}</p>
        </div>
      </ElCol>
    </ElRow>

    <ElRow :gutter="20" class="mb-4">
      <ElCol :span="12">
        <ElCard shadow="never">
          <template #header>
            <span class="font-medium">五维度评测</span>
          </template>
          <ArtRadarChart
            :data="radarData"
            :indicator="radarIndicator"
            height="18rem"
          />
        </ElCard>
      </ElCol>
      <ElCol :span="12">
        <ElCard shadow="never">
          <template #header>
            <span class="font-medium">最近练习记录</span>
          </template>
          <ArtTable :data="report.recentPractices" size="small" max-height="18rem">
            <ElTableColumn prop="content" label="内容" min-width="120" />
            <ElTableColumn prop="score" label="得分" width="80" sortable />
            <ElTableColumn prop="accuracy" label="准确率" width="80">
              <template #default="{ row }">{{ row.accuracy }}%</template>
            </ElTableColumn>
            <ElTableColumn prop="stars" label="星星" width="70">
              <template #default="{ row }">
                <span v-for="i in row.stars" :key="i" class="text-warning">★</span>
              </template>
            </ElTableColumn>
            <ElTableColumn prop="passed" label="状态" width="80">
              <template #default="{ row }">
                <ElTag size="small" :type="row.passed ? 'success' : 'danger'">
                  {{ row.passed ? '通过' : '未通过' }}
                </ElTag>
              </template>
            </ElTableColumn>
            <ElTableColumn prop="time" label="时间" width="120" />
          </ArtTable>
        </ElCard>
      </ElCol>
    </ElRow>
  </div>
</template>

<script setup lang="ts">
  import { fetchGetChildReport, type PracticeRecordItem } from '@/api/backend/education/report'
  import { useRoute } from 'vue-router'

  defineOptions({ name: 'ChildReport' })

  const route = useRoute()
  const childId = Number(route.query.childId || 0)
  const childName = route.query.childName as string || ''

  const report = ref({
    totalStars: 0,
    avgScore: 0,
    practiceCount: 0,
    passCount: 0,
    lastLearnTime: '',
    dimensionScores: { accuracy: 0, fluency: 0, tone: 0, pronunciation: 0, completeness: 0 },
    recentPractices: [] as PracticeRecordItem[]
  })

  const radarIndicator = [
    { name: '准确度', max: 100 },
    { name: '流利度', max: 100 },
    { name: '声调', max: 100 },
    { name: '发音', max: 100 },
    { name: '完整度', max: 100 }
  ]

  const radarData = computed(() => {
    const d = report.value.dimensionScores
    return [{ value: [d.accuracy, d.fluency, d.tone, d.pronunciation, d.completeness], name: '评测结果' }]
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
        practiceCount: res?.practiceCount || 0,
        passCount: res?.passCount || 0,
        lastLearnTime: res?.lastLearnTime || '',
        dimensionScores: res?.dimensionScores || { accuracy: 0, fluency: 0, tone: 0, pronunciation: 0, completeness: 0 },
        recentPractices: res?.recentPractices || []
      }
    } catch {
    }
  }

  onMounted(() => {
    loadReport()
  })
</script>

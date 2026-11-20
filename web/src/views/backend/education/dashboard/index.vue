<template>
  <div class="education-dashboard">
    <ElRow :gutter="20" class="mb-4">
      <ElCol :xs="12" :sm="12" :md="6" :lg="3">
        <ArtStatsCard icon="ri:school-line" iconStyle="bg-blue-500" title="学校" :count="stats.schoolCount" description="启用学校数" />
      </ElCol>
      <ElCol :xs="12" :sm="12" :md="6" :lg="3">
        <ArtStatsCard icon="ri:baby-line" iconStyle="bg-pink-500" title="幼儿" :count="stats.childCount" description="启用幼儿数" />
      </ElCol>
      <ElCol :xs="12" :sm="12" :md="6" :lg="3">
        <ArtStatsCard icon="ri:flashlight-line" iconStyle="bg-green-500" title="活跃幼儿" :count="stats.activeChildCount" description="近30天活跃" />
      </ElCol>
      <ElCol :xs="12" :sm="12" :md="6" :lg="3">
        <ArtStatsCard icon="ri:percent-line" iconStyle="bg-orange-500" title="覆盖率" :count="stats.coverageRate" description="活跃覆盖率(%)" />
      </ElCol>
      <ElCol :xs="12" :sm="12" :md="6" :lg="3">
        <ArtStatsCard icon="ri:time-line" iconStyle="bg-cyan-500" title="平均时长" :count="stats.avgLearningMinutes" description="人均学习分钟" />
      </ElCol>
      <ElCol :xs="12" :sm="12" :md="6" :lg="3">
        <ArtStatsCard icon="ri:star-line" iconStyle="bg-yellow-500" title="总星星" :count="stats.totalStars" description="累计获得" />
      </ElCol>
      <ElCol :xs="12" :sm="12" :md="6" :lg="3">
        <ArtStatsCard icon="ri:user-star-line" iconStyle="bg-purple-500" title="教师" :count="stats.teacherCount" description="启用教师数" />
      </ElCol>
      <ElCol :xs="12" :sm="12" :md="6" :lg="3">
        <ArtStatsCard icon="ri:parent-line" iconStyle="bg-indigo-500" title="家长" :count="stats.parentCount" description="启用家长数" />
      </ElCol>
    </ElRow>

    <ElRow :gutter="20" class="mb-4">
      <ElCol :sm="24" :md="12" :lg="16">
        <ElCard shadow="never" class="art-table-card">
          <template #header>
            <div class="flex items-center justify-between">
              <span class="font-medium">学习活跃度趋势</span>
              <ElTag type="success" size="small">活跃幼儿: {{ stats.activeChildCount }}</ElTag>
            </div>
          </template>
          <ArtLineChart :data="learningTrendData" :x-axis-data="learningTrendXAxis" :show-legend="true" :show-area-color="true" height="320px" />
        </ElCard>
      </ElCol>
      <ElCol :sm="24" :md="12" :lg="8">
        <ElCard shadow="never" class="art-table-card">
          <template #header>
            <span class="font-medium">幼儿性别分布</span>
          </template>
          <ArtRingChart :data="genderDistData" :show-legend="true" legend-position="bottom" height="320px" />
        </ElCard>
      </ElCol>
    </ElRow>

    <ElRow :gutter="20" class="mb-4">
      <ElCol :sm="24" :md="12" :lg="8">
        <ElCard shadow="never" class="art-table-card">
          <template #header>
            <span class="font-medium">快捷入口</span>
          </template>
          <div class="grid grid-cols-3 gap-3 p-2">
            <div v-for="entry in quickEntries" :key="entry.path" class="flex flex-col items-center gap-1 p-3 rounded-lg hover:bg-blue-50 cursor-pointer transition" @click="navigateTo(entry.path)">
              <i :class="`ri-${entry.icon} text-2xl text-blue-500`" />
              <span class="text-sm">{{ entry.name }}</span>
            </div>
          </div>
        </ElCard>
      </ElCol>
      <ElCol :sm="24" :md="12" :lg="8">
        <ElCard shadow="never" class="art-table-card">
          <template #header>
            <span class="font-medium">学校类型分布</span>
          </template>
          <ArtBarChart :data="schoolTypeData" :x-axis-data="schoolTypeXAxis" height="300px" />
        </ElCard>
      </ElCol>
      <ElCol :sm="24" :md="12" :lg="8">
        <ElCard shadow="never" class="art-table-card">
          <template #header>
            <span class="font-medium">学习内容类型分布</span>
          </template>
          <ArtRingChart :data="contentTypeData" :show-legend="true" legend-position="bottom" height="300px" />
        </ElCard>
      </ElCol>
    </ElRow>

    <ElRow :gutter="20">
      <ElCol :sm="24" :md="12" :lg="8">
        <ElCard shadow="never" class="art-table-card">
          <template #header>
            <span class="font-medium">各单元关卡数量</span>
          </template>
          <ArtHBarChart :data="unitLevelData" :x-axis-data="unitLevelXAxis" height="300px" />
        </ElCard>
      </ElCol>
      <ElCol v-if="stats.pendingAuditCount > 0" :sm="24" :md="12" :lg="8">
        <ElCard shadow="never" class="art-table-card">
          <template #header>
            <div class="flex items-center justify-between">
              <span class="font-medium">待审核家长</span>
              <ElTag type="warning" size="small">{{ stats.pendingAuditCount }}人待审核</ElTag>
            </div>
          </template>
          <div class="p-4 text-center">
            <i class="ri-parent-line text-4xl text-orange-400" />
            <p class="mt-2 text-sm text-gray-500">有 {{ stats.pendingAuditCount }} 名家长等待审核</p>
            <ElButton type="primary" size="small" class="mt-3" @click="navigateTo('/education/parent')">前往审核</ElButton>
          </div>
        </ElCard>
      </ElCol>
    </ElRow>
  </div>
</template>

<script setup lang="ts">
  import ArtStatsCard from '@/components/core/cards/art-stats-card/index.vue'
  import ArtLineChart from '@/components/core/charts/art-line-chart/index.vue'
  import ArtRingChart from '@/components/core/charts/art-ring-chart/index.vue'
  import ArtBarChart from '@/components/core/charts/art-bar-chart/index.vue'
  import ArtHBarChart from '@/components/core/charts/art-h-bar-chart/index.vue'
  import { fetchGetEducationStats } from '@/api/backend/education/stats'
  import { fetchGetDashboardIndex, type DashboardStatsData, type QuickEntryItem } from '@/api/backend/education/dashboard'
  import { fetchGetSchoolList } from '@/api/backend/education/school'
  import { fetchGetChildList } from '@/api/backend/education/child'
  import { fetchGetLearningUnitList } from '@/api/backend/education/learning-unit'
  import { fetchGetLearningLessonList } from '@/api/backend/education/learning-lesson'
  import type { LineDataItem, PieDataItem } from '@/types/component/chart'

  defineOptions({ name: 'EducationDashboard' })

  const router = useRouter()

  const stats = ref<DashboardStatsData>({
    schoolCount: 0,
    childCount: 0,
    activeChildCount: 0,
    teacherCount: 0,
    classCount: 0,
    parentCount: 0,
    coverageRate: 0,
    avgLearningMinutes: 0,
    totalStars: 0,
    pendingAuditCount: 0
  })

  const quickEntries = ref<QuickEntryItem[]>([])

  const learningTrendXAxis = ref<string[]>(['周一', '周二', '周三', '周四', '周五', '周六', '周日'])
  const learningTrendData = ref<LineDataItem[]>([
    { name: '学习人数', data: [0, 0, 0, 0, 0, 0, 0] },
    { name: '完成关卡数', data: [0, 0, 0, 0, 0, 0, 0] }
  ])

  const genderDistData = ref<PieDataItem[]>([
    { value: 0, name: '男' },
    { value: 0, name: '女' },
    { value: 0, name: '未知' }
  ])

  const schoolTypeXAxis = ref<string[]>(['幼儿园', '托育机构', '学前班'])
  const schoolTypeData = ref<number[]>([0, 0, 0])

  const contentTypeData = ref<PieDataItem[]>([
    { value: 0, name: '拼音' },
    { value: 0, name: '汉字' },
    { value: 0, name: '词语' },
    { value: 0, name: '句子' },
    { value: 0, name: '故事' }
  ])

  const unitLevelXAxis = ref<string[]>([])
  const unitLevelData = ref<number[]>([])

  const schoolTypeMap: Record<string, number> = { kindergarten: 0, nursery: 1, preschool: 2 }
  const contentTypeMap: Record<string, number> = { pinyin: 0, character: 1, word: 2, sentence: 3, story: 4 }

  const navigateTo = (path: string) => {
    router.push(path)
  }

  onMounted(async () => {
    try {
      const data = await fetchGetDashboardIndex() as any
      if (data) {
        Object.assign(stats.value, data.stats || {})
        quickEntries.value = data.quickEntries || []
      }
    } catch { /* ignore */ }

    try {
      const data = await fetchGetEducationStats() as any
      if (data) {
        Object.assign(stats.value, data)
      }
    } catch { /* ignore */ }

    try {
      const schoolRes = await fetchGetSchoolList({ page: 1, pageSize: 100 }) as any
      const schoolList = schoolRes?.list || []
      const typeCounts = [0, 0, 0]
      schoolList.forEach((s: any) => {
        const idx = schoolTypeMap[s.schoolType]
        if (idx !== undefined) typeCounts[idx]++
      })
      schoolTypeData.value = typeCounts
    } catch { /* ignore */ }

    try {
      const childRes = await fetchGetChildList({ page: 1, pageSize: 100 }) as any
      const childList = childRes?.list || []
      const genderCounts = [0, 0, 0]
      childList.forEach((c: any) => {
        if (c.gender === 1) genderCounts[0]++
        else if (c.gender === 2) genderCounts[1]++
        else genderCounts[2]++
      })
      genderDistData.value = [
        { value: genderCounts[0], name: '男' },
        { value: genderCounts[1], name: '女' },
        { value: genderCounts[2], name: '未知' }
      ]
    } catch { /* ignore */ }

    try {
      const lessonRes = await fetchGetLearningLessonList({ page: 1, pageSize: 100 }) as any
      const lessonList = lessonRes?.list || []
      const contentCounts = [0, 0, 0, 0, 0]
      lessonList.forEach((l: any) => {
        const idx = contentTypeMap[l.contentType]
        if (idx !== undefined) contentCounts[idx]++
      })
      contentTypeData.value = [
        { value: contentCounts[0], name: '拼音' },
        { value: contentCounts[1], name: '汉字' },
        { value: contentCounts[2], name: '词语' },
        { value: contentCounts[3], name: '句子' },
        { value: contentCounts[4], name: '故事' }
      ]
    } catch { /* ignore */ }

    try {
      const unitRes = await fetchGetLearningUnitList({ page: 1, pageSize: 100 }) as any
      const unitList = unitRes?.list || []
      unitLevelXAxis.value = unitList.map((u: any) => u.unitName)
      unitLevelData.value = unitList.map((u: any) => u.levelCount || 0)
    } catch { /* ignore */ }
  })
</script>

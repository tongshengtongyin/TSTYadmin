<template>
  <div class="data-screen">
    <div class="flex items-center justify-between mb-4">
      <h2 class="text-xl font-bold">数据大屏</h2>
      <div class="flex items-center gap-2">
        <ElSelect v-model="currentDeptType" placeholder="选择层级" size="small" style="width: 120px" @change="loadRegionRank">
          <ElOption label="省级" :value="2" />
          <ElOption label="市级" :value="3" />
          <ElOption label="区级" :value="4" />
          <ElOption label="社区" :value="5" />
          <ElOption label="学校" :value="6" />
        </ElSelect>
        <ElButton type="primary" size="small" :icon="Refresh" @click="refreshAll">刷新</ElButton>
      </div>
    </div>

    <ElRow :gutter="20" class="mb-4">
      <ElCol :xs="12" :sm="12" :md="6" :lg="3">
        <ArtStatsCard icon="ri:school-line" iconStyle="bg-blue-500" title="学校" :count="overview.schoolCount" description="启用学校数" />
      </ElCol>
      <ElCol :xs="12" :sm="12" :md="6" :lg="3">
        <ArtStatsCard icon="ri:baby-line" iconStyle="bg-pink-500" title="幼儿" :count="overview.childCount" description="启用幼儿数" />
      </ElCol>
      <ElCol :xs="12" :sm="12" :md="6" :lg="3">
        <ArtStatsCard icon="ri:flashlight-line" iconStyle="bg-green-500" title="活跃幼儿" :count="overview.activeChildCount" description="近30天活跃" />
      </ElCol>
      <ElCol :xs="12" :sm="12" :md="6" :lg="3">
        <ArtStatsCard icon="ri:percent-line" iconStyle="bg-orange-500" title="覆盖率" :count="overview.coverageRate" description="活跃覆盖率(%)" />
      </ElCol>
      <ElCol :xs="12" :sm="12" :md="6" :lg="3">
        <ArtStatsCard icon="ri:time-line" iconStyle="bg-cyan-500" title="平均时长" :count="overview.avgLearningMinutes" description="人均学习分钟" />
      </ElCol>
      <ElCol :xs="12" :sm="12" :md="6" :lg="3">
        <ArtStatsCard icon="ri:star-line" iconStyle="bg-yellow-500" title="总星星" :count="overview.totalStars" description="累计获得" />
      </ElCol>
      <ElCol :xs="12" :sm="12" :md="6" :lg="3">
        <ArtStatsCard icon="ri:user-star-line" iconStyle="bg-purple-500" title="教师" :count="overview.teacherCount" description="启用教师数" />
      </ElCol>
      <ElCol :xs="12" :sm="12" :md="6" :lg="3">
        <ArtStatsCard icon="ri:parent-line" iconStyle="bg-indigo-500" title="家长" :count="overview.parentCount" description="启用家长数" />
      </ElCol>
    </ElRow>

    <ElRow :gutter="20" class="mb-4">
      <ElCol :sm="24" :md="24" :lg="16">
        <ElCard shadow="never" class="art-table-card">
          <template #header>
            <div class="flex items-center justify-between">
              <span class="font-medium">区域排名</span>
              <ElTag type="info" size="small">{{ deptTypeName }}</ElTag>
            </div>
          </template>
          <ElTable :data="regionRankList" stripe size="small" height="360">
            <ElTableColumn type="index" label="排名" width="60" />
            <ElTableColumn prop="deptName" label="区域" min-width="120" />
            <ElTableColumn prop="schoolCount" label="学校数" width="80" />
            <ElTableColumn prop="childCount" label="幼儿数" width="80" />
            <ElTableColumn prop="activeChildCount" label="活跃数" width="80" />
            <ElTableColumn prop="coverageRate" label="覆盖率(%)" width="100">
              <template #default="{ row }">{{ row.coverageRate.toFixed(1) }}</template>
            </ElTableColumn>
            <ElTableColumn prop="avgLearningMinutes" label="平均时长" width="90" />
            <ElTableColumn prop="avgScore" label="平均分" width="80">
              <template #default="{ row }">{{ row.avgScore.toFixed(1) }}</template>
            </ElTableColumn>
            <ElTableColumn prop="totalStars" label="总星星" width="80" />
          </ElTable>
        </ElCard>
      </ElCol>
      <ElCol :sm="24" :md="24" :lg="8">
        <ElCard shadow="never" class="art-table-card">
          <template #header>
            <span class="font-medium">覆盖率分布</span>
          </template>
          <ArtRingChart :data="coverageDistData" :show-legend="true" legend-position="bottom" height="360px" />
        </ElCard>
      </ElCol>
    </ElRow>

    <ElRow :gutter="20">
      <ElCol :sm="24" :md="24" :lg="12">
        <ElCard shadow="never" class="art-table-card">
          <template #header>
            <span class="font-medium">学校排名</span>
          </template>
          <ElTable :data="schoolRankList" stripe size="small" height="320">
            <ElTableColumn type="index" label="排名" width="60" />
            <ElTableColumn prop="schoolName" label="学校" min-width="120" />
            <ElTableColumn prop="childCount" label="幼儿数" width="80" />
            <ElTableColumn prop="activeChildCount" label="活跃数" width="80" />
            <ElTableColumn prop="coverageRate" label="覆盖率(%)" width="100">
              <template #default="{ row }">{{ row.coverageRate.toFixed(1) }}</template>
            </ElTableColumn>
            <ElTableColumn prop="avgScore" label="平均分" width="80">
              <template #default="{ row }">{{ row.avgScore.toFixed(1) }}</template>
            </ElTableColumn>
          </ElTable>
        </ElCard>
      </ElCol>
      <ElCol :sm="24" :md="24" :lg="12">
        <ElCard shadow="never" class="art-table-card">
          <template #header>
            <span class="font-medium">学习时长分布</span>
          </template>
          <ArtBarChart :data="learningMinutesData" :x-axis-data="learningMinutesXAxis" height="320px" />
        </ElCard>
      </ElCol>
    </ElRow>
  </div>
</template>

<script setup lang="ts">
  import { Refresh } from '@element-plus/icons-vue'
  import ArtStatsCard from '@/components/core/cards/art-stats-card/index.vue'
  import ArtRingChart from '@/components/core/charts/art-ring-chart/index.vue'
  import ArtBarChart from '@/components/core/charts/art-bar-chart/index.vue'
  import {
    fetchGetDataScreenOverview,
    fetchGetDataScreenRegionRank,
    fetchGetDataScreenSchoolRank,
    type DataScreenOverviewData,
    type RegionRankItem,
    type SchoolRankItem
  } from '@/api/backend/education/data-screen'
  import type { PieDataItem } from '@/types/component/chart'

  defineOptions({ name: 'DataScreen' })

  const currentDeptType = ref<number>(4)
  const deptTypeName = computed(() => {
    const map: Record<number, string> = { 2: '省级', 3: '市级', 4: '区级', 5: '社区', 6: '学校' }
    return map[currentDeptType.value] || ''
  })

  const overview = ref<DataScreenOverviewData>({
    schoolCount: 0,
    childCount: 0,
    activeChildCount: 0,
    coverageRate: 0,
    avgLearningMinutes: 0,
    totalLearningMinutes: 0,
    teacherCount: 0,
    classCount: 0,
    parentCount: 0,
    avgScore: 0,
    totalStars: 0
  })

  const regionRankList = ref<RegionRankItem[]>([])
  const schoolRankList = ref<SchoolRankItem[]>([])

  const coverageDistData = ref<PieDataItem[]>([])
  const learningMinutesXAxis = ref<string[]>([])
  const learningMinutesData = ref<number[]>([])

  const loadOverview = async () => {
    try {
      const data = await fetchGetDataScreenOverview() as any
      if (data) Object.assign(overview.value, data)
    } catch { /* ignore */ }
  }

  const loadRegionRank = async () => {
    try {
      const data = await fetchGetDataScreenRegionRank(currentDeptType.value) as any
      if (data?.rankList) {
        regionRankList.value = data.rankList
        const high = data.rankList.filter((r: RegionRankItem) => r.coverageRate >= 50).length
        const mid = data.rankList.filter((r: RegionRankItem) => r.coverageRate >= 20 && r.coverageRate < 50).length
        const low = data.rankList.filter((r: RegionRankItem) => r.coverageRate < 20).length
        coverageDistData.value = [
          { value: high, name: '高覆盖率(>=50%)' },
          { value: mid, name: '中等覆盖率(20-50%)' },
          { value: low, name: '低覆盖率(<20%)' }
        ]
        learningMinutesXAxis.value = data.rankList.map((r: RegionRankItem) => r.deptName)
        learningMinutesData.value = data.rankList.map((r: RegionRankItem) => r.avgLearningMinutes)
      }
    } catch { /* ignore */ }
  }

  const loadSchoolRank = async () => {
    try {
      const data = await fetchGetDataScreenSchoolRank() as any
      if (data?.rankList) {
        schoolRankList.value = data.rankList
      }
    } catch { /* ignore */ }
  }

  const refreshAll = async () => {
    await Promise.all([loadOverview(), loadRegionRank(), loadSchoolRank()])
  }

  onMounted(() => {
    refreshAll()
  })
</script>

<template>
  <ElDrawer
    v-model="visible"
    title="幼儿学习进度详情"
    size="700px"
    :destroy-on-close="true"
  >
    <div v-if="loading" class="flex justify-center py-10">
      <ElIcon class="is-loading" :size="24"><Loading /></ElIcon>
    </div>
    <div v-else-if="childInfo" class="space-y-4">
      <ElDescriptions :column="2" border>
        <ElDescriptionsItem label="姓名">{{ childInfo.fullName }}</ElDescriptionsItem>
        <ElDescriptionsItem label="昵称">{{ childInfo.nickname || '-' }}</ElDescriptionsItem>
        <ElDescriptionsItem label="性别">{{ genderMap[childInfo.gender] || '未知' }}</ElDescriptionsItem>
        <ElDescriptionsItem label="所属班级">{{ childInfo.className || '-' }}</ElDescriptionsItem>
        <ElDescriptionsItem label="所属学校">{{ childInfo.schoolName || '-' }}</ElDescriptionsItem>
        <ElDescriptionsItem label="幼儿编号">{{ childInfo.childNo || '-' }}</ElDescriptionsItem>
      </ElDescriptions>

      <ElCard shadow="never">
        <template #header>
          <span class="font-medium">学习统计概览</span>
        </template>
        <ElRow :gutter="16">
          <ElCol :span="6">
            <div class="text-center">
              <p class="text-2xl font-bold text-blue-500">{{ progressStats.totalLevels }}</p>
              <p class="text-sm text-gray-500">总关卡数</p>
            </div>
          </ElCol>
          <ElCol :span="6">
            <div class="text-center">
              <p class="text-2xl font-bold text-green-500">{{ progressStats.completedLevels }}</p>
              <p class="text-sm text-gray-500">已完成关卡</p>
            </div>
          </ElCol>
          <ElCol :span="6">
            <div class="text-center">
              <p class="text-2xl font-bold text-orange-500">{{ progressStats.totalLessons }}</p>
              <p class="text-sm text-gray-500">总课程数</p>
            </div>
          </ElCol>
          <ElCol :span="6">
            <div class="text-center">
              <p class="text-2xl font-bold text-purple-500">{{ progressStats.completedLessons }}</p>
              <p class="text-sm text-gray-500">已完成课程</p>
            </div>
          </ElCol>
        </ElRow>
        <ElProgress
          :percentage="progressStats.completionRate"
          :stroke-width="10"
          class="mt-4"
          status="success"
        >
          <template #default>
            <span>总体完成率: {{ progressStats.completionRate }}%</span>
          </template>
        </ElProgress>
      </ElCard>

      <ElCard shadow="never">
        <template #header>
          <span class="font-medium">各单元学习进度</span>
        </template>
        <ElTable :data="unitProgressList" stripe size="small">
          <ElTableColumn prop="unitName" label="学习单元" min-width="150" />
          <ElTableColumn prop="totalLevels" label="关卡数" width="80" align="center" />
          <ElTableColumn prop="completedLevels" label="已完成" width="80" align="center">
            <template #default="{ row }">
              <ElTag :type="row.completedLevels === row.totalLevels ? 'success' : 'warning'" size="small">
                {{ row.completedLevels }}/{{ row.totalLevels }}
              </ElTag>
            </template>
          </ElTableColumn>
          <ElTableColumn label="完成率" width="120">
            <template #default="{ row }">
              <ElProgress
                :percentage="row.totalLevels > 0 ? Math.round(row.completedLevels / row.totalLevels * 100) : 0"
                :stroke-width="8"
                :show-text="true"
                size="small"
              />
            </template>
          </ElTableColumn>
          <ElTableColumn prop="lastLearnTime" label="最后学习时间" width="160">
            <template #default="{ row }">
              {{ row.lastLearnTime ? formatTimestamp(row.lastLearnTime) : '未学习' }}
            </template>
          </ElTableColumn>
        </ElTable>
      </ElCard>

      <ElCard shadow="never">
        <template #header>
          <span class="font-medium">最近学习记录</span>
        </template>
        <ElTimeline v-if="recentRecords.length > 0">
          <ElTimelineItem
            v-for="record in recentRecords"
            :key="record.id"
            :timestamp="formatTimestamp(record.learnTime)"
            :type="record.status === 1 ? 'success' : 'warning'"
          >
            <div class="flex items-center gap-2">
              <span class="font-medium">{{ record.levelName }}</span>
              <span class="text-sm text-gray-500">- {{ record.lessonName }}</span>
              <ElTag v-if="record.score" size="small" type="success">得分: {{ record.score }}</ElTag>
            </div>
          </ElTimelineItem>
        </ElTimeline>
        <ElEmpty v-else description="暂无学习记录" />
      </ElCard>
    </div>
    <ElEmpty v-else description="未找到幼儿信息" />
  </ElDrawer>
</template>

<script setup lang="ts">
  import { Loading } from '@element-plus/icons-vue'
  import { fetchGetChildDetail, type ChildListItem } from '@/api/backend/education/child'
  import { fetchGetLearningUnitList } from '@/api/backend/education/learning-unit'
  import { fetchGetLearningLevelList } from '@/api/backend/education/learning-level'
  import { formatTimestamp } from '@/utils/time'

  const visible = defineModel<boolean>({ default: false })

  interface Props {
    childId?: number
  }
  const props = defineProps<Props>()

  const loading = ref(false)
  const childInfo = ref<ChildListItem | null>(null)
  const unitProgressList = ref<any[]>([])
  const recentRecords = ref<any[]>([])

  const genderMap: Record<number, string> = { 0: '未知', 1: '男', 2: '女' }

  const progressStats = computed(() => {
    const totalLevels = unitProgressList.value.reduce((sum, u) => sum + (u.totalLevels || 0), 0)
    const completedLevels = unitProgressList.value.reduce((sum, u) => sum + (u.completedLevels || 0), 0)
    const totalLessons = unitProgressList.value.reduce((sum, u) => sum + (u.totalLessons || 0), 0)
    const completedLessons = unitProgressList.value.reduce((sum, u) => sum + (u.completedLessons || 0), 0)
    const completionRate = totalLevels > 0 ? Math.round(completedLevels / totalLevels * 100) : 0
    return { totalLevels, completedLevels, totalLessons, completedLessons, completionRate }
  })

  watch(visible, async (val) => {
    if (val && props.childId) {
      loading.value = true
      try {
        childInfo.value = await fetchGetChildDetail(props.childId) as any

        const unitRes = await fetchGetLearningUnitList({ page: 1, pageSize: 100 }) as any
        const units = unitRes?.list || []

        const levelRes = await fetchGetLearningLevelList({ page: 1, pageSize: 100 }) as any
        const levels = levelRes?.list || []

        unitProgressList.value = units.map((unit: any) => {
          const unitLevels = levels.filter((l: any) => l.unitId === unit.id)
          return {
            unitId: unit.id,
            unitName: unit.unitName,
            totalLevels: unitLevels.length,
            completedLevels: 0,
            totalLessons: unitLevels.reduce((sum: number, l: any) => sum + (l.lessonCount || 0), 0),
            completedLessons: 0,
            lastLearnTime: 0
          }
        })
      } catch {
        childInfo.value = null
      }
      loading.value = false
    }
  })
</script>

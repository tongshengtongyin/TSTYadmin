<template>
  <div class="diagnosis-page art-full-height">
    <ElPageHeader @back="goBack" class="mb-4">
      <template #content>
        <span class="font-medium">{{ childName }} - 学习诊断</span>
      </template>
    </ElPageHeader>

    <ElRow :gutter="20" class="mb-4">
      <ElCol :span="6">
        <div class="art-card p-4">
          <p class="text-sm text-gray-500">平均分</p>
          <p class="text-2xl font-bold mt-2 text-theme">{{ diagnosis.avgScore }}</p>
        </div>
      </ElCol>
      <ElCol :span="6">
        <div class="art-card p-4">
          <p class="text-sm text-gray-500">练习次数</p>
          <p class="text-2xl font-bold mt-2">{{ diagnosis.totalAttempts }}</p>
        </div>
      </ElCol>
      <ElCol :span="6">
        <div class="art-card p-4">
          <p class="text-sm text-gray-500">通过次数</p>
          <p class="text-2xl font-bold mt-2 text-success">{{ diagnosis.passedCount }}</p>
        </div>
      </ElCol>
      <ElCol :span="6">
        <div class="art-card p-4">
          <p class="text-sm text-gray-500">总星星数</p>
          <p class="text-2xl font-bold mt-2 text-warning">{{ diagnosis.totalStars }}</p>
        </div>
      </ElCol>
    </ElRow>

    <ElRow :gutter="20" class="mb-4">
      <ElCol :span="24">
        <ElCard shadow="never">
          <template #header>
            <span class="font-medium">诊断标签</span>
          </template>
          <ElSpace wrap>
            <ElTag v-for="tag in diagnosis.tags" :key="tag" size="large" type="warning">{{ tag }}</ElTag>
          </ElSpace>
          <ElEmpty v-if="diagnosis.tags.length === 0" description="暂无诊断标签" :image-size="60" />
        </ElCard>
      </ElCol>
    </ElRow>

    <ElRow :gutter="20" class="mb-4">
      <ElCol :span="24">
        <ElCard shadow="never">
          <template #header>
            <span class="font-medium">学习建议</span>
          </template>
          <div v-if="diagnosis.suggestion" class="flex-c mb-3">
            <div class="size-8 flex-cc rounded-lg bg-theme/10 text-theme mr-3">
              <ArtSvgIcon icon="ri:lightbulb-line" />
            </div>
            <span class="text-sm">{{ diagnosis.suggestion }}</span>
          </div>
          <ElEmpty v-if="!diagnosis.suggestion" description="暂无学习建议" :image-size="60" />
        </ElCard>
      </ElCol>
    </ElRow>

    <ElRow :gutter="20" class="mb-4">
      <ElCol :span="12">
        <ElCard shadow="never">
          <template #header>
            <span class="font-medium">维度分析</span>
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
            <span class="font-medium">薄弱内容</span>
          </template>
          <ArtTable :data="diagnosis.weakContents" size="small" max-height="18rem">
            <ElTableColumn prop="contentValue" label="内容" min-width="120" />
            <ElTableColumn prop="contentType" label="类型" width="100" />
            <ElTableColumn prop="attempts" label="练习次数" width="100" sortable />
            <ElTableColumn prop="avgScore" label="平均分" width="80" sortable />
            <ElTableColumn prop="passedCount" label="通过次数" width="100" />
          </ArtTable>
          <ElEmpty v-if="diagnosis.weakContents.length === 0" description="暂无薄弱内容" :image-size="60" />
        </ElCard>
      </ElCol>
    </ElRow>
  </div>
</template>

<script setup lang="ts">
  import { fetchGetDiagnosis, type WeakContentItem } from '@/api/backend/education/report'
  import { useRoute } from 'vue-router'

  defineOptions({ name: 'Diagnosis' })

  const route = useRoute()
  const childId = Number(route.query.childId || 0)
  const childName = route.query.childName as string || ''
  const classDeptId = Number(route.query.classDeptId || 0)

  const diagnosis = ref<{
    avgScore: number
    totalAttempts: number
    passedCount: number
    totalStars: number
    tags: string[]
    suggestion: string
    weakContents: WeakContentItem[]
    dimensionScores: { accuracy: number; fluency: number; tone: number; pronunciation: number; completeness: number }
  }>({
    avgScore: 0,
    totalAttempts: 0,
    passedCount: 0,
    totalStars: 0,
    tags: [],
    suggestion: '',
    weakContents: [],
    dimensionScores: { accuracy: 0, fluency: 0, tone: 0, pronunciation: 0, completeness: 0 }
  })

  const radarIndicator = [
    { name: '准确度', max: 100 },
    { name: '流利度', max: 100 },
    { name: '声调', max: 100 },
    { name: '发音', max: 100 },
    { name: '完整度', max: 100 }
  ]

  const radarData = computed(() => {
    const d = diagnosis.value.dimensionScores
    return [{ value: [d.accuracy, d.fluency, d.tone, d.pronunciation, d.completeness], name: '诊断结果' }]
  })

  const goBack = () => {
    window.history.back()
  }

  const loadDiagnosis = async () => {
    if (!childId || !classDeptId) return
    try {
      const res = await fetchGetDiagnosis(classDeptId, childId) as any
      diagnosis.value = {
        avgScore: res?.avgScore || 0,
        totalAttempts: res?.totalAttempts || 0,
        passedCount: res?.passedCount || 0,
        totalStars: res?.totalStars || 0,
        tags: res?.diagnosisTags || [],
        suggestion: res?.suggestion || '',
        weakContents: [],
        dimensionScores: {
          accuracy: res?.accuracyScore || 0,
          fluency: res?.fluencyScore || 0,
          tone: res?.toneScore || 0,
          pronunciation: res?.phoneScore || 0,
          completeness: res?.integrityScore || 0
        }
      }
    } catch {
    }
  }

  onMounted(() => {
    loadDiagnosis()
  })
</script>

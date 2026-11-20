<template>
  <div class="diagnosis-page art-full-height">
    <ElPageHeader @back="goBack" class="mb-4">
      <template #content>
        <span class="font-medium">{{ childName }} - 学习诊断</span>
      </template>
    </ElPageHeader>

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
          <div v-for="(suggestion, index) in diagnosis.suggestions" :key="index" class="flex-c mb-3">
            <div class="size-8 flex-cc rounded-lg bg-theme/10 text-theme mr-3">
              <ArtSvgIcon icon="ri:lightbulb-line" />
            </div>
            <span class="text-sm">{{ suggestion }}</span>
          </div>
          <ElEmpty v-if="diagnosis.suggestions.length === 0" description="暂无学习建议" :image-size="60" />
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
            <ElTableColumn prop="content" label="内容" min-width="120" />
            <ElTableColumn prop="practiceCount" label="练习次数" width="100" sortable />
            <ElTableColumn prop="avgScore" label="平均分" width="80" sortable />
            <ElTableColumn prop="passCount" label="通过次数" width="100" />
          </ArtTable>
          <ElEmpty v-if="diagnosis.weakContents.length === 0" description="暂无薄弱内容" :image-size="60" />
        </ElCard>
      </ElCol>
    </ElRow>
  </div>
</template>

<script setup lang="ts">
  import { fetchGetDiagnosis, type DiagnosisResult, type WeakContentItem } from '@/api/backend/education/report'
  import { useRoute } from 'vue-router'

  defineOptions({ name: 'Diagnosis' })

  const route = useRoute()
  const childId = Number(route.query.childId || 0)
  const childName = route.query.childName as string || ''

  const diagnosis = ref<DiagnosisResult>({
    tags: [],
    suggestions: [],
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
    if (!childId) return
    try {
      const res = await fetchGetDiagnosis(childId) as any
      diagnosis.value = {
        tags: res?.tags || [],
        suggestions: res?.suggestions || [],
        weakContents: res?.weakContents || [],
        dimensionScores: res?.dimensionScores || { accuracy: 0, fluency: 0, tone: 0, pronunciation: 0, completeness: 0 }
      }
    } catch {
    }
  }

  onMounted(() => {
    loadDiagnosis()
  })
</script>

<template>
  <div class="learning-path-page art-full-height">
    <ElRow :gutter="16" class="h-full">
      <ElCol :span="6" class="h-full">
        <ElCard shadow="never" class="h-full">
          <template #header>
            <div class="flex items-center justify-between">
              <span class="font-medium">学习单元</span>
              <ElTag size="small" type="info">{{ units.length }} 个</ElTag>
            </div>
          </template>
          <div v-if="unitLoading" class="flex justify-center py-10">
            <ElIcon class="is-loading" :size="24"><Loading /></ElIcon>
          </div>
          <div v-else class="unit-list">
            <div
              v-for="unit in units"
              :key="unit.id"
              class="unit-item"
              :class="{ active: selectedUnit?.id === unit.id }"
              @click="selectUnit(unit)"
            >
              <div class="flex items-center gap-2">
                <ElIcon :size="18" :color="getDifficultyColor(unit.difficultyLevel)">
                  <Reading v-if="unit.unitType === 'character' || unit.unitType === 'word'" />
                  <Microphone v-else-if="unit.unitType === 'pinyin'" />
                  <Trophy v-else-if="unit.unitType === 'game'" />
                  <Headset v-else-if="unit.unitType === 'music'" />
                  <Picture v-else-if="unit.unitType === 'image'" />
                  <Reading v-else />
                </ElIcon>
                <span class="font-medium text-sm">{{ unit.unitName }}</span>
              </div>
              <div class="flex items-center gap-1 mt-1">
                <ElTag size="small" :type="unit.status === 1 ? 'success' : 'danger'">
                  {{ unit.status === 1 ? '启用' : '禁用' }}
                </ElTag>
                <ElTag size="small" type="info">{{ unit.levelCount || 0 }} 关卡</ElTag>
              </div>
            </div>
            <ElEmpty v-if="units.length === 0" description="暂无学习单元" />
          </div>
        </ElCard>
      </ElCol>

      <ElCol :span="18" class="h-full">
        <ElCard shadow="never" class="h-full">
          <template #header>
            <div class="flex items-center justify-between">
              <span v-if="selectedUnit" class="font-medium">
                {{ selectedUnit.unitName }} - 学习路径
              </span>
              <span v-else class="text-gray-400">请选择左侧学习单元</span>
              <ElSpace v-if="selectedUnit">
                <ElTag size="small">难度: {{ difficultyMap[selectedUnit.difficultyLevel] || '未知' }}</ElTag>
                <ElTag size="small" type="info">类型: {{ selectedUnit.unitType || '通用' }}</ElTag>
              </ElSpace>
            </div>
          </template>

          <div v-if="levelLoading" class="flex justify-center py-10">
            <ElIcon class="is-loading" :size="24"><Loading /></ElIcon>
          </div>

          <div v-else-if="selectedUnit && levels.length > 0" class="level-path">
            <div
              v-for="(level, index) in levels"
              :key="level.id"
              class="level-section"
            >
              <div class="level-header" @click="toggleLevel(level)">
                <div class="flex items-center gap-3">
                  <div class="level-index">{{ index + 1 }}</div>
                  <div>
                    <span class="font-medium">{{ level.levelName }}</span>
                    <p class="text-xs text-gray-500 mt-0.5">{{ level.description || '暂无描述' }}</p>
                  </div>
                </div>
                <div class="flex items-center gap-2">
                  <ElTag size="small" type="info">{{ level.lessonCount || 0 }} 课程</ElTag>
                  <ElTag v-if="level.minScoreToPass" size="small" type="warning">
                    及格: {{ level.minScoreToPass }}分
                  </ElTag>
                  <ElTag size="small" :type="level.status === 1 ? 'success' : 'danger'">
                    {{ level.status === 1 ? '启用' : '禁用' }}
                  </ElTag>
                  <ElIcon :size="14" class="transition-transform">
                    <ArrowDown v-if="expandedLevels.has(level.id)" />
                    <ArrowRight v-else />
                  </ElIcon>
                </div>
              </div>

              <transition name="el-zoom-in-top">
                <div v-if="expandedLevels.has(level.id)" class="lesson-grid">
                  <div v-if="lessonLoadingMap[level.id]" class="flex justify-center py-4">
                    <ElIcon class="is-loading" :size="20"><Loading /></ElIcon>
                  </div>
                  <div v-else-if="lessonMap[level.id] && lessonMap[level.id].length > 0">
                    <ElRow :gutter="12">
                      <ElCol
                        v-for="lesson in lessonMap[level.id]"
                        :key="lesson.id"
                        :span="8"
                      >
                        <div class="lesson-card">
                          <div class="flex items-center justify-between mb-2">
                            <ElTag size="small" :type="getContentTypeTag(lesson.contentType)">
                              {{ contentTypeMap[lesson.contentType] || lesson.contentType }}
                            </ElTag>
                            <ElTag size="small" :type="lesson.status === 1 ? 'success' : 'danger'">
                              {{ lesson.status === 1 ? '启用' : '禁用' }}
                            </ElTag>
                          </div>
                          <div class="text-center py-2">
                            <p class="text-lg font-bold">{{ lesson.contentValue }}</p>
                            <p v-if="lesson.pinyin" class="text-sm text-blue-500">{{ lesson.pinyin }}</p>
                            <p v-if="lesson.tone" class="text-xs text-gray-400">声调: {{ lesson.tone }}</p>
                          </div>
                          <div v-if="lesson.exampleWord" class="text-xs text-gray-500 mt-2">
                            例词: {{ lesson.exampleWord }}
                          </div>
                          <div v-if="lesson.exampleSentence" class="text-xs text-gray-500">
                            例句: {{ lesson.exampleSentence }}
                          </div>
                          <div v-if="lesson.tips" class="text-xs text-orange-400 mt-1">
                            提示: {{ lesson.tips }}
                          </div>
                        </div>
                      </ElCol>
                    </ElRow>
                  </div>
                  <ElEmpty v-else description="该关卡暂无课程" :image-size="60" />
                </div>
              </transition>

              <div v-if="index < levels.length - 1" class="level-connector">
                <ElIcon :size="20" color="#a0cfff"><ArrowDown /></ElIcon>
              </div>
            </div>
          </div>

          <ElEmpty v-else-if="selectedUnit && levels.length === 0" description="该单元暂无关卡" />
          <ElEmpty v-else description="请选择左侧学习单元查看学习路径" />
        </ElCard>
      </ElCol>
    </ElRow>
  </div>
</template>

<script setup lang="ts">
  import { Loading, ArrowDown, ArrowRight, Reading, Microphone, Trophy, Headset, Picture } from '@element-plus/icons-vue'
  import {
    fetchGetLearningUnitList,
    type LearningUnitListItem
  } from '@/api/backend/education/learning-unit'
  import {
    fetchGetLearningLevelList,
    type LearningLevelListItem
  } from '@/api/backend/education/learning-level'
  import {
    fetchGetLearningLessonList,
    type LearningLessonListItem
  } from '@/api/backend/education/learning-lesson'

  defineOptions({ name: 'LearningPath' })

  const units = ref<LearningUnitListItem[]>([])
  const levels = ref<LearningLevelListItem[]>([])
  const selectedUnit = ref<LearningUnitListItem | null>(null)
  const unitLoading = ref(false)
  const levelLoading = ref(false)
  const expandedLevels = ref<Set<number>>(new Set())
  const lessonMap = ref<Record<number, LearningLessonListItem[]>>({})
  const lessonLoadingMap = ref<Record<number, boolean>>({})

  const difficultyMap: Record<number, string> = { 1: '入门', 2: '初级', 3: '中级', 4: '高级', 5: '专家' }
  const contentTypeMap: Record<string, string> = {
    pinyin: '拼音',
    character: '汉字',
    word: '词语',
    sentence: '句子',
    audio: '音频',
    image: '图片',
    video: '视频'
  }

  const getDifficultyColor = (level: number) => {
    const colors = ['#67c23a', '#409eff', '#e6a23c', '#f56c6c', '#909399']
    return colors[level - 1] || '#909399'
  }

  const getContentTypeTag = (type?: string): 'primary' | 'success' | 'warning' | 'info' | 'danger' => {
    const tagMap: Record<string, 'primary' | 'success' | 'warning' | 'info' | 'danger'> = {
      pinyin: 'success',
      character: 'primary',
      word: 'warning',
      sentence: 'info',
      audio: 'info',
      image: 'danger',
      video: 'danger'
    }
    return tagMap[type || ''] || 'info'
  }

  const loadUnits = async () => {
    unitLoading.value = true
    try {
      const res = await fetchGetLearningUnitList({ page: 1, pageSize: 100, status: 1 }) as any
      units.value = res?.list || []
      if (units.value.length > 0) {
        selectUnit(units.value[0])
      }
    } catch {
      units.value = []
    }
    unitLoading.value = false
  }

  const selectUnit = async (unit: LearningUnitListItem) => {
    selectedUnit.value = unit
    expandedLevels.value = new Set()
    lessonMap.value = {}
    levelLoading.value = true
    try {
      const res = await fetchGetLearningLevelList({
        page: 1,
        pageSize: 100,
        unitId: unit.id,
        status: 1
      }) as any
      levels.value = res?.list || []
    } catch {
      levels.value = []
    }
    levelLoading.value = false
  }

  const toggleLevel = async (level: LearningLevelListItem) => {
    if (expandedLevels.value.has(level.id)) {
      expandedLevels.value.delete(level.id)
      return
    }
    expandedLevels.value.add(level.id)
    if (!lessonMap.value[level.id]) {
      lessonLoadingMap.value[level.id] = true
      try {
        const res = await fetchGetLearningLessonList({
          page: 1,
          pageSize: 100,
          levelId: level.id,
          status: 1
        }) as any
        lessonMap.value[level.id] = res?.list || []
      } catch {
        lessonMap.value[level.id] = []
      }
      lessonLoadingMap.value[level.id] = false
    }
  }

  onMounted(() => {
    loadUnits()
  })
</script>

<style scoped>
  .learning-path-page {
    padding: 0;
  }

  .unit-list {
    max-height: calc(100vh - 200px);
    overflow-y: auto;
  }

  .unit-item {
    padding: 10px 12px;
    border-radius: 8px;
    cursor: pointer;
    transition: all 0.2s;
    margin-bottom: 6px;
    border: 1px solid transparent;
  }

  .unit-item:hover {
    background-color: var(--el-fill-color-light);
  }

  .unit-item.active {
    background-color: var(--el-color-primary-light-9);
    border-color: var(--el-color-primary-light-7);
  }

  .level-section {
    margin-bottom: 8px;
  }

  .level-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 12px 16px;
    background-color: var(--el-fill-color-light);
    border-radius: 8px;
    cursor: pointer;
    transition: all 0.2s;
  }

  .level-header:hover {
    background-color: var(--el-color-primary-light-9);
  }

  .level-index {
    width: 32px;
    height: 32px;
    border-radius: 50%;
    background-color: var(--el-color-primary);
    color: #fff;
    display: flex;
    align-items: center;
    justify-content: center;
    font-weight: bold;
    font-size: 14px;
    flex-shrink: 0;
  }

  .lesson-grid {
    padding: 12px 16px 4px;
  }

  .lesson-card {
    padding: 12px;
    border: 1px solid var(--el-border-color-light);
    border-radius: 8px;
    margin-bottom: 12px;
    background-color: var(--el-bg-color);
    transition: all 0.2s;
  }

  .lesson-card:hover {
    border-color: var(--el-color-primary-light-5);
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
  }

  .level-connector {
    display: flex;
    justify-content: center;
    padding: 4px 0;
  }
</style>

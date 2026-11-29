<template>
  <div class="learning-path-page art-full-height">
    <ElRow :gutter="16" class="h-full">
      <ElCol :span="6" class="h-full">
        <ElCard shadow="never" class="h-full">
          <template #header>
            <div class="flex items-center justify-between">
              <span class="font-medium">学习单元</span>
              <div class="flex items-center gap-2">
                <ElTag size="small" type="info">{{ units.length }} 个</ElTag>
                <ElButton size="small" type="primary" @click="openUnitDialog()">
                  <ElIcon class="mr-1"><Plus /></ElIcon>新增
                </ElButton>
              </div>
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
                <span class="ml-auto flex items-center gap-1">
                  <ElIcon
                    class="text-gray-400 hover:text-blue-500"
                    :size="16"
                    @click.stop="openUnitDialog(unit)"
                  >
                    <Edit />
                  </ElIcon>
                  <ElIcon
                    class="text-gray-400 hover:text-red-500"
                    :size="16"
                    @click.stop="deleteUnit(unit)"
                  >
                    <Delete />
                  </ElIcon>
                </span>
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
                <ElTag size="small"
                  >难度: {{ difficultyMap[selectedUnit.difficultyLevel] || '未知' }}</ElTag
                >
                <ElTag size="small" type="info">类型: {{ selectedUnit.unitType || '通用' }}</ElTag>
                <ElButton size="small" type="primary" @click="openLevelDialog()">
                  <ElIcon class="mr-1"><Plus /></ElIcon>新增关卡
                </ElButton>
              </ElSpace>
            </div>
          </template>

          <div v-if="levelLoading" class="flex justify-center py-10">
            <ElIcon class="is-loading" :size="24"><Loading /></ElIcon>
          </div>

          <div v-else-if="selectedUnit && levels.length > 0" class="level-path">
            <div v-for="(level, index) in levels" :key="level.id" class="level-section">
              <div class="level-header" @click="toggleLevel(level)">
                <div class="flex items-center gap-3">
                  <div class="level-index">{{ index + 1 }}</div>
                  <div>
                    <span class="font-medium">{{ level.levelName }}</span>
                    <p class="text-xs text-gray-500 mt-0.5">{{
                      level.description || '暂无描述'
                    }}</p>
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
                  <ElIcon
                    class="text-gray-400 hover:text-blue-500"
                    :size="16"
                    @click.stop="openLevelDialog(level)"
                  >
                    <Edit />
                  </ElIcon>
                  <ElIcon
                    class="text-gray-400 hover:text-red-500"
                    :size="16"
                    @click.stop="deleteLevel(level)"
                  >
                    <Delete />
                  </ElIcon>
                  <ElIcon :size="14" class="transition-transform">
                    <ArrowDown v-if="expandedLevels.has(level.id)" />
                    <ArrowRight v-else />
                  </ElIcon>
                </div>
              </div>

              <transition name="el-zoom-in-top">
                <div v-if="expandedLevels.has(level.id)" class="lesson-grid">
                  <div class="flex justify-end mb-2">
                    <ElButton size="small" type="primary" plain @click="openLessonDialog(level)">
                      <ElIcon class="mr-1"><Plus /></ElIcon>新增课程
                    </ElButton>
                  </div>
                  <div v-if="lessonLoadingMap[level.id]" class="flex justify-center py-4">
                    <ElIcon class="is-loading" :size="20"><Loading /></ElIcon>
                  </div>
                  <div v-else-if="lessonMap[level.id] && lessonMap[level.id].length > 0">
                    <ElRow :gutter="12">
                      <ElCol v-for="lesson in lessonMap[level.id]" :key="lesson.id" :span="8">
                        <div class="lesson-card">
                          <div class="flex items-center justify-between mb-2">
                            <ElTag size="small" :type="getContentTypeTag(lesson.contentType)">
                              {{ contentTypeMap[lesson.contentType] || lesson.contentType }}
                            </ElTag>
                            <div class="flex items-center gap-1">
                              <ElTag
                                size="small"
                                :type="lesson.status === 1 ? 'success' : 'danger'"
                              >
                                {{ lesson.status === 1 ? '启用' : '禁用' }}
                              </ElTag>
                              <ElIcon
                                class="text-gray-400 hover:text-blue-500"
                                :size="16"
                                @click="openLessonDialog(level, lesson)"
                              >
                                <Edit />
                              </ElIcon>
                              <ElIcon
                                class="text-gray-400 hover:text-red-500"
                                :size="16"
                                @click="deleteLesson(level, lesson)"
                              >
                                <Delete />
                              </ElIcon>
                            </div>
                          </div>
                          <div class="text-center py-2">
                            <p class="text-lg font-bold">{{ lesson.contentValue }}</p>
                            <p v-if="lesson.pinyin" class="text-sm text-blue-500">{{
                              lesson.pinyin
                            }}</p>
                            <p v-if="lesson.tone" class="text-xs text-gray-400"
                              >声调: {{ lesson.tone }}</p
                            >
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
            </div>
          </div>

          <ElEmpty v-else-if="selectedUnit && levels.length === 0" description="该单元暂无关卡" />
          <ElEmpty v-else description="请选择左侧学习单元查看学习路径" />
        </ElCard>
      </ElCol>
    </ElRow>

    <!-- 学习单元编辑弹窗 -->
    <ElDialog
      v-model="unitDialogVisible"
      :title="unitForm.id ? '编辑单元' : '新增单元'"
      width="520px"
      align-center
    >
      <ElForm :model="unitForm" label-width="90px">
        <ElFormItem label="单元名称" required>
          <ElInput v-model="unitForm.unitName" placeholder="请输入单元名称" />
        </ElFormItem>
        <ElRow :gutter="12">
          <ElCol :span="12">
            <ElFormItem label="单元类型">
              <ElSelect v-model="unitForm.unitType" class="!w-full">
                <ElOption label="拼音" value="pinyin" />
                <ElOption label="汉字" value="character" />
                <ElOption label="词语" value="word" />
                <ElOption label="游戏" value="game" />
                <ElOption label="音乐" value="music" />
                <ElOption label="图片" value="image" />
              </ElSelect>
            </ElFormItem>
          </ElCol>
          <ElCol :span="12">
            <ElFormItem label="难度等级">
              <ElInputNumber v-model="unitForm.difficultyLevel" :min="1" :max="5" class="!w-full" />
            </ElFormItem>
          </ElCol>
        </ElRow>
        <ElRow :gutter="12">
          <ElCol :span="12">
            <ElFormItem label="排序号">
              <ElInputNumber v-model="unitForm.sequenceNumber" :min="1" class="!w-full" />
            </ElFormItem>
          </ElCol>
          <ElCol :span="12">
            <ElFormItem label="状态">
              <ElSwitch v-model="unitForm.status" :active-value="1" :inactive-value="0" />
            </ElFormItem>
          </ElCol>
        </ElRow>
        <ElFormItem label="描述">
          <ElInput
            v-model="unitForm.description"
            type="textarea"
            :rows="2"
            placeholder="请输入单元描述"
          />
        </ElFormItem>
      </ElForm>
      <template #footer>
        <ElButton @click="unitDialogVisible = false">取消</ElButton>
        <ElButton type="primary" :loading="saving" @click="submitUnit">保存</ElButton>
      </template>
    </ElDialog>

    <!-- 学习关卡编辑弹窗 -->
    <ElDialog
      v-model="levelDialogVisible"
      :title="levelForm.id ? '编辑关卡' : '新增关卡'"
      width="520px"
      align-center
    >
      <ElForm :model="levelForm" label-width="90px">
        <ElFormItem label="关卡名称" required>
          <ElInput v-model="levelForm.levelName" placeholder="请输入关卡名称" />
        </ElFormItem>
        <ElRow :gutter="12">
          <ElCol :span="12">
            <ElFormItem label="排序号">
              <ElInputNumber v-model="levelForm.sequenceNumber" :min="1" class="!w-full" />
            </ElFormItem>
          </ElCol>
          <ElCol :span="12">
            <ElFormItem label="及格分">
              <ElInputNumber v-model="levelForm.minScoreToPass" :min="0" class="!w-full" />
            </ElFormItem>
          </ElCol>
        </ElRow>
        <ElRow :gutter="12">
          <ElCol :span="12">
            <ElFormItem label="时限(秒)">
              <ElInputNumber v-model="levelForm.timeLimitSeconds" :min="0" class="!w-full" />
            </ElFormItem>
          </ElCol>
          <ElCol :span="12">
            <ElFormItem label="状态">
              <ElSwitch v-model="levelForm.status" :active-value="1" :inactive-value="0" />
            </ElFormItem>
          </ElCol>
        </ElRow>
        <ElFormItem label="描述">
          <ElInput
            v-model="levelForm.description"
            type="textarea"
            :rows="2"
            placeholder="请输入关卡描述"
          />
        </ElFormItem>
      </ElForm>
      <template #footer>
        <ElButton @click="levelDialogVisible = false">取消</ElButton>
        <ElButton type="primary" :loading="saving" @click="submitLevel">保存</ElButton>
      </template>
    </ElDialog>

    <!-- 学习课程编辑弹窗 -->
    <ElDialog
      v-model="lessonDialogVisible"
      :title="lessonForm.id ? '编辑课程' : '新增课程'"
      width="520px"
      align-center
    >
      <ElForm :model="lessonForm" label-width="90px">
        <ElRow :gutter="12">
          <ElCol :span="12">
            <ElFormItem label="内容类型">
              <ElSelect v-model="lessonForm.contentType" class="!w-full">
                <ElOption
                  v-for="(label, key) in contentTypeMap"
                  :key="key"
                  :label="label"
                  :value="key"
                />
              </ElSelect>
            </ElFormItem>
          </ElCol>
          <ElCol :span="12">
            <ElFormItem label="状态">
              <ElSwitch v-model="lessonForm.status" :active-value="1" :inactive-value="0" />
            </ElFormItem>
          </ElCol>
        </ElRow>
        <ElFormItem label="内容值" required>
          <ElInput v-model="lessonForm.contentValue" placeholder="如：b / 巴 / 你好" />
        </ElFormItem>
        <ElRow :gutter="12">
          <ElCol :span="12">
            <ElFormItem label="拼音">
              <ElInput v-model="lessonForm.pinyin" placeholder="如：bā" />
            </ElFormItem>
          </ElCol>
          <ElCol :span="12">
            <ElFormItem label="声调">
              <ElInputNumber v-model="lessonForm.tone" :min="0" :max="4" class="!w-full" />
            </ElFormItem>
          </ElCol>
        </ElRow>
        <ElFormItem label="例词">
          <ElInput v-model="lessonForm.exampleWord" placeholder="请输入例词" />
        </ElFormItem>
        <ElFormItem label="例句">
          <ElInput v-model="lessonForm.exampleSentence" placeholder="请输入例句" />
        </ElFormItem>
        <ElFormItem label="提示">
          <ElInput
            v-model="lessonForm.tips"
            type="textarea"
            :rows="2"
            placeholder="请输入学习提示"
          />
        </ElFormItem>
      </ElForm>
      <template #footer>
        <ElButton @click="lessonDialogVisible = false">取消</ElButton>
        <ElButton type="primary" :loading="saving" @click="submitLesson">保存</ElButton>
      </template>
    </ElDialog>
  </div>
</template>

<script setup lang="ts">
  import {
    Loading,
    ArrowDown,
    ArrowRight,
    Reading,
    Microphone,
    Trophy,
    Headset,
    Picture,
    Plus,
    Edit,
    Delete
  } from '@element-plus/icons-vue'
  import { ElMessage, ElMessageBox } from 'element-plus'
  import {
    fetchGetLearningUnitList,
    fetchSaveLearningUnit,
    fetchDeleteLearningUnit,
    type LearningUnitListItem
  } from '@/api/backend/education/learning-unit'
  import {
    fetchGetLearningLevelList,
    fetchSaveLearningLevel,
    fetchDeleteLearningLevel,
    type LearningLevelListItem
  } from '@/api/backend/education/learning-level'
  import {
    fetchGetLearningLessonList,
    fetchSaveLearningLesson,
    fetchDeleteLearningLesson,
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

  const difficultyMap: Record<number, string> = {
    1: '入门',
    2: '初级',
    3: '中级',
    4: '高级',
    5: '专家'
  }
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

  const getContentTypeTag = (
    type?: string
  ): 'primary' | 'success' | 'warning' | 'info' | 'danger' => {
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
      const res = (await fetchGetLearningUnitList({ page: 1, pageSize: 100, status: 1 })) as any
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
      const res = (await fetchGetLearningLevelList({
        page: 1,
        pageSize: 100,
        unitId: unit.id,
        status: 1
      })) as any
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
        const res = (await fetchGetLearningLessonList({
          page: 1,
          pageSize: 100,
          levelId: level.id,
          status: 1
        })) as any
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

  // ==================== 编辑：单元 ====================
  const saving = ref(false)
  const unitDialogVisible = ref(false)
  const unitForm = ref<Partial<LearningUnitListItem>>({})

  const openUnitDialog = (unit?: LearningUnitListItem) => {
    unitForm.value = unit
      ? { ...unit }
      : {
          unitName: '',
          unitType: 'pinyin',
          difficultyLevel: 1,
          sequenceNumber: units.value.length + 1,
          status: 1,
          description: ''
        }
    unitDialogVisible.value = true
  }

  const submitUnit = async () => {
    if (!unitForm.value.unitName?.trim()) {
      ElMessage.warning('请输入单元名称')
      return
    }
    saving.value = true
    try {
      await fetchSaveLearningUnit(unitForm.value as any)
      ElMessage.success(unitForm.value.id ? '单元已更新' : '单元已创建')
      unitDialogVisible.value = false
      await loadUnits()
    } catch (e) {
      console.error('[学习路径] 保存单元失败:', e)
    } finally {
      saving.value = false
    }
  }

  const deleteUnit = async (unit: LearningUnitListItem) => {
    try {
      await ElMessageBox.confirm(`确定删除单元"${unit.unitName}"吗？`, '删除单元', {
        type: 'warning'
      })
    } catch {
      return
    }
    try {
      await fetchDeleteLearningUnit(unit.id)
      ElMessage.success('单元已删除')
      if (selectedUnit.value?.id === unit.id) {
        selectedUnit.value = null
        levels.value = []
      }
      await loadUnits()
    } catch (e) {
      console.error('[学习路径] 删除单元失败:', e)
    }
  }

  // ==================== 编辑：关卡 ====================
  const levelDialogVisible = ref(false)
  const levelForm = ref<Partial<LearningLevelListItem>>({})

  const openLevelDialog = (level?: LearningLevelListItem) => {
    if (!selectedUnit.value) {
      ElMessage.warning('请先选择左侧学习单元')
      return
    }
    levelForm.value = level
      ? { ...level }
      : {
          unitId: selectedUnit.value.id,
          levelName: '',
          sequenceNumber: levels.value.length + 1,
          minScoreToPass: 0,
          timeLimitSeconds: 0,
          status: 1,
          description: ''
        }
    levelDialogVisible.value = true
  }

  const submitLevel = async () => {
    if (!levelForm.value.levelName?.trim()) {
      ElMessage.warning('请输入关卡名称')
      return
    }
    saving.value = true
    try {
      await fetchSaveLearningLevel({ ...levelForm.value, unitId: selectedUnit.value!.id } as any)
      ElMessage.success(levelForm.value.id ? '关卡已更新' : '关卡已创建')
      levelDialogVisible.value = false
      await selectUnit(selectedUnit.value!)
    } catch (e) {
      console.error('[学习路径] 保存关卡失败:', e)
    } finally {
      saving.value = false
    }
  }

  const deleteLevel = async (level: LearningLevelListItem) => {
    try {
      await ElMessageBox.confirm(`确定删除关卡"${level.levelName}"吗？`, '删除关卡', {
        type: 'warning'
      })
    } catch {
      return
    }
    try {
      await fetchDeleteLearningLevel(level.id)
      ElMessage.success('关卡已删除')
      expandedLevels.value.delete(level.id)
      await selectUnit(selectedUnit.value!)
    } catch (e) {
      console.error('[学习路径] 删除关卡失败:', e)
    }
  }

  // ==================== 编辑：课程 ====================
  const lessonDialogVisible = ref(false)
  const lessonForm = ref<Partial<LearningLessonListItem>>({})
  const lessonFormLevelId = ref<number>(0)

  const openLessonDialog = (level: LearningLevelListItem, lesson?: LearningLessonListItem) => {
    lessonFormLevelId.value = level.id
    lessonForm.value = lesson
      ? { ...lesson }
      : {
          contentType: 'pinyin',
          contentValue: '',
          status: 1,
          pinyin: '',
          tone: 0,
          exampleWord: '',
          exampleSentence: '',
          tips: ''
        }
    lessonDialogVisible.value = true
  }

  const submitLesson = async () => {
    if (!lessonForm.value.contentValue?.trim()) {
      ElMessage.warning('请输入内容值')
      return
    }
    saving.value = true
    try {
      await fetchSaveLearningLesson({
        ...lessonForm.value,
        levelId: lessonFormLevelId.value
      } as any)
      ElMessage.success(lessonForm.value.id ? '课程已更新' : '课程已创建')
      lessonDialogVisible.value = false
      // 刷新当前关卡的课程列表
      const levelId = lessonFormLevelId.value
      lessonLoadingMap.value[levelId] = true
      try {
        const res = (await fetchGetLearningLessonList({
          page: 1,
          pageSize: 100,
          levelId,
          status: 1
        })) as any
        lessonMap.value[levelId] = res?.list || []
      } catch {
        lessonMap.value[levelId] = []
      }
      lessonLoadingMap.value[levelId] = false
    } catch (e) {
      console.error('[学习路径] 保存课程失败:', e)
    } finally {
      saving.value = false
    }
  }

  const deleteLesson = async (level: LearningLevelListItem, lesson: LearningLessonListItem) => {
    try {
      await ElMessageBox.confirm(`确定删除课程"${lesson.contentValue}"吗？`, '删除课程', {
        type: 'warning'
      })
    } catch {
      return
    }
    try {
      await fetchDeleteLearningLesson(lesson.id)
      ElMessage.success('课程已删除')
      const res = (await fetchGetLearningLessonList({
        page: 1,
        pageSize: 100,
        levelId: level.id,
        status: 1
      })) as any
      lessonMap.value[level.id] = res?.list || []
    } catch (e) {
      console.error('[学习路径] 删除课程失败:', e)
    }
  }
</script>

<style scoped>
  .learning-path-page {
    padding: 0;
  }

  /* 卡片主体占满剩余高度并允许滚动，解决内容超出视口无法滚动查看的问题 */
  .learning-path-page :deep(.el-card__body) {
    height: calc(100% - 57px);
    overflow-y: auto;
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
</style>

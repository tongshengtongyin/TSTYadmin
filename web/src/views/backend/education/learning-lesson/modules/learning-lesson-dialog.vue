<template>
  <ElDialog
    v-model="dialogVisible"
    :title="dialogType === 'add' ? '新增学习课程' : '编辑学习课程'"
    width="700px"
    align-center
    :close-on-click-modal="false"
  >
    <ElForm ref="formRef" :model="formData" :rules="computedRules" label-width="100px">
      <ElFormItem label="所属关卡" prop="levelId">
        <ElSelect v-model="formData.levelId" placeholder="请选择所属关卡" clearable class="!w-full">
          <ElOption
            v-for="l in levelList"
            :key="l.id"
            :label="l.levelName"
            :value="l.id"
          />
        </ElSelect>
      </ElFormItem>
      <ElRow :gutter="16">
        <ElCol :span="12">
          <ElFormItem label="内容类型" prop="contentType">
            <ElSelect v-model="formData.contentType" class="!w-full">
              <ElOption label="拼音" value="pinyin" />
              <ElOption label="汉字" value="character" />
              <ElOption label="词语" value="word" />
              <ElOption label="句子" value="sentence" />
              <ElOption label="故事" value="story" />
            </ElSelect>
          </ElFormItem>
        </ElCol>
        <ElCol :span="12">
          <ElFormItem label="内容值" prop="contentValue">
            <ElInput v-model="formData.contentValue" placeholder="请输入内容值" />
          </ElFormItem>
        </ElCol>
      </ElRow>
      <ElRow :gutter="16">
        <ElCol :span="12">
          <ElFormItem label="拼音" prop="pinyin">
            <ElInput v-model="formData.pinyin" placeholder="请输入拼音" />
          </ElFormItem>
        </ElCol>
        <ElCol :span="12">
          <ElFormItem label="声调" prop="tone">
            <ElSelect v-model="formData.tone" class="!w-full">
              <ElOption label="轻声" :value="0" />
              <ElOption label="一声" :value="1" />
              <ElOption label="二声" :value="2" />
              <ElOption label="三声" :value="3" />
              <ElOption label="四声" :value="4" />
            </ElSelect>
          </ElFormItem>
        </ElCol>
      </ElRow>
      <ElRow :gutter="16">
        <ElCol :span="12">
          <ElFormItem label="示例词语" prop="exampleWord">
            <ElInput v-model="formData.exampleWord" placeholder="请输入示例词语" />
          </ElFormItem>
        </ElCol>
        <ElCol :span="12">
          <ElFormItem label="状态" prop="status">
            <ElSwitch v-model="formData.status" :active-value="1" :inactive-value="0" />
          </ElFormItem>
        </ElCol>
      </ElRow>
      <ElFormItem label="示例句子" prop="exampleSentence">
        <ElInput v-model="formData.exampleSentence" placeholder="请输入示例句子" />
      </ElFormItem>
      <ElFormItem label="音频地址" prop="audioUrl">
        <ElInput v-model="formData.audioUrl" placeholder="请输入音频地址" />
      </ElFormItem>
      <ElFormItem label="图片地址" prop="imageUrl">
        <ElInput v-model="formData.imageUrl" placeholder="请输入图片地址" />
      </ElFormItem>
      <ElFormItem label="视频地址" prop="videoUrl">
        <ElInput v-model="formData.videoUrl" placeholder="请输入视频地址" />
      </ElFormItem>
      <ElFormItem label="学习提示" prop="tips">
        <ElInput v-model="formData.tips" type="textarea" placeholder="请输入学习提示" />
      </ElFormItem>
    </ElForm>
    <template #footer>
      <div class="dialog-footer">
        <ElButton @click="dialogVisible = false">取消</ElButton>
        <ElButton type="primary" :loading="submitting" @click="handleSubmit">提交</ElButton>
      </div>
    </template>
  </ElDialog>
</template>

<script setup lang="ts">
  import type { FormInstance, FormRules } from 'element-plus'
  import { fetchGetLearningLevelList, type LearningLevelListItem } from '@/api/backend/education/learning-level'
  import { fetchGetLearningLessonDetail } from '@/api/backend/education/learning-lesson'

  interface Props {
    visible: boolean
    type: string
    data?: Record<string, any>
  }
  interface Emits {
    (e: 'update:visible', value: boolean): void
    (e: 'submit', formData: any): void
  }
  const props = defineProps<Props>()
  const emit = defineEmits<Emits>()

  const dialogVisible = computed({
    get: () => props.visible,
    set: (value) => emit('update:visible', value)
  })
  const dialogType = computed(() => props.type)

  const formRef = ref<FormInstance>()
  const submitting = ref(false)
  const levelList = ref<LearningLevelListItem[]>([])

  const formData = reactive({
    id: 0,
    levelId: undefined as number | undefined,
    contentType: 'pinyin',
    contentValue: '',
    pinyin: '',
    tone: 0,
    audioUrl: '',
    imageUrl: '',
    videoUrl: '',
    exampleWord: '',
    exampleSentence: '',
    tips: '',
    status: 1
  })

  const computedRules = computed<FormRules>(() => ({
    levelId: [{ required: true, message: '请选择所属关卡', trigger: 'change' }],
    contentValue: [{ required: true, message: '请输入内容值', trigger: 'blur' }]
  }))

  const loadOptions = async () => {
    try {
      const res = await fetchGetLearningLevelList({ page: 1, pageSize: 100 }) as any
      levelList.value = res?.list || []
    } catch { /* ignore */ }
  }

  const initFormData = async () => {
    if (props.type === 'edit' && props.data?.id) {
      try {
        const detail = await fetchGetLearningLessonDetail(props.data.id) as any
        if (detail) {
          formData.id = detail.id || 0
          formData.levelId = detail.levelId || undefined
          formData.contentType = detail.contentType || 'pinyin'
          formData.contentValue = detail.contentValue || ''
          formData.pinyin = detail.pinyin || ''
          formData.tone = detail.tone ?? 0
          formData.audioUrl = detail.audioUrl || ''
          formData.imageUrl = detail.imageUrl || ''
          formData.videoUrl = detail.videoUrl || ''
          formData.exampleWord = detail.exampleWord || ''
          formData.exampleSentence = detail.exampleSentence || ''
          formData.tips = detail.tips || ''
          formData.status = detail.status ?? 1
          return
        }
      } catch { /* fallback */ }
    } else {
      formData.id = 0
      formData.levelId = undefined
      formData.contentType = 'pinyin'
      formData.contentValue = ''
      formData.pinyin = ''
      formData.tone = 0
      formData.audioUrl = ''
      formData.imageUrl = ''
      formData.videoUrl = ''
      formData.exampleWord = ''
      formData.exampleSentence = ''
      formData.tips = ''
      formData.status = 1
    }
  }

  watch(
    () => [props.visible, props.type, props.data],
    ([visible]) => {
      if (visible) {
        loadOptions()
        initFormData()
        nextTick(() => formRef.value?.clearValidate())
      }
    },
    { immediate: true }
  )

  const handleSubmit = async () => {
    if (!formRef.value) return
    await formRef.value.validate((valid) => {
      if (valid) {
        submitting.value = true
        emit('submit', { ...formData })
        submitting.value = false
      }
    })
  }
</script>

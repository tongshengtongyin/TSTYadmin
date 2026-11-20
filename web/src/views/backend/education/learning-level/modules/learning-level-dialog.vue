<template>
  <ElDialog
    v-model="dialogVisible"
    :title="dialogType === 'add' ? '新增学习关卡' : '编辑学习关卡'"
    width="600px"
    align-center
    :close-on-click-modal="false"
  >
    <ElForm ref="formRef" :model="formData" :rules="computedRules" label-width="100px">
      <ElFormItem label="所属单元" prop="unitId">
        <ElSelect v-model="formData.unitId" placeholder="请选择所属单元" clearable class="!w-full">
          <ElOption
            v-for="u in unitList"
            :key="u.id"
            :label="u.unitName"
            :value="u.id"
          />
        </ElSelect>
      </ElFormItem>
      <ElFormItem label="关卡名称" prop="levelName">
        <ElInput v-model="formData.levelName" placeholder="请输入关卡名称" />
      </ElFormItem>
      <ElRow :gutter="16">
        <ElCol :span="12">
          <ElFormItem label="排序序号" prop="sequenceNumber">
            <ElInputNumber v-model="formData.sequenceNumber" :min="0" class="!w-full" />
          </ElFormItem>
        </ElCol>
        <ElCol :span="12">
          <ElFormItem label="通关分数" prop="minScoreToPass">
            <ElInputNumber v-model="formData.minScoreToPass" :min="0" :max="100" class="!w-full" />
          </ElFormItem>
        </ElCol>
      </ElRow>
      <ElRow :gutter="16">
        <ElCol :span="12">
          <ElFormItem label="时间限制(秒)" prop="timeLimitSeconds">
            <ElInputNumber v-model="formData.timeLimitSeconds" :min="0" class="!w-full" />
          </ElFormItem>
        </ElCol>
        <ElCol :span="12">
          <ElFormItem label="状态" prop="status">
            <ElSwitch v-model="formData.status" :active-value="1" :inactive-value="0" />
          </ElFormItem>
        </ElCol>
      </ElRow>
      <ElFormItem label="解锁条件" prop="unlockCondition">
        <ElInput v-model="formData.unlockCondition" placeholder="请输入解锁条件" />
      </ElFormItem>
      <ElFormItem label="关卡描述" prop="description">
        <ElInput v-model="formData.description" type="textarea" placeholder="请输入关卡描述" />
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
  import { fetchGetLearningUnitList, type LearningUnitListItem } from '@/api/backend/education/learning-unit'
  import { fetchGetLearningLevelDetail } from '@/api/backend/education/learning-level'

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
  const unitList = ref<LearningUnitListItem[]>([])

  const formData = reactive({
    id: 0,
    unitId: undefined as number | undefined,
    levelName: '',
    description: '',
    sequenceNumber: 0,
    minScoreToPass: 60,
    timeLimitSeconds: 0,
    unlockCondition: '',
    status: 1
  })

  const computedRules = computed<FormRules>(() => ({
    unitId: [{ required: true, message: '请选择所属单元', trigger: 'change' }],
    levelName: [{ required: true, message: '请输入关卡名称', trigger: 'blur' }]
  }))

  const loadOptions = async () => {
    try {
      const res = await fetchGetLearningUnitList({ page: 1, pageSize: 100 }) as any
      unitList.value = res?.list || []
    } catch { /* ignore */ }
  }

  const initFormData = async () => {
    if (props.type === 'edit' && props.data?.id) {
      try {
        const detail = await fetchGetLearningLevelDetail(props.data.id) as any
        if (detail) {
          formData.id = detail.id || 0
          formData.unitId = detail.unitId || undefined
          formData.levelName = detail.levelName || ''
          formData.description = detail.description || ''
          formData.sequenceNumber = detail.sequenceNumber ?? 0
          formData.minScoreToPass = detail.minScoreToPass ?? 60
          formData.timeLimitSeconds = detail.timeLimitSeconds ?? 0
          formData.unlockCondition = detail.unlockCondition || ''
          formData.status = detail.status ?? 1
          return
        }
      } catch { /* fallback */ }
    } else {
      formData.id = 0
      formData.unitId = undefined
      formData.levelName = ''
      formData.description = ''
      formData.sequenceNumber = 0
      formData.minScoreToPass = 60
      formData.timeLimitSeconds = 0
      formData.unlockCondition = ''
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

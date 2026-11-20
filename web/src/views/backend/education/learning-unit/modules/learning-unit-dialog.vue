<template>
  <ElDialog
    v-model="dialogVisible"
    :title="dialogType === 'add' ? '新增学习单元' : '编辑学习单元'"
    width="600px"
    align-center
    :close-on-click-modal="false"
  >
    <ElForm ref="formRef" :model="formData" :rules="computedRules" label-width="100px">
      <ElFormItem label="单元名称" prop="unitName">
        <ElInput v-model="formData.unitName" placeholder="请输入单元名称" />
      </ElFormItem>
      <ElRow :gutter="16">
        <ElCol :span="12">
          <ElFormItem label="单元类型" prop="unitType">
            <ElSelect v-model="formData.unitType" class="!w-full">
              <ElOption label="普通单元" value="normal" />
              <ElOption label="拼音单元" value="pinyin" />
              <ElOption label="识字单元" value="literacy" />
              <ElOption label="语音单元" value="voice" />
            </ElSelect>
          </ElFormItem>
        </ElCol>
        <ElCol :span="12">
          <ElFormItem label="难度等级" prop="difficultyLevel">
            <ElSelect v-model="formData.difficultyLevel" class="!w-full">
              <ElOption label="简单" :value="1" />
              <ElOption label="中等" :value="2" />
              <ElOption label="困难" :value="3" />
            </ElSelect>
          </ElFormItem>
        </ElCol>
      </ElRow>
      <ElRow :gutter="16">
        <ElCol :span="12">
          <ElFormItem label="排序序号" prop="sequenceNumber">
            <ElInputNumber v-model="formData.sequenceNumber" :min="0" class="!w-full" />
          </ElFormItem>
        </ElCol>
        <ElCol :span="12">
          <ElFormItem label="状态" prop="status">
            <ElSwitch v-model="formData.status" :active-value="1" :inactive-value="0" />
          </ElFormItem>
        </ElCol>
      </ElRow>
      <ElFormItem label="单元描述" prop="description">
        <ElInput v-model="formData.description" type="textarea" placeholder="请输入单元描述" />
      </ElFormItem>
      <ElFormItem label="图标地址" prop="iconUrl">
        <ElInput v-model="formData.iconUrl" placeholder="请输入图标地址" />
      </ElFormItem>
      <ElFormItem label="横幅地址" prop="bannerUrl">
        <ElInput v-model="formData.bannerUrl" placeholder="请输入横幅地址" />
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
  import { fetchGetLearningUnitDetail } from '@/api/backend/education/learning-unit'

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

  const formData = reactive({
    id: 0,
    unitName: '',
    unitType: 'normal',
    description: '',
    difficultyLevel: 1,
    sequenceNumber: 0,
    iconUrl: '',
    bannerUrl: '',
    status: 1
  })

  const computedRules = computed<FormRules>(() => ({
    unitName: [{ required: true, message: '请输入单元名称', trigger: 'blur' }]
  }))

  const initFormData = async () => {
    if (props.type === 'edit' && props.data?.id) {
      try {
        const detail = await fetchGetLearningUnitDetail(props.data.id) as any
        if (detail) {
          formData.id = detail.id || 0
          formData.unitName = detail.unitName || ''
          formData.unitType = detail.unitType || 'normal'
          formData.description = detail.description || ''
          formData.difficultyLevel = detail.difficultyLevel ?? 1
          formData.sequenceNumber = detail.sequenceNumber ?? 0
          formData.iconUrl = detail.iconUrl || ''
          formData.bannerUrl = detail.bannerUrl || ''
          formData.status = detail.status ?? 1
          return
        }
      } catch { /* fallback */ }
    } else {
      formData.id = 0
      formData.unitName = ''
      formData.unitType = 'normal'
      formData.description = ''
      formData.difficultyLevel = 1
      formData.sequenceNumber = 0
      formData.iconUrl = ''
      formData.bannerUrl = ''
      formData.status = 1
    }
  }

  watch(
    () => [props.visible, props.type, props.data],
    ([visible]) => {
      if (visible) {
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

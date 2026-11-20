<template>
  <ElDialog
    v-model="dialogVisible"
    :title="dialogType === 'add' ? '新增家长' : '编辑家长'"
    width="500px"
    align-center
    :close-on-click-modal="false"
  >
    <ElForm ref="formRef" :model="formData" :rules="computedRules" label-width="100px">
      <ElFormItem label="关联幼儿" prop="childId">
        <ElInputNumber v-model="formData.childId" :min="1" placeholder="请输入幼儿ID" class="!w-full" />
      </ElFormItem>
      <ElFormItem label="家长姓名" prop="fullName">
        <ElInput v-model="formData.fullName" placeholder="请输入家长姓名" />
      </ElFormItem>
      <ElFormItem label="手机号" prop="phone">
        <ElInput v-model="formData.phone" placeholder="请输入手机号" maxlength="11" />
      </ElFormItem>
      <ElFormItem label="与幼儿关系" prop="relationship">
        <ElSelect v-model="formData.relationship" class="!w-full">
          <ElOption label="父亲" value="father" />
          <ElOption label="母亲" value="mother" />
          <ElOption label="爷爷" value="grandfather" />
          <ElOption label="奶奶" value="grandmother" />
          <ElOption label="其他" value="other" />
        </ElSelect>
      </ElFormItem>
      <ElFormItem label="状态" prop="status">
        <ElSwitch v-model="formData.status" :active-value="1" :inactive-value="0" />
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
  import { fetchGetParentDetail } from '@/api/backend/education/parent'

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
    childId: undefined as number | undefined,
    fullName: '',
    phone: '',
    relationship: '',
    status: 1
  })

  const computedRules = computed<FormRules>(() => ({
    childId: [{ required: true, message: '请输入幼儿ID', trigger: 'blur' }],
    fullName: [{ required: true, message: '请输入家长姓名', trigger: 'blur' }],
    phone: [
      { required: true, message: '请输入手机号', trigger: 'blur' },
      { pattern: /^1[3-9]\d{9}$/, message: '请输入正确的手机号格式', trigger: 'blur' }
    ],
    relationship: [{ required: true, message: '请选择与幼儿关系', trigger: 'change' }]
  }))

  const initFormData = async () => {
    if (props.type === 'edit' && props.data?.id) {
      try {
        const detail = await fetchGetParentDetail(props.data.id) as any
        if (detail) {
          formData.id = detail.id || 0
          formData.childId = detail.childId || undefined
          formData.fullName = detail.fullName || ''
          formData.phone = detail.phone || ''
          formData.relationship = detail.relationship || ''
          formData.status = detail.status ?? 1
          return
        }
      } catch { /* fallback */ }
    } else {
      formData.id = 0
      formData.childId = undefined
      formData.fullName = ''
      formData.phone = ''
      formData.relationship = ''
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

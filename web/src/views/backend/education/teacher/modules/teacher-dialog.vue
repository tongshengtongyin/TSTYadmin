<template>
  <ElDialog
    v-model="dialogVisible"
    :title="dialogType === 'add' ? '新增教师' : '编辑教师'"
    width="600px"
    align-center
    :close-on-click-modal="false"
  >
    <ElForm ref="formRef" :model="formData" :rules="computedRules" label-width="100px">
      <ElFormItem label="所属学校" prop="schoolDeptId">
        <ElTreeSelect
          v-model="formData.schoolDeptId"
          :data="deptTree"
          :props="{ label: 'name', value: 'id', children: 'children' }"
          placeholder="请选择所属学校"
          clearable
          check-strictly
          :render-after-expand="false"
          class="!w-full"
        />
      </ElFormItem>
      <ElRow :gutter="16">
        <ElCol :span="12">
          <ElFormItem label="教师编号" prop="teacherNo">
            <ElInput v-model="formData.teacherNo" placeholder="请输入教师编号" />
          </ElFormItem>
        </ElCol>
        <ElCol :span="12">
          <ElFormItem label="姓名" prop="fullName">
            <ElInput v-model="formData.fullName" placeholder="请输入姓名" />
          </ElFormItem>
        </ElCol>
      </ElRow>
      <ElRow :gutter="16">
        <ElCol :span="12">
          <ElFormItem label="手机号" prop="phone">
            <ElInput v-model="formData.phone" placeholder="请输入手机号" maxlength="11" />
          </ElFormItem>
        </ElCol>
        <ElCol :span="12">
          <ElFormItem label="邮箱" prop="email">
            <ElInput v-model="formData.email" placeholder="请输入邮箱" />
          </ElFormItem>
        </ElCol>
      </ElRow>
      <ElFormItem label="头像" prop="avatarUrl">
        <ElInput v-model="formData.avatarUrl" placeholder="请输入头像地址" />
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
  import { fetchGetDeptList } from '@/api/backend/system/dept'
  import { fetchGetTeacherDetail } from '@/api/backend/education/teacher'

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
  const deptTree = ref<any[]>([])

  const formData = reactive({
    id: 0,
    schoolDeptId: undefined as number | undefined,
    teacherNo: '',
    fullName: '',
    phone: '',
    email: '',
    avatarUrl: '',
    status: 1
  })

  const computedRules = computed<FormRules>(() => ({
    schoolDeptId: [{ required: true, message: '请选择所属学校', trigger: 'change' }],
    fullName: [{ required: true, message: '请输入姓名', trigger: 'blur' }],
    phone: [{ pattern: /^1[3-9]\d{9}$/, message: '请输入正确的手机号格式', trigger: 'blur' }],
    email: [{ type: 'email', message: '请输入正确的邮箱格式', trigger: 'blur' }]
  }))

  const loadOptions = async () => {
    try { deptTree.value = await fetchGetDeptList({}) } catch { /* ignore */ }
  }

  const initFormData = async () => {
    if (props.type === 'edit' && props.data?.id) {
      try {
        const detail = await fetchGetTeacherDetail(props.data.id) as any
        if (detail) {
          formData.id = detail.id || 0
          formData.schoolDeptId = detail.schoolDeptId || undefined
          formData.teacherNo = detail.teacherNo || ''
          formData.fullName = detail.fullName || ''
          formData.phone = detail.phone || ''
          formData.email = detail.email || ''
          formData.avatarUrl = detail.avatarUrl || ''
          formData.status = detail.status ?? 1
          return
        }
      } catch { /* fallback */ }
    } else {
      formData.id = 0
      formData.schoolDeptId = undefined
      formData.teacherNo = ''
      formData.fullName = ''
      formData.phone = ''
      formData.email = ''
      formData.avatarUrl = ''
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

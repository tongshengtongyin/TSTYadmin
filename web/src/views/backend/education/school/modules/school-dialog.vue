<template>
  <ElDialog
    v-model="dialogVisible"
    :title="dialogType === 'add' ? '新增学校' : '编辑学校'"
    width="600px"
    align-center
    :close-on-click-modal="false"
  >
    <ElForm ref="formRef" :model="formData" :rules="computedRules" label-width="100px">
      <ElFormItem label="学校名称" prop="deptId">
        <ElTreeSelect
          v-model="formData.deptId"
          :data="deptTree"
          :props="{ label: 'name', value: 'id', children: 'children' }"
          placeholder="请选择学校（部门）"
          clearable
          check-strictly
          :render-after-expand="false"
          class="!w-full"
        />
      </ElFormItem>
      <ElRow :gutter="16">
        <ElCol :span="12">
          <ElFormItem label="学校编码" prop="schoolCode">
            <ElInput v-model="formData.schoolCode" placeholder="请输入学校编码" />
          </ElFormItem>
        </ElCol>
        <ElCol :span="12">
          <ElFormItem label="学校类型" prop="schoolType">
            <ElSelect v-model="formData.schoolType" class="!w-full">
              <ElOption label="幼儿园" value="kindergarten" />
              <ElOption label="托育机构" value="nursery" />
              <ElOption label="学前班" value="preschool" />
            </ElSelect>
          </ElFormItem>
        </ElCol>
      </ElRow>
      <ElFormItem label="详细地址" prop="address">
        <ElInput v-model="formData.address" placeholder="请输入详细地址" />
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
  import { fetchGetSchoolDetail } from '@/api/backend/education/school'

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
    deptId: undefined as number | undefined,
    schoolCode: '',
    schoolType: 'kindergarten',
    address: '',
    status: 1
  })

  const computedRules = computed<FormRules>(() => ({
    deptId: [{ required: true, message: '请选择学校', trigger: 'change' }]
  }))

  const loadOptions = async () => {
    try {
      deptTree.value = await fetchGetDeptList({})
    } catch { /* ignore */ }
  }

  const initFormData = async () => {
    if (props.type === 'edit' && props.data?.id) {
      try {
        const detail = await fetchGetSchoolDetail(props.data.id) as any
        if (detail) {
          formData.id = detail.id || 0
          formData.deptId = detail.deptId || undefined
          formData.schoolCode = detail.schoolCode || ''
          formData.schoolType = detail.schoolType || 'kindergarten'
          formData.address = detail.address || ''
          formData.status = detail.status ?? 1
          return
        }
      } catch { /* fallback */ }
    } else {
      formData.id = 0
      formData.deptId = undefined
      formData.schoolCode = ''
      formData.schoolType = 'kindergarten'
      formData.address = ''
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

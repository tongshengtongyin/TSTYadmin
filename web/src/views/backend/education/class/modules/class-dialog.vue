<template>
  <ElDialog
    v-model="dialogVisible"
    :title="dialogType === 'add' ? '新增班级' : '编辑班级'"
    width="600px"
    align-center
    :close-on-click-modal="false"
  >
    <ElForm ref="formRef" :model="formData" :rules="computedRules" label-width="100px">
      <ElFormItem label="班级名称" prop="deptId">
        <ElTreeSelect
          v-model="formData.deptId"
          :data="deptTree"
          :props="{ label: 'name', value: 'id', children: 'children' }"
          placeholder="请选择班级（部门）"
          clearable
          check-strictly
          :render-after-expand="false"
          class="!w-full"
        />
      </ElFormItem>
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
      <ElFormItem label="所属年级" prop="gradeDeptId">
        <ElTreeSelect
          v-model="formData.gradeDeptId"
          :data="deptTree"
          :props="{ label: 'name', value: 'id', children: 'children' }"
          placeholder="请选择所属年级"
          clearable
          check-strictly
          :render-after-expand="false"
          class="!w-full"
        />
      </ElFormItem>
      <ElFormItem label="班主任" prop="teacherId">
        <ElSelect v-model="formData.teacherId" placeholder="请选择班主任" clearable class="!w-full">
          <ElOption
            v-for="t in teacherList"
            :key="t.id"
            :label="t.fullName"
            :value="t.id"
          />
        </ElSelect>
      </ElFormItem>
      <ElRow :gutter="16">
        <ElCol :span="12">
          <ElFormItem label="最大人数" prop="maxStudents">
            <ElInputNumber v-model="formData.maxStudents" :min="1" :max="100" class="!w-full" />
          </ElFormItem>
        </ElCol>
        <ElCol :span="12">
          <ElFormItem label="状态" prop="status">
            <ElSwitch v-model="formData.status" :active-value="1" :inactive-value="0" />
          </ElFormItem>
        </ElCol>
      </ElRow>
      <ElFormItem label="班级描述" prop="description">
        <ElInput v-model="formData.description" type="textarea" placeholder="请输入班级描述" />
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
  import { fetchGetClassDetail, fetchGetTeacherList, type TeacherListItem } from '@/api/backend/education'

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
  const teacherList = ref<TeacherListItem[]>([])

  const formData = reactive({
    id: 0,
    deptId: undefined as number | undefined,
    schoolDeptId: undefined as number | undefined,
    gradeDeptId: undefined as number | undefined,
    teacherId: undefined as number | undefined,
    maxStudents: 30,
    description: '',
    status: 1
  })

  const computedRules = computed<FormRules>(() => ({
    deptId: [{ required: true, message: '请选择班级', trigger: 'change' }],
    schoolDeptId: [{ required: true, message: '请选择所属学校', trigger: 'change' }],
    gradeDeptId: [{ required: true, message: '请选择所属年级', trigger: 'change' }]
  }))

  const loadOptions = async () => {
    try { deptTree.value = await fetchGetDeptList({}) } catch { /* ignore */ }
    try {
      const res = await fetchGetTeacherList({ page: 1, pageSize: 100 }) as any
      teacherList.value = res?.list || []
    } catch { /* ignore */ }
  }

  const initFormData = async () => {
    if (props.type === 'edit' && props.data?.id) {
      try {
        const detail = await fetchGetClassDetail(props.data.id) as any
        if (detail) {
          formData.id = detail.id || 0
          formData.deptId = detail.deptId || undefined
          formData.schoolDeptId = detail.schoolDeptId || undefined
          formData.gradeDeptId = detail.gradeDeptId || undefined
          formData.teacherId = detail.teacherId || undefined
          formData.maxStudents = detail.maxStudents ?? 30
          formData.description = detail.description || ''
          formData.status = detail.status ?? 1
          return
        }
      } catch { /* fallback */ }
    } else {
      formData.id = 0
      formData.deptId = undefined
      formData.schoolDeptId = undefined
      formData.gradeDeptId = undefined
      formData.teacherId = undefined
      formData.maxStudents = 30
      formData.description = ''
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

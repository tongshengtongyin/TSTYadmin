<template>
  <ElDialog
    v-model="dialogVisible"
    :title="dialogType === 'add' ? '新增幼儿' : '编辑幼儿'"
    width="600px"
    align-center
    :close-on-click-modal="false"
  >
    <ElForm ref="formRef" :model="formData" :rules="computedRules" label-width="100px">
      <ElRow :gutter="16">
        <ElCol :span="12">
          <ElFormItem label="幼儿编号" prop="childNo">
            <ElInput v-model="formData.childNo" placeholder="请输入幼儿编号" />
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
          <ElFormItem label="昵称" prop="nickname">
            <ElInput v-model="formData.nickname" placeholder="请输入昵称" />
          </ElFormItem>
        </ElCol>
        <ElCol :span="12">
          <ElFormItem label="性别" prop="gender">
            <ElSelect v-model="formData.gender" class="!w-full">
              <ElOption label="未知" :value="0" />
              <ElOption label="男" :value="1" />
              <ElOption label="女" :value="2" />
            </ElSelect>
          </ElFormItem>
        </ElCol>
      </ElRow>
      <ElRow :gutter="16">
        <ElCol :span="12">
          <ElFormItem label="出生日期" prop="birthDate">
            <ElDatePicker v-model="formData.birthDate" type="date" placeholder="请选择出生日期" value-format="YYYY-MM-DD" class="!w-full" />
          </ElFormItem>
        </ElCol>
        <ElCol :span="12">
          <ElFormItem label="身份证号" prop="idCard">
            <ElInput v-model="formData.idCard" placeholder="请输入身份证号" maxlength="18" />
          </ElFormItem>
        </ElCol>
      </ElRow>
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
      <ElFormItem label="所属班级" prop="classDeptId">
        <ElTreeSelect
          v-model="formData.classDeptId"
          :data="deptTree"
          :props="{ label: 'name', value: 'id', children: 'children' }"
          placeholder="请选择所属班级"
          clearable
          check-strictly
          :render-after-expand="false"
          class="!w-full"
        />
      </ElFormItem>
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
  import { fetchGetChildDetail } from '@/api/backend/education/child'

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
    classDeptId: undefined as number | undefined,
    childNo: '',
    fullName: '',
    nickname: '',
    gender: 0,
    birthDate: '',
    idCard: '',
    avatarUrl: '',
    status: 1
  })

  const computedRules = computed<FormRules>(() => ({
    fullName: [{ required: true, message: '请输入姓名', trigger: 'blur' }],
    schoolDeptId: [{ required: true, message: '请选择所属学校', trigger: 'change' }],
    classDeptId: [{ required: true, message: '请选择所属班级', trigger: 'change' }]
  }))

  const loadOptions = async () => {
    try { deptTree.value = await fetchGetDeptList({}) } catch { /* ignore */ }
  }

  const initFormData = async () => {
    if (props.type === 'edit' && props.data?.id) {
      try {
        const detail = await fetchGetChildDetail(props.data.id) as any
        if (detail) {
          formData.id = detail.id || 0
          formData.schoolDeptId = detail.schoolDeptId || undefined
          formData.classDeptId = detail.classDeptId || undefined
          formData.childNo = detail.childNo || ''
          formData.fullName = detail.fullName || ''
          formData.nickname = detail.nickname || ''
          formData.gender = detail.gender ?? 0
          formData.birthDate = detail.birthDate || ''
          formData.idCard = detail.idCard || ''
          formData.avatarUrl = detail.avatarUrl || ''
          formData.status = detail.status ?? 1
          return
        }
      } catch { /* fallback */ }
    } else {
      formData.id = 0
      formData.schoolDeptId = undefined
      formData.classDeptId = undefined
      formData.childNo = ''
      formData.fullName = ''
      formData.nickname = ''
      formData.gender = 0
      formData.birthDate = ''
      formData.idCard = ''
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

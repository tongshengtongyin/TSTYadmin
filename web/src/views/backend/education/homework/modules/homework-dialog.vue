<template>
  <ElDialog
    v-model="visible"
    :title="type === 'add' ? '新增作业' : '编辑作业'"
    width="600px"
    :destroy-on-close="true"
  >
    <ElForm ref="formRef" :model="formData" :rules="rules" label-width="80px">
      <ElFormItem label="作业标题" prop="title">
        <ElInput v-model="formData.title" placeholder="请输入作业标题" />
      </ElFormItem>
      <ElFormItem label="班级" prop="classId">
        <ElSelect v-model="formData.classId" placeholder="请选择班级" style="width: 100%">
          <ElOption v-for="item in classList" :key="item.id" :label="item.className" :value="item.id" />
        </ElSelect>
      </ElFormItem>
      <ElFormItem label="截止时间" prop="deadline">
        <ElDatePicker v-model="formData.deadline" type="date" placeholder="请选择截止时间" value-format="YYYY-MM-DD" style="width: 100%" />
      </ElFormItem>
      <ElFormItem label="作业内容" prop="content">
        <ElInput v-model="formData.content" type="textarea" :rows="4" placeholder="请输入作业内容" />
      </ElFormItem>
    </ElForm>
    <template #footer>
      <ElButton @click="visible = false">取消</ElButton>
      <ElButton type="primary" @click="handleSubmit">确定</ElButton>
    </template>
  </ElDialog>
</template>

<script setup lang="ts">
  import type { FormInstance, FormRules } from 'element-plus'
  import { fetchGetClassList } from '@/api/backend/education/class'
  import { type HomeworkSaveParams } from '@/api/backend/education/homework'

  const visible = defineModel<boolean>('visible', { default: false })

  interface Props {
    type: 'add' | 'edit'
    data?: Partial<HomeworkSaveParams>
  }
  const props = defineProps<Props>()

  const emit = defineEmits<{
    submit: [formData: HomeworkSaveParams]
  }>()

  const formRef = ref<FormInstance>()
  const classList = ref<any[]>([])

  const formData = reactive<HomeworkSaveParams>({
    title: '',
    classId: 0,
    deadline: '',
    content: '',
    status: 0
  })

  const rules: FormRules = {
    title: [{ required: true, message: '请输入作业标题', trigger: 'blur' }],
    classId: [{ required: true, message: '请选择班级', trigger: 'change' }],
    deadline: [{ required: true, message: '请选择截止时间', trigger: 'change' }],
    content: [{ required: true, message: '请输入作业内容', trigger: 'blur' }]
  }

  watch(visible, (val) => {
    if (val) {
      Object.assign(formData, props.data || { title: '', classId: 0, deadline: '', content: '', status: 0 })
    }
  })

  const handleSubmit = async () => {
    if (!formRef.value) return
    await formRef.value.validate()
    emit('submit', { ...formData })
  }

  const loadClassList = async () => {
    try {
      const res = await fetchGetClassList({ page: 1, pageSize: 100 }) as any
      classList.value = res?.list || []
    } catch {
      classList.value = []
    }
  }

  onMounted(() => {
    loadClassList()
  })
</script>

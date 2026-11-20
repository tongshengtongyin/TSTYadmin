<template>
  <ArtSearchBar
    ref="searchBarRef"
    v-model="formData"
    :items="formItems"
    @reset="handleReset"
    @search="handleSearch"
  />
</template>

<script setup lang="ts">
  interface Props {
    modelValue: Record<string, any>
  }
  interface Emits {
    (e: 'update:modelValue', value: Record<string, any>): void
    (e: 'search', params: Record<string, any>): void
    (e: 'reset'): void
  }
  const props = defineProps<Props>()
  const emit = defineEmits<Emits>()

  const searchBarRef = ref()
  const formData = computed({
    get: () => props.modelValue,
    set: (val) => emit('update:modelValue', val)
  })

  const genderOptions = [
    { label: '男', value: '1' },
    { label: '女', value: '2' }
  ]

  const statusOptions = [
    { label: '启用', value: '1' },
    { label: '禁用', value: '0' }
  ]

  const formItems = computed(() => [
    {
      label: '姓名',
      key: 'fullName',
      type: 'input',
      props: { placeholder: '请输入姓名', clearable: true }
    },
    {
      label: '性别',
      key: 'gender',
      type: 'select',
      props: { placeholder: '请选择性别', options: genderOptions, clearable: true }
    },
    {
      label: '学校',
      key: 'schoolDeptId',
      type: 'input',
      props: { placeholder: '请输入学校部门ID', clearable: true }
    },
    {
      label: '班级',
      key: 'classDeptId',
      type: 'input',
      props: { placeholder: '请输入班级部门ID', clearable: true }
    },
    {
      label: '状态',
      key: 'status',
      type: 'select',
      props: { placeholder: '请选择状态', options: statusOptions, clearable: true }
    }
  ])

  function handleReset() {
    emit('reset')
  }

  async function handleSearch() {
    await searchBarRef.value?.validate()
    emit('search', formData.value)
  }
</script>

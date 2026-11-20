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

  const schoolTypeOptions = [
    { label: '幼儿园', value: 'kindergarten' },
    { label: '托育机构', value: 'nursery' },
    { label: '学前班', value: 'preschool' }
  ]

  const statusOptions = [
    { label: '启用', value: '1' },
    { label: '禁用', value: '0' }
  ]

  const formItems = computed(() => [
    {
      label: '学校编码',
      key: 'schoolCode',
      type: 'input',
      props: { placeholder: '请输入学校编码', clearable: true }
    },
    {
      label: '学校类型',
      key: 'schoolType',
      type: 'select',
      props: { placeholder: '请选择学校类型', options: schoolTypeOptions, clearable: true }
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

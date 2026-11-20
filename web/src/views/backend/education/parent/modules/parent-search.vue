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

  const relationshipOptions = [
    { label: '父亲', value: 'father' },
    { label: '母亲', value: 'mother' },
    { label: '爷爷', value: 'grandfather' },
    { label: '奶奶', value: 'grandmother' },
    { label: '其他', value: 'other' }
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
      label: '手机号',
      key: 'phone',
      type: 'input',
      props: { placeholder: '请输入手机号', clearable: true }
    },
    {
      label: '关系',
      key: 'relationship',
      type: 'select',
      props: { placeholder: '请选择关系', options: relationshipOptions, clearable: true }
    },
    {
      label: '幼儿ID',
      key: 'childId',
      type: 'input',
      props: { placeholder: '请输入幼儿ID', clearable: true }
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

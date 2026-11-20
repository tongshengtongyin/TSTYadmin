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

  const contentTypeOptions = [
    { label: '拼音', value: 'pinyin' },
    { label: '汉字', value: 'character' },
    { label: '词语', value: 'word' },
    { label: '句子', value: 'sentence' },
    { label: '故事', value: 'story' }
  ]

  const statusOptions = [
    { label: '启用', value: '1' },
    { label: '禁用', value: '0' }
  ]

  const formItems = computed(() => [
    {
      label: '关卡ID',
      key: 'levelId',
      type: 'input',
      props: { placeholder: '请输入关卡ID', clearable: true }
    },
    {
      label: '内容类型',
      key: 'contentType',
      type: 'select',
      props: { placeholder: '请选择内容类型', options: contentTypeOptions, clearable: true }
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

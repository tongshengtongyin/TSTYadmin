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
  import { fetchGetDeptList } from '@/api/backend/system/dept'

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

  const statusOptions = [
    { label: '启用', value: '1' },
    { label: '禁用', value: '0' }
  ]

  const deptTree = ref<any[]>([])
  const schoolTree = ref<any[]>([])
  const gradeTree = ref<any[]>([])

  function filterDeptTree(nodes: any[], maxDeptType: number): any[] {
    return nodes
      .filter((node) => (node.deptType ?? 0) <= maxDeptType)
      .map((node) => ({
        ...node,
        children: node.children ? filterDeptTree(node.children, maxDeptType) : []
      }))
      .filter((node) => (node.deptType ?? 0) <= maxDeptType)
  }

  const loadDeptTree = async () => {
    try {
      deptTree.value = await fetchGetDeptList({})
      schoolTree.value = filterDeptTree(deptTree.value, 6)
      gradeTree.value = filterDeptTree(deptTree.value, 7)
    } catch { /* ignore */ }
  }

  onMounted(() => {
    loadDeptTree()
  })

  const formItems = computed(() => [
    {
      label: '学校',
      key: 'schoolDeptId',
      type: 'treeselect',
      props: {
        data: schoolTree.value,
        props: { label: 'name', value: 'id', children: 'children' },
        placeholder: '请选择学校',
        clearable: true,
        checkStrictly: true,
        renderAfterExpand: false,
        style: 'width: 100%'
      }
    },
    {
      label: '年级',
      key: 'gradeDeptId',
      type: 'treeselect',
      props: {
        data: gradeTree.value,
        props: { label: 'name', value: 'id', children: 'children' },
        placeholder: '请选择年级',
        clearable: true,
        checkStrictly: true,
        renderAfterExpand: false,
        style: 'width: 100%'
      }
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

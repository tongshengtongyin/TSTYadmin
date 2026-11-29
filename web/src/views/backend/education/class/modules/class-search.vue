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

  interface DeptOption {
    label: string
    value: number
  }
  const schoolOptions = ref<DeptOption[]>([])
  const gradeOptions = ref<DeptOption[]>([])

  // 深度优先遍历部门树，为每个目标层级节点生成"全路径"候选
  function buildOptions(
    nodes: any[],
    deptType: number,
    path: string[],
    out: DeptOption[]
  ): DeptOption[] {
    for (const node of nodes || []) {
      const currentPath = [...path, node.name]
      if (node.deptType === deptType) {
        out.push({ label: currentPath.join(' / '), value: node.id })
      }
      if (node.children?.length) {
        buildOptions(node.children, deptType, currentPath, out)
      }
    }
    return out
  }

  const loadDeptTree = async () => {
    try {
      deptTree.value = await fetchGetDeptList({})
      schoolOptions.value = buildOptions(deptTree.value, 6, [], [])
      gradeOptions.value = buildOptions(deptTree.value, 7, [], [])
    } catch {
      /* ignore */
    }
  }

  onMounted(() => {
    loadDeptTree()
  })

  const formItems = computed(() => [
    {
      label: '学校',
      key: 'schoolDeptId',
      type: 'select',
      props: {
        placeholder: '输入关键字筛选学校',
        options: schoolOptions.value,
        filterable: true,
        clearable: true
      }
    },
    {
      label: '年级',
      key: 'gradeDeptId',
      type: 'select',
      props: {
        placeholder: '输入关键字筛选年级',
        options: gradeOptions.value,
        filterable: true,
        clearable: true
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

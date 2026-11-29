<template>
  <ElSelect
    :model-value="props.modelValue"
    filterable
    clearable
    :loading="loading"
    :placeholder="props.placeholder || '输入关键字筛选'"
    class="!w-full"
    @update:model-value="handleChange"
  >
    <ElOption v-for="opt in options" :key="opt.value" :label="opt.label" :value="opt.value" />
  </ElSelect>
</template>

<script setup lang="ts">
  import { fetchGetDeptList } from '@/api/backend/system/dept'

  interface Props {
    modelValue: number | undefined
    /** 可选的部门层级：6学校 7年级 8班级 */
    deptType: number
    placeholder?: string
  }
  const props = defineProps<Props>()
  const emit = defineEmits<{
    (e: 'update:modelValue', value: number | undefined): void
  }>()

  const loading = ref(false)
  const options = ref<{ label: string; value: number }[]>([])

  const handleChange = (val: number | undefined) => {
    emit('update:modelValue', val)
  }

  // 深度优先遍历部门树，为每个目标层级节点生成"全路径"候选
  const buildOptions = (nodes: any[], path: string[], out: { label: string; value: number }[]) => {
    for (const node of nodes || []) {
      const currentPath = [...path, node.name]
      if (node.deptType === props.deptType) {
        out.push({ label: currentPath.join(' / '), value: node.id })
      }
      if (node.children?.length) {
        buildOptions(node.children, currentPath, out)
      }
    }
  }

  const loadOptions = async () => {
    loading.value = true
    try {
      const tree = await fetchGetDeptList({})
      const out: { label: string; value: number }[] = []
      buildOptions(tree, [], out)
      options.value = out
    } catch {
      /* ignore */
    } finally {
      loading.value = false
    }
  }

  onMounted(loadOptions)
</script>

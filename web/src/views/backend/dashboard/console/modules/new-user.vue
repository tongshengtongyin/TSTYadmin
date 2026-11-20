<template>
  <div class="art-card p-5 h-128 overflow-hidden mb-5 max-sm:mb-4">
    <div class="art-card-header">
      <div class="title">
        <h4>新增幼儿</h4>
        <p>本月新增<span class="text-success">+20%</span></p>
      </div>
      <ElRadioGroup v-model="radio2">
        <ElRadioButton value="本月" label="本月"></ElRadioButton>
        <ElRadioButton value="上月" label="上月"></ElRadioButton>
        <ElRadioButton value="今年" label="今年"></ElRadioButton>
      </ElRadioGroup>
    </div>
    <ArtTable
      class="w-full"
      :data="tableData"
      style="width: 100%"
      size="large"
      :border="false"
      :stripe="false"
      :header-cell-style="{ background: 'transparent' }"
    >
      <template #default>
        <ElTableColumn label="姓名" prop="name" width="120px" />
        <ElTableColumn label="班级" prop="className" />
        <ElTableColumn label="性别" width="80">
          <template #default="scope">
            <span>{{ scope.row.gender === 1 ? '男' : '女' }}</span>
          </template>
        </ElTableColumn>
        <ElTableColumn label="学习进度" width="240">
          <template #default="scope">
            <ElProgress
              :percentage="scope.row.pro"
              :color="scope.row.color"
              :stroke-width="4"
            />
          </template>
        </ElTableColumn>
      </template>
    </ArtTable>
  </div>
</template>

<script setup lang="ts">
  interface ChildTableItem {
    name: string
    className: string
    gender: number
    percentage: number
    pro: number
    color: string
  }

  const ANIMATION_DELAY = 100

  const radio2 = ref('本月')

  const tableData = reactive<ChildTableItem[]>([
    { name: '小明', className: '大一班', gender: 1, percentage: 85, pro: 0, color: 'var(--art-primary)' },
    { name: '小红', className: '大二班', gender: 2, percentage: 72, pro: 0, color: 'var(--art-secondary)' },
    { name: '小华', className: '中一班', gender: 1, percentage: 60, pro: 0, color: 'var(--art-warning)' },
    { name: '小丽', className: '中二班', gender: 2, percentage: 45, pro: 0, color: 'var(--art-info)' },
    { name: '小强', className: '小一班', gender: 1, percentage: 30, pro: 0, color: 'var(--art-error)' },
    { name: '小芳', className: '小二班', gender: 2, percentage: 90, pro: 0, color: 'var(--art-success)' }
  ])

  const addAnimation = (): void => {
    setTimeout(() => {
      tableData.forEach((item) => {
        item.pro = item.percentage
      })
    }, ANIMATION_DELAY)
  }

  onMounted(() => {
    addAnimation()
  })
</script>

<style lang="scss" scoped>
  .art-card {
    :deep(.el-radio-button__original-radio:checked + .el-radio-button__inner) {
      color: var(--el-color-primary) !important;
      background: transparent !important;
    }
  }
</style>

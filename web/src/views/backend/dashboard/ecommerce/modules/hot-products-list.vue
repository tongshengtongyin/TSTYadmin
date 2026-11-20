<template>
  <div class="art-card p-5 h-[27.8rem] mb-5 overflow-hidden max-sm:mb-4">
    <div class="art-card-header">
      <div class="title">
        <h4>热门课程</h4>
        <p>本月学习情况</p>
      </div>
    </div>

    <ElScrollbar style="height: 21.55rem" class="w-full">
      <ArtTable
        :data="tableData"
        style="margin-top: 0 !important"
        :border="false"
        :stripe="false"
        :header-cell-style="{ background: 'transparent' }"
      >
        <template #default>
          <ElTableColumn label="课程" prop="product" width="220px">
            <template #default="scope">
              <div class="flex-c">
                <img class="size-12.5 object-cover rounded-md" :src="scope.row.image" />
                <div class="flex flex-col ml-3">
                  <div class="font-medium">{{ scope.row.name }}</div>
                  <div class="text-xs text-slate-500">{{ scope.row.category }}</div>
                </div>
              </div>
            </template>
          </ElTableColumn>
          <ElTableColumn label="关卡数" prop="levelCount">
            <template #default="scope">
              <span class="font-semibold">{{ scope.row.levelCount }}</span>
            </template>
          </ElTableColumn>
          <ElTableColumn label="状态" prop="status">
            <template #default="scope">
              <div
                class="inline-block px-2 py-1 text-xs font-medium rounded"
                :class="getStatusClass(scope.row.status)"
              >
                {{ getStatusText(scope.row.status) }}
              </div>
            </template>
          </ElTableColumn>
          <ElTableColumn label="学习人数" prop="learnerCount" />
          <ElTableColumn label="完成率" width="240">
            <template #default="scope">
              <ElProgress :percentage="scope.row.pro" :color="scope.row.color" :stroke-width="4" />
            </template>
          </ElTableColumn>
        </template>
      </ArtTable>
    </ElScrollbar>
  </div>
</template>

<script setup lang="ts">
  import product1 from '@/assets/images/3d/icon1.webp'
  import product2 from '@/assets/images/3d/icon2.webp'
  import product3 from '@/assets/images/3d/icon3.webp'
  import product4 from '@/assets/images/3d/icon4.webp'
  import product5 from '@/assets/images/3d/icon5.webp'
  import product6 from '@/assets/images/3d/icon6.webp'

  interface CourseItem {
    name: string
    category: string
    levelCount: number
    status: number
    learnerCount: number
    percentage: number
    pro: number
    color: string
    image: string
  }

  const ANIMATION_DELAY = 100

  const tableData = reactive<CourseItem[]>([
    { name: '声母学习', category: '声母单元', levelCount: 8, status: 1, learnerCount: 423, percentage: 75, pro: 0, color: 'var(--art-primary)', image: product1 },
    { name: '韵母学习', category: '韵母单元', levelCount: 6, status: 1, learnerCount: 652, percentage: 85, pro: 0, color: 'var(--art-success)', image: product2 },
    { name: '汉字认读', category: '汉字单元', levelCount: 12, status: 0, learnerCount: 238, percentage: 45, pro: 0, color: 'var(--art-warning)', image: product3 },
    { name: '词语拼读', category: '词语单元', levelCount: 10, status: 0, learnerCount: 126, percentage: 30, pro: 0, color: 'var(--art-error)', image: product4 },
    { name: '短语朗读', category: '短语单元', levelCount: 5, status: 1, learnerCount: 321, percentage: 60, pro: 0, color: 'var(--art-info)', image: product5 },
    { name: '声调练习', category: '声调单元', levelCount: 4, status: 1, learnerCount: 489, percentage: 70, pro: 0, color: 'var(--art-secondary)', image: product6 }
  ])

  const getStatusText = (status: number): string => {
    if (status === 1) return '已发布'
    return '草稿'
  }

  const getStatusClass = (status: number): string => {
    if (status === 1) return 'text-success bg-success/12'
    return 'text-warning bg-warning/12'
  }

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

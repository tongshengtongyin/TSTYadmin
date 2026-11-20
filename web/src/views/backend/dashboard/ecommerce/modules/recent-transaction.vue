<template>
  <ArtTimelineListCard
    :list="timelineData"
    title="近期学习动态"
    subtitle="今日学习记录"
    class="h-[27.8rem] mb-5 max-sm:mb-4"
  />
</template>

<script setup lang="ts">
  interface TimelineItem {
    time: string
    status: string
    content: string
    code?: string
  }

  const timelineData: TimelineItem[] = [
    {
      time: '上午 09:30',
      status: 'rgb(73, 190, 255)',
      content: '小明 完成声母b关卡挑战'
    },
    {
      time: '上午 10:00',
      status: 'rgb(54, 158, 255)',
      content: '小红 开始韵母a学习',
      code: 'LEVEL-A01'
    },
    {
      time: '上午 12:00',
      status: 'rgb(103, 232, 207)',
      content: '小华 获得5颗学习星星'
    },
    {
      time: '下午 14:30',
      status: 'rgb(255, 193, 7)',
      content: '王老师 发布新作业',
      code: 'HW-2026'
    },
    {
      time: '下午 15:45',
      status: 'rgb(255, 105, 105)',
      content: '小丽 学习诊断报告生成',
      code: 'RPT-9876'
    },
    {
      time: '下午 17:00',
      status: 'rgb(103, 232, 207)',
      content: '完成日学习统计报表'
    }
  ]
</script>

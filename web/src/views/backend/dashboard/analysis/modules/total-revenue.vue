<template>
  <div class="art-card h-100 p-5 mb-5 max-sm:mb-4">
    <div class="art-card-header">
      <div class="title">
        <h4>学习时长</h4>
      </div>
    </div>
    <ArtBarChart
      height="calc(100% - 30px)"
      :data="revenueData"
      :xAxisData="weekDays"
      :showLegend="true"
      :showAxisLine="false"
      barWidth="18%"
    />
  </div>
</template>

<script setup lang="ts">
  interface RevenueDataItem {
    name: string
    data: number[]
  }

  const weekDays = ref(['周一', '周二', '周三', '周四', '周五', '周六', '周日'])

  const revenueData = ref<RevenueDataItem[]>([
    { name: '线上学习', data: [120, 130, 85, 150, 110, 95, 80] },
    { name: '课堂学习', data: [100, 110, 140, 80, 120, 60, 50] }
  ])
</script>

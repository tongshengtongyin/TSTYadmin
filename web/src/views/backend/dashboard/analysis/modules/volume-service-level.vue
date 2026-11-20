<template>
  <div class="art-card h-82 p-5 mb-5 max-sm:mb-4">
    <div class="art-card-header">
      <div class="title">
        <h4>教学量与覆盖率</h4>
      </div>
    </div>

    <ArtBarChart
      class="mt-6"
      height="14.3rem"
      :data="volumeServiceData"
      :xAxisData="serviceCategories"
      :showLegend="true"
      :showAxisLine="false"
      :stack="true"
      barWidth="22%"
    />
  </div>
</template>

<script setup lang="ts">
  interface VolumeServiceDataItem {
    name: string
    data: number[]
    stack: string
  }

  const serviceCategories = ref(['大班', '中班', '小班', '托班', '混龄班'])

  const volumeServiceData = ref<VolumeServiceDataItem[]>([
    { name: '教学量', data: [20, 25, 30, 35, 40], stack: 'total' },
    { name: '覆盖率', data: [30, 35, 40, 45, 50], stack: 'total' }
  ])
</script>

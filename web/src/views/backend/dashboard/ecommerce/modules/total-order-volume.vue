<template>
  <div class="art-card h-53 p-5 pt-3.5 mb-5 max-sm:mb-4">
    <div class="art-card-header">
      <div class="title">
        <h4 class="text-2xl font-medium">8,523</h4>
        <p>本月学习次数</p>
      </div>
    </div>

    <ArtRingChart
      :data="[
        { value: 30, name: '已完成' },
        { value: 25, name: '进行中' },
        { value: 45, name: '待开始' }
      ]"
      :color="['#4C87F3', '#93F1B4', '#8BD8FC']"
      :radius="['56%', '76%']"
      height="7rem"
      :showLabel="false"
      :borderRadius="0"
    />
  </div>
</template>

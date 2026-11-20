<template>
  <ArtLineChartCard
    class="mb-5 max-sm:mb-4"
    :value="85"
    label="学习完成率"
    :percentage="1.2"
    :height="13.5"
    :chartData="[120, 132, 101, 134, 90, 230, 210]"
    :showAreaColor="true"
  />
</template>

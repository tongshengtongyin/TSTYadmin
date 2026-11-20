<template>
  <div class="art-card p-5 h-[28.2rem] mb-5 max-sm:mb-4">
    <div class="art-card-header">
      <div class="title">
        <h4>年度学习统计</h4>
        <p>按季度统计</p>
      </div>
    </div>

    <ArtBarChart
      :showAxisLabel="false"
      :showAxisLine="false"
      :showSplitLine="false"
      :data="[50, 80, 50, 90, 60, 70, 50]"
      barWidth="26px"
      height="calc(100% - 155px)"
    />
    <div class="flex justify-around mt-10">
      <div class="flex-c">
        <div class="flex-cc size-10.5 mr-2.5 text-theme bg-theme/10 rounded-lg">
          <ArtSvgIcon icon="ri:book-open-line" class="text-xl" />
        </div>
        <div>
          <p class="text-lg">8,523</p>
          <span class="text-sm">线上学习</span>
        </div>
      </div>
      <div class="flex-c">
        <div class="flex-cc size-10.5 mr-2.5 text-theme bg-theme/10 rounded-lg">
          <ArtSvgIcon icon="ri:school-line" class="text-xl" />
        </div>
        <div>
          <p class="text-lg">4,260</p>
          <span class="text-sm">课堂学习</span>
        </div>
      </div>
    </div>
  </div>
</template>

<template>
  <div class="art-card p-5 mb-5 h-105 max-sm:mb-4">
    <div class="art-card-header">
      <div class="title">
        <h4>学习内容分类</h4>
        <p>按内容类型</p>
      </div>
    </div>

    <ArtRingChart
      :data="[
        { value: 30, name: '声母学习' },
        { value: 55, name: '韵母学习' },
        { value: 36, name: '汉字认读' }
      ]"
      :color="['#4C87F3', '#EDF2FF', '#8BD8FC']"
      :radius="['70%', '80%']"
      height="16.5rem"
      :showLabel="false"
      :borderRadius="0"
      centerText="3,520课时"
    />
    <div class="flex justify-around">
      <div class="flex-c">
        <div class="flex-cc size-10.5 mr-2.5 text-theme bg-theme/10 rounded-lg">
          <ArtSvgIcon icon="ri:book-open-line" class="text-xl" />
        </div>
        <div>
          <p class="text-lg">8,523</p>
          <span class="text-sm">总学习次数</span>
        </div>
      </div>
      <div class="flex-c">
        <div class="flex-cc size-10.5 mr-2.5 text-theme bg-theme/10 rounded-lg">
          <ArtSvgIcon icon="ri:star-line" class="text-xl" />
        </div>
        <div>
          <p class="text-lg">2,860</p>
          <span class="text-sm">获得星星</span>
        </div>
      </div>
    </div>
  </div>
</template>

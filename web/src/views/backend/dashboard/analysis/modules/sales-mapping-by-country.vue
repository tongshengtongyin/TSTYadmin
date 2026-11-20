<template>
  <div class="art-card h-82 p-5 mb-5 max-sm:mb-4">
    <div class="art-card-header">
      <div class="title">
        <h4>各校学习分布</h4>
      </div>
    </div>

    <ArtRingChart
      :data="[
        { value: 30, name: '第一幼儿园' },
        { value: 25, name: '第二幼儿园' },
        { value: 45, name: '第三幼儿园' }
      ]"
      :color="['#4C87F3', '#93F1B4', '#8BD8FC']"
      :radius="['46%', '60%']"
    />
  </div>
</template>

<template>
  <div class="art-card p-5 flex-b mb-5 max-sm:mb-4">
    <div>
      <h2 class="text-2xl font-medium">平台概况</h2>
      <p class="text-g-700 mt-1">童声同音学前教育管理平台，专注幼儿拼音语音学习</p>
      <p class="text-g-700 mt-1">覆盖学校、班级、教师、幼儿、家长全链条管理，助力教育均衡发展</p>

      <div class="flex flex-wrap gap-3.5 max-w-150 mt-9">
        <div
          class="w-60 flex-cb h-12.5 px-3.5 border border-g-300 c-p rounded-lg text-sm bg-g-100 duration-300 hover:-translate-y-1 max-sm:w-full"
          v-for="link in linkList"
          :key="link.label"
          @click="goPage(link.url)"
        >
          <span class="text-g-700">{{ link.label }}</span>
          <ArtSvgIcon icon="ri:arrow-right-s-line" class="text-lg text-g-600" />
        </div>
      </div>
    </div>
    <img class="w-75 max-md:!hidden" src="@imgs/draw/draw1.png" alt="draw1" />
  </div>
</template>

<script setup lang="ts">
  const linkList = [
    { label: '教育仪表盘', url: '/admin#/education/dashboard' },
    { label: '学习路径', url: '/admin#/education/learning-path' },
    { label: '学校管理', url: '/admin#/education/school' },
    { label: '幼儿管理', url: '/admin#/education/child' }
  ]

  const goPage = (url: string): void => {
    window.open(url, '_self')
  }
</script>

<template>
  <ElRow :gutter="20" class="flex">
    <ElCol v-for="(item, index) in dataList" :key="index" :sm="12" :md="6" :lg="6">
      <div class="art-card relative flex flex-col justify-center h-35 px-5 mb-5 max-sm:mb-4">
        <span class="text-g-700 text-sm">{{ item.des }}</span>
        <ArtCountTo class="text-[26px] font-medium mt-2" :target="item.num" :duration="1300" />
        <div class="flex-c mt-1">
          <span class="text-xs text-g-600">较上周</span>
          <span
            class="ml-1 text-xs font-semibold"
            :class="[item.change.indexOf('+') === -1 ? 'text-danger' : 'text-success']"
          >
            {{ item.change }}
          </span>
        </div>
        <div
          class="absolute top-0 bottom-0 right-5 m-auto size-12.5 rounded-xl flex-cc bg-theme/10"
        >
          <ArtSvgIcon :icon="item.icon" class="text-xl text-theme" />
        </div>
      </div>
    </ElCol>
  </ElRow>
</template>

<script setup lang="ts">
  interface CardDataItem {
    des: string
    icon: string
    startVal: number
    duration: number
    num: number
    change: string
  }

  const dataList = reactive<CardDataItem[]>([
    {
      des: '学校总数',
      icon: 'ri:school-line',
      startVal: 0,
      duration: 1000,
      num: 128,
      change: '+5%'
    },
    {
      des: '教师总数',
      icon: 'ri:user-star-line',
      startVal: 0,
      duration: 1000,
      num: 856,
      change: '+12%'
    },
    {
      des: '幼儿总数',
      icon: 'ri:baby-line',
      startVal: 0,
      duration: 1000,
      num: 3520,
      change: '+8%'
    },
    {
      des: '今日活跃',
      icon: 'ri:fire-line',
      startVal: 0,
      duration: 1000,
      num: 2180,
      change: '+15%'
    }
  ])
</script>

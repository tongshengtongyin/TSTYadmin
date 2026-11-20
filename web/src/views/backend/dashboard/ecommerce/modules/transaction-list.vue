<template>
  <ArtDataListCard
    class="mb-5 max-sm:mb-4"
    :maxCount="4"
    :list="dataList"
    title="最近学习活动"
    subtitle="学习状态"
    :showMoreButton="true"
    @more="handleMore"
  />
</template>

<script setup lang="ts">
  interface TransactionItem {
    title: string
    status: string
    time: string
    class: string
    icon: string
  }

  const dataList: TransactionItem[] = [
    {
      title: '小明 完成声母b关卡',
      status: '已完成',
      time: '5分钟',
      class: 'bg-theme/12 text-theme',
      icon: 'ri:check-line'
    },
    {
      title: '小红 开始韵母a学习',
      status: '进行中',
      time: '10分钟',
      class: 'bg-secondary/12 text-secondary',
      icon: 'ri:play-line'
    },
    {
      title: '小华 解锁汉字认读关卡',
      status: '待开始',
      time: '15分钟',
      class: 'bg-warning/12 text-warning',
      icon: 'ri:lock-unlock-line'
    },
    {
      title: '小丽 获得5颗学习星星',
      status: '已完成',
      time: '20分钟',
      class: 'bg-success/12 text-success',
      icon: 'ri:star-line'
    },
    {
      title: '小强 开始词语拼读练习',
      status: '进行中',
      time: '20分钟',
      class: 'bg-secondary/12 text-secondary',
      icon: 'ri:play-line'
    }
  ]

  const handleMore = (): void => {
  }
</script>

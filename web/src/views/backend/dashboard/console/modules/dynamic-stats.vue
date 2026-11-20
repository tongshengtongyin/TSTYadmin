<template>
  <div class="art-card h-128 p-5 mb-5 max-sm:mb-4">
    <div class="art-card-header">
      <div class="title">
        <h4>教学动态</h4>
        <p>今日新增<span class="text-success">+6</span></p>
      </div>
    </div>

    <div class="h-9/10 mt-2 overflow-hidden">
      <ElScrollbar>
        <div
          class="h-17.5 leading-17.5 border-b border-g-300 text-sm overflow-hidden last:border-b-0"
          v-for="(item, index) in list"
          :key="index"
        >
          <span class="text-g-800 font-medium">{{ item.username }}</span>
          <span class="mx-2 text-g-600">{{ item.type }}</span>
          <span class="text-theme">{{ item.target }}</span>
        </div>
      </ElScrollbar>
    </div>
  </div>
</template>

<script setup lang="ts">
  interface DynamicItem {
    username: string
    type: string
    target: string
  }

  const list = reactive<DynamicItem[]>([
    { username: '王老师', type: '完成了', target: '声母b的教学' },
    { username: '李老师', type: '发布了', target: '拼音跟读作业' },
    { username: '张老师', type: '创建了', target: '韵母a学习关卡' },
    { username: '陈老师', type: '审核了', target: '汉字认读课程内容' },
    { username: '赵老师', type: '更新了', target: '词语拼读教学进度' },
    { username: '小明', type: '完成了', target: '声母m关卡挑战' },
    { username: '小红', type: '获得了', target: '5颗学习星星' },
    { username: '小华', type: '解锁了', target: '韵母o学习关卡' }
  ])
</script>

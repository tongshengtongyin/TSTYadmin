<template>
  <div class="tsty-nfc">
    <!-- Hero -->
    <section class="relative pt-16 pb-20 px-6 overflow-hidden">
      <div class="absolute inset-0 -z-10">
        <img src="/assets/images/banners/nfc.png" alt="" class="w-full h-full object-cover" />
        <div class="absolute inset-0 bg-gradient-to-b from-black/50 via-black/40 to-black/60 backdrop-blur-sm"></div>
      </div>
      <div class="max-w-7xl mx-auto text-center text-white relative z-10">
        <div class="w-20 h-20 mx-auto mb-6 rounded-2xl bg-white/20 backdrop-blur-md flex items-center justify-center">
          <img src="/assets/icons/icon_book.svg" alt="NFC教材" class="w-10 h-10" />
        </div>
        <h1 class="font-heading font-black text-4xl sm:text-5xl mb-4">NFC智能教材</h1>
        <p class="text-lg text-white/80 max-w-2xl mx-auto">传统教材与NFC技术融合，触碰即可播放标准发音，互动学习更高效。</p>
      </div>
    </section>

    <!-- Tech Principle -->
    <section class="py-20 px-6">
      <div class="max-w-7xl mx-auto">
        <div v-scroll-anim class="text-center mb-16">
          <h2 class="font-heading font-extrabold text-4xl text-clay-foreground mb-4">技术原理</h2>
          <p class="text-xl text-clay-muted">四步实现智能交互学习</p>
        </div>
        <div class="grid md:grid-cols-4 gap-6">
          <div
            v-for="(step, i) in techSteps"
            :key="i"
            v-scroll-anim
            class="rounded-[24px] bg-white/70 p-6 shadow-clay-card backdrop-blur-xl border border-[#d1d9e6]/40 text-center"
          >
            <div class="w-12 h-12 mx-auto rounded-full bg-clay-accent text-white font-bold text-xl flex items-center justify-center mb-4">{{ i + 1 }}</div>
            <h3 class="font-bold text-lg text-clay-foreground mb-2">{{ step.title }}</h3>
            <p class="text-sm text-clay-muted">{{ step.desc }}</p>
          </div>
        </div>
      </div>
    </section>

    <!-- Comparison -->
    <section class="py-20 px-6 bg-[#f0f3f8]/50">
      <div class="max-w-4xl mx-auto">
        <div v-scroll-anim class="text-center mb-16">
          <h2 class="font-heading font-extrabold text-4xl text-clay-foreground mb-4">对比优势</h2>
        </div>
        <div v-scroll-anim class="rounded-[32px] bg-white/70 shadow-clay-card backdrop-blur-xl border border-[#d1d9e6]/40 overflow-hidden">
          <table class="w-full">
            <thead>
              <tr class="border-b border-[#d1d9e6]/40">
                <th class="py-4 px-6 text-left font-bold text-clay-foreground">特性</th>
                <th class="py-4 px-6 text-center font-bold text-clay-accent">NFC智能教材</th>
                <th class="py-4 px-6 text-center font-bold text-clay-muted">传统教材</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="row in comparison" :key="row.feature" class="border-b border-[#d1d9e6]/20">
                <td class="py-4 px-6 text-clay-foreground font-medium">{{ row.feature }}</td>
                <td class="py-4 px-6 text-center text-clay-accent font-bold">{{ row.nfc }}</td>
                <td class="py-4 px-6 text-center text-clay-muted">{{ row.traditional }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </section>

    <!-- Textbook Content -->
    <section class="py-20 px-6">
      <div class="max-w-7xl mx-auto">
        <div v-scroll-anim class="text-center mb-16">
          <h2 class="font-heading font-extrabold text-4xl text-clay-foreground mb-4">教材内容</h2>
        </div>
        <div class="grid md:grid-cols-3 gap-8">
          <div
            v-for="(content, i) in contents"
            :key="content.title"
            v-scroll-anim="{ slideDirection: i === 0 ? 'left' : i === 2 ? 'right' : 'up' }"
            class="rounded-[32px] bg-white/70 p-6 shadow-clay-card backdrop-blur-xl border border-[#d1d9e6]/40 overflow-hidden"
          >
            <img :src="content.image" :alt="content.title" class="w-full h-40 object-cover rounded-[24px] mb-4" />
            <h3 class="font-heading font-bold text-xl text-clay-foreground mb-2">{{ content.title }}</h3>
            <p class="text-clay-muted text-sm leading-relaxed">{{ content.desc }}</p>
          </div>
        </div>
      </div>
    </section>

    <!-- Download APP CTA -->
    <section v-scroll-anim class="py-20 px-6">
      <div class="max-w-4xl mx-auto rounded-[60px] bg-gradient-to-br from-blue-400 to-blue-600 p-8 md:p-16 text-center text-white shadow-clay-deep relative overflow-hidden">
        <div class="absolute top-0 right-0 w-64 h-64 bg-white/10 rounded-full blur-3xl"></div>
        <div class="absolute bottom-0 left-0 w-64 h-64 bg-white/10 rounded-full blur-3xl"></div>
        <div class="relative z-10">
          <h2 class="font-heading font-extrabold text-3xl sm:text-4xl mb-4">下载配套APP</h2>
          <p class="text-lg text-white/90 max-w-2xl mx-auto mb-8 leading-relaxed">NFC教材需配合童声同音APP使用，下载APP解锁完整学习体验</p>
          <div class="flex flex-col sm:flex-row items-center justify-center gap-6">
            <a href="#" class="px-8 py-3 rounded-full bg-white/20 backdrop-blur-md border border-white/40 text-white font-bold flex items-center gap-3 hover:bg-white/30 transition-all">
              <ArtSvgIcon icon="ri:apple-fill" class="text-2xl" />
              <span>App Store（开发中）</span>
            </a>
            <a href="#" class="px-8 py-3 rounded-full bg-white/20 backdrop-blur-md border border-white/40 text-white font-bold flex items-center gap-3 hover:bg-white/30 transition-all">
              <ArtSvgIcon icon="ri:google-play-line" class="text-2xl" />
              <span>安卓市场（开发中）</span>
            </a>
          </div>
        </div>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { vScrollAnim } from '@/hooks/useScrollAnimation'

defineOptions({ name: 'FrontendNfc' })

const techSteps = [
  { title: '触碰', desc: '点读笔轻触教材NFC标签区域' },
  { title: '识别', desc: 'NFC芯片读取标签中的数字内容标识' },
  { title: '播放', desc: '点读笔播放对应的标准普通话发音' },
  { title: '互动', desc: '引导孩子跟读练习并给出评测反馈' }
]

const comparison = [
  { feature: '互动性', nfc: '触碰即读，智能互动', traditional: '仅静态图文' },
  { feature: '发音指导', nfc: '标准发音即时播放', traditional: '需额外音频设备' },
  { feature: '内容更新', nfc: '云端更新，无需换书', traditional: '需重新印刷' },
  { feature: '多语言支持', nfc: '支持多语言切换', traditional: '单一语言' },
  { feature: '学习反馈', nfc: '实时评测与鼓励', traditional: '无反馈机制' },
  { feature: '使用门槛', nfc: '触碰即用，零门槛', traditional: '需家长陪同指导' }
]

const contents = [
  { title: '民族文化故事', image: '/assets/images/textbook/story.jpg', desc: '融合民族文化元素的趣味故事，让孩子在阅读中感受文化魅力。' },
  { title: '普通话发音', image: '/assets/images/textbook/speak.png', desc: '从声母韵母到完整词汇，循序渐进的发音练习课程。' },
  { title: '日常对话', image: '/assets/images/textbook/talk.jpeg', desc: '模拟真实生活场景的对话练习，学以致用更高效。' }
]
</script>

<style lang="scss" scoped>
.text-clay-foreground { color: #32325d; }
.text-clay-muted { color: #8898aa; }
.text-clay-accent { color: #5a8dee; }
.bg-clay-accent { background-color: #5a8dee; }
.font-heading { font-family: 'Nunito', 'PingFang SC', sans-serif; }
.shadow-clay-card {
  box-shadow: 16px 16px 32px rgba(165, 175, 190, 0.3), -10px -10px 24px rgba(255, 255, 255, 0.9),
    inset 6px 6px 12px rgba(90, 141, 238, 0.03), inset -6px -6px 12px rgba(255, 255, 255, 1);
}
.shadow-clay-deep {
  box-shadow: 30px 30px 60px #d1d9e6, -30px -30px 60px #ffffff,
    inset 10px 10px 20px rgba(90, 141, 238, 0.05), inset -10px -10px 20px rgba(255, 255, 255, 0.8);
}
</style>

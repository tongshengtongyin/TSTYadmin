<template>
  <div class="tsty-pen">
    <!-- Hero -->
    <section class="relative pt-16 pb-20 px-6 overflow-hidden">
      <div class="absolute inset-0 -z-10">
        <img src="/assets/images/banners/pen.png" alt="" class="w-full h-full object-cover" />
        <div class="absolute inset-0 bg-gradient-to-b from-black/50 via-black/40 to-black/60 backdrop-blur-sm"></div>
      </div>
      <div class="max-w-7xl mx-auto text-center text-white relative z-10">
        <div class="w-20 h-20 mx-auto mb-6 rounded-2xl bg-white/20 backdrop-blur-md flex items-center justify-center">
          <img src="/assets/icons/icon_pen.svg" alt="点读笔" class="w-10 h-10" />
        </div>
        <h1 class="font-heading font-black text-4xl sm:text-5xl mb-4">智能点读笔</h1>
        <p class="text-lg text-white/80 max-w-2xl mx-auto">NFC智能识别，触碰即读，让传统教材焕发新生，随时随地自主学习。</p>
      </div>
    </section>

    <!-- Product Specs -->
    <section class="py-20 px-6">
      <div class="max-w-7xl mx-auto">
        <div v-scroll-anim class="grid grid-cols-2 md:grid-cols-4 gap-6">
          <div v-for="spec in specs" :key="spec.label" class="rounded-[24px] bg-white/70 p-6 text-center shadow-clay-card backdrop-blur-xl border border-[#d1d9e6]/40">
            <div class="font-heading font-black text-3xl text-clay-accent mb-2">{{ spec.value }}</div>
            <div class="text-sm font-bold text-clay-muted">{{ spec.label }}</div>
          </div>
        </div>
      </div>
    </section>

    <!-- Tech Features -->
    <section class="py-20 px-6 bg-[#f0f3f8]/50">
      <div class="max-w-7xl mx-auto">
        <div v-scroll-anim class="text-center mb-16">
          <h2 class="font-heading font-extrabold text-4xl text-clay-foreground mb-4">技术特点</h2>
        </div>
        <div class="grid md:grid-cols-2 gap-8">
          <div
            v-for="(tech, i) in techFeatures"
            :key="tech.title"
            v-scroll-anim="{ slideDirection: i % 2 === 0 ? 'left' : 'right' }"
            class="rounded-[32px] bg-white/70 p-8 shadow-clay-card backdrop-blur-xl border border-[#d1d9e6]/40"
          >
            <div class="w-16 h-16 rounded-2xl bg-white shadow-clay-btn flex items-center justify-center mb-6">
              <img :src="tech.icon" :alt="tech.title" class="w-8 h-8" />
            </div>
            <h3 class="font-heading font-bold text-2xl text-clay-foreground mb-3">{{ tech.title }}</h3>
            <p class="text-clay-muted leading-relaxed">{{ tech.desc }}</p>
          </div>
        </div>
      </div>
    </section>

    <!-- Usage Steps -->
    <section class="py-20 px-6">
      <div class="max-w-7xl mx-auto">
        <div v-scroll-anim class="text-center mb-16">
          <h2 class="font-heading font-extrabold text-4xl text-clay-foreground mb-4">使用教程</h2>
        </div>
        <div class="grid md:grid-cols-4 gap-6">
          <div
            v-for="(step, i) in steps"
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
  </div>
</template>

<script setup lang="ts">
import { vScrollAnim } from '@/hooks/useScrollAnimation'

defineOptions({ name: 'FrontendPen' })

const specs = [
  { value: '12h', label: '续航时间' },
  { value: '16GB', label: '存储容量' },
  { value: '35g', label: '轻巧重量' },
  { value: 'NFC', label: '识别技术' }
]

const techFeatures = [
  { title: 'NFC智能识别', icon: '/assets/icons/icon_nfc.svg', desc: '内置NFC芯片，触碰教材即可识别内容，无需扫描，即触即读。' },
  { title: '高清语音播放', icon: '/assets/icons/icon_speaker.svg', desc: '高品质扬声器，清晰播放标准普通话发音，保护儿童听力。' },
  { title: '智能互动', icon: '/assets/icons/icon_active.svg', desc: '支持问答互动模式，点读笔会根据教材内容提出问题，引导思考。' },
  { title: '多语言支持', icon: '/assets/icons/icon_language.svg', desc: '支持普通话、英语等多种语言切换，满足不同学习需求。' }
]

const steps = [
  { title: '开机', desc: '长按电源键3秒启动点读笔' },
  { title: '触碰教材', desc: '将点读笔轻触NFC教材表面' },
  { title: '语音播放', desc: '自动识别内容并播放标准发音' },
  { title: '互动学习', desc: '跟随引导完成互动练习' }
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
.shadow-clay-btn {
  box-shadow: 12px 12px 24px rgba(90, 141, 238, 0.3), -8px -8px 16px rgba(255, 255, 255, 0.4),
    inset 4px 4px 8px rgba(255, 255, 255, 0.4), inset -4px -4px 8px rgba(0, 0, 0, 0.05);
}
</style>

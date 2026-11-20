<template>
  <div class="tsty-app">
    <!-- Hero -->
    <section class="relative pt-16 pb-20 px-6 overflow-hidden">
      <div class="absolute inset-0 -z-10">
        <img src="/assets/images/banners/app.gif" alt="" class="w-full h-full object-cover" />
        <div class="absolute inset-0 bg-gradient-to-b from-black/50 via-black/40 to-black/60 backdrop-blur-sm"></div>
      </div>
      <div class="max-w-7xl mx-auto text-center text-white relative z-10">
        <img src="/assets/images/logo/app.png" alt="童声同音APP" class="w-24 h-24 mx-auto mb-6 rounded-[24px] shadow-clay-btn" />
        <h1 class="font-heading font-black text-4xl sm:text-5xl mb-4">童声同音APP</h1>
        <p class="text-lg text-white/80 mb-2">版本 {{ appConfig.version || '2.0.0' }} · 45MB</p>
        <p class="text-lg text-white/80 max-w-2xl mx-auto mb-8">3D交互学习、智能语音识别、游戏化课程，让孩子在趣味互动中自然掌握普通话。</p>
        <div class="flex flex-col sm:flex-row items-center justify-center gap-6">
          <a
            :href="appConfig.downloadEnabled ? appConfig.iosDownloadUrl : '#'"
            class="px-8 py-3 rounded-full bg-white/20 backdrop-blur-md border border-white/40 text-white font-bold flex items-center gap-3 hover:bg-white/30 transition-all"
            :class="[
              { 'ring-2 ring-white/60 scale-105': detectedOS === 'ios' && appConfig.downloadEnabled },
              { 'pointer-events-none opacity-50 cursor-not-allowed': !appConfig.downloadEnabled }
            ]"
          >
            <ArtSvgIcon icon="ri:apple-fill" class="text-2xl" />
            <span>{{ appConfig.downloadEnabled ? 'App Store（适配中）' : '下载功能暂未开放' }}</span>
          </a>
          <a
            :href="appConfig.downloadEnabled ? appConfig.androidDownloadUrl : '#'"
            class="px-8 py-3 rounded-full bg-white/20 backdrop-blur-md border border-white/40 text-white font-bold flex items-center gap-3 hover:bg-white/30 transition-all"
            :class="[
              { 'ring-2 ring-white/60 scale-105': detectedOS === 'android' && appConfig.downloadEnabled },
              { 'pointer-events-none opacity-50 cursor-not-allowed': !appConfig.downloadEnabled }
            ]"
          >
            <ArtSvgIcon icon="ri:google-play-line" class="text-2xl" />
            <span>{{ appConfig.downloadEnabled ? '安卓版下载' : '下载功能暂未开放' }}</span>
          </a>
        </div>
        <p class="text-sm text-white/60 mt-4">支持 {{ appConfig.iosMinVersion }} / {{ appConfig.androidMinVersion }}</p>
      </div>
    </section>

    <!-- Core Features -->
    <section class="py-20 px-6">
      <div class="max-w-7xl mx-auto">
        <div v-scroll-anim class="text-center mb-16">
          <h2 class="font-heading font-extrabold text-4xl text-clay-foreground mb-4">核心功能</h2>
          <p class="text-xl text-clay-muted">四大核心功能，打造沉浸式普通话学习体验</p>
        </div>
        <div class="grid md:grid-cols-2 gap-8">
          <div
            v-for="(feature, i) in features"
            :key="feature.title"
            v-scroll-anim="{ slideDirection: i % 2 === 0 ? 'left' : 'right' }"
            class="rounded-[32px] bg-white/70 p-8 shadow-clay-card backdrop-blur-xl border border-[#d1d9e6]/40"
          >
            <div class="w-16 h-16 rounded-2xl bg-white shadow-clay-btn flex items-center justify-center mb-6">
              <img :src="feature.icon" :alt="feature.title" class="w-8 h-8" />
            </div>
            <h3 class="font-heading font-bold text-2xl text-clay-foreground mb-3">{{ feature.title }}</h3>
            <p class="text-clay-muted leading-relaxed">{{ feature.desc }}</p>
          </div>
        </div>
      </div>
    </section>

    <!-- App Preview -->
    <section class="py-20 px-6 bg-[#f0f3f8]/50">
      <div class="max-w-7xl mx-auto">
        <div v-scroll-anim class="text-center mb-16">
          <h2 class="font-heading font-extrabold text-4xl text-clay-foreground mb-4">应用预览</h2>
        </div>
        <div class="grid md:grid-cols-3 gap-8">
          <div
            v-for="(screenshot, i) in screenshots"
            :key="i"
            v-scroll-anim="{ slideDirection: i === 0 ? 'left' : i === 2 ? 'right' : 'up' }"
            class="rounded-[32px] bg-white/70 p-4 shadow-clay-card backdrop-blur-xl border border-[#d1d9e6]/40"
          >
            <img :src="screenshot" :alt="`预览${i+1}`" class="w-full rounded-[24px]" />
          </div>
        </div>
      </div>
    </section>

    <!-- FAQ -->
    <section class="py-20 px-6">
      <div class="max-w-3xl mx-auto">
        <div v-scroll-anim class="text-center mb-16">
          <h2 class="font-heading font-extrabold text-4xl text-clay-foreground mb-4">常见问题</h2>
        </div>
        <ElCollapse v-model="activeFaq" accordion>
          <ElCollapseItem v-for="(faq, i) in faqs" :key="i" :name="String(i)">
            <template #title>
              <span class="font-bold text-clay-foreground">{{ faq.q }}</span>
            </template>
            <p class="text-clay-muted leading-relaxed">{{ faq.a }}</p>
          </ElCollapseItem>
        </ElCollapse>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { vScrollAnim } from '@/hooks/useScrollAnimation'
import { fetchAppDownload, type AppDownloadInfo } from '@/api/site'

defineOptions({ name: 'FrontendApp' })

const features = [
  { title: '3D交互学习', icon: '/assets/icons/icon_3d.svg', desc: '沉浸式3D场景，让孩子在虚拟世界中探索学习，互动体验更生动。' },
  { title: '智能语音识别', icon: '/assets/icons/icon_audio.svg', desc: 'AI语音评测技术，实时分析发音准确度，精准指导口语练习。' },
  { title: '游戏化学习', icon: '/assets/icons/icon_game.svg', desc: '通关式课程设计，收集星星、解锁关卡，让学习像游戏一样有趣。' },
  { title: '学习报告', icon: '/assets/icons/icon_reports.svg', desc: '详细的学习数据分析，家长和老师随时掌握孩子的学习进度。' }
]

const screenshots = [
  '/assets/images/products/app1.jpg',
  '/assets/images/products/app2.jpg',
  '/assets/images/products/app3.jpg'
]

const faqs = [
  { q: '童声同音APP是免费的吗？', a: '是的，童声同音APP完全免费，所有课程和功能均可免费使用。' },
  { q: '支持哪些设备？', a: '目前支持iOS和Android平台，手机和平板均可使用。' },
  { q: '可以离线使用吗？', a: '基础学习内容支持离线使用，语音评测等高级功能需要联网。' },
  { q: '学习进度会丢失吗？', a: '不会，学习进度自动云端同步，更换设备也能继续学习。' }
]

const activeFaq = ref('0')

const detectedOS = ref<'ios' | 'android' | 'other'>('other')

const appConfig = ref<AppDownloadInfo>({
  iosDownloadUrl: '#',
  androidDownloadUrl: '#',
  version: '2.0.0',
  iosMinVersion: 'iOS 12+',
  androidMinVersion: 'Android 5+',
  downloadEnabled: true
})

onMounted(async () => {
  const ua = navigator.userAgent
  if (/iPad|iPhone|iPod/.test(ua)) {
    detectedOS.value = 'ios'
  } else if (/Android/.test(ua)) {
    detectedOS.value = 'android'
  }

  try {
    const data = await fetchAppDownload()
    appConfig.value = data
  } catch {
    // 使用默认值兜底，不影响页面渲染
  }
})
</script>

<style lang="scss" scoped>
.text-clay-foreground { color: #32325d; }
.text-clay-muted { color: #8898aa; }
.text-clay-accent { color: #5a8dee; }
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

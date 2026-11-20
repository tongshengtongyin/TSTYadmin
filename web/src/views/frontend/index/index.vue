<template>
  <div class="tsty-home">
    <!-- Hero Section -->
    <section class="relative pt-16 pb-20 px-6 overflow-hidden">
      <div class="absolute inset-0 -z-10">
        <img src="/assets/images/banners/home.jpg" alt="" class="w-full h-full object-cover" />
        <div class="absolute inset-0 bg-gradient-to-b from-black/40 via-black/30 to-black/50 backdrop-blur-sm"></div>
      </div>
      <div class="max-w-7xl mx-auto text-center text-white relative z-10">
        <div class="inline-flex items-center gap-2 px-5 py-2.5 rounded-full bg-white/20 backdrop-blur-md border border-white/30 mb-8 animate-float">
          <span class="text-sm font-bold tracking-wider">公益 · 科技 · 温暖</span>
        </div>
        <h1 class="font-heading font-black text-5xl sm:text-6xl lg:text-7xl leading-[1.1] mb-6">
          童声同音
        </h1>
        <p class="text-2xl sm:text-3xl font-bold mb-4 text-white/90">
          科技赋能教育，声音连接未来
        </p>
        <p class="text-lg text-white/80 max-w-3xl mx-auto mb-10 leading-relaxed">
          响应国家"童语同音"计划与推普助力乡村振兴战略，为民族地区学前儿童搭建普通话学习的桥梁，让每一个声音都被听见，让每一份温暖都能传递。
        </p>
        <div class="flex flex-col sm:flex-row items-center justify-center gap-6">
          <RouterLink
            to="/join"
            class="px-10 py-4 rounded-full bg-gradient-to-br from-orange-400 to-red-500 text-white text-lg font-bold shadow-clay-btn hover:shadow-clay-btn-hover hover:-translate-y-1 active:scale-95 transition-all duration-300"
          >
            加入我们
          </RouterLink>
          <a
            href="#about"
            class="px-10 py-4 rounded-full bg-white/20 backdrop-blur-md border border-white/40 text-white text-lg font-bold hover:bg-white/30 hover:-translate-y-1 transition-all duration-300"
          >
            了解更多
          </a>
        </div>
      </div>
    </section>

    <!-- About Section -->
    <section id="about" class="py-20 px-6">
      <div class="max-w-7xl mx-auto">
        <div v-scroll-anim class="text-center mb-16">
          <h2 class="font-heading font-extrabold text-4xl sm:text-5xl text-clay-foreground mb-4">
            用科技点亮<span class="text-clay-accent">教育的希望</span>
          </h2>
          <p class="text-xl text-clay-muted max-w-3xl mx-auto leading-relaxed">
            童声同音是一个致力于推广普通话教育、助力乡村振兴的公益项目。我们用创新科技为民族地区学前儿童搭建普通话学习的桥梁，让每一个声音都被听见。
          </p>
        </div>

        <!-- Core Values -->
        <div class="grid md:grid-cols-3 gap-8 mb-16">
          <div
            v-for="(value, i) in coreValues"
            :key="value.title"
            v-scroll-anim="{ slideDirection: i % 2 === 0 ? 'left' : 'right' }"
            class="group rounded-[32px] bg-white/70 p-8 shadow-clay-card backdrop-blur-xl transition-all duration-500 hover:-translate-y-2 hover:shadow-clay-card-hover border border-[#d1d9e6]/40"
          >
            <div class="w-16 h-16 rounded-2xl bg-white shadow-clay-btn flex items-center justify-center mb-6 transition-transform duration-300 group-hover:scale-110">
              <img :src="value.icon" :alt="value.title" class="w-8 h-8" />
            </div>
            <h3 class="font-heading font-bold text-2xl text-clay-foreground mb-3">{{ value.title }}</h3>
            <p class="text-clay-muted leading-relaxed">{{ value.desc }}</p>
          </div>
        </div>

        <!-- Stats -->
        <div v-scroll-anim class="grid grid-cols-2 md:grid-cols-4 gap-6">
          <div
            v-for="stat in stats"
            :key="stat.label"
            ref="statRefs"
            class="rounded-[24px] bg-white/70 p-6 text-center shadow-clay-card backdrop-blur-xl border border-[#d1d9e6]/40"
          >
            <div class="font-heading font-black text-4xl text-clay-accent mb-2">
              {{ stat.display }}{{ stat.suffix }}
            </div>
            <div class="text-sm font-bold text-clay-muted">{{ stat.label }}</div>
          </div>
        </div>
      </div>
    </section>

    <!-- Products Section -->
    <section class="py-20 px-6 bg-[#f0f3f8]/50">
      <div class="max-w-7xl mx-auto">
        <div v-scroll-anim class="text-center mb-16">
          <h2 class="font-heading font-extrabold text-4xl sm:text-5xl text-clay-foreground mb-4">
            科技让<span class="text-clay-accent">学习更温暖</span>
          </h2>
          <p class="text-xl text-clay-muted max-w-3xl mx-auto leading-relaxed">
            我们用创新科技打造沉浸式学习体验，让普通话学习变得生动有趣，让每一个孩子都能自信发声。
          </p>
        </div>

        <div class="grid md:grid-cols-3 gap-8">
          <RouterLink
            v-for="(product, i) in products"
            :key="product.title"
            v-scroll-anim="{ slideDirection: i === 0 ? 'left' : i === 2 ? 'right' : 'up' }"
            :to="product.link"
            class="group rounded-[32px] bg-white/70 p-8 shadow-clay-card backdrop-blur-xl transition-all duration-500 hover:-translate-y-2 hover:shadow-clay-card-hover border border-[#d1d9e6]/40 overflow-hidden"
          >
            <div class="relative mb-6 overflow-hidden rounded-[24px]">
              <img :src="product.image" :alt="product.title" class="w-full h-48 object-cover transition-transform duration-500 group-hover:scale-105" />
            </div>
            <h3 class="font-heading font-bold text-2xl text-clay-foreground mb-3">{{ product.title }}</h3>
            <p class="text-clay-muted leading-relaxed mb-4">{{ product.desc }}</p>
            <span class="inline-flex items-center gap-2 text-clay-accent font-bold text-sm">
              了解更多
              <ArtSvgIcon icon="ri:arrow-right-line" class="text-base" />
            </span>
          </RouterLink>
        </div>
      </div>
    </section>

    <!-- CTA Section -->
    <section v-scroll-anim class="py-20 px-6">
      <div class="max-w-7xl mx-auto rounded-[60px] bg-gradient-to-br from-orange-400 to-red-500 p-8 md:p-16 text-center text-white shadow-clay-deep relative overflow-hidden">
        <div class="absolute top-0 right-0 w-64 h-64 bg-white/10 rounded-full blur-3xl"></div>
        <div class="absolute bottom-0 left-0 w-64 h-64 bg-white/10 rounded-full blur-3xl"></div>
        <div class="relative z-10">
          <h2 class="font-heading font-extrabold text-4xl sm:text-5xl mb-6">
            每一份关注，都是一份温暖
          </h2>
          <p class="text-lg text-white/90 max-w-3xl mx-auto mb-10 leading-relaxed">
            加入童声同音，用科技的力量为民族地区儿童点亮普通话学习的希望之光。无论是志愿者、合作伙伴还是捐赠支持，每一份力量都将化作孩子们自信发声的勇气。
          </p>
          <div class="flex flex-col sm:flex-row items-center justify-center gap-6">
            <RouterLink
              to="/join"
              class="px-10 py-4 rounded-full bg-white text-orange-500 text-lg font-bold shadow-clay-btn hover:shadow-clay-btn-hover hover:-translate-y-1 active:scale-95 transition-all duration-300"
            >
              加入我们
            </RouterLink>
            <RouterLink
              to="/team"
              class="px-10 py-4 rounded-full bg-white/20 backdrop-blur-md border border-white/40 text-white text-lg font-bold hover:bg-white/30 hover:-translate-y-1 transition-all duration-300"
            >
              认识团队
            </RouterLink>
          </div>
        </div>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { vScrollAnim } from '@/hooks/useScrollAnimation'

defineOptions({ name: 'FrontendHome' })

const coreValues = [
  {
    title: '教育公平',
    icon: '/assets/icons/icon_fair.svg',
    desc: '让每一个孩子，无论身处何方，都能享有优质的普通话教育资源，打破地域与资源的壁垒。'
  },
  {
    title: '民族团结',
    icon: '/assets/icons/icon_team.svg',
    desc: '语言是沟通的桥梁，普通话学习促进各民族交流交融，增进理解与认同，共筑团结之心。'
  },
  {
    title: '乡村振兴',
    icon: '/assets/icons/icon_seeding.svg',
    desc: '语言能力提升就业竞争力，赋能乡村人才发展，让更多年轻人拥有走出大山、回报家乡的能力。'
  }
]

const stats = reactive([
  { value: 2843, suffix: '+', label: '服务学龄前儿童', display: 0 },
  { value: 3130, suffix: '+', label: '志愿总时长', display: 0 },
  { value: 42, suffix: '+', label: '志愿活动', display: 0 },
  { value: 17, suffix: '+', label: '媒体报道', display: 0 }
])

const products = [
  {
    title: '智能APP',
    image: '/assets/images/products/app.png',
    desc: '3D交互学习、智能语音识别、游戏化课程，让孩子在趣味互动中自然掌握普通话。',
    link: '/app'
  },
  {
    title: '智能点读笔',
    image: '/assets/images/products/pen.png',
    desc: 'NFC智能识别，触碰即读，让传统教材焕发新生，随时随地自主学习。',
    link: '/pen'
  },
  {
    title: 'NFC智能教材',
    image: '/assets/images/products/textbook.png',
    desc: '传统教材与NFC技术融合，触碰即可播放标准发音，互动学习更高效。',
    link: '/nfc'
  }
]

const statRefs = ref<HTMLElement[]>([])
let observer: IntersectionObserver | null = null
let rafIds: number[] = []

function easeOutQuart(t: number): number {
  return 1 - Math.pow(1 - t, 4)
}

function animateCount(stat: typeof stats[0], index: number) {
  const startTime = performance.now()
  const duration = 2000
  function step(now: number) {
    const elapsed = now - startTime
    const progress = Math.min(elapsed / duration, 1)
    stats[index].display = Math.floor(easeOutQuart(progress) * stat.value)
    if (progress < 1) {
      rafIds.push(requestAnimationFrame(step))
    } else {
      stats[index].display = stat.value
    }
  }
  rafIds.push(requestAnimationFrame(step))
}

onMounted(() => {
  observer = new IntersectionObserver((entries) => {
    entries.forEach((entry) => {
      if (entry.isIntersecting) {
        const idx = statRefs.value.indexOf(entry.target as HTMLElement)
        if (idx >= 0 && stats[idx].display === 0) {
          animateCount(stats[idx], idx)
        }
      }
    })
  }, { threshold: 0.3 })

  nextTick(() => {
    statRefs.value.forEach((el) => {
      if (el) observer?.observe(el)
    })
  })
})

onUnmounted(() => {
  observer?.disconnect()
  rafIds.forEach((id) => cancelAnimationFrame(id))
})
</script>

<style lang="scss" scoped>
.text-clay-foreground { color: #32325d; }
.text-clay-muted { color: #8898aa; }
.text-clay-accent { color: #5a8dee; }
.bg-clay-accent { background-color: #5a8dee; }
.font-heading { font-family: 'Nunito', 'PingFang SC', sans-serif; }

.shadow-clay-deep {
  box-shadow: 30px 30px 60px #d1d9e6, -30px -30px 60px #ffffff,
    inset 10px 10px 20px rgba(90, 141, 238, 0.05), inset -10px -10px 20px rgba(255, 255, 255, 0.8);
}
.shadow-clay-card {
  box-shadow: 16px 16px 32px rgba(165, 175, 190, 0.3), -10px -10px 24px rgba(255, 255, 255, 0.9),
    inset 6px 6px 12px rgba(90, 141, 238, 0.03), inset -6px -6px 12px rgba(255, 255, 255, 1);
}
.shadow-clay-card-hover {
  box-shadow: 20px 20px 40px rgba(165, 175, 190, 0.35), -12px -12px 30px rgba(255, 255, 255, 0.95),
    inset 6px 6px 12px rgba(90, 141, 238, 0.03), inset -6px -6px 12px rgba(255, 255, 255, 1);
}
.shadow-clay-btn {
  box-shadow: 12px 12px 24px rgba(90, 141, 238, 0.3), -8px -8px 16px rgba(255, 255, 255, 0.4),
    inset 4px 4px 8px rgba(255, 255, 255, 0.4), inset -4px -4px 8px rgba(0, 0, 0, 0.05);
}
.shadow-clay-btn-hover {
  box-shadow: 16px 16px 32px rgba(90, 141, 238, 0.4), -10px -10px 20px rgba(255, 255, 255, 0.5),
    inset 4px 4px 8px rgba(255, 255, 255, 0.4), inset -4px -4px 8px rgba(0, 0, 0, 0.05);
}

@keyframes float { 0%, 100% { transform: translateY(0); } 50% { transform: translateY(-20px); } }
.animate-float { animation: float 8s ease-in-out infinite; }
</style>

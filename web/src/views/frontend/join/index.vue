<template>
  <div class="tsty-join">
    <!-- Hero -->
    <section class="relative pt-16 pb-20 px-6 overflow-hidden">
      <div class="absolute inset-0 -z-10">
        <img src="/assets/images/banners/join.jpg" alt="" class="w-full h-full object-cover" />
        <div class="absolute inset-0 bg-gradient-to-b from-black/50 via-black/40 to-black/60 backdrop-blur-sm"></div>
      </div>
      <div class="max-w-7xl mx-auto text-center text-white relative z-10">
        <h1 class="font-heading font-black text-4xl sm:text-5xl mb-4">加入我们</h1>
        <p class="text-lg text-white/80 max-w-2xl mx-auto">每一份力量都将化作孩子们自信发声的勇气。无论是志愿者、合作伙伴还是捐赠支持，都欢迎加入童声同音。</p>
      </div>
    </section>

    <!-- Participation Ways -->
    <section class="py-20 px-6">
      <div class="max-w-7xl mx-auto">
        <div v-scroll-anim class="text-center mb-16">
          <h2 class="font-heading font-extrabold text-4xl text-clay-foreground mb-4">参与方式</h2>
        </div>
        <div class="grid md:grid-cols-3 gap-8">
          <div
            v-for="(way, i) in participationWays"
            :key="way.title"
            v-scroll-anim="{ slideDirection: i === 0 ? 'left' : i === 2 ? 'right' : 'up' }"
            class="rounded-[32px] bg-white/70 p-8 shadow-clay-card backdrop-blur-xl border border-[#d1d9e6]/40 text-center"
          >
            <div class="w-16 h-16 mx-auto rounded-2xl bg-white shadow-clay-btn flex items-center justify-center mb-6">
              <img :src="way.icon" :alt="way.title" class="w-8 h-8" />
            </div>
            <h3 class="font-heading font-bold text-2xl text-clay-foreground mb-3">{{ way.title }}</h3>
            <p class="text-clay-muted leading-relaxed mb-4">{{ way.desc }}</p>
            <a :href="way.link" class="inline-flex items-center gap-1 text-clay-accent font-bold text-sm hover:gap-2 transition-all">
              {{ way.linkText }}
              <ArtSvgIcon icon="ri:arrow-right-line" class="text-base" />
            </a>
          </div>
        </div>
      </div>
    </section>

    <!-- Volunteer Recruitment -->
    <section id="volunteer" class="py-20 px-6 bg-[#f0f3f8]/50">
      <div class="max-w-7xl mx-auto">
        <div v-scroll-anim class="text-center mb-16">
          <h2 class="font-heading font-extrabold text-4xl text-clay-foreground mb-4">志愿者招募</h2>
        </div>
        <div class="grid md:grid-cols-2 gap-8">
          <div v-scroll-anim="{ slideDirection: 'left' }" class="rounded-[32px] bg-white/70 p-8 shadow-clay-card backdrop-blur-xl border border-[#d1d9e6]/40">
            <h3 class="font-heading font-bold text-2xl text-clay-foreground mb-4">招募要求</h3>
            <ul class="space-y-3">
              <li v-for="req in volunteerReqs" :key="req" class="flex items-center gap-3">
                <div class="w-6 h-6 rounded-full bg-clay-accent/20 text-clay-accent flex items-center justify-center shrink-0">
                  <ArtSvgIcon icon="ri:check-line" class="text-sm" />
                </div>
                <span class="text-clay-foreground">{{ req }}</span>
              </li>
            </ul>
          </div>
          <div v-scroll-anim="{ slideDirection: 'right' }" class="rounded-[32px] bg-white/70 p-8 shadow-clay-card backdrop-blur-xl border border-[#d1d9e6]/40">
            <h3 class="font-heading font-bold text-2xl text-clay-foreground mb-4">志愿者类型</h3>
            <div class="grid grid-cols-2 gap-4">
              <div v-for="type in volunteerTypes" :key="type" class="rounded-[16px] bg-white/50 p-4 text-center">
                <p class="font-bold text-clay-foreground">{{ type }}</p>
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- Contact -->
    <section id="contact" class="py-20 px-6">
      <div class="max-w-4xl mx-auto">
        <div v-scroll-anim class="text-center mb-16">
          <h2 class="font-heading font-extrabold text-4xl text-clay-foreground mb-4">联系方式</h2>
        </div>
        <div class="grid md:grid-cols-3 gap-6">
          <div
            v-for="(contact, i) in contacts"
            :key="contact.label"
            v-scroll-anim="{ slideDirection: i === 0 ? 'left' : i === 2 ? 'right' : 'up' }"
            class="rounded-[24px] bg-white/70 p-6 shadow-clay-card backdrop-blur-xl border border-[#d1d9e6]/40 text-center"
          >
            <div class="w-12 h-12 mx-auto rounded-full bg-white shadow-clay-btn flex items-center justify-center mb-4">
              <img :src="contact.icon" :alt="contact.label" class="w-6 h-6" />
            </div>
            <p class="font-bold text-clay-foreground mb-1">{{ contact.label }}</p>
            <p class="text-sm text-clay-muted">{{ contact.value }}</p>
          </div>
        </div>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { vScrollAnim } from '@/hooks/useScrollAnimation'

defineOptions({ name: 'FrontendJoin' })

const participationWays = [
  { title: '志愿者', icon: '/assets/icons/icon_volunteer.svg', desc: '用你的时间和技能，直接参与教学、技术开发或运营推广，亲身感受公益的力量。', link: '#volunteer', linkText: '了解详情' },
  { title: '合作伙伴', icon: '/assets/icons/icon_partner.svg', desc: '学校、企业或公益组织，与我们携手共建普通话教育生态，扩大影响力。', link: '#partner', linkText: '了解详情' },
  { title: '捐赠支持', icon: '/assets/icons/icon_donate.svg', desc: '每一份捐赠都将用于教材开发、设备采购和志愿服务，让更多孩子受益。', link: '#contact', linkText: '联系我们' }
]

const volunteerReqs = [
  '热爱教育事业，关注民族地区发展',
  '具备普通话教学或技术开发能力',
  '能保证每月至少8小时志愿服务时间',
  '有责任心和团队协作精神',
  '愿意前往民族地区开展志愿服务'
]

const volunteerTypes = ['教学志愿者', '技术志愿者', '运营志愿者', '翻译志愿者', '设计志愿者', '传播志愿者']

const contacts = [
  { label: '邮箱', value: 'contact@tsty.org', icon: '/assets/icons/icon_email.svg' },
  { label: '电话', value: '400-888-0000', icon: '/assets/icons/icon_phone.svg' },
  { label: '微信公众号', value: '即将推出', icon: '/assets/icons/icon_wechat.svg' }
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

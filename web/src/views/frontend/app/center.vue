<template>
  <main class="pt-12 pb-8 px-6 max-w-7xl mx-auto min-h-[calc(100vh-128px)] flex flex-col">
    <div class="grid lg:grid-cols-12 gap-8 items-stretch flex-1">

      <!-- ===== 左侧侧边栏 ===== -->
      <aside class="lg:col-span-3 flex flex-col gap-6">
        <!-- 幼儿信息卡片 -->
        <div class="bg-white/70 backdrop-blur-xl rounded-[40px] shadow-clay-card border border-[#d1d9e6]/40 p-8 text-center relative overflow-hidden group">
          <div class="absolute -top-10 -right-10 w-32 h-32 rounded-full bg-blue-500/5 blur-2xl group-hover:scale-150 transition-transform"></div>
          <div class="relative inline-block mb-4">
            <div class="w-24 h-24 rounded-[32px] bg-white shadow-clay-btn p-1 animate-breathe">
              <ElAvatar :size="88" class="!rounded-[28px] !w-full !h-full">
                {{ childInfo.nickname?.charAt(0) || 'U' }}
              </ElAvatar>
            </div>
          </div>
          <h2 class="font-heading font-black text-xl text-clay-foreground mb-1">{{ childInfo.nickname || childInfo.username }}</h2>
          <p class="text-clay-muted text-sm font-medium mb-3">{{ childInfo.fullName }}</p>
          <div class="flex justify-center gap-3 mt-4">
            <div class="px-3 py-1.5 rounded-2xl bg-[#f0f3f8] shadow-clay-pressed text-xs font-bold text-clay-muted">
              {{ childInfo.ageYears ?? '-' }} 岁
            </div>
            <div class="px-3 py-1.5 rounded-2xl bg-[#f0f3f8] shadow-clay-pressed text-xs font-bold text-clay-muted">
              {{ genderText }}
            </div>
          </div>
          <div class="mt-4 text-xs text-clay-muted font-medium leading-relaxed">
            <p>{{ childInfo.schoolName || '-' }}</p>
            <p>{{ childInfo.className || '-' }} · {{ childInfo.grade || '-' }}</p>
            <p>教师：{{ childInfo.teacherName || '-' }}</p>
          </div>
        </div>

        <!-- 侧边菜单 -->
        <nav class="bg-white/70 backdrop-blur-xl rounded-[40px] shadow-clay-card border border-[#d1d9e6]/40 p-4 overflow-hidden flex-1">
          <div class="px-4 py-3 mb-2">
            <span class="text-xs font-black text-clay-muted uppercase tracking-widest">我的账户</span>
          </div>
          <ul class="space-y-2">
            <li v-for="item in menuItems" :key="item.id">
              <a
                href="javascript:;"
                @click="activeMenu = item.id"
                class="flex items-center gap-4 px-6 py-4 rounded-[24px] transition-all duration-300 group"
                :class="activeMenu === item.id
                  ? 'bg-gradient-to-br from-blue-400 to-blue-600 text-white shadow-clay-btn'
                  : 'text-clay-foreground hover:bg-white hover:shadow-clay-card'"
              >
                <ArtSvgIcon
                  :icon="item.icon"
                  class="text-xl"
                  :class="activeMenu === item.id ? 'text-white' : 'text-clay-accent opacity-70 group-hover:opacity-100'"
                />
                <span class="font-bold text-sm">{{ item.name }}</span>
                <ArtSvgIcon v-if="activeMenu === item.id" icon="ri:arrow-right-s-line" class="text-base ml-auto" />
              </a>
            </li>
          </ul>
        </nav>
      </aside>

      <!-- ===== 右侧主内容区 ===== -->
      <div class="lg:col-span-9">

        <!-- 1. 账户概览 -->
        <div v-if="activeMenu === 'overview'" class="h-full flex flex-col gap-8">
          <!-- 学习统计卡片 -->
          <section class="bg-white/70 backdrop-blur-xl rounded-[48px] shadow-clay-card border border-[#d1d9e6]/40 p-8 md:p-10 relative overflow-hidden group">
            <div class="absolute -bottom-20 -right-20 w-64 h-64 rounded-full bg-blue-500/5 blur-3xl group-hover:scale-110 transition-transform"></div>
            <div class="flex flex-col md:flex-row justify-between items-start md:items-center gap-6 mb-10 relative z-10">
              <div>
                <h3 class="text-sm font-black text-clay-muted uppercase tracking-wider mb-2">学习概览</h3>
                <div class="flex items-center gap-4">
                  <div class="w-16 h-16 rounded-2xl bg-white shadow-clay-pressed flex items-center justify-center text-3xl">⭐</div>
                  <div>
                    <h1 class="font-heading font-black text-2xl text-clay-foreground">{{ childInfo.nickname || childInfo.username }}，{{ greeting }}！</h1>
                    <p class="text-clay-muted font-medium">继续加油学习吧</p>
                  </div>
                </div>
              </div>
              <button @click="activeMenu = 'profile'" class="px-8 py-3 rounded-2xl bg-white shadow-clay-btn hover:shadow-clay-btn-hover active:scale-95 transition-all duration-300 font-bold text-clay-foreground flex items-center gap-2">
                <ArtSvgIcon icon="ri:user-line" class="text-lg" />
                个人资料
              </button>
            </div>
            <div class="grid sm:grid-cols-2 md:grid-cols-5 gap-4 relative z-10">
              <div class="p-5 rounded-[28px] bg-[#f0f3f8] shadow-clay-pressed">
                <span class="block text-xs font-black text-clay-muted uppercase tracking-widest mb-2">总星星</span>
                <div class="flex items-end gap-1">
                  <span class="text-2xl font-black text-clay-accent">{{ stats.totalStars ?? 0 }}</span>
                  <span class="text-xs font-bold text-clay-muted mb-1">颗</span>
                </div>
              </div>
              <div class="p-5 rounded-[28px] bg-[#f0f3f8] shadow-clay-pressed">
                <span class="block text-xs font-black text-clay-muted uppercase tracking-widest mb-2">完成关卡</span>
                <div class="flex items-end gap-1">
                  <span class="text-2xl font-black text-clay-accent">{{ stats.completedLevels ?? 0 }}</span>
                  <span class="text-xs font-bold text-clay-muted mb-1">关</span>
                </div>
              </div>
              <div class="p-5 rounded-[28px] bg-[#f0f3f8] shadow-clay-pressed">
                <span class="block text-xs font-black text-clay-muted uppercase tracking-widest mb-2">学习时长</span>
                <div class="flex items-end gap-1">
                  <span class="text-2xl font-black text-clay-accent">{{ stats.totalLearningMinutes ?? 0 }}</span>
                  <span class="text-xs font-bold text-clay-muted mb-1">分钟</span>
                </div>
              </div>
              <div class="p-5 rounded-[28px] bg-[#f0f3f8] shadow-clay-pressed">
                <span class="block text-xs font-black text-clay-muted uppercase tracking-widest mb-2">连续天数</span>
                <div class="flex items-end gap-1">
                  <span class="text-2xl font-black text-clay-accent">{{ stats.consecutiveDays ?? 0 }}</span>
                  <span class="text-xs font-bold text-clay-muted mb-1">天</span>
                </div>
              </div>
              <div class="p-5 rounded-[28px] bg-[#f0f3f8] shadow-clay-pressed">
                <span class="block text-xs font-black text-clay-muted uppercase tracking-widest mb-2">平均分</span>
                <div class="flex items-end gap-1">
                  <span class="text-2xl font-black text-clay-accent">{{ stats.avgScore ?? 0 }}</span>
                  <span class="text-xs font-bold text-clay-muted mb-1">分</span>
                </div>
              </div>
            </div>
          </section>

          <!-- 家长登录入口 -->
          <section class="bg-white/70 backdrop-blur-xl rounded-[48px] shadow-clay-card border border-[#d1d9e6]/40 p-8 md:p-10">
            <div v-if="!appUserStore.isParentLogin" class="text-center">
              <div class="w-20 h-20 rounded-[24px] bg-gradient-to-br from-amber-300 to-amber-500 shadow-clay-btn flex items-center justify-center text-4xl mx-auto mb-6">👨‍👩‍👧</div>
              <h3 class="font-heading font-black text-xl text-clay-foreground mb-2">家长登录</h3>
              <p class="text-clay-muted font-medium mb-6">登录后可查看学习报告和更多详情</p>
              <div v-if="!showParentLoginInput" class="flex justify-center">
                <button
                  class="px-10 py-4 rounded-2xl bg-gradient-to-br from-blue-400 to-blue-600 text-white shadow-clay-btn font-bold active:scale-95 transition-all"
                  @click="showParentLoginInput = true"
                >
                  家长登录
                </button>
              </div>
              <div v-else class="max-w-sm mx-auto">
                <ElInput
                  v-model.trim="parentPassword"
                  type="password"
                  show-password
                  placeholder="请输入家长密码"
                  size="large"
                  class="clay-input"
                  @keyup.enter="handleParentLogin"
                >
                  <template #prefix>
                    <ArtSvgIcon icon="ri:lock-line" class="text-lg text-clay-muted" />
                  </template>
                </ElInput>
                <div class="flex gap-4 mt-4">
                  <button
                    class="flex-1 py-3 rounded-2xl bg-white shadow-clay-btn font-bold text-clay-muted active:scale-95 transition-all"
                    @click="showParentLoginInput = false; parentPassword = ''"
                  >
                    取消
                  </button>
                  <button
                    class="flex-1 py-3 rounded-2xl bg-gradient-to-br from-blue-400 to-blue-600 text-white shadow-clay-btn font-bold active:scale-95 transition-all"
                    :disabled="parentLoginLoading"
                    @click="handleParentLogin"
                  >
                    {{ parentLoginLoading ? '登录中...' : '确认' }}
                  </button>
                </div>
              </div>
            </div>
            <div v-else class="flex flex-col md:flex-row justify-between items-start md:items-center gap-6">
              <div class="flex items-center gap-4">
                <div class="w-16 h-16 rounded-2xl bg-white shadow-clay-pressed flex items-center justify-center text-3xl">👨‍👩‍👧</div>
                <div>
                  <h3 class="font-heading font-black text-xl text-clay-foreground">{{ parentInfo.parentName }}</h3>
                  <p class="text-clay-muted font-medium">关系：{{ parentInfo.relationship }}</p>
                </div>
              </div>
              <div class="flex gap-4">
                <button
                  class="px-6 py-3 rounded-2xl bg-white shadow-clay-btn font-bold text-clay-foreground active:scale-95 transition-all"
                  @click="activeMenu = 'report'"
                >
                  查看学习报告
                </button>
                <button
                  class="px-6 py-3 rounded-2xl bg-[#f0f3f8] shadow-clay-pressed font-bold text-clay-muted active:scale-95 transition-all"
                  @click="handleParentLogout"
                >
                  家长退出
                </button>
              </div>
            </div>
          </section>
        </div>

        <!-- 2. 个人资料 -->
        <div v-if="activeMenu === 'profile'" class="animate-in">
          <section class="bg-white/70 backdrop-blur-xl rounded-[48px] shadow-clay-card border border-[#d1d9e6]/40 p-8 md:p-12">
            <h2 class="font-heading font-black text-2xl text-clay-foreground mb-8">个人资料</h2>
            <div class="grid md:grid-cols-2 gap-8">
              <div class="space-y-6">
                <div class="p-4 rounded-2xl bg-[#f0f3f8] shadow-clay-pressed">
                  <label class="block text-xs font-black text-clay-muted uppercase tracking-widest mb-2">用户名</label>
                  <div class="font-bold text-clay-foreground">{{ childInfo.username || '-' }}</div>
                </div>
                <div class="p-4 rounded-2xl bg-[#f0f3f8] shadow-clay-pressed">
                  <label class="block text-xs font-black text-clay-muted uppercase tracking-widest mb-2">昵称</label>
                  <ElInput v-model="profileForm.nickname" size="large" class="clay-input" />
                </div>
                <div class="p-4 rounded-2xl bg-[#f0f3f8] shadow-clay-pressed">
                  <label class="block text-xs font-black text-clay-muted uppercase tracking-widest mb-2">姓名</label>
                  <div class="font-bold text-clay-foreground">{{ childInfo.fullName || '-' }}</div>
                </div>
                <div class="p-4 rounded-2xl bg-[#f0f3f8] shadow-clay-pressed">
                  <label class="block text-xs font-black text-clay-muted uppercase tracking-widest mb-2">性别</label>
                  <div class="font-bold text-clay-foreground">{{ genderText }}</div>
                </div>
              </div>
              <div class="space-y-6">
                <div class="p-4 rounded-2xl bg-[#f0f3f8] shadow-clay-pressed">
                  <label class="block text-xs font-black text-clay-muted uppercase tracking-widest mb-2">出生日期</label>
                  <div class="font-bold text-clay-foreground">{{ childInfo.birthDate || '-' }}</div>
                </div>
                <div class="p-4 rounded-2xl bg-[#f0f3f8] shadow-clay-pressed">
                  <label class="block text-xs font-black text-clay-muted uppercase tracking-widest mb-2">年龄</label>
                  <div class="font-bold text-clay-foreground">{{ childInfo.ageYears ?? '-' }} 岁</div>
                </div>
                <div class="p-4 rounded-2xl bg-[#f0f3f8] shadow-clay-pressed">
                  <label class="block text-xs font-black text-clay-muted uppercase tracking-widest mb-2">学校</label>
                  <div class="font-bold text-clay-foreground">{{ childInfo.schoolName || '-' }}</div>
                </div>
                <div class="p-4 rounded-2xl bg-[#f0f3f8] shadow-clay-pressed">
                  <label class="block text-xs font-black text-clay-muted uppercase tracking-widest mb-2">班级</label>
                  <div class="font-bold text-clay-foreground">{{ childInfo.className || '-' }} · {{ childInfo.grade || '-' }}</div>
                </div>
              </div>
            </div>
            <div class="mt-12 flex justify-end gap-4">
              <button class="px-8 py-3 rounded-2xl bg-white shadow-clay-btn font-bold text-clay-muted active:scale-95 transition-all">取消</button>
              <button class="px-10 py-3 rounded-2xl bg-gradient-to-br from-blue-400 to-blue-600 text-white shadow-clay-btn font-bold active:scale-95 transition-all" :disabled="saving" @click="handleSaveProfile">
                {{ saving ? '保存中...' : '保存修改' }}
              </button>
            </div>
          </section>
        </div>

        <!-- 3. 修改密码 -->
        <div v-if="activeMenu === 'password'" class="animate-in">
          <section class="bg-white/70 backdrop-blur-xl rounded-[48px] shadow-clay-card border border-[#d1d9e6]/40 p-8 md:p-12">
            <h2 class="font-heading font-black text-2xl text-clay-foreground mb-8">修改密码</h2>
            <ElForm ref="passwordFormRef" :model="passwordForm" :rules="passwordRules" label-position="top" class="max-w-md space-y-6">
              <ElFormItem label="当前密码" prop="oldPassword">
                <ElInput v-model="passwordForm.oldPassword" type="password" show-password placeholder="请输入当前密码" size="large" class="clay-input" />
              </ElFormItem>
              <ElFormItem label="新密码" prop="newPassword">
                <ElInput v-model="passwordForm.newPassword" type="password" show-password placeholder="不少于6位" size="large" class="clay-input" />
              </ElFormItem>
              <ElFormItem label="确认新密码" prop="confirmPassword">
                <ElInput v-model="passwordForm.confirmPassword" type="password" show-password placeholder="再次输入新密码" size="large" class="clay-input" />
              </ElFormItem>
              <div class="pt-4">
                <button class="w-full py-4 rounded-2xl bg-gradient-to-br from-blue-400 to-blue-600 text-white shadow-clay-btn font-bold active:scale-95 transition-all" :disabled="changingPassword" @click="handleChangePassword">
                  {{ changingPassword ? '更新中...' : '更新密码' }}
                </button>
              </div>
            </ElForm>
          </section>
        </div>

        <!-- 4. 学习报告（家长可见） -->
        <div v-if="activeMenu === 'report' && appUserStore.isParentLogin" class="animate-in">
          <section class="bg-white/70 backdrop-blur-xl rounded-[48px] shadow-clay-card border border-[#d1d9e6]/40 p-8 md:p-10">
            <h2 class="font-heading font-black text-2xl text-clay-foreground mb-8">学习报告</h2>
            <div class="grid sm:grid-cols-2 md:grid-cols-4 gap-6 mb-8">
              <div class="p-6 rounded-[32px] bg-[#f0f3f8] shadow-clay-pressed">
                <span class="block text-xs font-black text-clay-muted uppercase tracking-widest mb-3">总学习时长</span>
                <div class="flex items-end gap-2">
                  <span class="text-3xl font-black text-clay-accent">{{ stats.totalLearningMinutes ?? 0 }}</span>
                  <span class="text-xs font-bold text-clay-muted mb-1">分钟</span>
                </div>
              </div>
              <div class="p-6 rounded-[32px] bg-[#f0f3f8] shadow-clay-pressed">
                <span class="block text-xs font-black text-clay-muted uppercase tracking-widest mb-3">完成关卡</span>
                <div class="flex items-end gap-2">
                  <span class="text-3xl font-black text-clay-accent">{{ stats.completedLevels ?? 0 }}</span>
                  <span class="text-xs font-bold text-clay-muted mb-1">关</span>
                </div>
              </div>
              <div class="p-6 rounded-[32px] bg-[#f0f3f8] shadow-clay-pressed">
                <span class="block text-xs font-black text-clay-muted uppercase tracking-widest mb-3">平均分</span>
                <div class="flex items-end gap-2">
                  <span class="text-3xl font-black text-clay-accent">{{ stats.avgScore ?? 0 }}</span>
                  <span class="text-xs font-bold text-clay-muted mb-1">分</span>
                </div>
              </div>
              <div class="p-6 rounded-[32px] bg-[#f0f3f8] shadow-clay-pressed">
                <span class="block text-xs font-black text-clay-muted uppercase tracking-widest mb-3">连续天数</span>
                <div class="flex items-end gap-2">
                  <span class="text-3xl font-black text-clay-accent">{{ stats.consecutiveDays ?? 0 }}</span>
                  <span class="text-xs font-bold text-clay-muted mb-1">天</span>
                </div>
              </div>
            </div>
          </section>
        </div>

      </div>
    </div>

    <!-- 登出按钮 -->
    <div class="flex justify-center mt-8">
      <button
        class="px-8 py-3 rounded-2xl bg-[#f0f3f8] shadow-clay-pressed font-bold text-clay-muted hover:bg-white hover:shadow-clay-btn active:scale-95 transition-all flex items-center gap-2"
        @click="handleLogout"
      >
        <ArtSvgIcon icon="ri:logout-box-line" class="text-lg" />
        退出登录
      </button>
    </div>
  </main>
</template>

<script setup lang="ts">
import { useAppUserStore } from '@/store/modules/appUser'
import { useSiteStore } from '@/store/modules/site'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { getChildProfile, parentLogin, changePassword, updateChildProfile } from '@/api/frontend'

defineOptions({ name: 'AppCenter' })

const router = useRouter()
const appUserStore = useAppUserStore()
const siteStore = useSiteStore()

const childInfo = computed(() => appUserStore.childInfo)
const parentInfo = computed(() => appUserStore.parentInfo)
const stats = computed(() => childInfo.value.stats || {
  totalStars: 0,
  completedLevels: 0,
  totalLearningMinutes: 0,
  consecutiveDays: 0,
  avgScore: 0
})

const genderText = computed(() => {
  const g = childInfo.value.gender
  if (g === 1) return '男'
  if (g === 2) return '女'
  return '保密'
})

const greeting = computed(() => {
  const h = new Date().getHours()
  if (h < 6) return '夜深了'
  if (h < 12) return '早上好'
  if (h < 14) return '中午好'
  if (h < 18) return '下午好'
  return '晚上好'
})

const menuItems = computed(() => {
  const items = [
    { id: 'overview', name: '账户概览', icon: 'ri:home-line' },
    { id: 'profile', name: '个人资料', icon: 'ri:user-line' },
    { id: 'password', name: '修改密码', icon: 'ri:lock-line' },
  ]
  if (appUserStore.isParentLogin) {
    items.push({ id: 'report', name: '学习报告', icon: 'ri:bar-chart-line' })
  }
  return items
})

const activeMenu = ref('overview')

onMounted(async () => {
  if (!appUserStore.getIsLogin) return
  try {
    const res = await getChildProfile()
    if (res) {
      appUserStore.childInfo = {
        ...appUserStore.childInfo,
        childId: res.childId,
        username: res.username,
        nickname: res.nickname,
        fullName: res.fullName,
        gender: res.gender,
        birthDate: res.birthDate,
        ageYears: res.ageYears,
        schoolId: res.classInfo?.schoolId,
        schoolName: res.classInfo?.schoolName,
        classId: res.classInfo?.classId,
        className: res.classInfo?.className,
        grade: res.classInfo?.grade,
        teacherId: res.classInfo?.teacherId,
        teacherName: res.classInfo?.teacherName,
        stats: res.stats
      }
    }
  } catch {
    appUserStore.logOut()
  }
})

// ===== 家长登录 =====
const showParentLoginInput = ref(false)
const parentPassword = ref('')
const parentLoginLoading = ref(false)

const handleParentLogin = async () => {
  if (!parentPassword.value) {
    ElMessage.warning('请输入家长密码')
    return
  }
  parentLoginLoading.value = true
  try {
    const res = await parentLogin({ password: parentPassword.value })
    appUserStore.setParentInfo(res)
    ElMessage.success('家长登录成功')
    showParentLoginInput.value = false
    parentPassword.value = ''
    if (res.forceChangePassword) {
      ElMessage.info('请修改家长密码')
      activeMenu.value = 'password'
    }
  } catch {
    // 错误已由拦截器处理
  } finally {
    parentLoginLoading.value = false
  }
}

const handleParentLogout = () => {
  appUserStore.clearParentInfo()
  ElMessage.success('家长已退出')
  if (activeMenu.value === 'report') {
    activeMenu.value = 'overview'
  }
}

// ===== 个人资料 =====
const profileForm = reactive({
  nickname: childInfo.value.nickname || ''
})
const saving = ref(false)

const handleSaveProfile = async () => {
  saving.value = true
  try {
    await updateChildProfile({ nickname: profileForm.nickname })
    ElMessage.success('保存成功')
    appUserStore.childInfo = { ...appUserStore.childInfo, nickname: profileForm.nickname }
  } catch {
    // 拦截器已处理
  } finally {
    saving.value = false
  }
}

// ===== 修改密码 =====
const passwordFormRef = ref<FormInstance>()
const passwordForm = reactive({
  oldPassword: '',
  newPassword: '',
  confirmPassword: ''
})

const passwordRules: FormRules = {
  oldPassword: [{ required: true, message: '请输入当前密码', trigger: 'blur' }],
  newPassword: [
    { required: true, message: '请输入新密码', trigger: 'blur' },
    { min: 6, message: '密码不少于 6 位', trigger: 'blur' },
  ],
  confirmPassword: [
    { required: true, message: '请再次输入新密码', trigger: 'blur' },
    {
      validator: (_r: any, v: string, cb: any) => {
        v !== passwordForm.newPassword ? cb(new Error('两次密码不一致')) : cb()
      },
      trigger: 'blur',
    },
  ],
}

const changingPassword = ref(false)

const handleChangePassword = async () => {
  if (!passwordFormRef.value) return
  const valid = await passwordFormRef.value.validate().catch(() => false)
  if (!valid) return

  changingPassword.value = true
  try {
    await changePassword({
      oldPassword: passwordForm.oldPassword,
      newPassword: passwordForm.newPassword
    })
    ElMessage.success('密码修改成功')
    passwordFormRef.value.resetFields()
  } catch {
    // 拦截器已处理
  } finally {
    changingPassword.value = false
  }
}

// ===== 登出 =====
const handleLogout = async () => {
  await appUserStore.logOut()
}
</script>

<style lang="scss" scoped>
.text-clay-foreground { color: #32325d; }
.text-clay-muted { color: #8898aa; }
.text-clay-accent { color: #5a8dee; }
.text-clay-success { color: #71dd37; }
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
.shadow-clay-btn-hover {
  box-shadow: 16px 16px 32px rgba(90, 141, 238, 0.4), -10px -10px 20px rgba(255, 255, 255, 0.5),
    inset 4px 4px 8px rgba(255, 255, 255, 0.4), inset -4px -4px 8px rgba(0, 0, 0, 0.05);
}
.shadow-clay-pressed {
  box-shadow: inset 10px 10px 20px #e0e5ec, inset -10px -10px 20px #ffffff;
}

@keyframes breathe { 0%, 100% { transform: scale(1); } 50% { transform: scale(1.05); } }
.animate-breathe { animation: breathe 6s ease-in-out infinite; }

.animate-in {
  animation: slideIn 0.4s ease-out;
}
@keyframes slideIn {
  from { opacity: 0; transform: translateY(12px); }
  to { opacity: 1; transform: translateY(0); }
}

:deep(.clay-input) {
  .el-input__wrapper {
    height: 48px;
    padding: 0 16px;
    border-radius: 16px;
    background: #f0f3f8;
    box-shadow: inset 10px 10px 20px #e0e5ec, inset -10px -10px 20px #ffffff;
    border: none;
    transition: all 0.3s;
    &.is-focus {
      background: #fff;
      box-shadow: 16px 16px 32px rgba(165, 175, 190, 0.3), -10px -10px 24px rgba(255, 255, 255, 0.9),
        inset 6px 6px 12px rgba(90, 141, 238, 0.03), inset -6px -6px 12px rgba(255, 255, 255, 1);
    }
  }
  .el-input__inner { font-weight: 500; color: #32325d; }
}
</style>

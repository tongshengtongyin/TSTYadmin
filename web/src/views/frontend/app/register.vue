<template>
  <main class="pt-20 pb-8 px-6 flex items-center justify-center min-h-[80vh]">
    <div class="w-full max-w-lg relative">
      <div class="bg-white/70 backdrop-blur-2xl rounded-[48px] shadow-clay-deep border border-[#d1d9e6]/40 p-8 md:p-10 relative z-10">
        <!-- Header -->
        <div class="text-center mb-6">
          <div class="inline-flex w-14 h-14 rounded-[18px] bg-gradient-to-br from-blue-400 to-blue-600 shadow-clay-btn items-center justify-center text-white text-2xl font-black mb-4 animate-breathe">
            <ArtSvgIcon icon="ri:user-add-line" class="text-xl" />
          </div>
          <h1 class="font-heading font-black text-2xl text-clay-foreground mb-1">幼儿注册</h1>
          <p class="text-clay-muted text-sm font-medium">请输入许可码和注册信息</p>
        </div>

        <!-- 注册成功状态 -->
        <div v-if="registerSuccess" class="text-center py-8">
          <div class="w-20 h-20 rounded-[24px] bg-gradient-to-br from-green-400 to-green-600 shadow-clay-btn flex items-center justify-center text-4xl mx-auto mb-6">✓</div>
          <h2 class="font-heading font-black text-2xl text-clay-foreground mb-2">注册成功！</h2>
          <p class="text-clay-muted font-medium mb-8">{{ successMessage }}</p>
          <button
            type="button"
            class="w-full h-14 rounded-2xl bg-gradient-to-br from-blue-400 to-blue-600 text-white font-black text-lg shadow-clay-btn hover:shadow-clay-btn-hover hover:-translate-y-1 active:scale-95 active:shadow-clay-pressed transition-all duration-300 flex items-center justify-center gap-2"
            @click="router.push('/user/login')"
          >
            <ArtSvgIcon icon="ri:login-box-line" class="text-xl" />
            前往登录
          </button>
        </div>

        <!-- 注册表单 -->
        <ElForm v-else ref="formRef" :model="formData" :rules="rules" label-position="top" @keyup.enter="handleSubmit">
          <!-- 许可码 - 全宽 -->
          <ElFormItem prop="licenseCode">
            <template #label><span class="form-label">许可码</span></template>
            <ElInput
              v-model.trim="formData.licenseCode"
              placeholder="请输入许可码"
              size="large"
              class="clay-input"
            >
              <template #prefix>
                <ArtSvgIcon icon="ri:ticket-line" class="text-lg text-clay-muted" />
              </template>
            </ElInput>
          </ElFormItem>

          <!-- 用户名 - 全宽 -->
          <ElFormItem prop="username">
            <template #label><span class="form-label">用户名</span></template>
            <ElInput
              v-model.trim="formData.username"
              placeholder="请输入用户名"
              size="large"
              class="clay-input"
            >
              <template #prefix>
                <ArtSvgIcon icon="ri:user-line" class="text-lg text-clay-muted" />
              </template>
            </ElInput>
          </ElFormItem>

          <!-- 密码 + 确认密码 - 并排 -->
          <div class="grid grid-cols-2 gap-4">
            <ElFormItem prop="password">
              <template #label><span class="form-label">密码</span></template>
              <ElInput
                v-model.trim="formData.password"
                placeholder="不少于6位"
                type="password"
                show-password
                size="large"
                class="clay-input"
              >
                <template #prefix>
                  <ArtSvgIcon icon="ri:lock-line" class="text-lg text-clay-muted" />
                </template>
              </ElInput>
            </ElFormItem>

            <ElFormItem prop="confirmPassword">
              <template #label><span class="form-label">确认密码</span></template>
              <ElInput
                v-model.trim="formData.confirmPassword"
                placeholder="再次输入"
                type="password"
                show-password
                size="large"
                class="clay-input"
              >
                <template #prefix>
                  <ArtSvgIcon icon="ri:lock-line" class="text-lg text-clay-muted" />
                </template>
              </ElInput>
            </ElFormItem>
          </div>

          <!-- 姓名 + 昵称 - 并排 -->
          <div class="grid grid-cols-2 gap-4">
            <ElFormItem prop="fullName">
              <template #label><span class="form-label">姓名</span></template>
              <ElInput
                v-model.trim="formData.fullName"
                placeholder="真实姓名"
                size="large"
                class="clay-input"
              >
                <template #prefix>
                  <ArtSvgIcon icon="ri:id-card-line" class="text-lg text-clay-muted" />
                </template>
              </ElInput>
            </ElFormItem>

            <ElFormItem prop="nickname">
              <template #label><span class="form-label">昵称</span></template>
              <ElInput
                v-model.trim="formData.nickname"
                placeholder="昵称"
                size="large"
                class="clay-input"
              >
                <template #prefix>
                  <ArtSvgIcon icon="ri:emotion-line" class="text-lg text-clay-muted" />
                </template>
              </ElInput>
            </ElFormItem>
          </div>

          <!-- 性别 + 出生日期 - 并排 -->
          <div class="grid grid-cols-2 gap-4">
            <ElFormItem prop="gender">
              <template #label><span class="form-label">性别</span></template>
              <ElSelect v-model="formData.gender" placeholder="选择性别" size="large" class="clay-select w-full">
                <ElOption :value="1" label="男" />
                <ElOption :value="2" label="女" />
                <ElOption :value="0" label="保密" />
              </ElSelect>
            </ElFormItem>

            <ElFormItem prop="birthDate">
              <template #label><span class="form-label">出生日期</span></template>
              <ElDatePicker
                v-model="formData.birthDate"
                type="date"
                placeholder="选择日期"
                size="large"
                class="clay-select w-full"
                format="YYYY-MM-DD"
                value-format="YYYY-MM-DD"
              />
            </ElFormItem>
          </div>

          <!-- 提交按钮 -->
          <button
            type="button"
            class="w-full h-14 rounded-2xl bg-gradient-to-br from-blue-400 to-blue-600 text-white font-black text-lg shadow-clay-btn hover:shadow-clay-btn-hover hover:-translate-y-1 active:scale-95 active:shadow-clay-pressed transition-all duration-300 mt-2 flex items-center justify-center gap-2"
            :disabled="loading"
            @click="handleSubmit"
          >
            <ArtSvgIcon v-if="loading" icon="ri:loader-4-line" class="text-xl animate-spin" />
            {{ loading ? '注册中...' : '立即注册' }}
          </button>
        </ElForm>

        <!-- Footer -->
        <div v-if="!registerSuccess" class="mt-4 text-center">
          <p class="text-sm text-clay-muted font-medium">
            已有账号？
            <RouterLink to="/user/login" class="text-clay-accent font-black hover:underline ml-1">返回登录</RouterLink>
          </p>
        </div>
      </div>

      <!-- 装饰球 -->
      <div class="absolute -top-6 -right-6 w-16 h-16 rounded-full bg-gradient-to-br from-blue-400 to-blue-600 shadow-clay-btn animate-breathe flex items-center justify-center text-white text-xl font-bold z-20">
        Hi!
      </div>
      <div class="absolute -bottom-10 -left-10 w-32 h-32 rounded-full bg-gradient-to-br from-cyan-300 to-cyan-500 opacity-20 blur-2xl animate-float z-0"></div>
    </div>
  </main>
</template>

<script setup lang="ts">
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { register } from '@/api/frontend'

defineOptions({ name: 'AppRegister' })

const router = useRouter()

const formRef = ref<FormInstance>()
const formData = reactive({
  licenseCode: '',
  username: '',
  password: '',
  confirmPassword: '',
  fullName: '',
  nickname: '',
  gender: 0,
  birthDate: ''
})

const rules: FormRules = {
  licenseCode: [{ required: true, message: '请输入许可码', trigger: 'blur' }],
  username: [{ required: true, message: '请输入用户名', trigger: 'blur' }],
  password: [
    { required: true, message: '请输入密码', trigger: 'blur' },
    { min: 6, message: '密码长度不能少于6位', trigger: 'blur' }
  ],
  confirmPassword: [
    { required: true, message: '请再次输入密码', trigger: 'blur' },
    {
      validator: (_r: any, v: string, cb: any) => {
        v !== formData.password ? cb(new Error('两次输入的密码不一致')) : cb()
      },
      trigger: 'blur'
    }
  ],
  fullName: [{ required: true, message: '请输入姓名', trigger: 'blur' }],
  nickname: [{ required: true, message: '请输入昵称', trigger: 'blur' }],
  gender: [{ required: true, message: '请选择性别', trigger: 'change' }],
  birthDate: [{ required: true, message: '请选择出生日期', trigger: 'change' }]
}

const loading = ref(false)
const registerSuccess = ref(false)
const successMessage = ref('')

const handleSubmit = async () => {
  if (!formRef.value) return
  const valid = await formRef.value.validate().catch(() => false)
  if (!valid) return

  loading.value = true
  try {
    const result = await register({
      licenseCode: formData.licenseCode,
      username: formData.username,
      password: formData.password,
      confirmPassword: formData.confirmPassword,
      fullName: formData.fullName,
      nickname: formData.nickname,
      gender: formData.gender,
      birthDate: formData.birthDate
    })

    registerSuccess.value = true
    successMessage.value = result.message || '注册成功，请登录'
  } catch {
    // 错误已由拦截器处理
  } finally {
    loading.value = false
  }
}
</script>

<style lang="scss" scoped>
.text-clay-foreground { color: #32325d; }
.text-clay-muted { color: #8898aa; }
.text-clay-accent { color: #5a8dee; }
.font-heading { font-family: 'Nunito', 'PingFang SC', sans-serif; }

.form-label {
  font-size: 13px;
  font-weight: 700;
  color: #32325d;
  margin-left: 2px;
}

:deep(.el-form-item) {
  margin-bottom: 16px;
}

.shadow-clay-deep {
  box-shadow: 30px 30px 60px #d1d9e6, -30px -30px 60px #ffffff,
    inset 10px 10px 20px rgba(90, 141, 238, 0.05), inset -10px -10px 20px rgba(255, 255, 255, 0.8);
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
@keyframes float { 0%, 100% { transform: translateY(0); } 50% { transform: translateY(-20px); } }
.animate-float { animation: float 8s ease-in-out infinite; }

:deep(.clay-input) {
  .el-input__wrapper {
    height: 44px;
    padding: 0 14px;
    border-radius: 14px;
    background: #f0f3f8;
    box-shadow: inset 8px 8px 16px #e0e5ec, inset -8px -8px 16px #ffffff;
    border: none;
    transition: all 0.3s;
    &.is-focus {
      background: #fff;
      box-shadow: 12px 12px 24px rgba(165, 175, 190, 0.25), -8px -8px 16px rgba(255, 255, 255, 0.9),
        inset 4px 4px 8px rgba(90, 141, 238, 0.03), inset -4px -4px 8px rgba(255, 255, 255, 1);
    }
  }
  .el-input__inner { font-weight: 500; color: #32325d; font-size: 14px; }
}

:deep(.clay-select) {
  .el-select__wrapper {
    height: 44px;
    padding: 0 14px;
    border-radius: 14px;
    background: #f0f3f8;
    box-shadow: inset 8px 8px 16px #e0e5ec, inset -8px -8px 16px #ffffff;
    border: none;
  }
  .el-input__wrapper {
    height: 44px;
    padding: 0 14px;
    border-radius: 14px;
    background: #f0f3f8;
    box-shadow: inset 8px 8px 16px #e0e5ec, inset -8px -8px 16px #ffffff;
    border: none;
  }
}
</style>

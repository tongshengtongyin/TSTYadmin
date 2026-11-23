import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { router } from '@/router'
import { getDeviceId } from '@/utils/device'

export interface ChildStats {
  totalStars: number
  completedLevels: number
  totalLearningMinutes: number
  consecutiveDays: number
  avgScore: number
}

export interface ChildInfo {
  childId: number
  username: string
  nickname: string
  fullName: string
  birthDate: string
  ageYears: number
  gender: number
  schoolId: number
  schoolName: string
  classId: number
  className: string
  grade: string
  teacherId: number
  teacherName: string
  stats: ChildStats
  isFirstLogin: boolean
  hasParentBound: boolean
}

export interface ParentInfo {
  parentId: number
  parentName: string
  relationship: string
  forceChangePassword: boolean
}

export const useAppUserStore = defineStore(
  'appUserStore',
  () => {
    const isLogin = ref(false)
    const accessToken = ref('')
    const refreshToken = ref('')
    const childInfo = ref<Partial<ChildInfo>>({})
    const parentInfo = ref<Partial<ParentInfo>>({})
    const deviceId = ref('')

    const getIsLogin = computed(() => isLogin.value && !!accessToken.value)
    const isParentLogin = computed(() => !!parentInfo.value.parentId)

    const setChildLoginData = (data: {
      childId: number
      username: string
      nickname: string
      fullName: string
      birthDate: string
      ageYears: number
      gender: number
      schoolId: number
      schoolName: string
      classId: number
      className: string
      grade: string
      teacherId: number
      teacherName: string
      stats: ChildStats
      isFirstLogin: boolean
      hasParentBound: boolean
      accessToken: string
      refreshToken: string
    }) => {
      const { accessToken: at, refreshToken: rt, ...info } = data
      accessToken.value = at
      refreshToken.value = rt
      childInfo.value = info
      isLogin.value = true
      if (!deviceId.value) {
        deviceId.value = getDeviceId()
      }
    }

    const setParentInfo = (data: ParentInfo) => {
      parentInfo.value = data
    }

    const clearParentInfo = () => {
      parentInfo.value = {}
    }

    const setToken = (at: string, rt: string) => {
      accessToken.value = at
      refreshToken.value = rt
    }

    const getDeviceId = (): string => {
      if (!deviceId.value) {
        deviceId.value = getDeviceId()
      }
      return deviceId.value
    }

    const logOut = async () => {
      const oldToken = accessToken.value
      const oldDeviceId = deviceId.value

      isLogin.value = false
      accessToken.value = ''
      refreshToken.value = ''
      childInfo.value = {}
      parentInfo.value = {}

      if (oldToken) {
        try {
          const { appRequest } = await import('@/utils/http')
          await appRequest.post({ url: '/auth/logout', data: { deviceId: oldDeviceId } })
        } catch { /* ignore */ }
      }

      const currentRoute = router.currentRoute.value
      if (currentRoute.path !== '/user/login') {
        const redirectPath = currentRoute.fullPath
        router.push({
          path: '/user/login',
          query: redirectPath ? { redirect: redirectPath } : undefined
        })
      }
    }

    return {
      isLogin,
      accessToken,
      refreshToken,
      childInfo,
      parentInfo,
      deviceId,
      getIsLogin,
      isParentLogin,
      setChildLoginData,
      setParentInfo,
      clearParentInfo,
      setToken,
      getDeviceId,
      logOut
    }
  },
  {
    persist: {
      key: 'appUser',
      storage: localStorage
    }
  }
)

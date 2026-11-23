import { appRequest } from '@/utils/http'

export interface ChildLoginParams {
  username: string
  password: string
  deviceId: string
  deviceType: string
}

export interface ChildLoginResult {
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
  stats: {
    totalStars: number
    completedLevels: number
    totalLearningMinutes: number
    consecutiveDays: number
    avgScore: number
  }
  accessToken: string
  refreshToken: string
  tokenExpiresIn: number
  isFirstLogin: boolean
  hasParentBound: boolean
}

export interface ParentLoginParams {
  password: string
}

export interface ParentLoginResult {
  parentId: number
  parentName: string
  relationship: string
  forceChangePassword: boolean
}

export interface RefreshTokenParams {
  refreshToken: string
  deviceId: string
}

export interface RefreshTokenResult {
  accessToken: string
  refreshToken: string
  tokenExpiresIn: number
}

export interface LogoutParams {
  deviceId: string
}

export interface VerifyTokenResult {
  valid: boolean
  userId: number
  userType: string
}

export interface AppChangePasswordParams {
  oldPassword: string
  newPassword: string
}

export interface AppChangePasswordResult {
  success: boolean
}

export interface AccountStatusResult {
  status: string
  lockedUntil?: string
}

export function childLogin(params: ChildLoginParams) {
  return appRequest.post<ChildLoginResult>({
    url: '/auth/child/login-password',
    data: params
  })
}

export function parentLogin(params: ParentLoginParams) {
  return appRequest.post<ParentLoginResult>({
    url: '/auth/parent/login',
    data: params
  })
}

export function refreshToken(params: RefreshTokenParams) {
  return appRequest.post<RefreshTokenResult>({
    url: '/auth/refresh',
    data: params
  })
}

export function logout(params: LogoutParams) {
  return appRequest.post<void>({
    url: '/auth/logout',
    data: params
  })
}

export function verifyToken() {
  return appRequest.get<VerifyTokenResult>({
    url: '/auth/verify'
  })
}

export function changePassword(params: AppChangePasswordParams) {
  return appRequest.post<AppChangePasswordResult>({
    url: '/auth/change-password',
    data: params
  })
}

export function parentChangePassword(params: AppChangePasswordParams) {
  return appRequest.post<AppChangePasswordResult>({
    url: '/auth/parent/change-password',
    data: params
  })
}

export function getAccountStatus() {
  return appRequest.get<AccountStatusResult>({
    url: '/auth/account-status'
  })
}

export interface RegisterParams {
  licenseCode: string
  username: string
  password: string
  confirmPassword: string
  fullName: string
  nickname: string
  gender: number
  birthDate: string
}

export interface RegisterResult {
  success: boolean
  childId: number
  message: string
}

export function register(params: RegisterParams) {
  return appRequest.post<RegisterResult>({
    url: '/auth/register',
    data: params
  })
}

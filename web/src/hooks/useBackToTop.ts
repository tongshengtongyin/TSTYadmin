import { ref, onMounted, onUnmounted } from 'vue'

export function useBackToTop(scrollThreshold = 500) {
  const visible = ref(false)
  let scrollHandler: (() => void) | null = null

  function scrollToTop() {
    window.scrollTo({ top: 0, behavior: 'smooth' })
  }

  onMounted(() => {
    scrollHandler = () => {
      visible.value = window.scrollY > scrollThreshold
    }
    window.addEventListener('scroll', scrollHandler, { passive: true })
  })

  onUnmounted(() => {
    if (scrollHandler) {
      window.removeEventListener('scroll', scrollHandler)
    }
  })

  return { visible, scrollToTop }
}
